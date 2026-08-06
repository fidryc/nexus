package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env              string           `yaml:"env"`
	RedisConfig      RedisConfig      `yaml:"redis_config"`
	GRPCServerConfig GRPCServerConfig `yaml:"grpc_server_config"`
	KeysConfig       KeysConfig       `yaml:"keys_config"`
	DataBase         DataBase         `yaml:"database"`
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

type RedisConfig struct {
	Port           int    `yaml:"port" env:"PORT"`
	Host           string `yaml:"host" env:"HOST"`
	Password       string `yaml:"password" env:"PASSWORD"`
	TimeoutSeconds int    `yaml:"timeout_seconds" env:"TIMEOUT_SECONDS"`
}

type GRPCServerConfig struct {
	Port int `yaml:"port" env:"PORT"`
}

type KeysConfig struct {
	PrivateKey string `yaml:"private_key" env:"PRIVATE_KEY"`
	PublicKey  string `yaml:"public_key" env:"PUBLIC_KEY"`
}

const ENV_CONFIG_PATH_NAME = "CONFIG_PATH_NEXUS_CHAT_SERVICE"

func GetConfigPath() string {
	flagConfigPath := GetConfigPathFromFlag()
	if flagConfigPath != "" {
		return flagConfigPath
	}
	envConfigPath := GetConfigPathFromEnv()
	return envConfigPath
}

func GetConfigPathFromFlag() string {
	var configPath *string
	configPath = flag.String("config-path", "", "Path config file")
	flag.Parse()
	return *configPath
}

func GetConfigPathFromEnv() string {
	confPath := os.Getenv(ENV_CONFIG_PATH_NAME)
	return confPath
}

func MustLoad() *Config {
	path := GetConfigPath()
	return MustLoadWithPath(path)
}

func MustLoadWithPath(path string) *Config {
	var cfg Config
	err := cleanenv.ReadConfig(path, &cfg)
	if err != nil {
		panic(err)
	}
	return &cfg
}

func (conf *Config) GetRedisUrl() string {
	connectionStr := fmt.Sprintf(
		"redis://:%s@%s:%d",
		conf.RedisConfig.Password,
		conf.RedisConfig.Host,
		conf.RedisConfig.Port,
	)
	return connectionStr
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

func NewTestConfig() *Config {
	return &Config{
		Env: "local",

		RedisConfig: RedisConfig{
			Host:           "localhost",
			Port:           6379,
			Password:       "password",
			TimeoutSeconds: 1,
		},

		GRPCServerConfig: GRPCServerConfig{
			Port: 50052,
		},

		KeysConfig: KeysConfig{
			PrivateKey: "../../keys/private.pem",
			PublicKey:  "../../keys/public.pem",
		},
	}
}
