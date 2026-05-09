package config

import (
    "fmt"
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    ServerPort string
    DBHost string
    DBPort string
    DBUser string
    DBPass string
    DBName string
}

func LoadConfig() *Config {
    _ = godotenv.Load()
    return &Config {
        ServerPort: getEnv("SERVER_PORT", "3000"),
        DBHost: getEnv("DB_HOST", "localhost"),
        DBPort: getEnv("DB_PORT", "5432"),
        DBUser: getEnv("DB_USER", "postgres"),
        DBPass: getEnv("DB_PASS", "12345"),
        DBName: getEnv("DB_NAME", "Test"),
    }
}

func getEnv(key, def string) string {
    if value, exists := os.LookupEnv(key); exists {
        return value
    }
    return def
}
func (c *Config) DSN() string {
    dsn := fmt.Sprintf(
        "postgres://%s:%s@%s:%s/%s?sslmode=disable",
        c.DBUser,
        c.DBPass,
        c.DBHost,
        c.DBPort,
        c.DBName,
    )
    return dsn
}