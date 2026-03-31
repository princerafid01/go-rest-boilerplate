package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	Host          string
	Port          int
	Name          string
	User          string
	Password      string
	EnableSSLMODE bool
}

type Config struct {
	Version      string
	ServiceName  string
	HttpPort     int
	JwtSecretKey string
	DB           *DBConfig
}

var configurations *Config

func loadConfig() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found, reading from environment")
	}

	mustGetEnv := func(key string) string {
		v := os.Getenv(key)
		if v == "" {
			fmt.Printf("%s is required\n", key)
			os.Exit(1)
		}
		return v
	}

	mustGetInt := func(key string) int {
		v := mustGetEnv(key)
		n, err := strconv.Atoi(v)
		if err != nil {
			fmt.Printf("%s must be a number\n", key)
			os.Exit(1)
		}
		return n
	}

	mustGetBool := func(key string) bool {
		v := mustGetEnv(key)
		b, err := strconv.ParseBool(v)
		if err != nil {
			fmt.Printf("%s must be a boolean\n", key)
			os.Exit(1)
		}
		return b
	}

	configurations = &Config{
		Version:      mustGetEnv("VERSION"),
		ServiceName:  mustGetEnv("SERVICE_NAME"),
		HttpPort:     mustGetInt("HTTP_PORT"),
		JwtSecretKey: mustGetEnv("JWT_SECRET_KEY"),
		DB: &DBConfig{
			Host:          mustGetEnv("DB_HOST"),
			Port:          mustGetInt("DB_PORT"),
			Name:          mustGetEnv("DB_NAME"),
			User:          mustGetEnv("DB_USER"),
			Password:      mustGetEnv("DB_PASSWORD"),
			EnableSSLMODE: mustGetBool("DB_ENABLE_SSL_MODE"),
		},
	}
}

func GetConfig() *Config {
	if configurations == nil {
		loadConfig()
	}
	return configurations
}
