package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DbPswd    string
	JwtSecret string
}

func (c *Config) Load() {
	err := godotenv.Load()
	if err != nil {
		log.Println("env not found using system")
	}
	db := os.Getenv("POSTGRES_PASSWORD")
	if db == "" {
		log.Fatal("DB password empty")
	}
	c.DbPswd = db
	jw := os.Getenv("JWT_SECRET")
	if jw == "" {
		log.Fatal("JWT is empty")
	}
	c.JwtSecret = jw
}
func Newconfig() *Config {
	c := &Config{}
	c.Load()
	return c
}
