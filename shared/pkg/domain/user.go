package domain

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/google/uuid"
)

type CacheKey = [sha256.Size]byte

type Authenticator = string

const (
	AuthenticatorUser   Authenticator = "user"
	AuthenticatorClient               = "client"
)

type UserStorage interface {
	CreateUser(ctx context.Context, user *User) error
	Users(ctx context.Context, req *GetUsersRequest) ([]*User, error)
	CountUsers(ctx context.Context, req *GetUsersRequest) (int, error)
	UpdateUser(ctx context.Context, user *User) error
}

type UserService interface {
	CreateInitialUser(ctx context.Context) error
	AuthenticateUser(ctx context.Context, authenticator UserAuthenticatorService) (*User, error)
	IssueUserToken(ctx context.Context, user *User, lifetime time.Duration) (string, error)
	VerifyUserToken(ctx context.Context, token string) (*UserSession, error)
}

type UserSession struct {
	User            *User
	UserCredentials *UserCredentials
	Token           string
	RefreshToken    string
}

type UserAppService interface {
	SignInUser(ctx context.Context, login string, password string) (*UserSession, error)
	RefreshUserToken(ctx context.Context, refreshToken string) (*UserSession, error)
	Users(ctx context.Context, req *GetUsersRequest) ([]*UserSession, error)
	UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UserSession, error)
	CreateUser(ctx context.Context, req *CreateUserRequest) (*UserSession, error)
	SearchLdapUsers(ctx context.Context, req *LdapSearchRequest) ([]*LdapUser, error)
	GetUserSession(ctx context.Context, token string) (*UserSession, error)

	ResetUserPassword(ctx context.Context, email string) error
	ConfirmUserPassword(ctx context.Context, req *ConfirmUserPasswordRequest) error
}

type ConfirmUserPasswordRequest struct {
	Password     string
	OneTimeToken string
}

type GetUsersRequest struct {
	Ids           []uuid.UUID
	Authenticator string
	Limit         int
	Offset        int
}

func (s *GetUsersRequest) Validate() {
	if s.Limit == 0 {
		s.Limit = 25
	}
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

type UpdateUserRequest struct {
	UserId   uuid.UUID
	Active   *bool
	Username *string
	LdapDn   *string
	Email    *string
	Password *string
}

type CreateUserRequest struct {
	Username string
	Password string
	Email    string
	LdapDn   *string
}

type User struct {
	Id            uuid.UUID
	Authenticator string
	Active        bool
	CreatedAt     time.Time
}

func (s *User) Validate() error {
	if s.Id == uuid.Nil {
		s.Id = uuid.New()
	}
	if !slices.Contains([]string{AuthenticatorUser, AuthenticatorClient}, s.Authenticator) {
		return fmt.Errorf("%w: invalid authenticator %s", ErrUserValidation, s.Authenticator)
	}
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now()
	}
	return nil
}

func GetUserSession(ctx context.Context) (*UserSession, error) {
	userSession := ctx.Value("user_session")
	if userSession == nil {
		return nil, ErrUserUnauthorized
	}

	result, ok := userSession.(*UserSession)
	if !ok {
		return nil, fmt.Errorf("%w: convert to *UserSession: %v", ErrUserUnauthorized, userSession)
	}

	return result, nil
}
