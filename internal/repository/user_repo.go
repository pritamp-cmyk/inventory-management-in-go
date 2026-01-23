package repository

import (
	"database/sql"
	"inventory-management-app/internal/model"
)

type UserRepo struct {
	DB *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{DB: db}
}

func (r *UserRepo) CreateUser(user *model.User) error {
	query := `INSERT INTO users (name, email, password)
	VALUES ($1, $2, $3)
	RETURNING id
	`
	return r.DB.QueryRow(
		query,
		user.Name,
		user.Email,
		user.Password,
	).Scan(&user.ID)
}

func (r *UserRepo) FindByID(id int) (*model.User, error) {
	user := &model.User{}
	query := `
	SELECT id, name, email FROM users WHERE id=$1
	`
	err := r.DB.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email)
	return user, err
}

func (r *UserRepo) FindByEmail(email string) (*model.User, error) {
	user := &model.User{}
	query := `
	SELECT id, name, email, password FROM users WHERE email=$1
	`
	err := r.DB.QueryRow(query, email).Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	if err != nil {
		return nil, err
	}
	return user, nil
}
