package gateway

import "crud-usuarios/internal/domain/entities"

type SubjectGateway interface {
	GetAll() ([]entities.Subject, error)
	GetByID(id string) (*entities.Subject, error)
	Create(subject *entities.Subject) error
	Update(subject *entities.Subject) error
	Delete(id string) error
}
