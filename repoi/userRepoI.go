package repoi

import (
	"registration/models"
	"context"
)

type UserRepoI interface {
	CheckUserExists(ctx context.Context, req *models.CheckUser) (bool, error)
	SignUp(ctx context.Context, req *models.SignUp)
	CreateUser(ctx context.Context, req models.SignUp) error
	GetByCredentials(ctx context.Context, gmail, password string) (*models.Account, error)
	GetByEmail(ctx context.Context, gmail string) (*models.Account, error)
}
