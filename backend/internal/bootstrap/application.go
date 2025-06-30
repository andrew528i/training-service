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

	internalApplication "aft/backend/internal/application"
	serviceConfig "aft/backend/internal/config"
	"aft/backend/internal/domain"
	"aft/backend/internal/repository/storage"
	"aft/backend/internal/service"
	"aft/backend/internal/transport/rest"
	"aft/shared"
	sharedConfig "aft/shared/config"
	sharedApplication "aft/shared/pkg/application"
	sharedDomain "aft/shared/pkg/domain"
	sharedAdapter "aft/shared/pkg/repository/adapter"
	sharedStorage "aft/shared/pkg/repository/storage"
	sharedService "aft/shared/pkg/service"
)

//go:embed public_key.bin
var publicKeyBytes []byte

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
	UserStorage              sharedDomain.UserStorage
	UserCredentialsStorage   sharedDomain.UserCredentialsStorage
	LicenseStorage           sharedDomain.LicenseStorage
	ModuleStorage            sharedDomain.ModuleStorage
	SettingsStorage          sharedDomain.SettingsStorage
	JournalStorage           sharedDomain.JournalStorage
	TemplateStorage          domain.TemplateStorage
	TrainingStorage          domain.TrainingStorage
	ClientCredentialsStorage domain.ClientCredentialsStorage
	AnalyticsStorage         domain.AnalyticsStorage
	SmtpAdapter              sharedDomain.SmtpAdapter

	// service
	UserService            sharedDomain.UserService
	ClientService          domain.ClientService
	TrainingService        domain.TrainingService
	TemplateArchiveService domain.TemplateArchiveService
	EmailService           sharedDomain.EmailService

	// service factory
	UserAuthenticatorServiceFactory   sharedDomain.UserAuthenticatorServiceFactory
	ClientAuthenticatorServiceFactory domain.ClientAuthenticatorServiceFactory

	// application service
	UserAppService      sharedDomain.UserAppService
	SettingsAppService  sharedDomain.SettingsAppService
	LicenseAppService   sharedDomain.LicenseAppService
	ModuleAppService    sharedDomain.ModuleAppService
	JournalAppService   sharedDomain.JournalAppService
	ClientAppService    domain.ClientAppService
	TemplateAppService  domain.TemplateAppService
	TrainingAppService  domain.TrainingAppService
	AnalyticsAppService domain.AnalyticsAppService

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
	s.TemplateStorage = storage.NewTemplateStorage(s.PostgresConnection)
	s.TrainingStorage = storage.NewTrainingStorage(s.PostgresConnection)
	s.ClientCredentialsStorage = storage.NewClientCredentialsStorage(s.PostgresConnection)
	s.AnalyticsStorage = storage.NewAnalyticsStorage(s.ClickhouseConnection)
	s.SmtpAdapter = sharedAdapter.NewSmtpAdapter(s.SettingsStorage)

	// service
	jwtSecret, err := s.Config.Service.JwtSecretBytes()
	if err != nil {
		return err
	}
	s.UserService = sharedService.NewUserService(jwtSecret, s.UserStorage, s.UserCredentialsStorage)

	s.ClientService = service.NewClientService(jwtSecret, s.ClientCredentialsStorage)
	s.TrainingService = service.NewTrainingService(s.TemplateStorage, s.TrainingStorage)

	ldapAdapterFactory := sharedAdapter.NewLdapAdapterFactory(s.SettingsStorage)

	s.UserAuthenticatorServiceFactory = sharedService.NewUserAuthenticatorServiceFactory(
		s.UserCredentialsStorage,
		s.SettingsStorage,
		ldapAdapterFactory,
	)
	s.ClientAuthenticatorServiceFactory = service.NewClientAuthenticatorServiceFactory(
		s.ClientCredentialsStorage,
		s.UserStorage,
	)
	s.TemplateArchiveService = service.NewTemplateArchiveService(s.SettingsStorage)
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

	s.SettingsAppService = sharedApplication.NewSettingsAppService(s.SettingsStorage, s.JournalStorage, s.Config.Service.StaticBaseUrl, s.Config.Service.StaticFilePath)
	// lazy fill system settings (base api url and static path)
	systemSettings, err := s.SettingsAppService.SystemSettings(s.Ctx)
	if err != nil {
		return err
	}
	if err = s.SettingsAppService.SetSystemSettings(s.Ctx, systemSettings); err != nil {
		return err
	}

	//publicKey, privateKey, err := ed25519.GenerateKey(nil)
	publicKey := ed25519.PublicKey(publicKeyBytes)
	s.ModuleAppService = sharedApplication.NewModuleAppService(s.ModuleStorage)
	s.JournalAppService = sharedApplication.NewJournalAppService(s.JournalStorage, s.UserAppService)
	s.ClientAppService = internalApplication.NewClientAppService(
		s.Config.Service.TokenLifetime,
		s.Config.Service.RefreshTokenLifetime,
		s.UserService,
		s.ClientService,
		s.UserStorage,
		s.ClientCredentialsStorage,
		s.ClientAuthenticatorServiceFactory,
	)
	s.TemplateAppService = internalApplication.NewTemplateAppService(
		s.TemplateStorage,
		s.JournalStorage,
		s.TemplateArchiveService,
		s.TrainingStorage,
	)
	s.TrainingAppService = internalApplication.NewTrainingAppService(
		s.TrainingService,
		s.TrainingStorage,
		s.TemplateStorage,
	)
	s.AnalyticsAppService = internalApplication.NewAnalyticsAppService(s.AnalyticsStorage)
	s.LicenseAppService = sharedApplication.NewLicenseAppService(
		publicKey,
		nil,
		s.LicenseStorage,
		s.SettingsStorage,
		s.ModuleStorage,
		s.UserStorage,
		s.JournalStorage,
	)

	s.Logger.Info().Msg("application initialized")

	return nil
}

func (s *Application) Start() error {
	ctx, cancel := signal.NotifyContext(s.Ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// rest server init here for ability to spoof LicenseAppService during tests
	s.RestServer = rest.New(
		s.UserService,
		s.UserAppService,
		s.SettingsAppService,
		s.LicenseAppService,
		s.ModuleAppService,
		s.JournalAppService,
		s.TemplateAppService,
		s.ClientAppService,
		s.TrainingAppService,
		s.AnalyticsAppService,
	)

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
