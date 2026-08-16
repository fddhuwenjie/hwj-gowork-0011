package service

import (
	"errors"
	"testing"

	"insect-loan-service/internal/domain"
	"insect-loan-service/internal/storage"
)

func newTestService() *Service {
	repo := storage.NewMemoryRepository()
	return NewService(repo)
}

func TestApproveLoan_SpecimenConditionPoor_Rejected(t *testing.T) {
	svc := newTestService()

	// 登记保存状况不佳的标本
	spec, err := svc.RegisterSpecimen("鞘翅目", "受损独角仙", domain.ConditionPoor)
	if err != nil {
		t.Fatalf("register specimen failed: %v", err)
	}
	if spec.Status != domain.SpecimenRestricted {
		t.Fatalf("expected restricted status, got %s", spec.Status)
	}

	// 申请借展应该失败，因为标本不可借
	_, err = svc.ApplyLoan(spec.ID, "测试单位")
	if !errors.Is(err, ErrSpecimenNotAvailable) {
		t.Fatalf("expected ErrSpecimenNotAvailable, got %v", err)
	}
}

func TestDuplicateActiveLoan(t *testing.T) {
	svc := newTestService()

	// 登记良好标本
	spec, err := svc.RegisterSpecimen("鳞翅目", "金斑喙凤蝶", domain.ConditionGood)
	if err != nil {
		t.Fatalf("register specimen failed: %v", err)
	}

	// 第一次申请成功
	_, err = svc.ApplyLoan(spec.ID, "单位A")
	if err != nil {
		t.Fatalf("first apply loan failed: %v", err)
	}

	// 第二次申请应失败，因为已有有效借展
	_, err = svc.ApplyLoan(spec.ID, "单位B")
	if !errors.Is(err, ErrDuplicateActiveLoan) {
		t.Fatalf("expected ErrDuplicateActiveLoan, got %v", err)
	}
}

func TestReturnLoan_Damaged_RestrictsSpecimen(t *testing.T) {
	svc := newTestService()

	// 登记良好标本
	spec, err := svc.RegisterSpecimen("鞘翅目", "独角仙", domain.ConditionGood)
	if err != nil {
		t.Fatalf("register specimen failed: %v", err)
	}

	// 创建申请
	loan, err := svc.ApplyLoan(spec.ID, "自然博物馆")
	if err != nil {
		t.Fatalf("apply loan failed: %v", err)
	}

	// 批准
	if err := svc.ApproveLoan(loan.ID); err != nil {
		t.Fatalf("approve loan failed: %v", err)
	}

	// 出库
	if err := svc.CheckoutLoan(loan.ID); err != nil {
		t.Fatalf("checkout loan failed: %v", err)
	}

	// 归还并报告损伤
	if err := svc.ReturnLoan(loan.ID, true); err != nil {
		t.Fatalf("return loan failed: %v", err)
	}

	// 验证标本状态变为限制借出
	updatedSpec, err := svc.repo.GetSpecimen(spec.ID)
	if err != nil {
		t.Fatalf("get specimen failed: %v", err)
	}
	if updatedSpec.Status != domain.SpecimenRestricted {
		t.Fatalf("expected restricted status, got %s", updatedSpec.Status)
	}
	if updatedSpec.Condition != domain.ConditionPoor {
		t.Fatalf("expected poor condition, got %s", updatedSpec.Condition)
	}

	// 验证申请状态
	updatedLoan, err := svc.repo.GetLoan(loan.ID)
	if err != nil {
		t.Fatalf("get loan failed: %v", err)
	}
	if updatedLoan.Status != domain.LoanReturnedDamaged {
		t.Fatalf("expected returned_damaged status, got %s", updatedLoan.Status)
	}
}

func TestReturnLoan_Undamaged_PreservesSpecimen(t *testing.T) {
	svc := newTestService()

	// 登记良好标本
	spec, err := svc.RegisterSpecimen("鞘翅目", "独角仙", domain.ConditionGood)
	if err != nil {
		t.Fatalf("register specimen failed: %v", err)
	}

	// 创建申请、批准、出库
	loan, err := svc.ApplyLoan(spec.ID, "自然博物馆")
	if err != nil {
		t.Fatalf("apply loan failed: %v", err)
	}
	if err := svc.ApproveLoan(loan.ID); err != nil {
		t.Fatalf("approve loan failed: %v", err)
	}
	if err := svc.CheckoutLoan(loan.ID); err != nil {
		t.Fatalf("checkout loan failed: %v", err)
	}

	// 无损归还
	if err := svc.ReturnLoan(loan.ID, false); err != nil {
		t.Fatalf("return loan failed: %v", err)
	}

	// 无损归还不应改变标本保存状况，且标本应恢复为可借状态
	updatedSpec, err := svc.repo.GetSpecimen(spec.ID)
	if err != nil {
		t.Fatalf("get specimen failed: %v", err)
	}
	if updatedSpec.Condition != domain.ConditionGood {
		t.Fatalf("expected good condition after undamaged return, got %s", updatedSpec.Condition)
	}
	if updatedSpec.Status != domain.SpecimenAvailable {
		t.Fatalf("expected available status after undamaged return, got %s", updatedSpec.Status)
	}

	// 申请状态应为已归还（无损伤）
	updatedLoan, err := svc.repo.GetLoan(loan.ID)
	if err != nil {
		t.Fatalf("get loan failed: %v", err)
	}
	if updatedLoan.Status != domain.LoanReturned {
		t.Fatalf("expected returned status, got %s", updatedLoan.Status)
	}

	// 无损归还后标本应重新可被借出
	available := svc.ListAvailableSpecimens(spec.Category)
	found := false
	for _, s := range available {
		if s.ID == spec.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected specimen %s to be available again after undamaged return", spec.ID)
	}

	// 无损归还后应能再次创建新的借展申请
	if _, err := svc.ApplyLoan(spec.ID, "另一个单位"); err != nil {
		t.Fatalf("expected to create a new loan after undamaged return, got %v", err)
	}
}

func TestListAvailableSpecimens_ByCategory(t *testing.T) {
	svc := newTestService()

	// 登记多个标本
	spec1, _ := svc.RegisterSpecimen("鳞翅目", "蝴蝶A", domain.ConditionGood)
	svc.RegisterSpecimen("鳞翅目", "蝴蝶B", domain.ConditionPoor)
	spec3, _ := svc.RegisterSpecimen("鞘翅目", "甲虫A", domain.ConditionGood)

	// 给 spec1 创建有效借展（使其不可借）
	if _, err := svc.ApplyLoan(spec1.ID, "单位X"); err != nil {
		t.Fatalf("apply loan for spec1 failed: %v", err)
	}

	// 查询鳞翅目可借标本，应只返回 spec3? 不对，spec3是鞘翅目，所以只返回空，因为 spec1 有有效借展，spec2 poor，都不应出现。
	available := svc.ListAvailableSpecimens("鳞翅目")
	if len(available) != 0 {
		t.Fatalf("expected 0 available specimens in 鳞翅目, got %d", len(available))
	}

	// 查询鞘翅目可借标本，应返回 spec3
	available = svc.ListAvailableSpecimens("鞘翅目")
	if len(available) != 1 {
		t.Fatalf("expected 1 available specimen in 鞘翅目, got %d", len(available))
	}
	if available[0].ID != spec3.ID {
		t.Fatalf("expected spec3, got %s", available[0].ID)
	}

	// 查询所有分类可借标本，应只有 spec3
	available = svc.ListAvailableSpecimens("")
	if len(available) != 1 {
		t.Fatalf("expected 1 total available specimen, got %d", len(available))
	}
}
