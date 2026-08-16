package storage

import (
	"errors"
	"sync"

	"insect-loan-service/internal/domain"
)

var (
	ErrSpecimenExists = errors.New("specimen already exists")
	ErrLoanExists     = errors.New("loan already exists")
)

// MemoryRepository 内存存储实现
type MemoryRepository struct {
	mu        sync.RWMutex
	specimens map[string]domain.Specimen
	loans     map[string]domain.LoanApplication
}

// NewMemoryRepository 创建内存存储实例
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		specimens: make(map[string]domain.Specimen),
		loans:     make(map[string]domain.LoanApplication),
	}
}

func (r *MemoryRepository) CreateSpecimen(s domain.Specimen) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.specimens[s.ID]; exists {
		return ErrSpecimenExists
	}
	r.specimens[s.ID] = s
	return nil
}

func (r *MemoryRepository) GetSpecimen(id string) (domain.Specimen, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.specimens[id]
	if !ok {
		return domain.Specimen{}, errors.New("specimen not found")
	}
	return s, nil
}

func (r *MemoryRepository) UpdateSpecimen(s domain.Specimen) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.specimens[s.ID]; !exists {
		return errors.New("specimen not found")
	}
	r.specimens[s.ID] = s
	return nil
}

func (r *MemoryRepository) ListSpecimens(category string) []domain.Specimen {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []domain.Specimen
	for _, s := range r.specimens {
		if category == "" || s.Category == category {
			result = append(result, s)
		}
	}
	return result
}

func (r *MemoryRepository) CreateLoan(l domain.LoanApplication) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.loans[l.ID]; exists {
		return ErrLoanExists
	}
	r.loans[l.ID] = l
	return nil
}

func (r *MemoryRepository) GetLoan(id string) (domain.LoanApplication, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	l, ok := r.loans[id]
	if !ok {
		return domain.LoanApplication{}, errors.New("loan not found")
	}
	return l, nil
}

func (r *MemoryRepository) UpdateLoan(l domain.LoanApplication) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.loans[l.ID]; !exists {
		return errors.New("loan not found")
	}
	r.loans[l.ID] = l
	return nil
}

func (r *MemoryRepository) ListActiveLoans(specimenID string) []domain.LoanApplication {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []domain.LoanApplication
	for _, l := range r.loans {
		if l.SpecimenID == specimenID && isActiveLoanStatus(l.Status) {
			result = append(result, l)
		}
	}
	return result
}

func isActiveLoanStatus(status domain.LoanStatus) bool {
	switch status {
	case domain.LoanPending, domain.LoanApproved, domain.LoanCheckedOut:
		return true
	default:
		return false
	}
}
