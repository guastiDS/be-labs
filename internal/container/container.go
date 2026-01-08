package container

import (
	"context"
	"net/http"
	"sync"

	"github.com/tupi-fintech/yby-go-pkg/authentication"
	"github.com/tupi-fintech/yby-go-pkg/authorization"
	"github.com/tupi-fintech/yby-go-pkg/authz"
	"github.com/tupi-fintech/yby-go-pkg/cache/v2"
	cacheAPI "github.com/tupi-fintech/yby-go-pkg/cache/v2/api"
	"github.com/tupi-fintech/yby-go-pkg/crud"
	"github.com/tupi-fintech/yby-go-pkg/idp"

	"github.com/tupi-fintech/yby-go-pkg/database"
	"github.com/tupi-fintech/yby-go-pkg/log"
	"github.com/tupi-fintech/yby-go-scaffold/embeds"
	"github.com/tupi-fintech/yby-go-scaffold/internal/config/health"
	"github.com/tupi-fintech/yby-go-scaffold/internal/config/swagger"
	"github.com/tupi-fintech/yby-go-scaffold/internal/vault"
	"github.com/tupi-fintech/yby-go-scaffold/pkg/domains/settings"
)

// Components are a like service, but it doesn't include business case
// Or domains, but likely used by multiple domains
type components struct {
	Database      *database.Connections
	Health        http.Handler
	Logger        log.Logger
	Swagger       http.Handler
	Authorization authorization.Authorization
	Cache         cache.CacheI
	AuthZ         authz.AuthZI

	// SubscriberFoo broker.Subscriber
	// Tracer   telemetry.Tracer
}

// Services hold the business case, and make the bridge between
// Controllers and Domains
type Services struct {
	Cache    cacheAPI.ServiceI
	Settings settings.ServiceI
}

type Dependency struct {
	Components components
	Services   Services
}

func New(ctx context.Context) (context.Context, *Dependency, error) {
	cmp, err := setupComponents(ctx)
	if err != nil {
		return nil, nil, err
	}

	settingsRepository, err := crud.NewRepository(cmp.Database.GORM, crud.OnlyCreate, false, settings.Parameter{})
	if err != nil {
		return nil, nil, err
	}

	// Configure cache for the settings repository using the default TTL
	settingsRepository.WithCache(cmp.Cache, vault.Secrets.CacheDefaultTTL.ToDuration())

	settingsService, err := settings.NewService(settingsRepository)
	if err != nil {
		return nil, nil, err
	}

	cacheService, err := cacheAPI.NewService(cmp.Cache)
	if err != nil {
		return nil, nil, err
	}

	srv := Services{
		Cache:    cacheService,
		Settings: settingsService,
	}

	dep := Dependency{
		Components: *cmp,
		Services:   srv,
	}

	return ctx, &dep, err
}

func setupComponents(ctx context.Context) (*components, error) {
	wg := sync.WaitGroup{}

	wg.Add(1)

	var atz authz.AuthZI

	go func() {
		if !vault.Secrets.SkipAuthZ {
			var err error

			atz, err = loadAuthz(ctx)
			if err != nil {
				log.With(ctx, log.Err(err)).Fatal("failed to load authz")
			}
		}

		wg.Done()
	}()

	dbConfig := database.Config{
		Engine:            vault.Secrets.DBEngine,
		DSN:               vault.Secrets.DBDSN,
		MaxOpenConn:       vault.Secrets.DBMaxOpenConn,
		MaxIdleTime:       vault.Secrets.DBMaxIdleTime.ToDuration(),
		ConnectionTimeout: vault.Secrets.DBConnectionTimeout.ToDuration(),
		// You can define gorm config here if needed
		GORMConfig: nil,
	}

	dbInstance, err := database.Init(ctx, dbConfig)
	if err != nil {
		return nil, err
	}

	cacheConfig := cache.Config{
		Engine:    vault.Secrets.CacheEngine,
		DSN:       vault.Secrets.CacheDSN,
		NoTLS:     vault.Secrets.CacheNoTLS,
		Namespace: vault.Secrets.CacheNamespace,
	}

	cacheInstance, err := cache.New(ctx, cacheConfig)
	if err != nil {
		return nil, err
	}

	var authorizationInstance authorization.Authorization

	if !vault.Secrets.SkipAuth {
		idpConfig := idp.Config{
			ClientID:     vault.Secrets.IDPClientID,
			ClientSecret: vault.Secrets.IDPClientSecret,
			BaseURL:      vault.Secrets.IDPBaseURL,
			Realm:        vault.Secrets.IDPRealm,
			RedirectURI:  vault.Secrets.IDPRedirectURI,
			Provider:     vault.Secrets.IDPProvider,
		}

		idpInstance, err := idp.New(ctx, idpConfig)
		if err != nil {
			return nil, err
		}

		authorizationInstance = authorization.New(ctx, cacheInstance, idpInstance)
	}

	healthInstance, err := health.Init(ctx, &dbConfig, &cacheConfig)
	if err != nil {
		return nil, err
	}

	swaggerInstance, err := swagger.Init(ctx)
	if err != nil {
		return nil, err
	}

	if !vault.Secrets.SkipAuth {
		err = authentication.New(ctx)
		if err != nil {
			return nil, err
		}
	}

	wg.Wait()

	return &components{
		Database:      dbInstance,
		Health:        healthInstance,
		Swagger:       swaggerInstance,
		Authorization: authorizationInstance,
		Cache:         cacheInstance,
		AuthZ:         atz,
		// SubscriberFoo: brokerInstance,
		// Tracer:   tracer,
		// include components initialized bellow here
	}, nil
}

func loadAuthz(ctx context.Context) (authz.AuthZI, error) {
	authZYamlContent, err := embeds.ReadFile("authz.yaml")
	if err != nil {
		return nil, err
	}

	authZConfig := authz.Config{
		AppName:          vault.Secrets.APIName,
		AuthZYamlContent: authZYamlContent,
	}

	atz, err := authz.New(ctx, authZConfig)
	if err != nil {
		return nil, err
	}

	return atz, nil
}
