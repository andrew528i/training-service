package storage

import (
	"encoding/hex"

	"github.com/google/uuid"

	"aft/shared/pkg/domain"
)

type userCredentialsDto struct {
	Id           uuid.UUID `db:"id"`
	UserId       uuid.UUID `db:"user_id"`
	OneTimeToken uuid.UUID `db:"one_time_token"`
	LdapDn       string    `db:"ldap_dn"`
	Username     string    `db:"username"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	PasswordSalt string    `db:"password_salt"`
}

func (dto *userCredentialsDto) toDomain() (*domain.UserCredentials, error) {
	credentials := &domain.UserCredentials{
		Id:           dto.Id,
		UserId:       dto.UserId,
		OneTimeToken: dto.OneTimeToken,
		LdapDn:       dto.LdapDn,
		Username:     dto.Username,
		Email:        dto.Email,
	}

	if dto.PasswordHash != "" {
		passwordHash, err := hex.DecodeString(dto.PasswordHash)
		if err != nil {
			return nil, err
		}
		credentials.PasswordHash = passwordHash
	}

	if dto.PasswordSalt != "" {
		passwordSalt, err := hex.DecodeString(dto.PasswordSalt)
		if err != nil {
			return nil, err
		}
		credentials.PasswordSalt = passwordSalt
	}

	return credentials, nil
}

func toUserCredentialsDto(credentials *domain.UserCredentials) (*userCredentialsDto, error) {
	dto := &userCredentialsDto{
		Id:           credentials.Id,
		UserId:       credentials.UserId,
		OneTimeToken: credentials.OneTimeToken,
		LdapDn:       credentials.LdapDn,
		Username:     credentials.Username,
		Email:        credentials.Email,
	}

	if len(credentials.PasswordHash) > 0 {
		dto.PasswordHash = hex.EncodeToString(credentials.PasswordHash)
	}

	if len(credentials.PasswordSalt) > 0 {
		dto.PasswordSalt = hex.EncodeToString(credentials.PasswordSalt)
	}

	return dto, nil
}
