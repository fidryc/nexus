package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	DataBase DataBase `yaml:"database" env:"PORT" env-default:"5432"`
	Grpc     Grpc     `yaml:"grpc" env:"PORT" env-default:"8080"`
}

type DataBase struct {
	Port           int    `yaml:"port" env:"PORT"`
	Host           string `yaml:"host" env:"HOST"`
	Name           string `yaml:"name" env:"NAME"`
	User           string `yaml:"user" env:"USER"`
	Password       string `yaml:"password" env:"PASSWORD"`
	SSLMode        string `yaml:"ssl_mode" env:"SSLMODE"`
	TimeoutSeconds int    `yaml:"timeout_seconds"`
}

type Grpc struct {
	Port int `yaml:"port" env:"PORT"`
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

func (conf *Config) GetDataBaseUrl() string {
	connectionStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		conf.DataBase.User,
		conf.DataBase.Password,
		conf.DataBase.Host,
		conf.DataBase.Port,
		conf.DataBase.Name,
		conf.DataBase.SSLMode,
	)
	return connectionStr
}
