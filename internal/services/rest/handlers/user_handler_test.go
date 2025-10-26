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
// Mock del gateway para construir un use case real
//
type mockUserGateway struct {
	GetAllFn  func() ([]entities.User, error)
	GetByIDFn func(id string) (*entities.User, error)
	CreateFn  func(u *entities.User) error
	UpdateFn  func(u *entities.User) error
	DeleteFn  func(id string) error
}

func (m *mockUserGateway) GetAll() ([]entities.User, error) {
	if m.GetAllFn != nil {
		return m.GetAllFn()
	}
	return nil, nil
}
func (m *mockUserGateway) GetByID(id string) (*entities.User, error) {
	if m.GetByIDFn != nil {
		return m.GetByIDFn(id)
	}
	return nil, nil
}
func (m *mockUserGateway) Create(u *entities.User) error {
	if m.CreateFn != nil {
		return m.CreateFn(u)
	}
	return nil
}
func (m *mockUserGateway) Update(u *entities.User) error {
	if m.UpdateFn != nil {
		return m.UpdateFn(u)
	}
	return nil
}
func (m *mockUserGateway) Delete(id string) error {
	if m.DeleteFn != nil {
		return m.DeleteFn(id)
	}
	return nil
}

// compile-time check
var _ gateway.UserGateway = (*mockUserGateway)(nil)

// Helpers
func mkUser(id, name, email string) entities.User {
	return entities.User{
		ID:        id,
		Name:      name,
		Email:     email,
		CreatedAt: time.Date(2024, 10, 1, 12, 0, 0, 0, time.UTC),
	}
}

func setupRouter(h *UserHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/users", h.GetUsers)
	r.GET("/users/:id", h.GetUserByID)
	r.POST("/users", h.CreateUser)
	r.PUT("/users/:id", h.UpdateUser)
	r.DELETE("/users/:id", h.DeleteUser)
	return r
}

// ========================= GetUsers =========================

func TestUserHandler_GetUsers_OK(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{
		GetAllFn: func() ([]entities.User, error) {
			return []entities.User{
				mkUser("u1", "Juan", "juan@example.com"),
				mkUser("u2", "María", "maria@example.com"),
			}, nil
		},
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusOK)
	}
	var body struct {
		Data []entities.User `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(body.Data) != 2 || body.Data[0].ID != "u1" || body.Data[1].ID != "u2" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestUserHandler_GetUsers_Error(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{
		GetAllFn: func() ([]entities.User, error) { return nil, errors.New("db down") },
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusInternalServerError)
	}
}

// ========================= GetUserByID =========================

func TestUserHandler_GetUserByID_OK(t *testing.T) {
	// AAA: Arrange
	want := mkUser("u42", "Carlos", "carlos@example.com")
	mgw := &mockUserGateway{
		GetByIDFn: func(id string) (*entities.User, error) {
			if id == "u42" {
				cp := want
				return &cp, nil
			}
			return nil, errors.New("not found")
		},
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	req := httptest.NewRequest(http.MethodGet, "/users/u42", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusOK)
	}
	var body struct {
		Data entities.User `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if body.Data.ID != "u42" || body.Data.Email != "carlos@example.com" {
		t.Fatalf("unexpected user: %+v", body.Data)
	}
}

func TestUserHandler_GetUserByID_NotFound(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{
		GetByIDFn: func(id string) (*entities.User, error) { return nil, errors.New("not found") },
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	req := httptest.NewRequest(http.MethodGet, "/users/nope", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusNotFound)
	}
}

// ========================= CreateUser =========================

