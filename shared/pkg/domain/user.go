package domain

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"time"

	"github.com/google/uuid"
)

type CacheKey = [sha256.Size]byte

type UserStorage interface {
	CreateUser(ctx context.Context, user *User) error
	GetUsers(ctx context.Context, req *GetUsersRequest) ([]*User, error)
}

type UserService interface {
	AuthenticateUser(ctx context.Context, authenticator UserAuthenticatorService) (*User, error)
	IssueUserToken(ctx context.Context, user *User, lifetime time.Duration) (string, error)
	VerifyUserToken(ctx context.Context, token string) (*User, error)
}

type GetUsersRequest struct {
	Ids           []uuid.UUID
	Authenticator string
}

func (s *GetUsersRequest) CacheKey() CacheKey {
	buf := make([]byte, 0)
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(s.Ids)))
	sort.Slice(s.Ids, func(i, j int) bool {
		return s.Ids[i].String() < s.Ids[j].String()
	})
	for _, id := range s.Ids {
		buf = append(buf, id[:]...)
	}
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(s.Authenticator)))
	buf = append(buf, s.Authenticator...)

	return sha256.Sum256(buf)
}

type User struct {
	Id            uuid.UUID
	Authenticator string
	Active        bool
	CreatedAt     time.Time
}
