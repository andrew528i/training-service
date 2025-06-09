package shared

import (
	"database/sql"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/suite"
	"golang.org/x/net/context"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/clickhouse"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"aft/shared/config"
)

const (
	postgresImage    = "postgres:16-alpine"
	postgresUsername = "postgres"
	postgresPassword = "postgres"
	postgresDatabase = "postgres"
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
	ClickhouseContainer *clickhouse.ClickhouseContainer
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

func (s *Suite[S]) TearDownSuite() {
	if s.PostgresContainer != nil {
		s.Require().NoError(s.PostgresContainer.Terminate(s.Ctx))
	}
	if s.Cancel != nil {
		s.Cancel()
	}
}
