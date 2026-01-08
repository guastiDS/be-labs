/**
 * @description Generates a Go endpoint template for a given package name.
 * @param {string} packageName nome do pacote, ex: settings
 * @param {string} projectModule ex: github.com/tupi-fintech/yby-go-scaffold
 * @param {boolean} isPublic
 * @returns {string}
 */
export const genEndpointTemplate = (
	packageName, 
	projectModule = "github.com/tupi-fintech/yby-go-scaffold", 
	isPublic = false
) => {
    if (!packageName || typeof packageName !== "string") {
        throw new Error("Invalid package name");
    }

    const scope = isPublic ? "public" : "private";
    const sanitizedPackageName = packageName.replace(/[^a-zA-Z0-9_]/g, "_");
    const PascalCasePackageName = sanitizedPackageName.split("_").map((word, index) => {
        return word.charAt(0).toUpperCase() + word.slice(1);
    }).join("");
    
    return `
package ${sanitizedPackageName}

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"github.com/tupi-fintech/yby-go-pkg/crud"
	"github.com/tupi-fintech/yby-go-pkg/http"
	"github.com/tupi-fintech/yby-go-pkg/id"
	"${projectModule}/pkg/shared/errors"
)

// @Summary Create a ${sanitizedPackageName}
// @Description Create a ${sanitizedPackageName}
// @Tags ${sanitizedPackageName}
// @Accept json
// @Produce json
// @Param payload body ${PascalCasePackageName}Data true "${PascalCasePackageName}"
// @Success 200 {object} ${PascalCasePackageName}
// @Error 400
// @Router /api/${scope}/${sanitizedPackageName} [post]
func Create(svc ServiceI) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(${PascalCasePackageName}Data)
		if !ok {
			return nil, errors.ErrDecodeBody
		}

		model := req.ToModel()

		return model, svc.Create(ctx, model)
	}
}

// @Summary Get a ${sanitizedPackageName}
// @Description Get a ${sanitizedPackageName}
// @Tags ${sanitizedPackageName}
// @Produce json
// @Param id path string true "${PascalCasePackageName} ID"
// @Success 200 {object} ${PascalCasePackageName}
// @Error 400
// @Router /api/${scope}/${sanitizedPackageName}/{id} [get]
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

// @Summary Update a ${sanitizedPackageName}
// @Description Update a ${sanitizedPackageName}
// @Tags ${sanitizedPackageName}
// @Accept json
// @Produce json
// @Param id path string true "${PascalCasePackageName} ID"
// @Param payload body ${PascalCasePackageName} true "${PascalCasePackageName}"
// @Success 200
// @Error 400
// @Router /api/${scope}/${sanitizedPackageName}/{id} [put]
func Update(svc ServiceI) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(http.DecodedParamsAndBody)
		if !ok {
			return nil, errors.ErrDecodeBody
		}

		data, ok := req.Model.(${PascalCasePackageName}Data)
		if !ok {
			return nil, errors.ErrDecodeBody
		}

		var err error

		uid, err := id.FromString(req.PathParams["id"])
		if err != nil {
			return nil, errors.ErrDecodeBody
		}

		model := data.ToModel()
		model.ID = uid

		err = svc.Update(ctx, model)
		if err != nil {
			return nil, err
		}
		return model, nil
	}
}

// @Summary Delete a ${sanitizedPackageName}
// @Description Delete a ${sanitizedPackageName}
// @Tags ${sanitizedPackageName}
// @Produce json
// @Param id path string true "${PascalCasePackageName} ID"
// @Success 200
// @Error 400
// @Router /api/${scope}/${sanitizedPackageName}/{id} [delete]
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

// @Summary List ${sanitizedPackageName}
// @Description List ${sanitizedPackageName}
// @Tags ${sanitizedPackageName}
// @Produce json
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 204 {object} ${PascalCasePackageName}
// @Error 400
// @Router /api/${scope}/${sanitizedPackageName} [get]
func List(svc ServiceI) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(crud.Query)
		if !ok {
			return nil, errors.ErrDecodeBody
		}

		return svc.List(ctx, req)
	}
}
    `.trim();
}