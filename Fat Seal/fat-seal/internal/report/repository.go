package report

import (
	"database/sql"
)

type Repository interface {
	GetSpeciesReport() ([]SpeciesReport, error)
	GetTransactionReport() ([]TransactionReport, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetSpeciesReport() ([]SpeciesReport, error) {
	rows, err := r.db.Query("SELECT name, population_count, conservation_status FROM species")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []SpeciesReport
	for rows.Next() {
		var rep SpeciesReport
		if err := rows.Scan(&rep.SpeciesName, &rep.PopulationCount, &rep.ConservationStatus); err != nil {
			return nil, err
		}
		reports = append(reports, rep)
	}
	return reports, nil
}

func (r *repository) GetTransactionReport() ([]TransactionReport, error) {
	rows, err := r.db.Query("SELECT user_id, SUM(amount) as total, COUNT(*) as count FROM transactions GROUP BY user_id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []TransactionReport
	for rows.Next() {
		var rep TransactionReport
		if err := rows.Scan(&rep.UserID, &rep.Total, &rep.Count); err != nil {
			return nil, err
		}
		reports = append(reports, rep)
	}
	return reports, nil
}
