package vault

import (
	"github.com/tupi-fintech/yby-go-pkg/secrets"
)

type SecretStcr struct {
	// API settings
	Environment         string           `json:"ENVIRONMENT" env:"ENVIRONMENT"` // Environment of the service (e.g., development, staging, production)
	APIName             string           `json:"API_NAME" env:"API_NAME"`       // Name of the API, used for logging and identification
	APIAddr             string           `json:"API_HOST_PORT" env:"API_HOST_PORT"`
	APIGatewayType      string           `json:"API_GATEWAY_TYPE" env:"API_GATEWAY_TYPE"`
	APIGracefulDuration secrets.Duration `json:"API_GRACEFUL_WAIT_TIME" env:"API_GRACEFUL_WAIT_TIME"`
	APICorsAllowOrigin  string           `json:"API_CORS_ALLOW_ORIGIN" env:"API_CORS_ALLOW_ORIGIN,default=*"` // CORS allowed origin for the API

	// Authentication settings
	SkipAuth       bool `json:"SKIP_AUTH" env:"SKIP_AUTH"`               // Skip authentication for the service, useful for local development
	SkipAuthZ      bool `json:"SKIP_AUTHZ" env:"SKIP_AUTHZ"`             // Skip authorization between internal services, useful for local development
	SkipSuperAdmin bool `json:"SKIP_SUPER_ADMIN" env:"SKIP_SUPER_ADMIN"` // Skip super admin check, useful for local development

	// DB connection settings
	DBDSN               string           `json:"DB_DSN" env:"DB_DSN,default=database.db"` // Database connection string
	DBEngine            string           `json:"DB_ENGINE" env:"DB_ENGINE,default=sqlite"`
	DBMaxOpenConn       int              `json:"DB_MAX_OPEN" env:"DB_MAX_OPEN,default=10"`
	DBMaxIdleTime       secrets.Duration `json:"DB_MAX_IDLE_DURATION" env:"DB_MAX_IDLE_DURATION,default=3m"`
	DBConnectionTimeout secrets.Duration `json:"DB_CONNECTION_TIMEOUT" env:"DB_CONNECTION_TIMEOUT,default=5s"`

	// Swagger settings
	SwaggerHost   string `json:"SWAGGER_HOST" env:"SWAGGER_HOST,default=localhost:8080"` // Host for Swagger documentation
	SwaggerURL    string `json:"SWAGGER_URL" env:"SWAGGER_URL,default=docs/doc.json"`    // URL for Swagger documentation
	SwaggerScheme string `json:"SWAGGER_SCHEME" env:"SWAGGER_SCHEME,default=http"`       // Scheme for Swagger documentation

	// Cache settings
	CacheEngine     string           `json:"CACHE_ENGINE" env:"CACHE_ENGINE,default=memory"`       // Cache engine type (e.g., memory, redis)
	CacheDSN        string           `json:"CACHE_DSN" env:"CACHE_DSN"`                            // Cache connection string or configuration
	CacheNoTLS      bool             `json:"CACHE_NO_TLS" env:"CACHE_NO_TLS"`                      // Disable TLS for cache connection
	CacheNamespace  string           `json:"CACHE_NAMESPACE" env:"CACHE_NAMESPACE"`                // Cache namespace
	CacheDefaultTTL secrets.Duration `json:"CACHE_DEFAULT_TTL" env:"CACHE_DEFAULT_TTL,default=5m"` // Default TTL for cache entries

	// IDP settings
	IDPClientID                  string           `json:"IDP_CLIENT_ID" env:"IDP_CLIENT_ID"`                                   // Client ID for IDP
	IDPClientSecret              string           `json:"IDP_CLIENT_SECRET" env:"IDP_CLIENT_SECRET"`                           // Client secret for IDP
	IDPBaseURL                   string           `json:"IDP_BASE_URL" env:"IDP_BASE_URL"`                                     // Base URL for IDP
	IDPRealm                     string           `json:"IDP_REALM" env:"IDP_REALM"`                                           // Realm for IDP
	IDPRedirectURI               string           `json:"IDP_REDIRECT_URI" env:"IDP_REDIRECT_URI"`                             // Redirect URI for IDP
	IDPProvider                  string           `json:"IDP_PROVIDER" env:"IDP_PROVIDER"`                                     // Provider for IDP
	IDPAdminToken                string           `json:"IDP_ADMIN_TOKEN" env:"IDP_ADMIN_TOKEN,default="`                      // Admin token for IDP
	IDPTimeout                   secrets.Duration `json:"IDP_HTTP_CLIENT_TIMEOUT" env:"IDP_HTTP_CLIENT_TIMEOUT,default=10s"`   // Timeout for IDP HTTP client
	IDPDefaultOrganizationDomain string           `json:"DEFAULT_ORG_DOMAIN" env:"IDP_DEFAULT_ORG_DOMAIN,default=example.com"` // Default organization domain for IDP

	// Health check settings
	HealthAddr string `json:"HEALTH_ADDR" env:"HEALTH_ADDR"` // Address for health checks
	HealthPath string `json:"HEALTH_PATH" env:"HEALTH_PATH"` // Path for health checks

	// Broker settings
	Broker BrokerSettings `json:"Broker"`
}

type BrokerSettings struct {
	BrokerDestinyAWSAccountID string `json:"BROKER_DESTINY_AWS_ACCOUNT_ID" env:"BROKER_DESTINY_AWS_ACCOUNT_ID"` // AWS account ID for the broker's destination
	AWSRegion                 string `json:"BROKER_AWS_REGION" env:"BROKER_AWS_REGION"`                         // AWS region for SNS and SQS
	URLSNS                    string `json:"BROKER_URL_SNS" env:"BROKER_URL_SNS"`                               // URL for the SNS broker
	URLSQS                    string `json:"BROKER_URL_SQS" env:"BROKER_URL_SQS"`                               // URL for the SQS broker
}
