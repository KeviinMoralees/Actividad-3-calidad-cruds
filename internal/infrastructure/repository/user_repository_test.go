package repository

import (
	"crud-usuarios/internal/domain/entities"
	"testing"
	"time"
)

// helper: crea un usuario de prueba con fecha fija para evitar flaky tests por time.Now()
func makeUser(id, name, email string) *entities.User {
	return &entities.User{
		ID:        id,
		Name:      name,
		Email:     email,
		CreatedAt: time.Date(2024, 10, 1, 12, 0, 0, 0, time.UTC),
	}
}

func TestUserGetAll_ReturnsAll(t *testing.T) {
	// AAA: Arrange
	r := NewUserRepository()

	// AAA: Act
	got, err := r.GetAll()

	// AAA: Assert
	if err != nil {
		t.Fatalf("GetAll() error = %v; want nil", err)
	}
	if len(got) != 3 {
		t.Fatalf("GetAll() len = %d; want 3", len(got))
	}
}

func TestUserGetByID_Found(t *testing.T) {
	// AAA: Arrange
	r := NewUserRepository()
	wantID := "2d7xsA0x3cf4asD23"

	// AAA: Act
	u, err := r.GetByID(wantID)

	// AAA: Assert
	if err != nil {
		t.Fatalf("GetByID(%q) error = %v; want nil", wantID, err)
	}
	if u == nil || u.ID != wantID {
		t.Fatalf("GetByID(%q) got = %#v; want ID=%q", wantID, u, wantID)
	}
}

func TestUserGetByID_NotFound(t *testing.T) {
	// AAA: Arrange
	r := NewUserRepository()

	// AAA: Act
	u, err := r.GetByID("no-existe")

	// AAA: Assert
	if err == nil {
		t.Fatalf("GetByID() error = nil; want not found error")
	}
	if u != nil {
		t.Fatalf("GetByID() user = %#v; want nil", u)
	}
}

func TestUserCreate_Appends(t *testing.T) {
	// AAA: Arrange
	r := NewUserRepository()
	before, _ := r.GetAll()
	nBefore := len(before)
	newU := makeUser("usr-123", "Ana Ruiz", "ana@example.com")

	// AAA: Act
	if err := r.Create(newU); err != nil {
		t.Fatalf("Create() error = %v; want nil", err)
	}

	// AAA: Assert
	after, _ := r.GetAll()
	if len(after) != nBefore+1 {
		t.Fatalf("Create() len = %d; want %d", len(after), nBefore+1)
	}
	found := false
	for _, u := range after {
		if u.ID == "usr-123" && u.Name == "Ana Ruiz" && u.Email == "ana@example.com" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Create() did not append expected user")
	}
}

func TestUserUpdate_Succeeds(t *testing.T) {
	// AAA: Arrange
	r := NewUserRepository()
	origID := "2d7xsAMkocf4as908"
	updated := &entities.User{
		ID:        origID,
		Name:      "María G. Actualizada",
		Email:     "maria.updated@example.com",
		CreatedAt: time.Date(2025, 1, 2, 8, 0, 0, 0, time.UTC),
	}

	// AAA: Act
	err := r.Update(updated)

	// AAA: Assert
	if err != nil {
		t.Fatalf("Update() error = %v; want nil", err)
	}
	got, err := r.GetByID(origID)
	if err != nil {
		t.Fatalf("GetByID() after Update error = %v; want nil", err)
	}
	if got.Name != "María G. Actualizada" || got.Email != "maria.updated@example.com" {
		t.Fatalf("Update() got = %#v; want Name=%q, Email=%q", got, "María G. Actualizada", "maria.updated@example.com")
	}
}

func TestUserUpdate_NotFound(t *testing.T) {
	// AAA: Arrange
	r := NewUserRepository()
	nonExisting := makeUser("nope-404", "X", "x@example.com")

	// AAA: Act
	err := r.Update(nonExisting)

	// AAA: Assert
	if err == nil {
		t.Fatalf("Update() error = nil; want not found error")
	}
}

func TestUserDelete_Succeeds(t *testing.T) {
	// AAA: Arrange
	r := NewUserRepository()
	id := "2d7xsAMkK8H4asD11"
	before, _ := r.GetAll()
	nBefore := len(before)

	// AAA: Act
	err := r.Delete(id)

	// AAA: Assert
	if err != nil {
		t.Fatalf("Delete(%q) error = %v; want nil", id, err)
	}
	after, _ := r.GetAll()
	if len(after) != nBefore-1 {
		t.Fatalf("Delete() len = %d; want %d", len(after), nBefore-1)
	}
	if _, err := r.GetByID(id); err == nil {
		t.Fatalf("GetByID(%q) after delete: want not found error", id)
	}
}

func TestUserDelete_NotFound(t *testing.T) {
	// AAA: Arrange
	r := NewUserRepository()

	// AAA: Act
	err := r.Delete("no-existe")

	// AAA: Assert
	if err == nil {
		t.Fatalf("Delete() error = nil; want not found error")
	}
}
