package user

import "database/sql"

type Repository interface {
	Create(user User) error
	GetByEmail(email string) (*User, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(user User) error {
	_, err := r.db.Exec("INSERT INTO users (email, password, role) VALUES ($1, $2, $3)",
		user.Email, user.Password, user.Role)
	return err
}

func (r *repository) GetByEmail(email string) (*User, error) {
	row := r.db.QueryRow("SELECT id, email, password, role FROM users WHERE email=$1", email)
	u := &User{}
	err := row.Scan(&u.ID, &u.Email, &u.Password, &u.Role)
	if err != nil {
		return nil, err
	}
	return u, nil
}
