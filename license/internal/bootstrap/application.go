package bootstrap

import (
	"context"
	"crypto/ed25519"
	_ "embed"
	"os/signal"
	"syscall"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"golang.org/x/sync/errgroup"

	serviceConfig "aft/license/internal/config"
	"aft/license/internal/transport/rest"
	"aft/shared"
	sharedConfig "aft/shared/config"
	sharedApplication "aft/shared/pkg/application"
	sharedDomain "aft/shared/pkg/domain"
	sharedAdapter "aft/shared/pkg/repository/adapter"
	sharedStorage "aft/shared/pkg/repository/storage"
	sharedService "aft/shared/pkg/service"
)

//go:embed secret_key.bin
var secretKeyBytes []byte

const (
	EnvPrefix      = "AFT"
	ConfigFilename = "config.yaml"
)

func NewApp() *Application {
	return &Application{}
}

type Application struct {
	Ctx    context.Context
	Cancel context.CancelFunc

	Config *sharedConfig.Config[serviceConfig.Service]
	Logger zerolog.Logger

	// database connection
	PostgresConnection   *pgxpool.Pool
	ClickhouseConnection driver.Conn

	// repository
	UserStorage            sharedDomain.UserStorage
	UserCredentialsStorage sharedDomain.UserCredentialsStorage
	SettingsStorage        sharedDomain.SettingsStorage
	JournalStorage         sharedDomain.JournalStorage
	LicenseStorage         sharedDomain.LicenseStorage
	ModuleStorage          sharedDomain.ModuleStorage
	SmtpAdapter            sharedDomain.SmtpAdapter

	// service
	UserService  sharedDomain.UserService
	EmailService sharedDomain.EmailService

	// service factory
	UserAuthenticatorServiceFactory sharedDomain.UserAuthenticatorServiceFactory

	// application service
	UserAppService     sharedDomain.UserAppService
	SettingsAppService sharedDomain.SettingsAppService
	LicenseAppService  sharedDomain.LicenseAppService
	ModuleAppService   sharedDomain.ModuleAppService
	JournalAppService  sharedDomain.JournalAppService

	// transport
	RestServer *fiber.App
}

func (s *Application) Initialize() error {
	s.Ctx, s.Cancel = context.WithCancel(context.Background())

	var err error

	if s.Config == nil {
		s.Config, err = sharedConfig.Load[serviceConfig.Service](EnvPrefix, ConfigFilename)
		if err != nil {
			return err
		}
	}

	// TODO: validate config

	// logger
	s.Logger = shared.Logger
	s.Ctx = s.Logger.WithContext(s.Ctx)

	s.PostgresConnection, err = shared.ConnectPostgres(s.Ctx, s.Config.Postgres)
	if err != nil {
		return err
	}

	s.ClickhouseConnection, err = shared.ConnectClickhouse(s.Ctx, s.Config.Clickhouse)
	if err != nil {
		return err
	}

	s.UserStorage = sharedStorage.NewUserStorage(s.PostgresConnection)
	s.UserCredentialsStorage = sharedStorage.NewUserCredentialsStorage(s.PostgresConnection)
	s.LicenseStorage = sharedStorage.NewLicenseStorage(s.PostgresConnection)
	s.ModuleStorage = sharedStorage.NewModuleStorage()
	s.SettingsStorage = sharedStorage.NewSettingsStorage(s.PostgresConnection)
	s.JournalStorage = sharedStorage.NewJournalStorage(s.ClickhouseConnection)
	s.SmtpAdapter = sharedAdapter.NewSmtpAdapter(s.SettingsStorage)

	// service
	jwtSecret, err := s.Config.Service.JwtSecretBytes()
	if err != nil {
		return err
	}
	s.UserService = sharedService.NewUserService(jwtSecret, s.UserStorage, s.UserCredentialsStorage)

	ldapAdapterFactory := sharedAdapter.NewLdapAdapterFactory(s.SettingsStorage)

	s.UserAuthenticatorServiceFactory = sharedService.NewUserAuthenticatorServiceFactory(
		s.UserCredentialsStorage,
		s.SettingsStorage,
		ldapAdapterFactory,
	)
	s.EmailService = sharedService.NewEmailService(s.Config.FrontBaseUrl, s.SmtpAdapter)

	// application service
	s.UserAppService = sharedApplication.NewUserAppService(
		s.Config.Service.TokenLifetime,
		s.Config.Service.RefreshTokenLifetime,
		s.UserService,
		s.UserAuthenticatorServiceFactory,
		s.EmailService,
		s.UserStorage,
		s.UserCredentialsStorage,
		ldapAdapterFactory,
		s.JournalStorage,
	)

	s.SettingsAppService = sharedApplication.NewSettingsAppService(s.SettingsStorage, s.JournalStorage, s.Config.Service.StaticBaseUrl, "")

	//publicKey, privateKey, err := ed25519.GenerateKey(nil)
	secretKey := ed25519.NewKeyFromSeed(secretKeyBytes)
	publicKey := secretKey.Public().(ed25519.PublicKey)
	s.LicenseAppService = sharedApplication.NewLicenseAppService(
		publicKey,
		secretKey,
		s.LicenseStorage,
		s.SettingsStorage,
		s.ModuleStorage,
		s.UserStorage,
		s.JournalStorage,
	)
	s.ModuleAppService = sharedApplication.NewModuleAppService(s.ModuleStorage)

	s.JournalAppService = sharedApplication.NewJournalAppService(s.JournalStorage, s.UserAppService)

	// transport
	s.RestServer = rest.New(
		s.UserService,
		s.UserAppService,
		s.SettingsAppService,
		s.LicenseAppService,
		s.ModuleAppService,
		s.JournalAppService,
	)

	s.Logger.Info().Msg("application initialized")

	return nil
}

func (s *Application) Start() error {
	ctx, cancel := signal.NotifyContext(s.Ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// apply migrations
	if err := shared.ApplyMigrations(s.Config.Postgres); err != nil {
		return err
	}
	if err := shared.ApplyMigrations(s.Config.Clickhouse); err != nil {
		return err
	}

	// create initial user once if needed
	if err := s.UserService.CreateInitialUser(s.Ctx); err != nil {
		return err
	}

	// start the application
	var eg errgroup.Group

	eg.Go(func() error {
		s.Logger.Info().
			Str("host", s.Config.Service.Host).
			Int("port", s.Config.Service.Port).
			Msg("rest server started")

		return s.RestServer.Listen(s.Config.Service.RestListenAddress(), fiber.ListenConfig{
			GracefulContext:       s.Ctx,
			DisableStartupMessage: true,
		})
	})

	eg.Go(func() error {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.RestServer.ShutdownWithContext(shutdownCtx)
	})

	s.Logger.Info().Msg("application started")

	level := zerolog.InfoLevel
	err := eg.Wait()
	if err != nil {
		level = zerolog.ErrorLevel
	}

	s.Logger.WithLevel(level).Err(err).Msg("application stopped")
	return err
}
