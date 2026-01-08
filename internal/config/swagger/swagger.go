package swagger

import (
	"context"
	"net/http"

	"github.com/carlmjohnson/versioninfo"
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/tupi-fintech/yby-go-scaffold/cmd/api/docs"
	"github.com/tupi-fintech/yby-go-scaffold/internal/vault"
)

func Init(ctx context.Context) (http.Handler, error) {
	r := chi.NewRouter()

	docs.SwaggerInfo.Title = vault.Secrets.APIName
	docs.SwaggerInfo.Host = vault.Secrets.SwaggerHost
	docs.SwaggerInfo.Schemes = []string{vault.Secrets.SwaggerScheme}
	docs.SwaggerInfo.Version = versioninfo.Revision

	r.Get("/*", httpSwagger.Handler(
		httpSwagger.URL(vault.Secrets.SwaggerURL),
	))

	return r, nil
}
