package handlers

import (
	"crud-usuarios/internal/domain/entities"
	"crud-usuarios/internal/domain/usecases"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type SubjectHandler struct {
	subjectUseCase *usecases.SubjectUseCase
}

func NewSubjectHandler(subjectUseCase *usecases.SubjectUseCase) *SubjectHandler {
	return &SubjectHandler{
		subjectUseCase: subjectUseCase,
	}
}

func (h *SubjectHandler) GetSubjects(c *gin.Context) {
	subjects, err := h.subjectUseCase.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get subjects",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": subjects,
	})
}

func (h *SubjectHandler) GetSubjectByID(c *gin.Context) {
	id := c.Param("id")

	subject, err := h.subjectUseCase.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Subject not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": subject,
	})
}

func (h *SubjectHandler) CreateSubject(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		Credits     int    `json:"credits" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Generate ID
	idBytes := make([]byte, 8)
	rand.Read(idBytes)
	id := hex.EncodeToString(idBytes)

	subject := &entities.Subject{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Credits:     req.Credits,
		CreatedAt:   time.Now(),
	}

	if err := h.subjectUseCase.Create(subject); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create subject",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Subject created successfully",
		"data":    subject,
	})
}

func (h *SubjectHandler) UpdateSubject(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Credits     int    `json:"credits" binding:"omitempty,min=1"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Get existing subject
	existingSubject, err := h.subjectUseCase.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Subject not found",
		})
		return
	}

	// Update fields if provided
	if req.Name != "" {
		existingSubject.Name = req.Name
	}
	if req.Description != "" {
		existingSubject.Description = req.Description
	}
	if req.Credits > 0 {
		existingSubject.Credits = req.Credits
	}

	if err := h.subjectUseCase.Update(existingSubject); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update subject",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Subject updated successfully",
		"data":    existingSubject,
	})
}

func (h *SubjectHandler) DeleteSubject(c *gin.Context) {
	id := c.Param("id")

	if err := h.subjectUseCase.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Subject not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Subject deleted successfully",
	})
}
