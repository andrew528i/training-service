package config

type Service struct {
	Host string `koanf:"host"`
	Port int    `koanf:"port"`
}
