package domain

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"mime/multipart"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"go.uber.org/dig"

	"aft/shared"
)

type GetLicensesRequest struct {
	Ids []uuid.UUID
}

type LicenseStorage interface {
	CreateLicense(ctx context.Context, license *License) error
	Licenses(ctx context.Context, req *GetLicensesRequest) ([]*License, error)
}

type LicenseAppService interface {
	SignLicense(ctx context.Context, license *License) error
	IssueLicense(ctx context.Context, license *License) (*License, error)
	DownloadLicense(ctx context.Context, licenseId uuid.UUID) ([]byte, error)
	UploadLicense(ctx context.Context, file multipart.File) (*License, error)
	ActivateLicense(ctx context.Context, licenseId uuid.UUID) error
	ActiveLicense(ctx context.Context) (*License, error)
	LicenseContainer(ctx context.Context, license *License) (*dig.Container, error)
	Licenses(ctx context.Context, req *GetLicensesRequest) ([]*License, error)
	IsValidLicense(ctx context.Context, license *License) error
}

type License struct {
	Id          uuid.UUID
	Capacity    int
	GracePeriod time.Duration

	Comment  string
	Type     string
	Contract string

	CreatedAt time.Time
	StartsAt  time.Time
	ExpiresAt time.Time

	Modules   []*ModuleInstance
	Signature []byte
}

func (s *License) Validate(signature bool) error {
	if s.Capacity == 0 {
		return fmt.Errorf("%w: capacity", shared.ErrLicenseValidation)
	}

	// TODO: type should be enum
	if s.Type == "" {
		return fmt.Errorf("%w: type", shared.ErrLicenseValidation)
	}

	if s.CreatedAt.IsZero() {
		return fmt.Errorf("%w: created_at", shared.ErrLicenseValidation)
	}

	if s.StartsAt.IsZero() {
		return fmt.Errorf("%w: starts_at", shared.ErrLicenseValidation)
	}

	if s.ExpiresAt.IsZero() {
		return fmt.Errorf("%w: expires_at", shared.ErrLicenseValidation)
	}

	if signature && len(s.Signature) == 0 {
		return fmt.Errorf("%w: signature", shared.ErrLicenseValidation)
	}

	for _, m := range s.Modules {
		if err := m.Validate(); err != nil {
			return err
		}
	}

	return nil
}

func (s *License) Hash(ctx context.Context) (result []byte, err error) {
	h := sha256.New()

	if err = s.Validate(false); err != nil {
		return
	}

	h.Write([]byte(s.Id.String()))
	h.Write([]byte(fmt.Sprintf("%d", s.Capacity)))
	h.Write([]byte(fmt.Sprintf("%d", int(s.GracePeriod.Seconds()))))

	h.Write([]byte(s.Comment))
	h.Write([]byte(s.Type))
	h.Write([]byte(s.Contract))

	h.Write([]byte(fmt.Sprintf("%d", s.CreatedAt.Unix())))
	h.Write([]byte(fmt.Sprintf("%d", s.StartsAt.Unix())))
	h.Write([]byte(fmt.Sprintf("%d", s.ExpiresAt.Unix())))

	// modules
	sort.Slice(s.Modules, func(i, j int) bool {
		return s.Modules[i].ModuleId.String() > s.Modules[j].ModuleId.String()
	})

	for _, m := range s.Modules {
		h.Write(m.ModuleId[:])
		h.Write(m.Params)
	}

	result = h.Sum(nil)
	zerolog.Ctx(ctx).Debug().
		Str("id", s.Id.String()).
		Int("capacity", s.Capacity).
		Dur("grace_period", s.GracePeriod).
		Str("comment", s.Comment).
		Str("type", s.Type).
		Str("contract", s.Contract).
		Time("created_at", s.CreatedAt).
		Time("starts_at", s.StartsAt).
		Time("expires_at", s.ExpiresAt).
		Str("result", hex.EncodeToString(result)).
		Msg("generated license hash")
	return
}

func (s *License) Sign(ctx context.Context, secretKey ed25519.PrivateKey) error {
	hash, err := s.Hash(ctx)
	if err != nil {
		return err
	}

	s.Signature = ed25519.Sign(secretKey, hash)

	zerolog.Ctx(ctx).Debug().
		Str("id", s.Id.String()).
		Str("signature", hex.EncodeToString(s.Signature)).
		Msg("signed license")

	return nil
}

func (s *License) Verify(ctx context.Context, publicKey ed25519.PublicKey) error {
	hash, err := s.Hash(ctx)
	if err != nil {
		return err
	}

	zerolog.Ctx(ctx).Debug().
		Str("id", s.Id.String()).
		Str("signature", hex.EncodeToString(s.Signature)).
		Str("hash", hex.EncodeToString(hash)).
		Str("public_key", hex.EncodeToString(publicKey)).
		Msg("verify license")

	if !ed25519.Verify(publicKey, hash, s.Signature) {
		return shared.ErrLicenseVerification
	}

	return nil
}

func (s *License) Active(ctx context.Context) bool {
	now := time.Now()
	active := now.After(s.StartsAt) && now.Before(s.ExpiresAt.Add(s.GracePeriod))

	zerolog.Ctx(ctx).Debug().
		Str("id", s.Id.String()).
		Time("now", now).
		Time("starts_at", s.StartsAt).
		Time("expires_at", s.ExpiresAt).
		Bool("active", active).
		Msg("license is active check")

	return active
}
