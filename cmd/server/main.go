package main

import (
	"log"
	"net/http"

	"insect-loan-service/internal/api"
	"insect-loan-service/internal/service"
	"insect-loan-service/internal/storage"
)

func main() {
	repo := storage.NewMemoryRepository()
	svc := service.NewService(repo)
	router := api.NewRouter(svc)

	log.Println("馆藏昆虫标本借展服务启动在 :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
