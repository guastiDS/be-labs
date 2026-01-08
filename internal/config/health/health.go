package health

import (
	"context"
	"net/http"
	"time"

	"github.com/carlmjohnson/versioninfo"
	fresh "github.com/hellofresh/health-go/v5"
	healthPostgres "github.com/hellofresh/health-go/v5/checks/postgres"
	healthRedis "github.com/hellofresh/health-go/v5/checks/redis"
	"github.com/tupi-fintech/yby-go-pkg/cache/v2"
	"github.com/tupi-fintech/yby-go-pkg/database"
	"github.com/tupi-fintech/yby-go-scaffold/internal/vault"
)

const (
	// HealthCheckTimeout is the default timeout for the health check
	HealthCheckTimeout = time.Second * 5
)

type HealthCheck struct {
	fresh.Check
}

// @Summary Health
// @Description Health check
// @Tags Health
// @Produce json
// @Success 200 {object} HealthCheck "OK"
// @Router /health [get]
func Init(_ context.Context, dbConfig *database.Config, cacheConfig *cache.Config) (http.Handler, error) {
	h, err := fresh.New(fresh.WithComponent(fresh.Component{
		Name:    vault.Secrets.APIName,
		Version: versioninfo.Revision,
	}), fresh.WithSystemInfo())
	if err != nil {
		return nil, err
	}

	if dbConfig.Engine == "postgres" {
		err := h.Register(fresh.Config{
			Name:      "postgres",
			Timeout:   HealthCheckTimeout,
			SkipOnErr: true,
			Check: healthPostgres.New(healthPostgres.Config{
				DSN: dbConfig.DSN,
			}),
		})
		if err != nil {
			return nil, err
		}
	}

	// Add Redis cache health check
	if cacheConfig != nil && cacheConfig.Engine == "redis" {
		err := h.Register(fresh.Config{
			Name:      "redis",
			Timeout:   HealthCheckTimeout,
			SkipOnErr: true,
			Check: healthRedis.New(healthRedis.Config{
				DSN: cacheConfig.DSN,
			}),
		})
		if err != nil {
			return nil, err
		}
	}

	return h.Handler(), nil
}
