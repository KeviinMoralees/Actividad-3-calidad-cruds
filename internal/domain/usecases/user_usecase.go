package usecases

import (
	"crud-usuarios/internal/domain/entities"
	"crud-usuarios/internal/domain/gateway"
)

type UserUseCase struct {
	userGateway gateway.UserGateway
}

func NewUserUseCase(userGateway gateway.UserGateway) *UserUseCase {
	return &UserUseCase{
		userGateway: userGateway,
	}
}

func (uc *UserUseCase) GetAll() ([]entities.User, error) {
	return uc.userGateway.GetAll()
}

func (uc *UserUseCase) GetByID(id string) (*entities.User, error) {
	return uc.userGateway.GetByID(id)
}

func (uc *UserUseCase) Create(user *entities.User) error {
	return uc.userGateway.Create(user)
}

func (uc *UserUseCase) Update(user *entities.User) error {
	return uc.userGateway.Update(user)
}

func (uc *UserUseCase) Delete(id string) error {
	return uc.userGateway.Delete(id)
}
