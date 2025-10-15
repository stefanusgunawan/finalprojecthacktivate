package species

import "database/sql"

type Repository interface {
	Create(s Species) error
	GetAll() ([]Species, error)
	GetByID(id int) (*Species, error)
	Update(s Species) error
	Delete(id int) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(s Species) error {
	_, err := r.db.Exec(
		"INSERT INTO species (name, category, population_count, conservation_status, habitat) VALUES ($1, $2, $3, $4, $5)",
		s.Name, s.Category, s.PopulationCount, s.ConservationStatus, s.Habitat,
	)
	return err
}

func (r *repository) GetAll() ([]Species, error) {
	rows, err := r.db.Query("SELECT id, name, category, population_count, conservation_status, habitat FROM species")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var speciesList []Species
	for rows.Next() {
		var s Species
		if err := rows.Scan(&s.ID, &s.Name, &s.Category, &s.PopulationCount, &s.ConservationStatus, &s.Habitat); err != nil {
			return nil, err
		}
		speciesList = append(speciesList, s)
	}
	return speciesList, nil
}

func (r *repository) GetByID(id int) (*Species, error) {
	row := r.db.QueryRow("SELECT id, name, category, population_count, conservation_status, habitat FROM species WHERE id=$1", id)
	var s Species
	if err := row.Scan(&s.ID, &s.Name, &s.Category, &s.PopulationCount, &s.ConservationStatus, &s.Habitat); err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) Update(s Species) error {
	_, err := r.db.Exec(
		"UPDATE species SET name=$1, category=$2, population_count=$3, conservation_status=$4, habitat=$5 WHERE id=$6",
		s.Name, s.Category, s.PopulationCount, s.ConservationStatus, s.Habitat, s.ID,
	)
	return err
}

func (r *repository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM species WHERE id=$1", id)
	return err
}
