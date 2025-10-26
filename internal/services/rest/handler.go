package rest

import (
	"crud-usuarios/internal/domain/usecases"
	"crud-usuarios/internal/infrastructure/repository"
	"crud-usuarios/internal/services/rest/handlers"
	"crud-usuarios/internal/services/rest/routes"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	router *gin.Engine
	routes *routes.Routes
}

func NewHandler() *Handler {
	router := gin.Default()
	
	// Inicializar repositorios
	userRepo := repository.NewUserRepository()
	subjectRepo := repository.NewSubjectRepository()
	
	// Inicializar casos de uso
	userUseCase := usecases.NewUserUseCase(userRepo)
	subjectUseCase := usecases.NewSubjectUseCase(subjectRepo)
	
	// Inicializar handlers
	helloHandler := handlers.NewHelloHandler()
	userHandler := handlers.NewUserHandler(userUseCase)
	subjectHandler := handlers.NewSubjectHandler(subjectUseCase)
	
	// Inicializar rutas
	routesInstance := routes.NewRoutes(helloHandler, userHandler, subjectHandler)
	
	h := &Handler{
		router: router,
		routes: routesInstance,
	}
	
	// Configurar todas las rutas
	h.setupRoutes()
	
	return h
}

func (h *Handler) setupRoutes() {
	h.routes.SetupRoutes(h.router)
}

func (h *Handler) GetRouter() *gin.Engine {
	return h.router
}
