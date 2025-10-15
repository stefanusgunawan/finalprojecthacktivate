package user

import (
	"errors"
	"fat-seal/internal/auth"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(email, password, role string) error
	Login(email, password string) (string, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Register(email, password, role string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := User{
		Email:    email,
		Password: string(hashed),
		Role:     role,
	}
	if err := s.repo.Create(user); err != nil {
		fmt.Println("Register error:", err) // 👈 log actual DB error
		return err
	}
	return nil
}

func (s *service) Login(email, password string) (string, error) {
	u, err := s.repo.GetByEmail(email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	// Generate JWT
	token, err := auth.GenerateJWT(u.ID, u.Email, u.Role)
	if err != nil {
		return "", err
	}
	return token, nil
}
