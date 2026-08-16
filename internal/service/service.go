package service

import (
	"errors"
	"fmt"
	"sync"

	"insect-loan-service/internal/domain"
)

var (
	ErrSpecimenNotFound      = errors.New("标本不存在")
	ErrLoanNotFound          = errors.New("借展申请不存在")
	ErrSpecimenNotAvailable  = errors.New("标本不可借")
	ErrSpecimenConditionPoor = errors.New("标本保存状况不适合展出")
	ErrDuplicateActiveLoan   = errors.New("标本已存在有效借展申请")
	ErrInvalidLoanState      = errors.New("无效的借展状态转换")
	ErrInvalidCondition      = errors.New("无效的保存状况")
)

// Repository 数据访问接口
type Repository interface {
	CreateSpecimen(s domain.Specimen) error
	GetSpecimen(id string) (domain.Specimen, error)
	UpdateSpecimen(s domain.Specimen) error
	ListSpecimens(category string) []domain.Specimen
	CreateLoan(l domain.LoanApplication) error
	GetLoan(id string) (domain.LoanApplication, error)
	UpdateLoan(l domain.LoanApplication) error
	ListActiveLoans(specimenID string) []domain.LoanApplication
}

// Service 业务逻辑服务
type Service struct {
	repo    Repository
	mu      sync.Mutex
	specSeq int
	loanSeq int
}

// NewService 创建服务实例
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// statusForCondition 根据保存状况决定标本的借出状态。
// 保存状况不佳的标本登记后应立即受到借展限制。
func statusForCondition(condition domain.SpecimenCondition) domain.SpecimenStatus {
	if condition == domain.ConditionPoor {
		return domain.SpecimenRestricted
	}
	return domain.SpecimenAvailable
}

// RegisterSpecimen 登记标本
func (s *Service) RegisterSpecimen(category, name string, condition domain.SpecimenCondition) (domain.Specimen, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if condition != domain.ConditionGood && condition != domain.ConditionPoor {
		return domain.Specimen{}, ErrInvalidCondition
	}

	s.specSeq++
	spec := domain.Specimen{
		ID:        fmt.Sprintf("SP%03d", s.specSeq),
		Category:  category,
		Name:      name,
		Condition: condition,
		Status:    statusForCondition(condition),
	}

	if err := s.repo.CreateSpecimen(spec); err != nil {
		return domain.Specimen{}, err
	}
	return spec, nil
}

// CheckCondition 保存状况检查
func (s *Service) CheckCondition(specimenID string, condition domain.SpecimenCondition) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if condition != domain.ConditionGood && condition != domain.ConditionPoor {
		return ErrInvalidCondition
	}

	spec, err := s.repo.GetSpecimen(specimenID)
	if err != nil {
		return ErrSpecimenNotFound
	}

	spec.Condition = condition
	spec.Status = statusForCondition(condition)

	return s.repo.UpdateSpecimen(spec)
}

// ListAvailableSpecimens 查询可借标本（按分类过滤）
func (s *Service) ListAvailableSpecimens(category string) []domain.Specimen {
	s.mu.Lock()
	defer s.mu.Unlock()

	specimens := s.repo.ListSpecimens(category)
	var available []domain.Specimen
	for _, spec := range specimens {
		if spec.Status != domain.SpecimenAvailable {
			continue
		}
		activeLoans := s.repo.ListActiveLoans(spec.ID)
		if len(activeLoans) == 0 {
			available = append(available, spec)
		}
	}
	return available
}

// ApplyLoan 创建借展申请
func (s *Service) ApplyLoan(specimenID, applicant string) (domain.LoanApplication, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	spec, err := s.repo.GetSpecimen(specimenID)
	if err != nil {
		return domain.LoanApplication{}, ErrSpecimenNotFound
	}
	if spec.Status != domain.SpecimenAvailable {
		return domain.LoanApplication{}, ErrSpecimenNotAvailable
	}

	activeLoans := s.repo.ListActiveLoans(specimenID)
	if len(activeLoans) > 0 {
		return domain.LoanApplication{}, ErrDuplicateActiveLoan
	}

	s.loanSeq++
	loan := domain.LoanApplication{
		ID:         fmt.Sprintf("LN%03d", s.loanSeq),
		SpecimenID: specimenID,
		Applicant:  applicant,
		Status:     domain.LoanPending,
	}

	if err := s.repo.CreateLoan(loan); err != nil {
		return domain.LoanApplication{}, err
	}
	return loan, nil
}

// ApproveLoan 批准借展申请
func (s *Service) ApproveLoan(loanID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	loan, err := s.repo.GetLoan(loanID)
	if err != nil {
		return ErrLoanNotFound
	}
	if loan.Status != domain.LoanPending {
		return ErrInvalidLoanState
	}

	spec, err := s.repo.GetSpecimen(loan.SpecimenID)
	if err != nil {
		return ErrSpecimenNotFound
	}
	if spec.Status != domain.SpecimenAvailable {
		return ErrSpecimenConditionPoor
	}

	// 确保标本没有其他有效借展（当前申请本身是有效，但应只有自身）
	activeLoans := s.repo.ListActiveLoans(loan.SpecimenID)
	if len(activeLoans) > 1 {
		return ErrDuplicateActiveLoan
	}

	loan.Status = domain.LoanApproved
	return s.repo.UpdateLoan(loan)
}

// CheckoutLoan 出库
func (s *Service) CheckoutLoan(loanID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	loan, err := s.repo.GetLoan(loanID)
	if err != nil {
		return ErrLoanNotFound
	}
	if loan.Status != domain.LoanApproved {
		return ErrInvalidLoanState
	}

	loan.Status = domain.LoanCheckedOut
	return s.repo.UpdateLoan(loan)
}

// ReturnLoan 归还验收
func (s *Service) ReturnLoan(loanID string, damaged bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	loan, err := s.repo.GetLoan(loanID)
	if err != nil {
		return ErrLoanNotFound
	}
	if loan.Status != domain.LoanCheckedOut {
		return ErrInvalidLoanState
	}

	if damaged {
		loan.Status = domain.LoanReturnedDamaged
		spec, err := s.repo.GetSpecimen(loan.SpecimenID)
		if err != nil {
			return ErrSpecimenNotFound
		}
		spec.Condition = domain.ConditionPoor
		spec.Status = domain.SpecimenRestricted
		if err := s.repo.UpdateSpecimen(spec); err != nil {
			return err
		}
	} else {
		loan.Status = domain.LoanReturned
	}

	return s.repo.UpdateLoan(loan)
}
