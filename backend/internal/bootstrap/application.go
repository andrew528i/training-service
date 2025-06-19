package bootstrap

import (
	"context"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/jackc/pgx/v5/pgxpool"

	serviceConfig "aft/backend/internal/config"
	"aft/backend/internal/domain"
	"aft/backend/internal/repository/storage"
	service2 "aft/backend/internal/service"
	"aft/shared"
	sharedConfig "aft/shared/config"
	sharedDomain "aft/shared/pkg/domain"
	sharedStorage "aft/shared/pkg/repository/storage"
	"aft/shared/pkg/service"
)

const (
	EnvPrefix      = "AFT"
	ConfigFilename = "config.yaml"
)

func New() *Application {
	return &Application{}
}

type Application struct {
	Ctx    context.Context
	Cancel context.CancelFunc

	Config *sharedConfig.Config[serviceConfig.Config]

	// database connection
	PostgresConnection   *pgxpool.Pool
	ClickhouseConnection driver.Conn

	// repository
	UserStorage     sharedDomain.UserStorage
	TemplateStorage domain.TemplateStorage
	LicenseStorage  sharedDomain.LicenseStorage
	SettingsStorage sharedDomain.SettingsStorage

	// service
	UserService            sharedDomain.UserService
	TemplateArchiveService domain.TemplateArchiveService
}

func (s *Application) Initialize() error {
	s.Ctx, s.Cancel = context.WithCancel(context.Background())
	config, err := sharedConfig.Load[serviceConfig.Config]("AFT", ConfigFilename)
	if err != nil {
		return err
	}
	s.Config = config

	// TODO: validate config

	s.PostgresConnection, err = shared.ConnectPostgres(s.Ctx, s.Config.Postgres)
	if err != nil {
		return err
	}

	s.ClickhouseConnection, err = shared.ConnectClickhouse(s.Ctx, s.Config.Clickhouse)
	if err != nil {
		return err
	}

	s.UserStorage = sharedStorage.NewUserStorage(s.PostgresConnection)
	s.TemplateStorage = storage.NewTemplateStorage(s.PostgresConnection)
	s.LicenseStorage = sharedStorage.NewLicenseStorage(s.PostgresConnection)
	s.SettingsStorage = sharedStorage.NewSettingsStorage(s.PostgresConnection)

	// service
	jwtSecret, err := s.Config.Service.JwtSecretBytes()
	if err != nil {
		return err
	}
	s.UserService = service.NewUserService(jwtSecret, s.UserStorage)
	s.TemplateArchiveService = service2.NewTemplateArchiveService(s.SettingsStorage)

	return nil
}
