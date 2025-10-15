package species

type Service interface {
	AddSpecies(s Species) error
	ListSpecies() ([]Species, error)
	GetSpecies(id int) (*Species, error)
	UpdateSpecies(s Species) error
	DeleteSpecies(id int) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) AddSpecies(sp Species) error {
	return s.repo.Create(sp)
}

func (s *service) ListSpecies() ([]Species, error) {
	return s.repo.GetAll()
}

func (s *service) GetSpecies(id int) (*Species, error) {
	return s.repo.GetByID(id)
}

func (s *service) UpdateSpecies(sp Species) error {
	return s.repo.Update(sp)
}

func (s *service) DeleteSpecies(id int) error {
	return s.repo.Delete(id)
}
