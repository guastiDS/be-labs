package api

import (
	"context"
	"net/http"

	coreMiddleware "github.com/tupi-fintech/yby-go-pkg/http/server/middleware"
	"github.com/tupi-fintech/yby-go-pkg/log"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	cacheTransport "github.com/tupi-fintech/yby-go-pkg/cache/v2/api/transport"
	"github.com/tupi-fintech/yby-go-scaffold/internal/container"
	"github.com/tupi-fintech/yby-go-scaffold/internal/vault"
	settingsTransport "github.com/tupi-fintech/yby-go-scaffold/pkg/domains/settings/transport"
)

var r *chi.Mux

func GetRouter() *chi.Mux {
	return r
}

func Handler(ctx context.Context, dep *container.Dependency, withDefaultMiddlewares bool) http.Handler {
	r = chi.NewMux()

	setMiddlewarers(ctx, withDefaultMiddlewares, r)

	// Private endpoints used only by internal services applications
	r.Route("/private", func(r chi.Router) {
		// private routes but without auth
		r.Handle("/health", dep.Components.Health)
		r.Handle("/metrics", promhttp.Handler())
		r.Mount("/swagger", dep.Components.Swagger)

		r.Route("/api", func(r chi.Router) {
			// SuperAdmin routes - only accessible with IsSuperAdmin middleware
			r.Group(func(r chi.Router) {
				r.Route("/admin", func(r chi.Router) {
					if !vault.Secrets.SkipSuperAdmin {
						r.Use(coreMiddleware.IsSuperAdmin())
					}

					r.Mount("/settings", settingsTransport.NewHTTPHandler(dep.Services.Settings))
					r.Mount("/cache", cacheTransport.NewHTTPHandler(dep.Services.Cache))
				})
			})

			// AuthZ routes for other endpoints (if needed in the future)
			if !vault.Secrets.SkipAuthZ {
				// Add here other routes that only need AuthZ (not SuperAdmin)
				// r.Mount("/other-domain", otherTransport.NewHTTPHandler(dep.Services.Other))
				r.Group(func(r chi.Router) {
					r.Use(coreMiddleware.AuthZ(dep.Components.AuthZ))
				})
			}
		})
	})

	// Public endpoints used by external applications
	r.Route("/public", func(r chi.Router) {
		r.Route("/api", func(r chi.Router) {
			r.Get("/", func(w http.ResponseWriter, r *http.Request) {
				if _, err := w.Write([]byte("You are in the public API!")); err != nil {
					// Optionally log the error or handle it as needed
					log.With(ctx, log.Err(err)).Error("failed to write response")
				}
			})

			r.Group(func(r chi.Router) {
				if !vault.Secrets.SkipAuth {
					r.Use(coreMiddleware.Authenticator())
					r.Use(coreMiddleware.Authorizer(dep.Components.Authorization))
				}
				// Add here public routes that need authentication/authorization
			})
		})
	})

	return r
}

func setMiddlewarers(ctx context.Context, withDefaultMiddlewares bool, r *chi.Mux) {
	if withDefaultMiddlewares {
		// r.Use(dep.Components.Tracer.Middleware)                                    // must be first
		r.Use(coreMiddleware.RequestID)                                               // must be second
		r.Use(coreMiddleware.Logger(log.With(ctx, log.Any("handler", "logger"))))     // must be third
		r.Use(coreMiddleware.Recoverer(log.With(ctx, log.Any("handler", "recover")))) // must be forty
	}

	r.Use(coreMiddleware.CORS(ctx, vault.Secrets.APICorsAllowOrigin))
	r.Use(coreMiddleware.OrganizationID)
}
