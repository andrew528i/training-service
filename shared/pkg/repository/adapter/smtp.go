package adapter

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/smtp"

	"github.com/rs/zerolog"

	sharedDomain "aft/shared/pkg/domain"
)

func NewSmtpAdapter(settingsStorage sharedDomain.SettingsStorage) sharedDomain.SmtpAdapter {
	return &smtpAdapter{
		settingsStorage: settingsStorage,
	}
}

type smtpAdapter struct {
	settingsStorage sharedDomain.SettingsStorage
}

func (s *smtpAdapter) SendMessage(ctx context.Context, to string, subject string, message string) error {
	var smtpSettings sharedDomain.SmtpSettings
	if err := s.settingsStorage.Settings(ctx, sharedDomain.SettingCategorySmtp, &smtpSettings); err != nil {
		return fmt.Errorf("%w: %w", sharedDomain.ErrSmtpSendMessage, err)
	}

	from := smtpSettings.Username
	if smtpSettings.From != "" {
		from = smtpSettings.From
	}

	data := []byte("From: " + from + "\n" +
		"To: " + to + "\n" +
		"MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n" +
		"Subject: " + subject + "\n\n" +
		"<html><body>" + message + "</body></html>\n\n",
	)

	conn, err := smtp.Dial(smtpSettings.Address())
	if err != nil {
		return fmt.Errorf("%w: %w", sharedDomain.ErrSmtpSendMessage, err)
	}
	defer conn.Close()

	zerolog.Ctx(ctx).Debug().
		Str("host", smtpSettings.Hostname).
		Int("port", smtpSettings.Port).
		Msg("smtp connected")

	if smtpSettings.Ssl {
		if err = conn.StartTLS(&tls.Config{InsecureSkipVerify: true}); err != nil {
			return fmt.Errorf("%w: %w", sharedDomain.ErrSmtpSendMessage, err)
		}
	}

	if err = conn.Auth(smtp.PlainAuth(
		"",
		smtpSettings.Username,
		smtpSettings.Password,
		smtpSettings.Hostname,
	)); err != nil {
		return fmt.Errorf("%w: %w", sharedDomain.ErrSmtpSendMessage, err)
	}

	if err = conn.Mail(from); err != nil {
		return fmt.Errorf("%w: %w", sharedDomain.ErrSmtpSendMessage, err)
	}

	if err = conn.Rcpt(to); err != nil {
		return fmt.Errorf("%w: %w", sharedDomain.ErrSmtpSendMessage, err)
	}

	w, err := conn.Data()
	if err != nil {
		return fmt.Errorf("%w: %w", sharedDomain.ErrSmtpSendMessage, err)
	}

	_, err = w.Write(data)
	if err != nil {
		return fmt.Errorf("%w: %w", sharedDomain.ErrSmtpSendMessage, err)
	}

	if err = w.Close(); err != nil {
		return fmt.Errorf("%w: %w", sharedDomain.ErrSmtpSendMessage, err)
	}

	if err = conn.Quit(); err != nil {
		return fmt.Errorf("%w: %w", sharedDomain.ErrSmtpSendMessage, err)
	}

	zerolog.Ctx(ctx).Info().
		Str("from", from).
		Str("to", to).
		Str("subject", subject).
		Msg("smtp message sent")

	return nil
}
