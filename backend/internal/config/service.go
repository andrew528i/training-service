package config

import "encoding/hex"

type Config struct {
	JwtSecret string `koanf:"jwt_secret"`
	Host      string `koanf:"host"`
	Port      int    `koanf:"port"`

	StaticFilePath string `koanf:"static_file_path"`
	StaticBaseUrl  string `koanf:"static_base_url"`
}

func (s *Config) JwtSecretBytes() ([]byte, error) {
	return hex.DecodeString(s.JwtSecret)
}
