package main

import (
	"context"
	"time"

	"github.com/carlmjohnson/versioninfo"
	_ "github.com/golang/mock/gomock"
	apiServer "github.com/tupi-fintech/yby-go-pkg/http/server"
	"github.com/tupi-fintech/yby-go-pkg/log"
	"github.com/tupi-fintech/yby-go-pkg/types"
	"github.com/tupi-fintech/yby-go-scaffold/internal/api"
	"github.com/tupi-fintech/yby-go-scaffold/internal/container"
	"github.com/tupi-fintech/yby-go-scaffold/internal/vault"
	_ "go.uber.org/automaxprocs"
)

func main() {
	// root context of application
	ctx := context.Background()
	ctx = context.WithValue(ctx, types.ContextKey(types.Version), versioninfo.Revision)
	ctx = context.WithValue(ctx, types.ContextKey(types.StartedAt), time.Now())

	log.Start(ctx, log.ZapConfig{
		Version: versioninfo.Revision,
	})

	if err := vault.LoadSecrets(ctx); err != nil {
		log.With(ctx, log.Err(err)).Fatal("failed to load secrets")
	}

	ctx, dep, err := container.New(ctx)
	if err != nil {
		log.With(ctx, log.Err(err)).Fatal("container")
	}

	apiServer.Run(
		ctx,
		apiServer.Config{
			Addr:             vault.Secrets.APIAddr,
			GracefulDuration: vault.Secrets.APIGracefulDuration.ToDuration(),
		},
		api.Handler(ctx, dep, true),
	)
}
