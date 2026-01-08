package settings

import (
	"context"

	"github.com/tupi-fintech/yby-go-pkg/crud"
	tupiID "github.com/tupi-fintech/yby-go-pkg/id"
)

type ServiceI interface {
	Create(context.Context, *Parameter) error
	Get(context.Context, tupiID.ID) (Parameter, error)
	Update(context.Context, *Parameter) error
	Delete(context.Context, tupiID.ID) error
	List(context.Context, crud.Query) ([]Parameter, error)
}

type Service struct {
	repository crud.RepositoryI
}

func NewService(repository crud.RepositoryI) (*Service, error) {
	return &Service{
		repository: repository,
	}, nil
}

func (s *Service) Create(ctx context.Context, param *Parameter) error {
	return s.repository.Create(ctx, &param)
}

func (s *Service) Get(ctx context.Context, id tupiID.ID) (Parameter, error) {
	var param Parameter
	return param, s.repository.Get(ctx, &param, id, false)
}

func (s *Service) Update(ctx context.Context, param *Parameter) error {
	return s.repository.Update(ctx, &param, param.ID)
}

func (s *Service) Delete(ctx context.Context, id tupiID.ID) error {
	return s.repository.Delete(ctx, &Parameter{}, id)
}

func (s *Service) List(ctx context.Context, params crud.Query) ([]Parameter, error) {
	var param []Parameter
	return param, s.repository.List(ctx, &param, params)
}