func TestUserHandler_CreateUser_OK(t *testing.T) {
	// AAA: Arrange
	var captured *entities.User
	mgw := &mockUserGateway{
		CreateFn: func(u *entities.User) error {
			captured = u
			return nil
		},
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	payload := []byte(`{"name":"Ana","email":"ana@example.com"}`)
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(payload))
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
	if captured.Name != "Ana" || captured.Email != "ana@example.com" {
		t.Fatalf("captured payload = %+v; want name=Ana email=ana@example.com", *captured)
	}
	if captured.ID == "" {
		t.Fatalf("expected generated ID, got empty")
	}
	if _, err := hex.DecodeString(captured.ID); err != nil {
		t.Fatalf("expected hex ID, got %q (%v)", captured.ID, err)
	}
	// 8 bytes -> 16 hex chars
	if len(captured.ID) != 16 {
		t.Fatalf("expected 16-hex-char ID; got %d chars (%q)", len(captured.ID), captured.ID)
	}
}

func TestUserHandler_CreateUser_BadRequest_MissingFields(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{CreateFn: func(u *entities.User) error { return nil }}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	// Falta email y name -> binding falla
	payload := []byte(`{}`)
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUserHandler_CreateUser_BadRequest_InvalidEmail(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{CreateFn: func(u *entities.User) error { return nil }}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	payload := []byte(`{"name":"Ana","email":"not-an-email"}`)
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUserHandler_CreateUser_CreateError(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{
		CreateFn: func(u *entities.User) error { return errors.New("insert fail") },
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	payload := []byte(`{"name":"Ana","email":"ana@example.com"}`)
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusInternalServerError)
	}
}

// ========================= UpdateUser =========================

func TestUserHandler_UpdateUser_OK(t *testing.T) {
	// AAA: Arrange
	existing := mkUser("u1", "Juan", "juan@example.com")
	mgw := &mockUserGateway{
		GetByIDFn: func(id string) (*entities.User, error) {
			cp := existing
			return &cp, nil
		},
		UpdateFn: func(u *entities.User) error {
			if u.ID != "u1" || u.Name != "Juan Actualizado" || u.Email != "juan.updated@example.com" {
				return errors.New("payload mismatch")
			}
			return nil
		},
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	payload := []byte(`{"name":"Juan Actualizado","email":"juan.updated@example.com"}`)
	req := httptest.NewRequest(http.MethodPut, "/users/u1", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusOK)
	}
}

func TestUserHandler_UpdateUser_BadRequest_InvalidJSON(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{
		GetByIDFn: func(id string) (*entities.User, error) { return &entities.User{ID: id}, nil },
		UpdateFn:  func(u *entities.User) error { return nil },
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	// JSON inválido para forzar ShouldBindJSON error
	payload := []byte(`{"name": "Juan",`) // <- mal cerrado
	req := httptest.NewRequest(http.MethodPut, "/users/u1", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUserHandler_UpdateUser_NotFoundOnGet(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{
		GetByIDFn: func(id string) (*entities.User, error) { return nil, errors.New("not found") },
		UpdateFn:  func(u *entities.User) error { return nil },
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	payload := []byte(`{"name":"X"}`)
	req := httptest.NewRequest(http.MethodPut, "/users/nope", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusNotFound)
	}
}

func TestUserHandler_UpdateUser_UpdateError(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{
		GetByIDFn: func(id string) (*entities.User, error) { return &entities.User{ID: id}, nil },
		UpdateFn:  func(u *entities.User) error { return errors.New("update fail") },
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	payload := []byte(`{"name":"Y"}`)
	req := httptest.NewRequest(http.MethodPut, "/users/u1", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusInternalServerError)
	}
}

// ========================= DeleteUser =========================

func TestUserHandler_DeleteUser_OK(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{
		DeleteFn: func(id string) error { return nil },
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	req := httptest.NewRequest(http.MethodDelete, "/users/u1", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusOK)
	}
}

func TestUserHandler_DeleteUser_NotFound(t *testing.T) {
	// AAA: Arrange
	mgw := &mockUserGateway{
		DeleteFn: func(id string) error { return errors.New("not found") },
	}
	uc := usecases.NewUserUseCase(mgw)
	r := setupRouter(NewUserHandler(uc))

	req := httptest.NewRequest(http.MethodDelete, "/users/nope", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusNotFound)
	}
}
