package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/cast"
)

type GeneralConfig struct {
	AppName     string
	Environment string // debug,
	Version     string
	HTTPPort    string
	HTTPScheme  string
	SignInKey   string
}

type PgConfig struct {
	DB_HOST     string
	DB_PORT     int
	DB_USER     string
	DB_PASSWORD string
	DB_NAME     string
}

type RedisConfig struct {
	REDIS_HOST     string
	REDIS_PORT     int
	REDIS_PASSWORD string
	REDIS_DB       int
}

type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

type Config struct {
	PgConfig      PgConfig
	RedisConfig   RedisConfig
	GeneralConfig GeneralConfig
	JWTConfig     JWTConfig
}

func Load() Config {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found")
	}
	var config Config

	// general config
	config.GeneralConfig.AppName = cast.ToString(getOrReturnDefaultValue("APP_NAME", "my_blogs_site_back_end"))
	config.GeneralConfig.Environment = cast.ToString(getOrReturnDefaultValue("ENVIRONMENT", "debug"))
	config.GeneralConfig.Version = cast.ToString(getOrReturnDefaultValue("VERSION", "1.0.0"))
	config.GeneralConfig.HTTPPort = cast.ToString(getOrReturnDefaultValue("HTTP_PORT", ":8080"))
	config.GeneralConfig.HTTPScheme = cast.ToString(getOrReturnDefaultValue("HTTP_SCHEME", "http"))
	config.GeneralConfig.SignInKey = cast.ToString(getOrReturnDefaultValue("SIGNIN_KEY", "supersecret"))

	// postgres config

	config.PgConfig.DB_USER = cast.ToString(getOrReturnDefaultValue("DB_USER", "boot"))
	config.PgConfig.DB_PASSWORD = cast.ToString(getOrReturnDefaultValue("DB_PASSWORD", "root"))
	config.PgConfig.DB_HOST = cast.ToString(getOrReturnDefaultValue("DB_HOST", "localhost"))
	config.PgConfig.DB_PORT = cast.ToInt(getOrReturnDefaultValue("DB_PORT", 5432))
	config.PgConfig.DB_NAME = cast.ToString(getOrReturnDefaultValue("DB_NAME", "register"))

	// redis config
	config.RedisConfig.REDIS_HOST = cast.ToString(getOrReturnDefaultValue("REDIS_HOST", "localhost"))
	config.RedisConfig.REDIS_PORT = cast.ToInt(getOrReturnDefaultValue("REDIS_PORT", 6379))
	config.RedisConfig.REDIS_PASSWORD = cast.ToString(getOrReturnDefaultValue("REDIS_PASSWORD", ""))
	config.RedisConfig.REDIS_DB = cast.ToInt(getOrReturnDefaultValue("REDIS_DB", 0))

	// jwt config
	config.JWTConfig.Secret = cast.ToString(getOrReturnDefaultValue("JWT_SECRET", "supersecretjwt"))

	access := cast.ToInt(getOrReturnDefaultValue("JWT_ACCESS_EXPIRES_IN", 3600))     // soniya
	refresh := cast.ToInt(getOrReturnDefaultValue("JWT_REFRESH_EXPIRES_IN", 604800)) // 7 kun

	config.JWTConfig.AccessExpiry = time.Duration(access) * time.Second
	config.JWTConfig.RefreshExpiry = time.Duration(refresh) * time.Second

	return config

}

func getOrReturnDefaultValue(key string, defaultValue interface{}) interface{} {

	val, exists := os.LookupEnv(key)

	if exists {
		return val
	}

	return defaultValue
}
