package rest

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"aft/shared"
	"aft/shared/pkg/domain"
)

// NewLicensesResponse converts domain licenses to REST response
func NewLicensesResponse(
	ctx context.Context,
	moduleAppService domain.ModuleAppService,
	domainLicenses []*domain.License,
) (*LicensesResponse, error) {
	licenses := make([]*License, 0, len(domainLicenses))
	for _, domainLicense := range domainLicenses {
		license, err := NewLicense(ctx, moduleAppService, domainLicense)
		if err != nil {
			return nil, err
		}
		licenses = append(licenses, license)
	}

	return &LicensesResponse{Licenses: licenses}, nil
}

// LicensesResponse represents the response containing a list of licenses
type LicensesResponse struct {
	Licenses []*License `json:"licenses" description:"List of licenses in the system"`
} // @name LicensesResponse

func NewLicenseModulesResponse(domainModules []*domain.Module) *LicenseModulesResponse {
	modules := shared.Map(domainModules, func(m *domain.Module) *LicenseModule {
		return &LicenseModule{
			ModuleId:    m.Id(),
			Code:        m.Code,
			Name:        m.Name,
			Description: m.Description,
			Params:      m.Params,
			Version:     m.Version,
		}
	})

	return &LicenseModulesResponse{Modules: modules}
}

// LicenseModulesResponse represents the response containing a list of available license modules
type LicenseModulesResponse struct {
	Modules []*LicenseModule `json:"modules" description:"List of modules in the system"`
} // @name LicenseModulesResponse

func NewLicense(ctx context.Context, moduleAppService domain.ModuleAppService, license *domain.License) (*License, error) {
	modules := make([]*LicenseModule, 0, len(license.Modules))

	for _, domainModuleInstance := range license.Modules {
		modulesReq := &domain.GetModulesRequest{Ids: []uuid.UUID{domainModuleInstance.ModuleId}}
		domainModules, err := moduleAppService.Modules(ctx, modulesReq)
		if err != nil {
			return nil, err
		}

		if len(domainModules) != 1 {
			return nil, fmt.Errorf("%w: expected one license: %v", domain.ErrLicenseNotFound, domainModules)
		}

		module, err := NewLicenseModule(domainModules[0], domainModuleInstance)
		if err != nil {
			return nil, err
		}

		modules = append(modules, module)
	}

	return &License{
		Id:          license.Id,
		Capacity:    license.Capacity,
		GracePeriod: int(license.GracePeriod.Hours()) / 24,
		Comment:     license.Comment,
		Type:        license.Type,
		Contract:    license.Contract,
		CreatedAt:   license.CreatedAt,
		StartsAt:    license.StartsAt,
		ExpiresAt:   license.ExpiresAt,
		Modules:     modules,
		Signature:   hex.EncodeToString(license.Signature),
	}, nil
}

// License represents anti-phishing license
type License struct {
	Id          uuid.UUID        `json:"id" example:"123e4567-e89b-12d3-a456-426614174000" description:"Unique license identifier" swaggertype:"string"`
	Capacity    int              `json:"capacity" example:"1000" description:"Maximum number of users allowed"`
	GracePeriod int              `json:"grace_period" example:"24" description:"Grace period after expiration"`
	Comment     string           `json:"comment" example:"Enterprise license for company XYZ" description:"License comment or description"`
	Type        string           `json:"type" example:"enterprise" description:"License type (trial, standard, enterprise)"`
	Contract    string           `json:"contract" example:"CONTRACT-2024-001" description:"Contract number or reference"`
	CreatedAt   time.Time        `json:"created_at" example:"2024-01-01T00:00:00Z" description:"License creation timestamp"`
	StartsAt    time.Time        `json:"starts_at" example:"2024-01-01T00:00:00Z" description:"License start date"`
	ExpiresAt   time.Time        `json:"expires_at" example:"2025-01-01T00:00:00Z" description:"License expiration date"`
	Modules     []*LicenseModule `json:"modules" description:"List of licensed modules"`
	Signature   string           `json:"signature" description:"License signature for validation"`
} // @name License

func (s *License) ToDomain() (*domain.License, error) {
	signature, err := hex.DecodeString(s.Signature)
	if err != nil {
		return nil, err
	}

	return &domain.License{
		Id:          s.Id,
		Capacity:    s.Capacity,
		GracePeriod: time.Duration(s.GracePeriod) * time.Hour * 24,
		Comment:     s.Comment,
		Type:        s.Type,
		Contract:    s.Contract,
		CreatedAt:   s.CreatedAt,
		StartsAt:    s.StartsAt,
		ExpiresAt:   s.ExpiresAt,
		Modules: shared.Map(s.Modules, func(m *LicenseModule) *domain.ModuleInstance {
			return m.ToDomain()
		}),
		Signature: signature,
	}, nil
}

func NewLicenseModule(module *domain.Module, instance *domain.ModuleInstance) (*LicenseModule, error) {
	params, err := mergeJson(module.Params, instance.Params)
	if err != nil {
		return nil, err
	}
	return &LicenseModule{
		ModuleId:    module.Id(),
		Code:        module.Code,
		Name:        module.Name,
		Description: module.Description,
		Params:      params,
		Version:     module.Version,
	}, nil
}

// LicenseModule represents module of the license
type LicenseModule struct {
	ModuleId    uuid.UUID       `json:"module_id" example:"456e7890-e89b-12d3-a456-426614174000" description:"Unique module identifier" swaggertype:"string"`
	Code        string          `json:"code" example:"PHISHING_AWARENESS" description:"Module code identifier"`
	Name        string          `json:"name" example:"Phishing Awareness Training" description:"Human-readable module name"`
	Description string          `json:"description" example:"Interactive phishing awareness training module" description:"Module description"`
	Params      json.RawMessage `json:"params" swaggertype:"object" description:"Module-specific configuration parameters as JSON object"`
	Version     int             `json:"version" example:"2" description:"Module version number"`
} // @name LicenseModule

func (s *LicenseModule) ToDomain() *domain.ModuleInstance {
	return &domain.ModuleInstance{
		ModuleId: s.ModuleId,
		Params:   s.Params,
	}
}

// NewGetLicensesRequestFromQuery creates a GetLicensesRequest from query parameters
func NewGetLicensesRequestFromQuery(c fiber.Ctx) (*domain.GetLicensesRequest, error) {
	req := &domain.GetLicensesRequest{}

	idsParam := c.Query("ids")
	if idsParam != "" {
		idStrings := strings.Split(idsParam, ",")
		ids := make([]uuid.UUID, 0, len(idStrings))
		for _, idStr := range idStrings {
			idStr = strings.TrimSpace(idStr)
			if idStr == "" {
				continue
			}
			id, err := uuid.Parse(idStr)
			if err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		req.Ids = ids
	}

	return req, nil
}

func mergeJson(json1, json2 []byte) ([]byte, error) {
	var m1, m2 map[string]interface{}
	if err := json.Unmarshal(json1, &m1); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(json2, &m2); err != nil {
		return nil, err
	}
	merged := mergeMaps(m1, m2)
	mergedJson, err := json.Marshal(merged)
	if err != nil {
		return nil, err
	}
	return mergedJson, nil
}

func mergeMaps(m1, m2 map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range m1 {
		result[k] = v
	}
	for k, v := range m2 {
		if v2, ok := v.(map[string]interface{}); ok {
			if v1, ok := result[k].(map[string]interface{}); ok {
				result[k] = mergeMaps(v1, v2)
			} else {
				result[k] = v2
			}
		} else {
			result[k] = v
		}
	}
	return result
}
