// Package config membaca konfigurasi dari environment variables,
// meniru application.yml milik backend Spring Boot asli.
package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret        string
	JWTExpire        time.Duration
	JWTRefreshExpire time.Duration
}

func loadEnvFile() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}

	for {
		path := filepath.Join(dir, ".env")
		file, err := os.Open(path)
		if err == nil {
			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				parts := SplitEnvLine(line)
				if len(parts) != 2 {
					continue
				}
				key := strings.TrimSpace(parts[0])
				value := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
				if key != "" {
					if _, exists := os.LookupEnv(key); !exists {
						_ = os.Setenv(key, value)
					}
				}
			}
			_ = file.Close()
			return
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}

func SplitEnvLine(line string) []string {
	index := strings.Index(line, "=")
	if index < 0 {
		return nil
	}
	return []string{line[:index], line[index+1:]}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Load() *Config {
	loadEnvFile()
	jwtExpireMs, _ := strconv.Atoi(getenv("JWT_EXPIRE_LENGTH", "1800000"))            // 30 menit
	jwtRefreshMs, _ := strconv.Atoi(getenv("JWT_REFRESH_EXPIRE_LENGTH", "604800000")) // 7 hari

	return &Config{
		Port: getenv("PORT", "8080"),

		DBHost:     getenv("DB_HOST", "localhost"),
		DBPort:     getenv("DB_PORT", "5432"),
		DBUser:     getenv("DB_USER", "postgres"),
		DBPassword: getenv("DB_PASSWORD", "postgres"),
		DBName:     getenv("DB_NAME", "axiis"),
		DBSSLMode:  getenv("DB_SSLMODE", "disable"),

		JWTSecret:        getenv("JWT_SECRET_KEY", "change-me-in-production"),
		JWTExpire:        time.Duration(jwtExpireMs) * time.Millisecond,
		JWTRefreshExpire: time.Duration(jwtRefreshMs) * time.Millisecond,
	}
}

// DSN membangun connection string PostgreSQL untuk pgx.
func (c *Config) DSN() string {
	return "postgres://" + c.DBUser + ":" + c.DBPassword +
		"@" + c.DBHost + ":" + c.DBPort + "/" + c.DBName +
		"?sslmode=" + c.DBSSLMode
}
