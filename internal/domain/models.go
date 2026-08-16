package domain

// SpecimenStatus 标本状态
type SpecimenStatus string

const (
	SpecimenAvailable  SpecimenStatus = "available"  // 可借出
	SpecimenRestricted SpecimenStatus = "restricted" // 限制借出
)

// SpecimenCondition 标本保存状况
type SpecimenCondition string

const (
	ConditionGood SpecimenCondition = "good" // 良好
	ConditionPoor SpecimenCondition = "poor" // 不佳
)

// Specimen 昆虫标本
type Specimen struct {
	ID        string            `json:"id"`
	Category  string            `json:"category"`
	Name      string            `json:"name"`
	Condition SpecimenCondition `json:"condition"`
	Status    SpecimenStatus    `json:"status"`
}

// LoanStatus 借展申请状态
type LoanStatus string

const (
	LoanPending         LoanStatus = "pending"          // 待审核
	LoanApproved        LoanStatus = "approved"         // 已批准
	LoanCheckedOut      LoanStatus = "checked_out"      // 已出库
	LoanReturned        LoanStatus = "returned"         // 已归还（无损伤）
	LoanReturnedDamaged LoanStatus = "returned_damaged" // 已归还（有损伤）
	LoanRejected        LoanStatus = "rejected"         // 已拒绝（预留）
)

// LoanApplication 借展申请
type LoanApplication struct {
	ID         string     `json:"id"`
	SpecimenID string     `json:"specimen_id"`
	Applicant  string     `json:"applicant"`
	Status     LoanStatus `json:"status"`
}
