package gateway

import "crud-usuarios/internal/domain/entities"

type UserGateway interface {
	GetAll() ([]entities.User, error)
	GetByID(id string) (*entities.User, error)
	Create(user *entities.User) error
	Update(user *entities.User) error
	Delete(id string) error
}
