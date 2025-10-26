package usecases

import (
	"crud-usuarios/internal/domain/entities"
	"crud-usuarios/internal/domain/gateway"
	"errors"
	"testing"
	"time"
)

// --- Mock del gateway de usuarios con funciones inyectables ---
type mockUserGateway struct {
	GetAllFn  func() ([]entities.User, error)
	GetByIDFn func(id string) (*entities.User, error)
	CreateFn  func(user *entities.User) error
	UpdateFn  func(user *entities.User) error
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

// helper: usuario estable para no depender de time.Now()
func makeUser(id, name, email string) entities.User {
	return entities.User{
		ID:        id,
		Name:      name,
		Email:     email,
		CreatedAt: time.Date(2024, 10, 1, 12, 0, 0, 0, time.UTC),
	}
}

// ==================== GetAll ====================

func TestUserUseCase_GetAll_OK(t *testing.T) {
	// AAA: Arrange
	users := []entities.User{
		makeUser("u1", "Juan", "juan@example.com"),
		makeUser("u2", "María", "maria@example.com"),
	}
	m := &mockUserGateway{
		GetAllFn: func() ([]entities.User, error) { return users, nil },
	}
	uc := NewUserUseCase(m)

	// AAA: Act
	got, err := uc.GetAll()

	// AAA: Assert
	if err != nil {
		t.Fatalf("GetAll() error = %v; want nil", err)
	}
	if len(got) != 2 || got[0].ID != "u1" || got[1].ID != "u2" {
		t.Fatalf("GetAll() got = %#v; want 2 items u1,u2", got)
	}
}

func TestUserUseCase_GetAll_Error(t *testing.T) {
	// AAA: Arrange
	wantErr := errors.New("db down")
	m := &mockUserGateway{
		GetAllFn: func() ([]entities.User, error) { return nil, wantErr },
	}
	uc := NewUserUseCase(m)

	// AAA: Act
	got, err := uc.GetAll()

	// AAA: Assert
	if err == nil {
		t.Fatalf("GetAll() error = nil; want %v", wantErr)
	}
	if got != nil {
		t.Fatalf("GetAll() got = %#v; want nil", got)
	}
}

// ==================== GetByID ====================

func TestUserUseCase_GetByID_Found(t *testing.T) {
	// AAA: Arrange
	want := makeUser("u42", "Carlos", "carlos@example.com")
	m := &mockUserGateway{
		GetByIDFn: func(id string) (*entities.User, error) {
			if id == "u42" {
				cp := want
				return &cp, nil
			}
			return nil, errors.New("not found")
		},
	}
	uc := NewUserUseCase(m)

	// AAA: Act
	got, err := uc.GetByID("u42")

	// AAA: Assert
	if err != nil {
		t.Fatalf("GetByID() error = %v; want nil", err)
	}
	if got == nil || got.ID != "u42" || got.Email != "carlos@example.com" {
		t.Fatalf("GetByID() got = %#v; want ID=u42 Email=carlos@example.com", got)
	}
}

func TestUserUseCase_GetByID_NotFound(t *testing.T) {
	// AAA: Arrange
	m := &mockUserGateway{
		GetByIDFn: func(id string) (*entities.User, error) { return nil, errors.New("not found") },
	}
	uc := NewUserUseCase(m)

	// AAA: Act
	got, err := uc.GetByID("no-existe")

	// AAA: Assert
	if err == nil {
		t.Fatalf("GetByID() error = nil; want not found")
	}
	if got != nil {
		t.Fatalf("GetByID() got = %#v; want nil", got)
	}
}

// ==================== Create ====================

func TestUserUseCase_Create_OK(t *testing.T) {
	// AAA: Arrange
	newU := makeUser("ux", "Ana", "ana@example.com")
	created := false
	m := &mockUserGateway{
		CreateFn: func(u *entities.User) error {
			if u.ID == "ux" && u.Name == "Ana" && u.Email == "ana@example.com" {
				created = true
				return nil
			}
			return errors.New("payload mismatch")
		},
	}
	uc := NewUserUseCase(m)

	// AAA: Act
	err := uc.Create(&newU)

	// AAA: Assert
	if err != nil {
		t.Fatalf("Create() error = %v; want nil", err)
	}
	if !created {
		t.Fatalf("Create() mock not invoked as expected")
	}
}

func TestUserUseCase_Create_Error(t *testing.T) {
	// AAA: Arrange
	newU := makeUser("ux", "Ana", "ana@example.com")
	m := &mockUserGateway{
		CreateFn: func(u *entities.User) error { return errors.New("insert fail") },
	}
	uc := NewUserUseCase(m)

	// AAA: Act
	err := uc.Create(&newU)

	// AAA: Assert
	if err == nil {
		t.Fatalf("Create() error = nil; want insert fail")
	}
}

// ==================== Update ====================

func TestUserUseCase_Update_OK(t *testing.T) {
	// AAA: Arrange
	up := makeUser("u1", "Juan Actualizado", "juan.updated@example.com")
	called := false
	m := &mockUserGateway{
		UpdateFn: func(u *entities.User) error {
			if u.ID == "u1" && u.Name == "Juan Actualizado" && u.Email == "juan.updated@example.com" {
				called = true
				return nil
			}
			return errors.New("payload mismatch")
		},
	}
	uc := NewUserUseCase(m)

	// AAA: Act
	err := uc.Update(&up)

	// AAA: Assert
	if err != nil {
		t.Fatalf("Update() error = %v; want nil", err)
	}
	if !called {
		t.Fatalf("Update() mock not invoked as expected")
	}
}

func TestUserUseCase_Update_Error(t *testing.T) {
	// AAA: Arrange
	up := makeUser("u404", "X", "x@example.com")
	m := &mockUserGateway{
		UpdateFn: func(u *entities.User) error { return errors.New("not found") },
	}
	uc := NewUserUseCase(m)

	// AAA: Act
	err := uc.Update(&up)

	// AAA: Assert
	if err == nil {
		t.Fatalf("Update() error = nil; want not found")
	}
}

// ==================== Delete ====================

func TestUserUseCase_Delete_OK(t *testing.T) {
	// AAA: Arrange
	deleted := false
	m := &mockUserGateway{
		DeleteFn: func(id string) error {
			if id == "u1" {
				deleted = true
				return nil
			}
			return errors.New("not found")
		},
	}
	uc := NewUserUseCase(m)

	// AAA: Act
	err := uc.Delete("u1")

	// AAA: Assert
	if err != nil {
		t.Fatalf("Delete() error = %v; want nil", err)
	}
	if !deleted {
		t.Fatalf("Delete() mock not invoked as expected")
	}
}

func TestUserUseCase_Delete_Error(t *testing.T) {
	// AAA: Arrange
	m := &mockUserGateway{
		DeleteFn: func(id string) error { return errors.New("not found") },
	}
	uc := NewUserUseCase(m)

	// AAA: Act
	err := uc.Delete("no-existe")

	// AAA: Assert
	if err == nil {
		t.Fatalf("Delete() error = nil; want not found")
	}
}

// Asegura en compilación que el mock implementa gateway.UserGateway
var _ gateway.UserGateway = (*mockUserGateway)(nil)
