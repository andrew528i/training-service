package shared

import (
	"database/sql"
	"os"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/suite"
	"golang.org/x/net/context"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"aft/shared/config"
)

const (
	postgresImage    = "postgres:16-alpine"
	postgresUsername = "postgres"
	postgresPassword = "postgres"
	postgresDatabase = "postgres"

	clickhouseImage    = "clickhouse/clickhouse-server:25.5-alpine"
	clickhouseUsername = "default"
	clickhousePassword = "clickhouse"
	clickhouseDatabase = "default"
)

type Suite[S any] struct {
	suite.Suite

	Ctx    context.Context
	Cancel context.CancelFunc
	Config *config.Config[S]
	Logger zerolog.Logger

	PostgresEnabled   bool
	PostgresContainer *postgres.PostgresContainer
	PostgresConn      *pgxpool.Pool

	ClickhouseEnabled   bool
	ClickhouseContainer testcontainers.Container
	ClickhouseConn      driver.Conn
}

func (s *Suite[S]) SetupSuite() {
	s.Ctx, s.Cancel = context.WithCancel(s.T().Context())

	s.Ctx = Logger.WithContext(s.Ctx)
	s.Logger = Logger

	var err error
	s.Config, err = config.Load[S]("", "")
	s.Require().NoError(err)
	s.Logger.Info().Msg("config loaded")

	if s.PostgresEnabled {
		s.startPostgres()
		s.migratePostgres()
	}

	if s.ClickhouseEnabled {
		s.startClickhouse()
		s.migrateClickhouse()
	}
}

func (s *Suite[S]) startPostgres() {
	// NOTE: https://github.com/testcontainers/testcontainers-go/issues/279#issuecomment-866840540
	s.NoError(os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true"))

	// start postgres container
	var err error
	s.PostgresContainer, err = postgres.Run(
		s.Ctx,
		postgresImage,
		postgres.WithDatabase(postgresDatabase),
		postgres.WithUsername(postgresUsername),
		postgres.WithPassword(postgresPassword),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithStartupTimeout(25*time.Second),
			wait.ForListeningPort("5432/tcp")),
	)
	s.Require().NoError(err)

	// update config database port
	containerPort, err := s.PostgresContainer.MappedPort(s.Ctx, "5432")
	s.Require().NoError(err)
	s.Config.Postgres = &config.Postgres{
		Host:              "localhost",
		Port:              containerPort.Int(),
		Username:          postgresUsername,
		Password:          postgresPassword,
		Database:          postgresDatabase,
		SslMode:           "disable",
		MaxConns:          5,
		MinConns:          1,
		MaxConnLifetime:   time.Minute,
		MaxConnIdleTime:   time.Minute,
		HealthCheckPeriod: time.Second * 30,
	}

	s.Logger.Info().
		Str("host", s.Config.Postgres.Host).
		Int("port", s.Config.Postgres.Port).
		Msg("postgres up")

	// connect to postgres
	s.PostgresConn, err = ConnectPostgres(s.Ctx, s.Config.Postgres)
	s.Require().NoError(err)
}

func (s *Suite[S]) migratePostgres() {
	if !s.PostgresEnabled {
		return
	}

	postgresMigrationDir, err := MigrationDirectory("postgres")
	if err != nil {
		s.Logger.Warn().Err(err).Msg("postgres skip migrations")
		s.Require().ErrorIs(err, ErrMigrationDirectoryNotFound)
		return
	}

	// apply migrations
	postgresNativeConn, err := sql.Open("postgres", s.Config.Postgres.Dsn())
	s.Require().NoError(err)

	s.NoError(goose.SetDialect("postgres"))
	s.NoError(goose.Up(postgresNativeConn, postgresMigrationDir))
}

func (s *Suite[S]) startClickhouse() {
	s.NoError(os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true"))

	var err error
	//s.ClickhouseContainer, err = clickhouse.Run(
	//	s.Ctx,
	//	clickhouseImage,
	//	clickhouse.WithUsername(clickhouseUsername),
	//	clickhouse.WithPassword(clickhousePassword),
	//	clickhouse.WithDatabase(clickhouseDatabase),
	//	testcontainers.WithWaitStrategy(
	//		wait.ForAll(
	//			wait.ForLog("Logging errors to").
	//				WithStartupTimeout(25*time.Second),
	//			wait.ForListeningPort("9000/tcp"),
	//			wait.ForListeningPort("8123/tcp"),
	//			wait.ForExposedPort(),
	//		)),
	//)
	//s.Require().NoError(err)
	containerRequest := testcontainers.ContainerRequest{
		Image:        clickhouseImage,
		ExposedPorts: []string{"9000/tcp", "8123/tcp"},
		Env: map[string]string{
			"CLICKHOUSE_DB":       clickhouseDatabase,
			"CLICKHOUSE_USER":     clickhouseUsername,
			"CLICKHOUSE_PASSWORD": clickhousePassword,
		},
		WaitingFor: wait.ForLog("Ready for connections").WithStartupTimeout(25 * time.Second),
	}

	// Start the container
	s.ClickhouseContainer, err = testcontainers.GenericContainer(
		s.Ctx,
		testcontainers.GenericContainerRequest{
			ContainerRequest: containerRequest,
			Started:          true,
		},
	)

	containerPort, err := s.ClickhouseContainer.MappedPort(s.Ctx, "9000")
	s.Require().NoError(err)
	s.Config.Clickhouse = &config.Clickhouse{
		Host:            "localhost",
		Port:            containerPort.Int(),
		Username:        clickhouseUsername,
		Password:        clickhousePassword,
		Database:        clickhouseDatabase,
		DialTimeout:     time.Minute,
		MaxOpenConns:    5,
		MaxIdleConns:    1,
		ConnMaxLifetime: time.Minute,
		BlockBufferSize: 10,
	}

	s.Logger.Info().
		Str("host", s.Config.Clickhouse.Host).
		Int("port", s.Config.Clickhouse.Port).
		Msg("clickhouse up")

	//time.Sleep(time.Second * 5)

	s.ClickhouseConn, err = ConnectClickhouse(s.Ctx, s.Config.Clickhouse)
	s.Require().NoError(err)
}

func (s *Suite[S]) migrateClickhouse() {
	if !s.ClickhouseEnabled {
		return
	}

	clickhouseMigrationDir, err := MigrationDirectory("clickhouse")
	if err != nil {
		s.Logger.Warn().Err(err).Msg("clickhouse skip migrations")
		s.Require().ErrorIs(err, ErrMigrationDirectoryNotFound)
		return
	}

	clickhouseNativeConn, err := sql.Open("clickhouse", s.Config.Clickhouse.Dsn())
	s.Require().NoError(err)

	s.NoError(goose.SetDialect("clickhouse"))
	s.NoError(goose.Up(clickhouseNativeConn, clickhouseMigrationDir))
}

func (s *Suite[S]) TearDownSuite() {
	if s.PostgresContainer != nil {
		s.Require().NoError(s.PostgresContainer.Terminate(s.Ctx))
	}
	if s.ClickhouseContainer != nil {
		s.Require().NoError(s.ClickhouseContainer.Terminate(s.Ctx))
	}
	if s.Cancel != nil {
		s.Cancel()
	}
}
