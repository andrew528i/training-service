package domain

import (
	"context"
	"encoding/binary"
	"encoding/json"

	"github.com/google/uuid"
)

type ModuleCode = string

const (
	ModuleCodeAnonymousUsers     ModuleCode = "anonymous_users"
	ModuleCodeExtendedStatistics            = "extended_statistics"
)

type Module struct {
	Code        string
	Name        string
	Description string
	Params      json.RawMessage
	Version     int
}

func (s *Module) Id() uuid.UUID {
	var versionBytes [8]byte
	binary.BigEndian.PutUint64(versionBytes[:], uint64(s.Version))

	seed := append([]byte(s.Code), versionBytes[:]...)

	return uuid.NewSHA1(uuid.NameSpaceOID, seed)
}

type ModuleInstance struct {
	ModuleId uuid.UUID
	Params   json.RawMessage
}

func (s *ModuleInstance) Validate() error {
	return nil
}

type GetModulesRequest struct {
	Ids   []uuid.UUID
	Codes []string
}

type ModuleStorage interface {
	Modules(ctx context.Context, req *GetModulesRequest) ([]*Module, error)
}

type ModuleAppService interface {
	Modules(ctx context.Context, req *GetModulesRequest) ([]*Module, error)
}
