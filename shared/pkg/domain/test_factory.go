package domain

import (
	"time"

	"github.com/brianvoe/gofakeit"
	"github.com/google/uuid"
)

type Factory struct{}

func (s *Factory) License() *License {
	now := time.Now()
	return &License{
		Id:          uuid.New(),
		Capacity:    1000 * gofakeit.Number(1, 10),
		GracePeriod: time.Hour * 24 * time.Duration(gofakeit.Number(1, 10)),
		Comment:     gofakeit.Sentence(10),
		Type:        gofakeit.Word(),
		Contract:    gofakeit.Word(),
		CreatedAt:   now,
		StartsAt:    now,
		ExpiresAt:   now.Add(time.Hour * 24 * time.Duration(gofakeit.Number(1, 10))),
		Modules:     nil, // TODO: add modules
	}
}

func (s *Factory) User() *User {
	return &User{
		Id:            uuid.New(),
		Authenticator: gofakeit.Word(),
		Active:        gofakeit.Bool(),
		CreatedAt:     time.Now(),
	}
}

func (s *Factory) UserCredentials(userId uuid.UUID) *UserCredentials {
	return &UserCredentials{
		Id:           uuid.New(),
		UserId:       userId,
		OneTimeToken: uuid.New(),
		LdapDn:       "",
		Username:     gofakeit.Username(),
		Email:        gofakeit.Email(),
	}
}
