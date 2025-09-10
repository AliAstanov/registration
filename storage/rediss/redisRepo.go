package redisrepo

import (
	"registration/models"
	"registration/repoi"
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisRepo struct {
	db *redis.Client
}

func NewRedisRepo(db *redis.Client) repoi.RedisRepoI {
	return &RedisRepo{db: db}
}

// Redis’ga yozish (OTP + user ma'lumotlari)
func (r *RedisRepo) Set(ctx context.Context, otp string, userData models.SignUp, ttlSeconds int) error {
	// bitta struct yasaymiz
	payload := struct {
		UserData models.SignUp `json:"user_data"`
		Otp      string        `json:"otp"`
	}{
		UserData: userData,
		Otp:      otp,
	}

	// JSON qilib saqlaymiz
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	return r.db.Set(ctx, userData.Gmail, data, time.Duration(ttlSeconds)*time.Second).Err()
}

// Redis’dan olish va tekshirish
func (r *RedisRepo) Get(ctx context.Context, gmail, otp string) (models.SignUp, error) {

	val, err := r.db.Get(ctx, gmail).Result()
	if err != nil {
		return models.SignUp{}, errors.New("gmail not found or expired")
	}

	var payload struct {
		UserData models.SignUp `json:"user_data"`
		Otp      string        `json:"otp"`
	}

	if err := json.Unmarshal([]byte(val), &payload); err != nil {
		return models.SignUp{}, errors.New("invalid data in redis")
	}

	if payload.Otp != otp {
		return models.SignUp{}, errors.New("invalid otp")
	}

	if err := r.Delete(ctx,payload.UserData.Gmail); err != nil {
		log.Fatal("failed to delete otp from redis:",err)
	}
	return payload.UserData, nil
}

func (r *RedisRepo) Delete(ctx context.Context, key string) error {
	return r.db.Del(ctx, key).Err()
}
