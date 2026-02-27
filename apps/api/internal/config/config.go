package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all application configuration.
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	JWT      JWTConfig
	CORS     CORSConfig
	Rate     RateLimitConfig
	Log      LogConfig
	Storage  StorageConfig
	Security SecurityConfig
}

type AppConfig struct {
	Env            string `mapstructure:"APP_ENV"`
	Port           string `mapstructure:"APP_PORT"`
	Name           string `mapstructure:"APP_NAME"`
	StorageBaseURL string `mapstructure:"STORAGE_BASE_URL"`
}

type DatabaseConfig struct {
	URL                string        `mapstructure:"DATABASE_URL"`
	MaxConns           int32         `mapstructure:"DATABASE_MAX_CONNS"`
	MinConns           int32         `mapstructure:"DATABASE_MIN_CONNS"`
	MaxConnLifetime    time.Duration `mapstructure:"DATABASE_MAX_CONN_LIFETIME"`
	MaxConnIdleTime    time.Duration `mapstructure:"DATABASE_MAX_CONN_IDLE_TIME"`
}

type JWTConfig struct {
	AccessSecret  string        `mapstructure:"JWT_ACCESS_SECRET"`
	RefreshSecret string        `mapstructure:"JWT_REFRESH_SECRET"`
	AccessExpiry  time.Duration `mapstructure:"JWT_ACCESS_EXPIRY"`
	RefreshExpiry time.Duration `mapstructure:"JWT_REFRESH_EXPIRY"`
}

type CORSConfig struct {
	AllowedOrigins []string
}

type RateLimitConfig struct {
	Public string `mapstructure:"RATE_LIMIT_PUBLIC"`
	Auth   string `mapstructure:"RATE_LIMIT_AUTH"`
}

type LogConfig struct {
	Level  string `mapstructure:"LOG_LEVEL"`
	Format string `mapstructure:"LOG_FORMAT"`
}

type StorageConfig struct {
	SupabaseURL        string `mapstructure:"SUPABASE_URL"`
	SupabaseServiceKey string `mapstructure:"SUPABASE_SERVICE_KEY"`
	StorageBucket      string `mapstructure:"SUPABASE_STORAGE_BUCKET"`
}

type SecurityConfig struct {
	BcryptCost     int    `mapstructure:"BCRYPT_COST"`
	CookieDomain   string `mapstructure:"COOKIE_DOMAIN"`
	CookieSecure   bool   `mapstructure:"COOKIE_SECURE"`
	CookieSameSite string `mapstructure:"COOKIE_SAME_SITE"`
}

// Load reads configuration from environment variables and .env file.
func Load() (*Config, error) {
	v := viper.New()

	// Set defaults
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("APP_PORT", "8080")
	v.SetDefault("APP_NAME", "landing-cms-api")
	v.SetDefault("DATABASE_MAX_CONNS", 25)
	v.SetDefault("DATABASE_MIN_CONNS", 5)
	v.SetDefault("DATABASE_MAX_CONN_LIFETIME", "1h")
	v.SetDefault("DATABASE_MAX_CONN_IDLE_TIME", "30m")
	v.SetDefault("JWT_ACCESS_EXPIRY", "15m")
	v.SetDefault("JWT_REFRESH_EXPIRY", "168h")
	v.SetDefault("RATE_LIMIT_PUBLIC", "100-M")
	v.SetDefault("RATE_LIMIT_AUTH", "300-M")
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_FORMAT", "json")
	v.SetDefault("SUPABASE_STORAGE_BUCKET", "media")
	v.SetDefault("BCRYPT_COST", 12)
	v.SetDefault("COOKIE_DOMAIN", "localhost")
	v.SetDefault("COOKIE_SECURE", false)
	v.SetDefault("COOKIE_SAME_SITE", "lax")
	v.SetDefault("ALLOWED_ORIGINS", "http://localhost:3000")

	// Read from .env file
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	_ = v.ReadInConfig() // Ignore error if .env not found

	// Override with actual environment variables
	v.AutomaticEnv()

	cfg := &Config{}

	// App
	cfg.App = AppConfig{
		Env:            v.GetString("APP_ENV"),
		Port:           v.GetString("APP_PORT"),
		Name:           v.GetString("APP_NAME"),
		StorageBaseURL: v.GetString("STORAGE_BASE_URL"),
	}

	// Database
	cfg.Database = DatabaseConfig{
		URL:             v.GetString("DATABASE_URL"),
		MaxConns:        int32(v.GetInt("DATABASE_MAX_CONNS")),
		MinConns:        int32(v.GetInt("DATABASE_MIN_CONNS")),
		MaxConnLifetime: v.GetDuration("DATABASE_MAX_CONN_LIFETIME"),
		MaxConnIdleTime: v.GetDuration("DATABASE_MAX_CONN_IDLE_TIME"),
	}

	if cfg.Database.URL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	// JWT
	cfg.JWT = JWTConfig{
		AccessSecret:  v.GetString("JWT_ACCESS_SECRET"),
		RefreshSecret: v.GetString("JWT_REFRESH_SECRET"),
		AccessExpiry:  v.GetDuration("JWT_ACCESS_EXPIRY"),
		RefreshExpiry: v.GetDuration("JWT_REFRESH_EXPIRY"),
	}

	if cfg.JWT.AccessSecret == "" || cfg.JWT.RefreshSecret == "" {
		return nil, fmt.Errorf("JWT_ACCESS_SECRET and JWT_REFRESH_SECRET are required")
	}

	// CORS
	originsStr := v.GetString("ALLOWED_ORIGINS")
	cfg.CORS = CORSConfig{
		AllowedOrigins: strings.Split(originsStr, ","),
	}

	// Rate Limiting
	cfg.Rate = RateLimitConfig{
		Public: v.GetString("RATE_LIMIT_PUBLIC"),
		Auth:   v.GetString("RATE_LIMIT_AUTH"),
	}

	// Logging
	cfg.Log = LogConfig{
		Level:  v.GetString("LOG_LEVEL"),
		Format: v.GetString("LOG_FORMAT"),
	}

	// Storage
	cfg.Storage = StorageConfig{
		SupabaseURL:        v.GetString("SUPABASE_URL"),
		SupabaseServiceKey: v.GetString("SUPABASE_SERVICE_KEY"),
		StorageBucket:      v.GetString("SUPABASE_STORAGE_BUCKET"),
	}

	// Security
	cfg.Security = SecurityConfig{
		BcryptCost:     v.GetInt("BCRYPT_COST"),
		CookieDomain:   v.GetString("COOKIE_DOMAIN"),
		CookieSecure:   v.GetBool("COOKIE_SECURE"),
		CookieSameSite: v.GetString("COOKIE_SAME_SITE"),
	}

	return cfg, nil
}

// IsDevelopment returns true if running in development mode.
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development"
}

// IsProduction returns true if running in production mode.
func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}
