/**
 * @description Generates a Go transport/http template for a given package name.
 * @param {string} packageName nome do pacote, ex: settings
 * @param {string} projectModule ex: github.com/tupi-fintech/yby-go-scaffold
 * @returns {string}
 */
export const genTransportHTTPTemplate = (
    packageName, 
    projectModule = "github.com/tupi-fintech/yby-go-scaffold"
) => {
    if (!packageName || typeof packageName !== "string") {
        throw new Error("Invalid package name");
    }

    const sanitizedPackageName = packageName.replace(/[^a-zA-Z0-9_]/g, "_");
    const PascalCasePackageName = sanitizedPackageName.split("_").map((word, index) => {
        return word.charAt(0).toUpperCase() + word.slice(1);
    }).join("");
    
    return `
package transport

import (
	stdHTTP "net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-kit/kit/transport/http"
	"github.com/tupi-fintech/yby-go-pkg/crud"
	"github.com/tupi-fintech/yby-go-pkg/errs"
	httpUtils "github.com/tupi-fintech/yby-go-pkg/http"
	"${projectModule}/pkg/domains/${sanitizedPackageName}"
)

func NewHTTPHandler(svc ${sanitizedPackageName}.ServiceI) stdHTTP.Handler {
	options := []http.ServerOption{
		http.ServerErrorEncoder(errs.ErrorHandler),
	}

	create := http.NewServer(
		${sanitizedPackageName}.Create(svc),
		httpUtils.DecodeRequest(${sanitizedPackageName}.${PascalCasePackageName}Data{}),
		httpUtils.EncodeJSONResponse,
		options...,
	)

	get := http.NewServer(
		${sanitizedPackageName}.Get(svc),
		httpUtils.DecodeRequestPathID(),
		httpUtils.EncodeJSONResponse,
		options...,
	)

	update := http.NewServer(
		${sanitizedPackageName}.Update(svc),
		httpUtils.DecodePathParamsAndBody[${sanitizedPackageName}.${PascalCasePackageName}Data](map[string]string{"id": "id"}),
		httpUtils.EncodeJSONResponse,
		options...,
	)

	delete := http.NewServer(
		${sanitizedPackageName}.Delete(svc),
		httpUtils.DecodeRequestPathID(),
		httpUtils.EncodeJSONResponse,
		options...,
	)

	list := http.NewServer(
		${sanitizedPackageName}.List(svc),
		httpUtils.DecodeRequest(crud.Query{}),
		httpUtils.EncodeJSONResponse,
		options...,
	)

	r := chi.NewRouter()

	r.Post("/", create.ServeHTTP)
	r.Get("/{id}", get.ServeHTTP)
	r.Put("/{id}", update.ServeHTTP)
	r.Delete("/{id}", delete.ServeHTTP)
	r.Get("/", list.ServeHTTP)

	return r
}
    `.trim();
}