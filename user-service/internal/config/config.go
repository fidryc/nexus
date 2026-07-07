package config

import (
	"flag"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Port     string `yaml:"port" env:"PORT" env-default:"5432"`
	Host     string `yaml:"host" env:"HOST" env-default:"localhost"`
	Name     string `yaml:"name" env:"NAME" env-default:"postgres"`
	User     string `yaml:"user" env:"USER" env-default:"user"`
	Password string `yaml:"password" env:"PASSWORD"`
}

const ENV_CONFIG_PATH_NAME = "CONFIG_PATH_NEXUS_USER_SERVICE"

func MustLoad() *Config {
	var cfg Config

	var configPath *string
	configPath = flag.String("config-path", "", "Path config file")
	flag.Parse()
	if *configPath != "" {
		err := cleanenv.ReadConfig(*configPath, &cfg)
		if err != nil {
			panic(err)
		}
		return &cfg
	}
	*configPath = os.Getenv(ENV_CONFIG_PATH_NAME)
	if *configPath != "" {
		err := cleanenv.ReadConfig(*configPath, &cfg)
		if err != nil {
			panic(err)
		}
		return &cfg
	}
	panic("Path to the configuration file not provided.")
}
