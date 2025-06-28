package domain

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"

	"github.com/google/uuid"
)

func NewUserCredentials(ctx context.Context, userId uuid.UUID, username string, password string) (*UserCredentials, error) {
	userCredentials := &UserCredentials{
		UserId:   userId,
		Username: username,
	}
	if err := userCredentials.SetPassword(ctx, password); err != nil {
		return nil, err
	}
	return userCredentials, nil
}

type UserCredentials struct {
	Id           uuid.UUID
	UserId       uuid.UUID
	OneTimeToken uuid.UUID
	LdapDn       string
	Username     string
	Email        string
	PasswordHash []byte
	PasswordSalt []byte
}

func (s *UserCredentials) Validate() error {
	if s.Id == uuid.Nil {
		s.Id = uuid.New()
	}

	if s.UserId == uuid.Nil {
		return fmt.Errorf("%w: user id required ", ErrUserCredentialsValidation)
	}

	if s.Username+s.Email == "" {
		return fmt.Errorf("%w: username or email is required ", ErrUserCredentialsValidation)
	}

	if s.OneTimeToken == uuid.Nil {
		s.OneTimeToken = uuid.New()
	}

	if s.LdapDn == "" && len(s.PasswordHash) == 0 {
		return fmt.Errorf("%w: password required (ldap not set)", ErrUserCredentialsValidation)
	}

	return nil
}

func (s *UserCredentials) SetPassword(ctx context.Context, password string) error {
	// TODO: warning log when password existed
	if s.LdapDn != "" {
		return fmt.Errorf("%w: ldap is already set ", ErrUserCredentialsSetPassword)
	}

	salt, err := uuid.New().MarshalBinary()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUserCredentialsSetPassword, err)
	}

	hash := sha256.New()
	hash.Write([]byte(password))
	hash.Write(salt)

	s.PasswordSalt = salt
	s.PasswordHash = hash.Sum(nil)

	return nil
}

func (s *UserCredentials) VerifyPassword(ctx context.Context, password string) error {
	if len(s.PasswordHash) == 0 || len(s.PasswordSalt) == 0 {
		return fmt.Errorf("%w: password required ", ErrUserCredentialsVerify)
	}

	hash := sha256.New()
	hash.Write([]byte(password))
	hash.Write(s.PasswordSalt)
	passwordHash := hash.Sum(nil)

	if !bytes.Equal(passwordHash, s.PasswordHash) {
		return fmt.Errorf("%w: %s invalid password", ErrUserCredentialsVerify, s.Username)
	}

	return nil
}

type GetUserCredentialsRequest struct {
	Id           uuid.UUID
	UserIds      []uuid.UUID
	Username     string
	Email        string
	OneTimeToken string
}

func (s *GetUserCredentialsRequest) CacheKey() CacheKey {
	totalSize := 16 + 16 + 4 + len(s.Username) + 4 + len(s.Email)
	buf := make([]byte, 0, totalSize)

	buf = append(buf, s.Id[:]...)

	// user ids
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(s.UserIds)))
	sort.Slice(s.UserIds, func(i, j int) bool {
		return s.UserIds[i].String() < s.UserIds[j].String()
	})
	for _, id := range s.UserIds {
		buf = append(buf, id[:]...)
	}
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(s.Username)))

	buf = append(buf, s.Username...)
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(s.Email)))
	buf = append(buf, s.Email...)

	return sha256.Sum256(buf)
}

type UserCredentialsStorage interface {
	CreateUserCredentials(ctx context.Context, credentials *UserCredentials) error
	UserCredentials(ctx context.Context, req *GetUserCredentialsRequest) ([]*UserCredentials, error)
	UpdateUserCredentials(ctx context.Context, credentials *UserCredentials) error
	RotateOneTimeToken(ctx context.Context, req *GetUserCredentialsRequest) error
}

type UserAuthenticatorServiceFactory = func(username string, password string) UserAuthenticatorService

type UserAuthenticatorService interface {
	Authenticator() string
	VerifyCredentials(ctx context.Context) error
	UserCredentials(ctx context.Context) (*UserCredentials, error)
}
