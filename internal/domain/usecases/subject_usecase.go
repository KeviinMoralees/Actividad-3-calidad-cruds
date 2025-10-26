package usecases

import (
	"crud-usuarios/internal/domain/entities"
	"crud-usuarios/internal/domain/gateway"
)

type SubjectUseCase struct {
	subjectGateway gateway.SubjectGateway
}

func NewSubjectUseCase(subjectGateway gateway.SubjectGateway) *SubjectUseCase {
	return &SubjectUseCase{
		subjectGateway: subjectGateway,
	}
}

func (uc *SubjectUseCase) GetAll() ([]entities.Subject, error) {
	return uc.subjectGateway.GetAll()
}

func (uc *SubjectUseCase) GetByID(id string) (*entities.Subject, error) {
	return uc.subjectGateway.GetByID(id)
}

func (uc *SubjectUseCase) Create(subject *entities.Subject) error {
	return uc.subjectGateway.Create(subject)
}

func (uc *SubjectUseCase) Update(subject *entities.Subject) error {
	return uc.subjectGateway.Update(subject)
}

func (uc *SubjectUseCase) Delete(id string) error {
	return uc.subjectGateway.Delete(id)
}
