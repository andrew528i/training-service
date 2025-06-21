package bootstrap

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"golang.org/x/sync/errgroup"

	serviceConfig "aft/backend/internal/config"
	"aft/backend/internal/domain"
	"aft/backend/internal/repository/storage"
	"aft/backend/internal/service"
	"aft/backend/internal/transport/rest"
	"aft/shared"
	sharedConfig "aft/shared/config"
	sharedDomain "aft/shared/pkg/domain"
	sharedStorage "aft/shared/pkg/repository/storage"
	sharedService "aft/shared/pkg/service"
)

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

	Config *sharedConfig.Config[serviceConfig.Config]
	Logger zerolog.Logger

	// database connection
	PostgresConnection   *pgxpool.Pool
	ClickhouseConnection driver.Conn

	// repository
	UserStorage            sharedDomain.UserStorage
	UserCredentialsStorage sharedDomain.UserCredentialsStorage
	LicenseStorage         sharedDomain.LicenseStorage
	SettingsStorage        sharedDomain.SettingsStorage
	TemplateStorage        domain.TemplateStorage
	TrainingStorage        domain.TrainingStorage

	// sharedService
	UserService            sharedDomain.UserService
	TemplateArchiveService domain.TemplateArchiveService

	// transport
	RestServer *fiber.App
}

func (s *Application) Initialize() error {
	s.Ctx, s.Cancel = context.WithCancel(context.Background())
	config, err := sharedConfig.Load[serviceConfig.Config](EnvPrefix, ConfigFilename)
	if err != nil {
		return err
	}
	s.Config = config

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
	s.SettingsStorage = sharedStorage.NewSettingsStorage(s.PostgresConnection)
	s.TemplateStorage = storage.NewTemplateStorage(s.PostgresConnection)
	s.TrainingStorage = storage.NewTrainingStorage(s.PostgresConnection)

	// sharedService
	jwtSecret, err := s.Config.Service.JwtSecretBytes()
	if err != nil {
		return err
	}
	s.UserService = sharedService.NewUserService(jwtSecret, s.UserStorage, s.UserCredentialsStorage)
	s.TemplateArchiveService = service.NewTemplateArchiveService(s.SettingsStorage)

	// transport
	s.RestServer = rest.New()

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
	//if err := shared.ApplyMigrations(s.Config.Clickhouse); err != nil {
	//	return err
	//}

	// create initial user if needed
	if err := s.UserService.CreateInitialUser(s.Ctx); err != nil {
		return err
	}

	// run the application
	var eg errgroup.Group

	eg.Go(func() error {
		s.Logger.Info().
			Str("host", s.Config.Service.Host).
			Int("port", s.Config.Service.Port).
			Msg("rest server started")

		return s.RestServer.Listen(s.Config.Service.RestListenAddress(), fiber.ListenConfig{
			GracefulContext: s.Ctx,
		})
	})

	eg.Go(func() error {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.RestServer.ShutdownWithContext(shutdownCtx)
	})

	s.Logger.Info().Msg("application started")

	return eg.Wait()
}
