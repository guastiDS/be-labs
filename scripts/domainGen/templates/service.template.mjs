/**
 * @description Generates a Go service template for a given package name.
 * @param {string} packageName nome do pacote, ex: settings
 * @returns {string}
 */
export const genServiceTemplate = (packageName) => {
    if (!packageName || typeof packageName !== "string") {
        throw new Error("Invalid package name");
    }

    const sanitizedPackageName = packageName.replace(/[^a-zA-Z0-9_]/g, "_");
    const PascalCasePackageName = sanitizedPackageName.split("_").map((word, index) => {
        return word.charAt(0).toUpperCase() + word.slice(1);
    }).join("");
    
    return `
package ${sanitizedPackageName}

import (
	"context"

	"github.com/tupi-fintech/yby-go-pkg/crud"
	tupiID "github.com/tupi-fintech/yby-go-pkg/id"
)

type ServiceI interface {
	Create(context.Context, *${PascalCasePackageName}) error
	Get(context.Context, tupiID.ID) (${PascalCasePackageName}, error)
	Update(context.Context, *${PascalCasePackageName}) error
	Delete(context.Context, tupiID.ID) error
	List(context.Context, crud.Query) ([]${PascalCasePackageName}, error)
}

type Service struct {
	repository crud.RepositoryI
}

func NewService(repository crud.RepositoryI) (*Service, error) {
	return &Service{
		repository: repository,
	}, nil
}

func (s *Service) Create(ctx context.Context, param *${PascalCasePackageName}) error {
	return s.repository.Create(ctx, &param)
}

func (s *Service) Get(ctx context.Context, id tupiID.ID) (${PascalCasePackageName}, error) {
	var param ${PascalCasePackageName}
	return param, s.repository.Get(ctx, &param, id, false)
}

func (s *Service) Update(ctx context.Context, param *${PascalCasePackageName}) error {
	return s.repository.Update(ctx, &param, param.BaseModel.ID)
}

func (s *Service) Delete(ctx context.Context, id tupiID.ID) error {
	return s.repository.Delete(ctx, &${PascalCasePackageName}{}, id)
}

func (s *Service) List(ctx context.Context, params crud.Query) ([]${PascalCasePackageName}, error) {
	var param []${PascalCasePackageName}
	return param, s.repository.List(ctx, &param, params)
}
    `.trim();
}