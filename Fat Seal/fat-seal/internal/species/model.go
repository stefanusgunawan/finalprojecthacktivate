package species

type Species struct {
	ID                 int    `json:"id"`
	Name               string `json:"name"`
	Category           string `json:"category"` // e.g., Mammal, Fish, Coral
	PopulationCount    int    `json:"population_count"`
	ConservationStatus string `json:"conservation_status"` // e.g., Endangered, Threatened, Safe
	Habitat            string `json:"habitat"`
}
