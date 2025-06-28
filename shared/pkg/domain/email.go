package domain

import (
	"context"
)

type EmailService interface {
	SendPasswordResetMessage(ctx context.Context, credentials *UserCredentials) error
}
