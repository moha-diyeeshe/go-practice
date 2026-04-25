// package config

// import (
// 	"log"
// 	"os"
// 	"strconv"
// 	"github.com/joho/godotenv" // Loads .env file values into process environment.

// )



// type Config struct {
// 	AppEnv       string
// 	HTTPPort     int
// 	DBURL        string
// 	JWTSecret    string
// 	JWTTTLMinutes int
// }


// func LoadConfig() (*Config, error) {
// 	_ = godotenv.Load() // Try loading .env from current directory (ignore if file doesn't exist).

// 	cfg := &Config{
// 		AppEnv:       os.Getenv("APP_ENV"),
// 		DBURL:        os.Getenv("DB_URL"),
// 		JWTSecret:    os.Getenv("JWT_SECRET"),
// 		JWTTTLMinutes: 60, // Default value
// 		httpPort:     8080, // Default value
// 	}
// 	// appEnv := os.Getenv("APP_ENV")
// 	// httpPortStr := os.Getenv("HTTP_PORT")
// 	// dbURL := os.Getenv("DB_URL")
// 	// jwtSecret := os.Getenv("JWT_SECRET")
// 	// jwtTTLMinutesStr := os.Getenv("JWT_TTL_MINUTES")

// 	// httpPort, err := strconv.Atoi(httpPortStr)
// 	// if err != nil {
// 	// 	log.Printf("Invalid HTTP_PORT: %v, defaulting to 8080", err)
// 	// 	httpPort = 8080
// 	// }

// 	// jwtTTLMinutes, err := strconv.Atoi(jwtTTLMinutesStr)
// 	// if err != nil {
// 	// 	log.Printf("Invalid JWT_TTL_MINUTES: %v, defaulting to 60", err)
// 	// 	jwtTTLMinutes = 60
// 	// }

// 	if cfg.AppEnv == "" {
// 		log.Println("APP_ENV not set, defaulting to 'development'")
// 		cfg.AppEnv = "development"
// 	}

// 	if cfg.DBURL == "" {
// 		log.Fatal("DB_URL is required but not set")
// 	}
// 	if cfg.JWTSecret == "" {
// 		log.Fatal("JWT_SECRET is required but not set")
// 	}

// 	if httpPortStr := os.Getenv("HTTP_PORT"); httpPortStr != "" {
// 		httpPort, err := strconv.Atoi(httpPortStr)
// 		if err != nil {
// 			log.Printf("Invalid HTTP_PORT: %v, defaulting to 8080", err)
// 			cfg.HTTPPort = 8080
// 		} else {
// 			cfg.HTTPPort = httpPort
// 		}
// 	}

// 	return &Config{
// 		AppEnv:       appEnv,
// 		HTTPPort:     httpPort,
// 		DBURL:        dbURL,
// 		JWTSecret:    jwtSecret,
// 		JWTTTLMinutes: jwtTTLMinutes,
// 	}, nil
// }

package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv             string
	HTTPPort           int
	DBURL              string
	JWTSecret          string
	JWTTTLMinutes      int
	JWTRefreshTTLHours int
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	appEnv := os.Getenv("APP_ENV")
	httpPortStr := os.Getenv("HTTP_PORT")
	dbURL := os.Getenv("DB_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	jwtTTLMinutesStr := os.Getenv("JWT_TTL_MINUTES")
	jwtRefreshTTLHoursStr := os.Getenv("JWT_REFRESH_TTL_HOURS")

	httpPort, err := strconv.Atoi(httpPortStr)
	if err != nil {
		httpPort = 8080
	}

	jwtTTLMinutes, err := strconv.Atoi(jwtTTLMinutesStr)
	if err != nil {
		jwtTTLMinutes = 60
	}

	jwtRefreshTTLHours, err := strconv.Atoi(jwtRefreshTTLHoursStr)
	if err != nil {
		jwtRefreshTTLHours = 168
	}

	if dbURL == "" {
		return nil, fmt.Errorf("DB_URL is required")
	}
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	return &Config{
		AppEnv:             appEnv,
		HTTPPort:           httpPort,
		DBURL:              dbURL,
		JWTSecret:          jwtSecret,
		JWTTTLMinutes:      jwtTTLMinutes,
		JWTRefreshTTLHours: jwtRefreshTTLHours,
	}, nil
}