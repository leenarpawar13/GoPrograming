package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServer struct {
	Addr string `yaml:"address" env-required:"true"`
}

type Config struct {
	Env         string     `yaml:"env" env:"ENV" env-required:"true"`
	StoragePath string     `yaml:"storage_path" env-required:"true"`
	HTTPServer  HTTPServer `yaml:"http_server"`
}

func MustLoad() *Config {
	var configpath string
	configpath = os.Getenv("config_path")
	if configpath == "" {
		flags := flag.String("config", "", "path to the configration file")
		flag.Parse()
		configpath = *flags

		if configpath == "" {
			log.Fatal("config path not set")
		}

	}
	if _, err := os.Stat(configpath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist", configpath)
	}

	var cfg Config
	err := cleanenv.ReadConfig(configpath, &cfg)
	if err != nil {
		log.Fatalf("not read config file  %s", err.Error())
	}
	return &cfg
}
