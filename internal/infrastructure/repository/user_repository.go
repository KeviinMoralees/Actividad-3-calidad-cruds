package repository

import (
	"crud-usuarios/internal/domain/entities"
	"errors"
	"time"
)

type UserRepository struct {
	users []entities.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users: []entities.User{
			{
				ID:        "2d7xsA0x3cf4asD23",
				Name:      "Juan Pérez",
				Email:     "juan@example.com",
				CreatedAt: time.Now().Add(-24 * time.Hour),
			},
			{
				ID:        "2d7xsAMkocf4as908",
				Name:      "María García",
				Email:     "maria@example.com",
				CreatedAt: time.Now().Add(-12 * time.Hour),
			},
			{
				ID:        "2d7xsAMkK8H4asD11",
				Name:      "Carlos López",
				Email:     "carlos@example.com",
				CreatedAt: time.Now().Add(-6 * time.Hour),
			},
		},
	}
}

func (r *UserRepository) GetAll() ([]entities.User, error) {
	return r.users, nil
}

func (r *UserRepository) GetByID(id string) (*entities.User, error) {
	for _, user := range r.users {
		if user.ID == id {
			return &user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (r *UserRepository) Create(user *entities.User) error {
	r.users = append(r.users, *user)
	return nil
}

func (r *UserRepository) Update(updatedUser *entities.User) error {
	for i, user := range r.users {
		if user.ID == updatedUser.ID {
			r.users[i] = *updatedUser
			return nil
		}
	}
	return errors.New("user not found")
}

func (r *UserRepository) Delete(id string) error {
	for i, user := range r.users {
		if user.ID == id {
			r.users = append(r.users[:i], r.users[i+1:]...)
			return nil
		}
	}
	return errors.New("user not found")
}
