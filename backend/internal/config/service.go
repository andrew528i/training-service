package config

type Service struct {
	StaticFilePath string `yaml:"static_file_path"`
	StaticBaseUrl  string `yaml:"static_base_url"`
}
