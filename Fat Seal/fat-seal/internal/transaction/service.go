package transaction

import (
	"fat-seal/pkg/email"
	"fmt"
)

type Service interface {
	AddTransaction(tx Transaction) error
	GetUserTransactions(userID int) ([]Transaction, error)
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) AddTransaction(tx Transaction) error {
	err := s.repo.Create(tx)
	if err != nil {
		return err
	}

	// ✅ Send thank-you email
	subject := "🌊 Thank You for Supporting Fat Seal!"
	plain := fmt.Sprintf("Dear user, thank you for your contribution of %.2f credits!", tx.Amount)
	html := fmt.Sprintf("<strong>Dear user</strong>,<br/>Thank you for your contribution of <b>%.2f</b> credits! 🌊🐟", tx.Amount)

	// Hardcoded for now
	_ = email.SendEmail("user1@example.com", subject, plain, html)

	return nil
}

func (s *service) GetUserTransactions(userID int) ([]Transaction, error) {
	return s.repo.GetByUser(userID) // ✅ uses GetByUser now
}
