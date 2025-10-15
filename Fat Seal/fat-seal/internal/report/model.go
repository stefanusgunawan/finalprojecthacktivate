package report

type SpeciesReport struct {
	SpeciesName        string `json:"species_name"`
	PopulationCount    int    `json:"population_count"`
	ConservationStatus string `json:"conservation_status"`
}

type TransactionReport struct {
	UserID int     `json:"user_id"`
	Total  float64 `json:"total"`
	Count  int     `json:"count"`
}
