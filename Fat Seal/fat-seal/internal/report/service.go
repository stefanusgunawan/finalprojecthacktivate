package report

type Service interface {
	GenerateSpeciesReport() ([]SpeciesReport, error)
	GenerateTransactionReport() ([]TransactionReport, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GenerateSpeciesReport() ([]SpeciesReport, error) {
	return s.repo.GetSpeciesReport()
}

func (s *service) GenerateTransactionReport() ([]TransactionReport, error) {
	return s.repo.GetTransactionReport()
}
