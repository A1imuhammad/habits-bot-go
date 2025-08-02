package config

import (
	"habits/postgress"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Postgres postgress.Config `yaml:"POSTGRES" env:"POSTGRES"`
	Telegram struct {
		Token string `yaml:"BOT_TOKEN" env:"BOT_TOKEN"`
	} `yaml:"TELEGRAM"`
}


func New() (*Config, error){
	var cfg Config
	if err := cleanenv.ReadConfig("../config/config.yaml", &cfg); err != nil {
		return nil, err
	}
	
	return &cfg, nil
}