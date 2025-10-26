package usecases

import (
	"crud-usuarios/internal/domain/entities"
	"crud-usuarios/internal/domain/gateway"
	"errors"
	"testing"
	"time"
)

// --- Mock del gateway con funciones inyectables ---
type mockSubjectGateway struct {
	GetAllFn func() ([]entities.Subject, error)
	GetByIDFn func(id string) (*entities.Subject, error)
	CreateFn func(subject *entities.Subject) error
	UpdateFn func(subject *entities.Subject) error
	DeleteFn func(id string) error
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

// helper para un Subject estable (evita depender de time.Now())
func makeSubject(id, name string, credits int) entities.Subject {
	return entities.Subject{
		ID:          id,
		Name:        name,
		Description: "desc",
		Credits:     credits,
		CreatedAt:   time.Date(2024, 9, 1, 10, 0, 0, 0, time.UTC),
	}
}

// ==================== GetAll ====================

func TestSubjectUseCase_GetAll_OK(t *testing.T) {
	// AAA: Arrange
	subjects := []entities.Subject{
		makeSubject("s1", "Matemáticas", 4),
		makeSubject("s2", "Programación", 3),
	}
	m := &mockSubjectGateway{
		GetAllFn: func() ([]entities.Subject, error) { return subjects, nil },
	}
	uc := NewSubjectUseCase(m)

	// AAA: Act
	got, err := uc.GetAll()

	// AAA: Assert
	if err != nil {
		t.Fatalf("GetAll() error = %v; want nil", err)
	}
	if len(got) != 2 || got[0].ID != "s1" || got[1].ID != "s2" {
		t.Fatalf("GetAll() got = %#v; want 2 items s1,s2", got)
	}
}

func TestSubjectUseCase_GetAll_Error(t *testing.T) {
	// AAA: Arrange
	wantErr := errors.New("db down")
	m := &mockSubjectGateway{
		GetAllFn: func() ([]entities.Subject, error) { return nil, wantErr },
	}
	uc := NewSubjectUseCase(m)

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

func TestSubjectUseCase_GetByID_Found(t *testing.T) {
	// AAA: Arrange
	want := makeSubject("s42", "Bases de Datos", 4)
	m := &mockSubjectGateway{
		GetByIDFn: func(id string) (*entities.Subject, error) {
			if id == "s42" {
				cp := want // copia para retornar dirección distinta
				return &cp, nil
			}
			return nil, errors.New("not found")
		},
	}
	uc := NewSubjectUseCase(m)

	// AAA: Act
	got, err := uc.GetByID("s42")

	// AAA: Assert
	if err != nil {
		t.Fatalf("GetByID() error = %v; want nil", err)
	}
	if got == nil || got.ID != "s42" || got.Name != "Bases de Datos" {
		t.Fatalf("GetByID() got = %#v; want ID=s42 Name=Bases de Datos", got)
	}
}

func TestSubjectUseCase_GetByID_NotFound(t *testing.T) {
	// AAA: Arrange
	m := &mockSubjectGateway{
		GetByIDFn: func(id string) (*entities.Subject, error) { return nil, errors.New("not found") },
	}
	uc := NewSubjectUseCase(m)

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

func TestSubjectUseCase_Create_OK(t *testing.T) {
	// AAA: Arrange
	newS := makeSubject("sx", "Redes", 3)
	created := false
	m := &mockSubjectGateway{
		CreateFn: func(s *entities.Subject) error {
			if s.ID == "sx" && s.Name == "Redes" && s.Credits == 3 {
				created = true
				return nil
			}
			return errors.New("payload mismatch")
		},
	}
	uc := NewSubjectUseCase(m)

	// AAA: Act
	err := uc.Create(&newS)

	// AAA: Assert
	if err != nil {
		t.Fatalf("Create() error = %v; want nil", err)
	}
	if !created {
		t.Fatalf("Create() mock not invoked as expected")
	}
}

func TestSubjectUseCase_Create_Error(t *testing.T) {
	// AAA: Arrange
	newS := makeSubject("sx", "Redes", 3)
	m := &mockSubjectGateway{
		CreateFn: func(s *entities.Subject) error { return errors.New("insert fail") },
	}
	uc := NewSubjectUseCase(m)

	// AAA: Act
	err := uc.Create(&newS)

	// AAA: Assert
	if err == nil {
		t.Fatalf("Create() error = nil; want insert fail")
	}
}

// ==================== Update ====================

func TestSubjectUseCase_Update_OK(t *testing.T) {
	// AAA: Arrange
	up := makeSubject("s1", "Programación II", 5)
	called := false
	m := &mockSubjectGateway{
		UpdateFn: func(s *entities.Subject) error {
			if s.ID == "s1" && s.Name == "Programación II" && s.Credits == 5 {
				called = true
				return nil
			}
			return errors.New("payload mismatch")
		},
	}
	uc := NewSubjectUseCase(m)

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

func TestSubjectUseCase_Update_Error(t *testing.T) {
	// AAA: Arrange
	up := makeSubject("s404", "X", 1)
	m := &mockSubjectGateway{
		UpdateFn: func(s *entities.Subject) error { return errors.New("not found") },
	}
	uc := NewSubjectUseCase(m)

	// AAA: Act
	err := uc.Update(&up)

	// AAA: Assert
	if err == nil {
		t.Fatalf("Update() error = nil; want not found")
	}
}

// ==================== Delete ====================

func TestSubjectUseCase_Delete_OK(t *testing.T) {
	// AAA: Arrange
	deleted := false
	m := &mockSubjectGateway{
		DeleteFn: func(id string) error {
			if id == "s1" {
				deleted = true
				return nil
			}
			return errors.New("not found")
		},
	}
	uc := NewSubjectUseCase(m)

	// AAA: Act
	err := uc.Delete("s1")

	// AAA: Assert
	if err != nil {
		t.Fatalf("Delete() error = %v; want nil", err)
	}
	if !deleted {
		t.Fatalf("Delete() mock not invoked as expected")
	}
}

func TestSubjectUseCase_Delete_Error(t *testing.T) {
	// AAA: Arrange
	m := &mockSubjectGateway{
		DeleteFn: func(id string) error { return errors.New("not found") },
	}
	uc := NewSubjectUseCase(m)

	// AAA: Act
	err := uc.Delete("no-existe")

	// AAA: Assert
	if err == nil {
		t.Fatalf("Delete() error = nil; want not found")
	}
}

// assert interfaz (opcional): garantiza que el mock cumple gateway.SubjectGateway en compile-time
var _ gateway.SubjectGateway = (*mockSubjectGateway)(nil)
