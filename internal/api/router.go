package api

import (
	"net/http"

	"insect-loan-service/internal/service"
)

// NewRouter 创建 HTTP 路由
func NewRouter(svc *service.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/specimens", handleSpecimens(svc))
	mux.HandleFunc("/specimens/condition", handleSpecimenCondition(svc))
	mux.HandleFunc("/loan-applications", handleLoanApplications(svc))
	mux.HandleFunc("/loan-applications/approve", handleLoanApprove(svc))
	mux.HandleFunc("/loan-applications/checkout", handleLoanCheckout(svc))
	mux.HandleFunc("/loan-applications/return", handleLoanReturn(svc))
	return mux
}
