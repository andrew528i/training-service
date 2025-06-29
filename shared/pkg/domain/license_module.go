package domain

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/dig"

	"aft/shared/pkg/domain/module"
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

func UnmarshalModuleParams(moduleCode ModuleCode, raw json.RawMessage, container *dig.Container) error {
	switch moduleCode {
	case ModuleCodeAnonymousUsers:
		var params module.AnonymousUserParams
		if err := json.Unmarshal(raw, &params); err != nil {
			return err
		}
		return container.Provide(func() *module.AnonymousUserParams { return &params })

	case ModuleCodeExtendedStatistics:
		var params module.ExtendedStatisticsParams
		if err := json.Unmarshal(raw, &params); err != nil {
			return err
		}
		return container.Provide(func() *module.ExtendedStatisticsParams { return &params })

	default:
		return fmt.Errorf("%w: unknown module code: %s", ErrModuleParamsUnmarshal, moduleCode)
	}
}
