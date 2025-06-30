package rest

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"aft/backend/internal/domain"
	sharedDomain "aft/shared/pkg/domain"
	sharedModule "aft/shared/pkg/domain/module"
)

func newClientHandler(
	clientAppService domain.ClientAppService,
	licenseAppService sharedDomain.LicenseAppService,
) *clientHandler {
	return &clientHandler{
		clientAppService:  clientAppService,
		licenseAppService: licenseAppService,
	}
}

type clientHandler struct {
	clientAppService  domain.ClientAppService
	licenseAppService sharedDomain.LicenseAppService
}

// clientSignIn handles client authentication requests
// @Summary Client sign-in
// @Description Authenticate a client using external ID and return session with tokens
// @Tags Client - Authentication
// @Accept json
// @Produce json
// @Param request body ClientSignInRequest true "Client sign-in credentials"
// @Success 200 {object} ClientSession "Client authenticated successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid request body"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /api/v1/client/sign-in [post]
func (s *clientHandler) clientSignIn(c fiber.Ctx) error {
	var req ClientSignInRequest
	var params *sharedModule.AnonymousUserParams

	activeLicense, _ := s.licenseAppService.ActiveLicense(c.Context())
	if activeLicense != nil {
		err := s.licenseAppService.IsValidLicense(c.Context(), activeLicense)
		if err == nil {
			activeLicenseContainer, _ := s.licenseAppService.LicenseContainer(c.Context(), activeLicense)
			_ = activeLicenseContainer.Invoke(func(anonymousUsersParams *sharedModule.AnonymousUserParams) {
				params = anonymousUsersParams
			})
		} else {
			zerolog.Ctx(c.Context()).
				Error().
				Err(err).
				Str("module", "anonymous users").
				Msg("cannot user license module")
		}
	}

	if err := c.Bind().JSON(&req); err != nil {
		if params == nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
	}
	if params != nil && req.ExternalId == "" {
		req.ExternalId = fmt.Sprintf("%s-%s", params.UsernamePrefix, uuid.New().String())
	}

	clientSession, err := s.clientAppService.ClientSignIn(c.Context(), req.ToDomain())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	c.Set(fiber.HeaderAuthorization, "Bearer "+clientSession.Token)

	return c.JSON(NewClientSession(clientSession))
}
