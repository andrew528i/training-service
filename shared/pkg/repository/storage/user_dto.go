package storage

import (
	"time"

	"github.com/google/uuid"

	"aft/shared/pkg/domain"
)

type userDto struct {
	Id            uuid.UUID `db:"id"`
	Authenticator string    `db:"authenticator"`
	Active        bool      `db:"active"`
	CreatedAt     time.Time `db:"created_at"`
}

func (dto *userDto) toDomain() (*domain.User, error) {
	user := &domain.User{
		Id:            dto.Id,
		Authenticator: dto.Authenticator,
		Active:        dto.Active,
		CreatedAt:     dto.CreatedAt,
	}

	return user, nil
}

func toUserDto(user *domain.User) (*userDto, error) {
	dto := &userDto{
		Id:            user.Id,
		Authenticator: user.Authenticator,
		Active:        user.Active,
		CreatedAt:     user.CreatedAt,
	}

	return dto, nil
}
