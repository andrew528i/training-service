package shared

import (
	"context"
	"crypto/tls"

	"github.com/ClickHouse/clickhouse-go/v2"
	_ "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/rs/zerolog"

	"aft/shared/config"
)

func ConnectClickhouse(ctx context.Context, cfg *config.Clickhouse) (driver.Conn, error) {
	opts := &clickhouse.Options{
		Addr: []string{cfg.Address()},
		Auth: clickhouse.Auth{
			Username: cfg.Username,
			Password: cfg.Password,
			Database: cfg.Database,
		},
		DialTimeout:      cfg.DialTimeout,
		MaxOpenConns:     cfg.MaxOpenConns,
		MaxIdleConns:     cfg.MaxIdleConns,
		ConnMaxLifetime:  cfg.ConnMaxLifetime,
		ConnOpenStrategy: clickhouse.ConnOpenInOrder,
		BlockBufferSize:  cfg.BlockBufferSize,
		Compression:      &clickhouse.Compression{Method: clickhouse.CompressionLZ4},
	}

	if cfg.InsecureSkipVerify {
		opts.TLS = &tls.Config{InsecureSkipVerify: true}
	}

	conn, err := clickhouse.Open(opts)
	if err != nil {
		return nil, err
	}

	if err = conn.Ping(ctx); err != nil {
		conn.Close()
		return nil, err
	}

	zerolog.Ctx(ctx).
		Info().
		Str("host", cfg.Host).
		Int("port", cfg.Port).
		Str("username", cfg.Username).
		Str("database", cfg.Database).
		Msg("connected to clickhouse")

	return conn, nil
}
