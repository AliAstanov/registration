package main

import (
	"registration/api"
	"registration/config"
	pkg "registration/pkg/db"
	"registration/pkg/token"
	"registration/storage"
	"context"
	"time"
)

func main() {
	ctx := context.Background()
	cfg := config.Load()

	pool := pkg.ConnToDb(ctx, cfg.PgConfig)
	rdb := pkg.NewRedisCli(cfg.RedisConfig)

	storage := storage.NewStorage(pool, rdb)

	jwt := token.NewJWTManager(
		cfg.JWTConfig.Secret,
		time.Duration(cfg.JWTConfig.AccessExpiry)*time.Second, // access muddati
		7*24*time.Hour)

	api.Api(storage, cfg, jwt)
}
