package repository

import (
	"crud-usuarios/internal/domain/entities"
	"errors"
	"time"
)

type SubjectRepository struct {
	subjects []entities.Subject
}

func NewSubjectRepository() *SubjectRepository {
	return &SubjectRepository{
		subjects: []entities.Subject{
			{
				ID:          "2d74f40213f4b6cb",
				Name:        "Matemáticas",
				Description: "Álgebra y cálculo diferencial",
				Credits:     4,
				CreatedAt:   time.Now().Add(-30 * 24 * time.Hour),
			},
			{
				ID:          "2d7xsA0x3cf4b123",
				Name:        "Programación",
				Description: "Fundamentos de programación en Go",
				Credits:     3,
				CreatedAt:   time.Now().Add(-20 * 24 * time.Hour),
			},
			{
				ID:          "2ddffasd3c2316cb",
				Name:        "Base de Datos",
				Description: "Diseño y gestión de bases de datos",
				Credits:     4,
				CreatedAt:   time.Now().Add(-15 * 24 * time.Hour),
			},
		},
	}
}

func (r *SubjectRepository) GetAll() ([]entities.Subject, error) {
	return r.subjects, nil
}

func (r *SubjectRepository) GetByID(id string) (*entities.Subject, error) {
	for _, subject := range r.subjects {
		if subject.ID == id {
			return &subject, nil
		}
	}
	return nil, errors.New("subject not found")
}

func (r *SubjectRepository) Create(subject *entities.Subject) error {
	r.subjects = append(r.subjects, *subject)
	return nil
}

func (r *SubjectRepository) Update(updatedSubject *entities.Subject) error {
	for i, subject := range r.subjects {
		if subject.ID == updatedSubject.ID {
			r.subjects[i] = *updatedSubject
			return nil
		}
	}
	return errors.New("subject not found")
}

func (r *SubjectRepository) Delete(id string) error {
	for i, subject := range r.subjects {
		if subject.ID == id {
			r.subjects = append(r.subjects[:i], r.subjects[i+1:]...)
			return nil
		}
	}
	return errors.New("subject not found")
}
