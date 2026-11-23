package models

type Config struct {
	AppName string
	Port    string
}

func NewConfig() *Config {
	return &Config{
		AppName: "BuildService",
		Port:    ":8080",
	}
}
