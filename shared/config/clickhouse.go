package config

type Clickhouse struct {
	Host               string `koanf:"host"`
	Port               int    `koanf:"port"`
	Username           string `koanf:"username"`
	Password           string `koanf:"password"`
	Database           string `koanf:"database"`
	InsecureSkipVerify bool   `koanf:"insecure_skip_verify"`
}
