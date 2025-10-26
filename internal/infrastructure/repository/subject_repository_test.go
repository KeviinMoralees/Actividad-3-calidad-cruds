package repository

import (
	"crud-usuarios/internal/domain/entities"
	"testing"
	"time"
)

// helper para crear un Subject de prueba con fecha fija
func makeSubject(id, name string, credits int) *entities.Subject {
	return &entities.Subject{
		ID:          id,
		Name:        name,
		Description: "desc",
		Credits:     credits,
		CreatedAt:   time.Date(2023, 10, 1, 0, 0, 0, 0, time.UTC),
	}
}

func TestGetAll_ReturnsAllSubjects(t *testing.T) {
	// AAA: Arrange
	r := NewSubjectRepository()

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

func TestGetByID_Found(t *testing.T) {
	// AAA: Arrange
	r := NewSubjectRepository()
	wantID := "2d74f40213f4b6cb"

	// AAA: Act
	subj, err := r.GetByID(wantID)

	// AAA: Assert
	if err != nil {
		t.Fatalf("GetByID(%q) error = %v; want nil", wantID, err)
	}
	if subj == nil || subj.ID != wantID {
		t.Fatalf("GetByID(%q) got = %#v; want ID=%q", wantID, subj, wantID)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	// AAA: Arrange
	r := NewSubjectRepository()

	// AAA: Act
	subj, err := r.GetByID("no-existe")

	// AAA: Assert
	if err == nil {
		t.Fatalf("GetByID() error = nil; want not found error")
	}
	if subj != nil {
		t.Fatalf("GetByID() subject = %#v; want nil", subj)
	}
}

func TestCreate_AppendsSubject(t *testing.T) {
	// AAA: Arrange
	r := NewSubjectRepository()
	before, _ := r.GetAll()
	nBefore := len(before)
	newS := makeSubject("xyz-123", "Redes", 3)

	// AAA: Act
	if err := r.Create(newS); err != nil {
		t.Fatalf("Create() error = %v; want nil", err)
	}

	// AAA: Assert
	after, _ := r.GetAll()
	if len(after) != nBefore+1 {
		t.Fatalf("Create() len = %d; want %d", len(after), nBefore+1)
	}
	found := false
	for _, s := range after {
		if s.ID == "xyz-123" && s.Name == "Redes" && s.Credits == 3 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Create() did not append expected subject")
	}
}

func TestUpdate_Succeeds(t *testing.T) {
	// AAA: Arrange
	r := NewSubjectRepository()
	// Tomamos uno existente y lo modificamos
	origID := "2d7xsA0x3cf4b123"
	updated := &entities.Subject{
		ID:          origID,
		Name:        "Programación II",
		Description: "Go avanzado",
		Credits:     5,
		CreatedAt:   time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), // el repo no valida esto, solo reemplaza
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
	if got.Name != "Programación II" || got.Credits != 5 {
		t.Fatalf("Update() got = %#v; want Name=%q, Credits=%d", got, "Programación II", 5)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	// AAA: Arrange
	r := NewSubjectRepository()
	nonExisting := makeSubject("nope-404", "X", 1)

	// AAA: Act
	err := r.Update(nonExisting)

	// AAA: Assert
	if err == nil {
		t.Fatalf("Update() error = nil; want not found error")
	}
}

func TestDelete_Succeeds(t *testing.T) {
	// AAA: Arrange
	r := NewSubjectRepository()
	id := "2ddffasd3c2316cb"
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
	// Verifica que ya no esté
	if _, err := r.GetByID(id); err == nil {
		t.Fatalf("GetByID(%q) after delete: want not found error", id)
	}
}

func TestDelete_NotFound(t *testing.T) {
	// AAA: Arrange
	r := NewSubjectRepository()

	// AAA: Act
	err := r.Delete("no-existe")

	// AAA: Assert
	if err == nil {
		t.Fatalf("Delete() error = nil; want not found error")
	}
}
