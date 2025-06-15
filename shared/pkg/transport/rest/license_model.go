package rest

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// License represents anti-phishing license
type License struct {
	Id          uuid.UUID        `json:"id" example:"123e4567-e89b-12d3-a456-426614174000" description:"Unique license identifier" swaggertype:"string"`
	Capacity    int              `json:"capacity" example:"1000" description:"Maximum number of users allowed"`
	GracePeriod time.Duration    `json:"grace_period" example:"720h" description:"Grace period after expiration" swaggertype:"string"`
	Comment     string           `json:"comment" example:"Enterprise license for company XYZ" description:"License comment or description"`
	Type        string           `json:"type" example:"enterprise" description:"License type (trial, standard, enterprise)"`
	Contract    string           `json:"contract" example:"CONTRACT-2024-001" description:"Contract number or reference"`
	CreatedAt   time.Time        `json:"created_at" example:"2024-01-01T00:00:00Z" description:"License creation timestamp"`
	StartsAt    time.Time        `json:"starts_at" example:"2024-01-01T00:00:00Z" description:"License start date"`
	ExpiresAt   time.Time        `json:"expires_at" example:"2025-01-01T00:00:00Z" description:"License expiration date"`
	Modules     []*LicenseModule `json:"modules" description:"List of licensed modules"`
	Signature   string           `json:"signature" description:"License signature for validation"`
} // @name License

// LicenseModule represents module of the license
type LicenseModule struct {
	ModuleId    uuid.UUID       `json:"module_id" example:"456e7890-e89b-12d3-a456-426614174000" description:"Unique module identifier" swaggertype:"string"`
	Code        string          `json:"code" example:"PHISHING_AWARENESS" description:"Module code identifier"`
	Name        string          `json:"name" example:"Phishing Awareness Training" description:"Human-readable module name"`
	Description string          `json:"description" example:"Interactive phishing awareness training module" description:"Module description"`
	Args        json.RawMessage `json:"args" description:"Module-specific configuration arguments"`
	Version     int             `json:"version" example:"2" description:"Module version number"`
} // @name LicenseModule
