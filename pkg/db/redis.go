package pkg

import (
	"registration/config"
	"fmt"

	"github.com/go-redis/redis/v8"
)

func NewRedisCli(cfg config.RedisConfig) *redis.Client {

	addr := fmt.Sprintf("%s:%d", cfg.REDIS_HOST, cfg.REDIS_PORT)

	option := redis.Options{
		Addr:     addr,
		Password: cfg.REDIS_PASSWORD,
		DB:       cfg.REDIS_DB,
	}

	cli := redis.NewClient(&option)
	return cli
}
