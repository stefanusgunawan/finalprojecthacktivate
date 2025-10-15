package transaction

import (
	"database/sql"
	"time"
)

type Repository interface {
	Create(t Transaction) error
	GetByUser(userID int) ([]Transaction, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(t Transaction) error {
	_, err := r.db.Exec(
		"INSERT INTO transactions (name, amount, user_id, status, created_at) VALUES ($1, $2, $3, $4, $5)",
		t.Name, t.Amount, t.UserID, t.Status, time.Now(),
	)
	return err
}

// ✅ Now matches the interface
func (r *repository) GetByUser(userID int) ([]Transaction, error) {
	rows, err := r.db.Query("SELECT id, name, amount, user_id, status, created_at FROM transactions WHERE user_id=$1", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var tx Transaction
		if err := rows.Scan(&tx.ID, &tx.Name, &tx.Amount, &tx.UserID, &tx.Status, &tx.CreatedAt); err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
	}
	return transactions, nil
}
