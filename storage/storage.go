package storage

import (
	"registration/repoi"
	"registration/storage/postgres"
	redisRepo "registration/storage/rediss"

	//"app/storage/redisRepo"

	"github.com/go-redis/redis/v8"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StorageI interface {
	GetUser() repoi.UserRepoI
	GetRedis() repoi.RedisRepoI
}
type Storage struct {
	userRepo  repoi.UserRepoI
	redisRepo repoi.RedisRepoI
}

func NewStorage(db *pgxpool.Pool, rdb *redis.Client) StorageI {
	return &Storage{
		userRepo:  postgres.NewUserRepo(db),
		redisRepo: redisRepo.NewRedisRepo(rdb),
	}
}

func (s *Storage) GetUser() repoi.UserRepoI {
	return s.userRepo
}

func (s *Storage) GetRedis() repoi.RedisRepoI {
	return s.redisRepo
}
