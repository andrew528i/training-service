package adapter

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"
)

func newSettingsStorageMock(
	ssl bool,
	port int,
	username string,
	password string,
	from string,
) *settingsStorageMock {
	return &settingsStorageMock{
		ssl:      ssl,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

type settingsStorageMock struct {
	domain.SettingsStorage
	port     int
	ssl      bool
	username string
	password string
	from     string
}

func (s *settingsStorageMock) Settings(ctx context.Context, category domain.SettingsCategory, settings any) error {
	smtpSettingsJson, err := json.Marshal(&domain.SmtpSettings{
		Hostname: "localhost",
		Port:     s.port,
		Ssl:      s.ssl,
		Username: s.username,
		Password: s.password,
		From:     s.from,
	})
	if err != nil {
		return err
	}
	return json.Unmarshal(smtpSettingsJson, settings)
}

type SmtpAdapterSuite struct {
	shared.Suite[any]
	adapter domain.SmtpAdapter
}

func (s *SmtpAdapterSuite) SetupSuite() {
	s.MailhogEnabled = true
	s.Suite.SetupSuite()
}

func (s *SmtpAdapterSuite) SetupTest() {
	smtpSettings := newSettingsStorageMock(
		false,
		s.MailhogPort,
		gofakeit.Email(),
		gofakeit.Password(true, true, true, true, true, 16),
		gofakeit.Email(),
	)
	s.adapter = NewSmtpAdapter(smtpSettings)
}

func (s *SmtpAdapterSuite) TestSendMessage() {
	err := s.adapter.SendMessage(
		s.Ctx,
		gofakeit.Email(),
		gofakeit.Word(),
		gofakeit.Sentence(10),
	)
	s.Require().NoError(err)
}

func TestSmtpAdapterSuite(t *testing.T) {
	suite.Run(t, new(SmtpAdapterSuite))
}
