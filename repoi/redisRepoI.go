package repoi

import (
	"registration/models"
	"context"
)

type RedisRepoI interface {
	Set(ctx context.Context, otp string, userData models.SignUp, ttlSeconds int) error
	Get(ctx context.Context, gmail, otp string) (models.SignUp, error) 
}
