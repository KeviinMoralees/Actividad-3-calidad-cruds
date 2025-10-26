package routes

import (
	"crud-usuarios/internal/services/rest/handlers"

	"github.com/gin-gonic/gin"
)

type Routes struct {
	helloHandler   *handlers.HelloHandler
	userHandler    *handlers.UserHandler
	subjectHandler *handlers.SubjectHandler
}

func NewRoutes(helloHandler *handlers.HelloHandler, userHandler *handlers.UserHandler, subjectHandler *handlers.SubjectHandler) *Routes {
	return &Routes{
		helloHandler:   helloHandler,
		userHandler:    userHandler,
		subjectHandler: subjectHandler,
	}
}

func (r *Routes) SetupRoutes(router *gin.Engine) {
	// Hello route
	router.GET("/hello", r.helloHandler.HandleHello)
	
	// User routes
	router.GET("/users", r.userHandler.GetUsers)
	router.GET("/users/:id", r.userHandler.GetUserByID)
	router.POST("/users", r.userHandler.CreateUser)
	router.PUT("/users/:id", r.userHandler.UpdateUser)
	router.DELETE("/users/:id", r.userHandler.DeleteUser)
	
	// Subject routes
	router.GET("/subjects", r.subjectHandler.GetSubjects)
	router.GET("/subjects/:id", r.subjectHandler.GetSubjectByID)
	router.POST("/subjects", r.subjectHandler.CreateSubject)
	router.PUT("/subjects/:id", r.subjectHandler.UpdateSubject)
	router.DELETE("/subjects/:id", r.subjectHandler.DeleteSubject)
}
