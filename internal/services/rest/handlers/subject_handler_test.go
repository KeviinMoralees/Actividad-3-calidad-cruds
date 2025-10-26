package handlers

import (
	"bytes"
	"crud-usuarios/internal/domain/entities"
	"crud-usuarios/internal/domain/gateway"
	"crud-usuarios/internal/domain/usecases"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

//
// Mock del gateway de Subjects para construir un use case real
//
type mockSubjectGateway struct {
	GetAllFn  func() ([]entities.Subject, error)
	GetByIDFn func(id string) (*entities.Subject, error)
	CreateFn  func(s *entities.Subject) error
	UpdateFn  func(s *entities.Subject) error
	DeleteFn  func(id string) error
}

func (m *mockSubjectGateway) GetAll() ([]entities.Subject, error) {
	if m.GetAllFn != nil {
		return m.GetAllFn()
	}
	return nil, nil
}
func (m *mockSubjectGateway) GetByID(id string) (*entities.Subject, error) {
	if m.GetByIDFn != nil {
		return m.GetByIDFn(id)
	}
	return nil, nil
}
func (m *mockSubjectGateway) Create(s *entities.Subject) error {
	if m.CreateFn != nil {
		return m.CreateFn(s)
	}
	return nil
}
func (m *mockSubjectGateway) Update(s *entities.Subject) error {
	if m.UpdateFn != nil {
		return m.UpdateFn(s)
	}
	return nil
}
func (m *mockSubjectGateway) Delete(id string) error {
	if m.DeleteFn != nil {
		return m.DeleteFn(id)
	}
	return nil
}

// compile-time check
var _ gateway.SubjectGateway = (*mockSubjectGateway)(nil)

// Helpers
func mkSubject(id, name string, credits int) entities.Subject {
	return entities.Subject{
		ID:          id,
		Name:        name,
		Description: "desc",
		Credits:     credits,
		CreatedAt:   time.Date(2024, 10, 1, 12, 0, 0, 0, time.UTC),
	}
}

func setupSubjectRouter(h *SubjectHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/subjects", h.GetSubjects)
	r.GET("/subjects/:id", h.GetSubjectByID)
	r.POST("/subjects", h.CreateSubject)
	r.PUT("/subjects/:id", h.UpdateSubject)
	r.DELETE("/subjects/:id", h.DeleteSubject)
	return r
}

// ========================= GetSubjects =========================

func TestSubjectHandler_GetSubjects_OK(t *testing.T) {
	// AAA: Arrange
	mgw := &mockSubjectGateway{
		GetAllFn: func() ([]entities.Subject, error) {
			return []entities.Subject{mkSubject("s1", "Matemáticas", 4), mkSubject("s2", "Go", 3)}, nil
		},
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	req := httptest.NewRequest(http.MethodGet, "/subjects", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusOK)
	}
	var body struct {
		Data []entities.Subject `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(body.Data) != 2 || body.Data[0].ID != "s1" || body.Data[1].ID != "s2" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestSubjectHandler_GetSubjects_Error(t *testing.T) {
	// AAA: Arrange
	mgw := &mockSubjectGateway{
		GetAllFn: func() ([]entities.Subject, error) { return nil, errors.New("db down") },
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	req := httptest.NewRequest(http.MethodGet, "/subjects", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusInternalServerError)
	}
}

// ========================= GetSubjectByID =========================

func TestSubjectHandler_GetSubjectByID_OK(t *testing.T) {
	// AAA: Arrange
	want := mkSubject("s42", "Bases de Datos", 4)
	mgw := &mockSubjectGateway{
		GetByIDFn: func(id string) (*entities.Subject, error) {
			if id == "s42" {
				cp := want
				return &cp, nil
			}
			return nil, errors.New("not found")
		},
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	req := httptest.NewRequest(http.MethodGet, "/subjects/s42", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusOK)
	}
	var body struct {
		Data entities.Subject `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if body.Data.ID != "s42" || body.Data.Name != "Bases de Datos" {
		t.Fatalf("unexpected subject: %+v", body.Data)
	}
}

func TestSubjectHandler_GetSubjectByID_NotFound(t *testing.T) {
	// AAA: Arrange
	mgw := &mockSubjectGateway{
		GetByIDFn: func(id string) (*entities.Subject, error) { return nil, errors.New("not found") },
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	req := httptest.NewRequest(http.MethodGet, "/subjects/nope", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusNotFound)
	}
}

// ========================= CreateSubject =========================

func TestSubjectHandler_CreateSubject_OK(t *testing.T) {
	// AAA: Arrange
	var captured *entities.Subject
	mgw := &mockSubjectGateway{
		CreateFn: func(s *entities.Subject) error {
			captured = s
			return nil
		},
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	payload := []byte(`{"name":"Redes","description":"Intro","credits":3}`)
	req := httptest.NewRequest(http.MethodPost, "/subjects", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusCreated)
	}
	if captured == nil {
		t.Fatalf("Create not called")
	}
	if captured.Name != "Redes" || captured.Description != "Intro" || captured.Credits != 3 {
		t.Fatalf("captured payload = %+v; want name=Redes desc=Intro credits=3", *captured)
	}
	// ID generado: 8 bytes -> 16 chars hex
	if captured.ID == "" {
		t.Fatalf("expected generated ID, got empty")
	}
	if _, err := hex.DecodeString(captured.ID); err != nil {
		t.Fatalf("expected hex ID, got %q (%v)", captured.ID, err)
	}
	if len(captured.ID) != 16 {
		t.Fatalf("expected 16-hex-char ID; got %d chars (%q)", len(captured.ID), captured.ID)
	}
}

func TestSubjectHandler_CreateSubject_BadRequest(t *testing.T) {
	// AAA: Arrange
	mgw := &mockSubjectGateway{CreateFn: func(s *entities.Subject) error { return nil }}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	// Falta name y/o credits -> binding debe fallar
	payload := []byte(`{"description":"x"}`)
	req := httptest.NewRequest(http.MethodPost, "/subjects", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusBadRequest)
	}
}

func TestSubjectHandler_CreateSubject_CreateError(t *testing.T) {
	// AAA: Arrange
	mgw := &mockSubjectGateway{
		CreateFn: func(s *entities.Subject) error { return errors.New("insert fail") },
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	payload := []byte(`{"name":"Redes","description":"Intro","credits":3}`)
	req := httptest.NewRequest(http.MethodPost, "/subjects", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusInternalServerError)
	}
}

// ========================= UpdateSubject =========================

func TestSubjectHandler_UpdateSubject_OK(t *testing.T) {
	// AAA: Arrange
	existing := mkSubject("s1", "Prog I", 3)
	mgw := &mockSubjectGateway{
		GetByIDFn: func(id string) (*entities.Subject, error) {
			cp := existing
			return &cp, nil
		},
		UpdateFn: func(s *entities.Subject) error {
			// Validamos que se apliquen cambios
			if s.ID != "s1" || s.Name != "Prog II" || s.Credits != 5 || s.Description != "Avanzado" {
				return errors.New("payload mismatch")
			}
			return nil
		},
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	payload := []byte(`{"name":"Prog II","description":"Avanzado","credits":5}`)
	req := httptest.NewRequest(http.MethodPut, "/subjects/s1", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusOK)
	}
}

func TestSubjectHandler_UpdateSubject_BadRequest(t *testing.T) {
	// AAA: Arrange
	mgw := &mockSubjectGateway{
		GetByIDFn: func(id string) (*entities.Subject, error) { return &entities.Subject{ID: id}, nil },
		UpdateFn:  func(s *entities.Subject) error { return nil },
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	// Enviar un valor NO vacío pero inválido: -1 (dispara min=1)
	payload := []byte(`{"credits":-1}`)
	req := httptest.NewRequest(http.MethodPut, "/subjects/s1", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusBadRequest)
	}
}



func TestSubjectHandler_UpdateSubject_NotFoundOnGet(t *testing.T) {
	// AAA: Arrange
	mgw := &mockSubjectGateway{
		GetByIDFn: func(id string) (*entities.Subject, error) { return nil, errors.New("not found") },
		UpdateFn:  func(s *entities.Subject) error { return nil },
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	payload := []byte(`{"name":"X"}`)
	req := httptest.NewRequest(http.MethodPut, "/subjects/nope", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusNotFound)
	}
}

func TestSubjectHandler_UpdateSubject_UpdateError(t *testing.T) {
	// AAA: Arrange
	mgw := &mockSubjectGateway{
		GetByIDFn: func(id string) (*entities.Subject, error) { return &entities.Subject{ID: id}, nil },
		UpdateFn:  func(s *entities.Subject) error { return errors.New("update fail") },
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	payload := []byte(`{"name":"Y"}`)
	req := httptest.NewRequest(http.MethodPut, "/subjects/s1", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusInternalServerError)
	}
}

// ========================= DeleteSubject =========================

func TestSubjectHandler_DeleteSubject_OK(t *testing.T) {
	// AAA: Arrange
	mgw := &mockSubjectGateway{
		DeleteFn: func(id string) error { return nil },
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	req := httptest.NewRequest(http.MethodDelete, "/subjects/s1", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusOK)
	}
}

func TestSubjectHandler_DeleteSubject_NotFound(t *testing.T) {
	// AAA: Arrange
	mgw := &mockSubjectGateway{
		DeleteFn: func(id string) error { return errors.New("not found") },
	}
	uc := usecases.NewSubjectUseCase(mgw)
	r := setupSubjectRouter(NewSubjectHandler(uc))

	req := httptest.NewRequest(http.MethodDelete, "/subjects/nope", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusNotFound)
	}
}
