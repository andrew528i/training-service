package config

import (
	"fmt"
	"time"
)

type Clickhouse struct {
	Host               string        `koanf:"host"`
	Port               int           `koanf:"port"`
	Username           string        `koanf:"username"`
	Password           string        `koanf:"password"`
	Database           string        `koanf:"database"`
	InsecureSkipVerify bool          `koanf:"insecure_skip_verify"`
	DialTimeout        time.Duration `koanf:"dial_timeout"`
	MaxOpenConns       int           `koanf:"max_open_conns"`
	MaxIdleConns       int           `koanf:"max_idle_conns"`
	ConnMaxLifetime    time.Duration `koanf:"conn_max_lifetime"`
	BlockBufferSize    uint8         `koanf:"block_buffer_size"`
}

func (s *Clickhouse) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

func (s *Clickhouse) Dsn() string {
	return fmt.Sprintf("tcp://%s:%s@%s:%d/%s", s.Username, s.Password, s.Host, s.Port, s.Database)
}

func (s *Clickhouse) Dialect() string {
	return "clickhouse"
}
