package main

import (
	"context"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	chiadapter "github.com/awslabs/aws-lambda-go-api-proxy/chi"
	"github.com/carlmjohnson/versioninfo"
	"github.com/tupi-fintech/yby-go-pkg/http/apigw"
	"github.com/tupi-fintech/yby-go-pkg/log"
	"github.com/tupi-fintech/yby-go-pkg/types"
	"github.com/tupi-fintech/yby-go-scaffold/internal/api"
	"github.com/tupi-fintech/yby-go-scaffold/internal/container"
	"github.com/tupi-fintech/yby-go-scaffold/internal/vault"
)

func main() {
	ctx := context.Background()
	ctx = context.WithValue(ctx, types.ContextKey(types.Version), versioninfo.Revision)
	ctx = context.WithValue(ctx, types.ContextKey(types.StartedAt), time.Now())

	log.Start(ctx, log.ZapConfig{Version: versioninfo.Revision})

	log.With(ctx, log.Any("version", versioninfo.Revision)).Info("Starting lambda")

	if err := vault.LoadSecrets(ctx); err != nil {
		log.With(ctx, log.Err(err)).Fatal("failed to load secrets")
	}

	ctx, dep, err := container.New(ctx)
	if err != nil {
		log.With(ctx, log.Err(err)).Fatal("new container failed")
	}

	log.With(ctx).Info("Dependencies initialized successfully")

	api.Handler(ctx, dep, false)

	apiGatewayType, err := apigw.GetAPIGatewayType(ctx, vault.Secrets.APIGatewayType)
	if err != nil {
		log.With(ctx, log.Err(err)).Fatal("failed to get API Gateway type")
	}

	var handler any

	if apiGatewayType == apigw.APIGatewayTypeREST {
		chiRouter := apigw.RouterWithBasePathForREST(vault.Secrets.APIName, api.GetRouter())
		adapterREST := chiadapter.New(chiRouter)
		handler = apigw.NewHandlerToREST(adapterREST)
	} else {
		adapterHTTP := chiadapter.NewV2(api.GetRouter())
		handler = apigw.NewHandlerToHTTP(adapterHTTP)
	}

	lambda.Start(handler)
}
