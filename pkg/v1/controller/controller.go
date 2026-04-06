package controller

import (
	"fmt"
	"os"

	"github.com/berrybytes/01cloud-status/pkg/v1/repository"
	"github.com/berrybytes/01cloud-status/pkg/v1/service"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router  *gin.Engine
	service service.IService
	dbsvc   repository.IRepository
}

func NewServer(service service.IService, dbsvc repository.IRepository) (*Server, error) {
	server := &Server{}
	server.router = gin.Default()
	server.service = service
	server.setupRouter()
	server.dbsvc = dbsvc
	return server, nil
}

func (server *Server) Start(port string) error {
	if port == "" {
		port = "8080"
	}

	go server.service.GetEvents(os.Getenv("NAMESPACE"))
	return server.router.Run(fmt.Sprintf(":%s", port))
}
