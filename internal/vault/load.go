package vault

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/tupi-fintech/yby-go-pkg/secrets"
)

var Secrets SecretStcr

var ErrInvalidSecretsManager = errors.New("invalid secrets manager")

func LoadSecrets(ctx context.Context) error {
	scrManager := secrets.SecretManagerE(os.Getenv("SECRETS_MANAGER"))
	if !scrManager.IsValid() {
		return fmt.Errorf("%w: %s", ErrInvalidSecretsManager, scrManager)
	}

	cfg := secrets.Config{
		Manager:   scrManager,
		SecretID:  os.Getenv("SECRETS_ID"),
		AWSRegion: os.Getenv("SECRETS_AWS_REGION"),
	}

	scrs, err := secrets.Get[SecretStcr](ctx, cfg)
	if err != nil {
		return fmt.Errorf("failed to get secrets due: %w", err)
	}

	Secrets = scrs

	return nil
}
