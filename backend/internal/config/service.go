package config

type Config struct {
	StaticFilePath string `yaml:"static_file_path"`
	StaticBaseUrl  string `yaml:"static_base_url"`
}
