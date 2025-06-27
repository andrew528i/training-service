package domain

import "context"

type SmtpAdapter interface {
	SendMessage(ctx context.Context, to string, subject string, message string) error
}
