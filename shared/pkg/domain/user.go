package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	Id        uuid.UUID
	Provider  string
	Active    bool
	CreatedAt time.Time
}

func (s *User) Authenticate(userId uuid.UUID, provider string, credentials) bool {

}
