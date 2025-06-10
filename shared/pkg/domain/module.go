package domain

import (
	"encoding/json"

	"github.com/google/uuid"
)

type Module struct {
	Id          uuid.UUID
	Code        string
	Name        string
	Description string
	Args        json.RawMessage
	Version     int
}

type ModuleInstance struct {
	ModuleId uuid.UUID
	Args     json.RawMessage
}
