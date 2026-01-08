package settings

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"github.com/tupi-fintech/yby-go-pkg/crud"
	httpUtils "github.com/tupi-fintech/yby-go-pkg/http"
	"github.com/tupi-fintech/yby-go-pkg/id"
	"github.com/tupi-fintech/yby-go-scaffold/pkg/shared/errors"
)

// @Summary Create a settings
// @Description Create a settings
// @Tags settings
// @Accept json
// @Produce json
// @Param payload body ParameterData true "Parameter"
// @Success 200 {object} Parameter
// @Error 400
// @Router /private/api/settings [post]
func Create(svc ServiceI) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(httpUtils.RequestData[ParameterData])
		if !ok {
			return nil, errors.ErrDecodeBody
		}

		model := req.Model.ToModel()

		return model, svc.Create(ctx, model)
	}
}

// @Summary Get a settings
// @Description Get a settings
// @Tags settings
// @Produce json
// @Param id path string true "Parameter ID"
// @Success 200 {object} Parameter
// @Error 400
// @Router /private/api/settings/{id} [get]
func Get(svc ServiceI) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(string)
		if !ok {
			return nil, errors.ErrDecodeBody
		}

		ID, err := id.FromString(req)
		if err != nil {
			return nil, err
		}

		return svc.Get(ctx, ID)
	}
}

// @Summary Update a settings
// @Description Update a settings
// @Tags settings
// @Accept json
// @Produce json
// @Param id path string true "Parameter ID"
// @Param payload body Parameter true "Parameter"
// @Success 200
// @Error 400
// @Router /private/api/settings/{id} [put]
func Update(svc ServiceI) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(httpUtils.RequestData[Parameter])
		if !ok {
			return nil, errors.ErrDecodeBody
		}

		if req.Path == nil || req.Path["id"] == "" {
			return nil, errors.ErrMissingPathParameter("id")
		}

		modelID, err := id.FromString(req.Path["id"])
		if err != nil {
			return nil, err
		}

		model := req.Model.ToModel()

		model.ID = modelID

		return model, svc.Update(ctx, model)
	}
}

// @Summary Delete a settings
// @Description Delete a settings
// @Tags settings
// @Produce json
// @Param id path string true "Parameter ID"
// @Success 200
// @Error 400
// @Router /private/api/settings/{id} [delete]
func Delete(svc ServiceI) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(string)
		if !ok {
			return nil, errors.ErrDecodeBody
		}

		ID, err := id.FromString(req)
		if err != nil {
			return nil, err
		}

		return nil, svc.Delete(ctx, ID)
	}
}

// @Summary List settings
// @Description List settings
// @Tags settings
// @Produce json
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 204 {object} Parameter
// @Error 400
// @Router /private/api/settings [get]
func List(svc ServiceI) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(httpUtils.RequestData[crud.Query])
		if !ok {
			return nil, errors.ErrDecodeBody
		}

		res, err := svc.List(ctx, req.Model)
		if err != nil {
			return nil, err
		}

		return crud.NewResponse(res, req.Model), nil
	}
}
