package transaction

import "time"

type Transaction struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"` // e.g., "Donation", "Adoption"
	Amount    float64   `json:"amount"`
	UserID    int       `json:"user_id"`
	Status    string    `json:"status"` // pending, completed, failed
	CreatedAt time.Time `json:"created_at"`
}
