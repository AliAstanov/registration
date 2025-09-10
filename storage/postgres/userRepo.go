package postgres

import (
	"registration/models"
	"registration/repoi"
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) repoi.UserRepoI {
	return &UserRepo{db: db}
}

func (u *UserRepo) CheckUserExists(ctx context.Context, req *models.CheckUser) (bool, error) {
	var Exists bool

	query := `
        SELECT NOT EXISTS(
            SELECT 
				1 
            FROM 
				users
            WHERE 
				gmail = $1 OR username = $2
        )
    `
	err := u.db.QueryRow(ctx, query, req.Gmail, req.Username).Scan(&Exists)
	if err != nil {
		log.Printf("CheckUserExists query failed: %v", err)
		return false, err
	}

	log.Println("user available (not exists):", Exists)
	return Exists, nil
}

func (u *UserRepo) SignUp(ctx context.Context, req *models.SignUp) {
	query := `
		INSERT INTO 
			users(
				user_id,
				username,
				gmail,
				password
			)VALUES($1,$2,$3,$4)
			RETURNING user_id`

	var user = models.Account{
		AccountId: uuid.New().String(),
		Username:  req.Username,
		Gmail:     req.Gmail,
		Password:  req.Password,
	}

	if err := u.db.QueryRow(ctx, query,
		user.AccountId,
		user.Username,
		user.Gmail,
		user.Password,
	).Scan(&user.AccountId); err != nil {
		log.Println("error on signUp:", err)
		return
	}
	log.Println("sign up soccessfully", user)

}

func (u *UserRepo) CreateUser(ctx context.Context, req models.SignUp) error {
	query := `
		INSERT INTO
			users(
				user_id,
				username,
				gmail,
				password
			)VALUES(
				$1, $2, $3, $4
			)
	`
	user := models.Account{
		AccountId: uuid.New().String(),
		Username:  req.Username,
		Gmail:     req.Gmail,
		Password:  req.Password,
	}

	_, err := u.db.Exec(ctx, query,
		user.AccountId,
		user.Username,
		user.Gmail,
		user.Password,
	)
	if err != nil{
		log.Println("error create user:",err)
		return err
	}
	return nil
}

func (u *UserRepo) GetByCredentials(ctx context.Context, gmail, password string) (*models.Account, error) {
	var user models.Account
	query := `
		SELECT 
			user_id, 
			username, 
			gmail, 
			password
		FROM 
			users
		WHERE 
			gmail = $1 
		AND 
			password = $2
	`
	err := u.db.QueryRow(ctx, query, gmail, password).Scan(
		&user.AccountId,
		&user.Username,
		&user.Gmail,
		&user.Password,
	)
	if err != nil {
		return &models.Account{}, err
	}
	return &user, nil
}

func(u *UserRepo)GetByEmail(ctx context.Context, gmail string) (*models.Account, error){
	query := `
		SELECT 
			user_id,
			username,
			gmail,
			password
		FROM
			users
		WHERE
			gmail = $1
	`
	var user models.Account
	if err := u.db.QueryRow(ctx,query,gmail).Scan(
		&user.AccountId,
		&user.Username,
		&user.Gmail,
		&user.Password,
	); err != nil {
		log.Println("error on get userdata by email:",err)
		return nil, err
	}

	return &user,nil
}