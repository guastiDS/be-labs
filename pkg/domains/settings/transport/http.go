package transport

import (
	stdHTTP "net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-kit/kit/transport/http"
	"github.com/tupi-fintech/yby-go-pkg/crud"
	"github.com/tupi-fintech/yby-go-pkg/errs"
	httpUtils "github.com/tupi-fintech/yby-go-pkg/http"
	"github.com/tupi-fintech/yby-go-scaffold/pkg/domains/settings"
)

func NewHTTPHandler(svc settings.ServiceI) stdHTTP.Handler {
	options := []http.ServerOption{
		http.ServerErrorEncoder(errs.ErrorHandler),
	}

	create := http.NewServer(
		settings.Create(svc),
		httpUtils.Decode[settings.ParameterData](nil, nil),
		httpUtils.EncodeJSONResponse,
		options...,
	)

	get := http.NewServer(
		settings.Get(svc),
		httpUtils.DecodePathID(),
		httpUtils.EncodeJSONResponse,
		options...,
	)

	update := http.NewServer(
		settings.Update(svc),
		httpUtils.Decode[settings.Parameter]([]string{"id"}, nil),
		httpUtils.EncodeJSONResponse,
		options...,
	)

	delete := http.NewServer(
		settings.Delete(svc),
		httpUtils.DecodePathID(),
		httpUtils.EncodeJSONResponse,
		options...,
	)

	list := http.NewServer(
		settings.List(svc),
		// example allowing filter:
		// httpUtils.Decode[crud.Query](nil, []string{"key", "key_lk"}),
		httpUtils.Decode[crud.Query](nil, nil),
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
