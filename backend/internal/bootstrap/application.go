package bootstrap

import (
	"context"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/jackc/pgx/v5/pgxpool"

	serviceConfig "aft/backend/internal/config"
	"aft/backend/internal/domain"
	"aft/backend/internal/repository/adapter"
	"aft/backend/internal/repository/storage"
	"aft/shared"
	sharedConfig "aft/shared/config"
	sharedDomain "aft/shared/pkg/domain"
	sharedStorage "aft/shared/pkg/repository/storage"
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
	UserStorage            sharedDomain.UserStorage
	TemplateStorage        domain.TemplateStorage
	TemplateArchiveAdapter domain.TemplateArchiveAdapter
	LicenseStorage         sharedDomain.LicenseStorage

	// service
	UserService sharedDomain.UserService
}

func (s *Application) Initialize() error {
	s.Ctx, s.Cancel = context.WithCancel(context.Background())
	config, err := sharedConfig.Load[serviceConfig.Config]("AFT", ConfigFilename)
	if err != nil {
		return err
	}
	s.Config = config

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
	s.TemplateArchiveAdapter = adapter.NewTemplateArchiveAdapter()
}
