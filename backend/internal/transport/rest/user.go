package rest

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	sharedDomain "aft/shared/pkg/domain"
	sharedrest "aft/shared/pkg/transport/rest"
)

func newUserHandler(userAppService sharedDomain.UserAppService) *userHandler {
	return &userHandler{userAppService: userAppService}
}

type userHandler struct {
	userAppService sharedDomain.UserAppService
}

// signInUser authenticates a user and returns JWT tokens
// @Summary User sign-in
// @Description Authenticate a user with username/email and password. This endpoint does not require authentication and is the entry point for obtaining JWT tokens.
// @Tags Admin - User Authentication
// @Accept json
// @Produce json
// @Param request body UserSignInRequest true "Client credentials for authentication"
// @Success 200 {object} UserSession "Authentication successful, returns user info and tokens"
// @Failure 400 {object} ErrorResponse "Bad request - invalid input format or missing required fields"
// @Router /api/v1/admin/user/sign-in [post]
func (s *userHandler) signInUser(c fiber.Ctx) error {
	var req UserSignInRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userSession, err := s.userAppService.SignInUser(c.Context(), req.Login, req.Password)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	}

	c.Set(fiber.HeaderAuthorization, "Bearer "+userSession.Token)

	return c.JSON(sharedrest.NewUserSession(userSession))
}

// verifyUserToken verifies the validity of a JWT token
// @Summary Verify JWT token
// @Description Verify if the provided JWT token in Authorization header is valid and not expired. Returns user information if token is valid.
// @Tags Admin - User Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} User "Token is valid - returns authenticated user information"
// @Router /api/v1/admin/user/verify [get]
func (s *userHandler) verifyUserToken(c fiber.Ctx) error {
	userSession := sharedrest.GetUserSession(c)
	return c.JSON(sharedrest.NewUser(userSession))
}

// refreshUserToken refreshes an expired JWT token using a refresh token
// @Summary Refresh JWT token
// @Description Generate new access and refresh tokens using a valid refresh token. Use this when the access token has expired.
// @Tags Admin - User Authentication
// @Accept json
// @Produce json
// @Param request body UserRefreshTokenRequest true "Valid refresh token to generate new tokens"
// @Success 200 {object} UserSession "New tokens generated successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid input format or missing refresh token"
// @Router /api/v1/admin/user/refresh [post]
func (s *userHandler) refreshUserToken(c fiber.Ctx) error {
	var req UserRefreshTokenRequest

	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	}

	userSession, err := s.userAppService.RefreshUserToken(c.Context(), req.RefreshToken)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	}

	return c.JSON(sharedrest.NewUserSession(userSession))
}

// searchLdapUsers searches for users in the LDAP directory
// @Summary Search LDAP users
// @Description Search for users in the configured LDAP directory by login pattern. This is used to find LDAP users before linking them to local accounts.
// @Tags Admin - User Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SearchLdapUsersRequest true "Search criteria for finding LDAP users"
// @Success 200 {object} SearchLdapUsersResponse "LDAP search completed successfully - returns matching users"
// @Failure 400 {object} ErrorResponse "Bad request - invalid search criteria or missing required fields"
// @Router /api/v1/admin/user/ldap [post]
func (s *userHandler) searchLdapUsers(c fiber.Ctx) error {
	var req SearchLdapUsersRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	ldapUsers, err := s.userAppService.SearchLdapUsers(c.Context(), req.ToDomain())
	if err != nil {
		status := fiber.StatusInternalServerError
		if errors.Is(err, sharedDomain.ErrLdapValidation) {
			status = fiber.StatusBadRequest
		}
		return fiber.NewError(status, err.Error())
	}

	return c.JSON(sharedrest.NewSearchLdapUsersResponse(ldapUsers))
}

// getUsers retrieves a paginated list of users
// @Summary Get users list
// @Description Retrieve a paginated list of all users in the system. Supports pagination through query parameters.
// @Tags Admin - User Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number for pagination" default(1) minimum(1)
// @Param size query int false "Number of items per page" default(10) minimum(1) maximum(100)
// @Success 200 {object} UsersResponse "Users retrieved successfully with pagination information"
// @Failure 400 {object} ErrorResponse "Bad request - invalid pagination parameters (page/size out of range)"
// @Router /api/v1/admin/user [get]
func (s *userHandler) getUsers(c fiber.Ctx) error {
	pagination := sharedrest.NewPaginationFromRequest(c)
	users, err := s.userAppService.Users(c.Context(), &sharedDomain.GetUsersRequest{
		Authenticator: sharedDomain.AuthenticatorUser,
		Limit:         pagination.Limit(),
		Offset:        pagination.Offset(),
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(sharedrest.NewUsersResponse(users, *pagination))
}

// getUser retrieves a specific user by ID
// @Summary Get user by ID
// @Description Retrieve detailed information about a specific user using their unique identifier.
// @Tags Admin - User Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id path string true "Client unique identifier" format(uuid)
// @Success 200 {object} User "Client information retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid user ID format (must be valid UUID)"
// @Failure 404 {object} ErrorResponse "Not found - user with specified ID does not exist"
// @Router /api/v1/admin/user/{user_id} [get]
func (s *userHandler) getUser(c fiber.Ctx) error {
	userId, err := uuid.Parse(c.Params("user_id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid user ID format")
	}

	users, err := s.userAppService.Users(c.Context(), &sharedDomain.GetUsersRequest{
		Ids: []uuid.UUID{userId},
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if len(users) != 1 {
		return fiber.NewError(fiber.StatusNotFound, sharedDomain.ErrUserNotFound.Error())
	}

	return c.JSON(sharedrest.NewUser(users[0]))
}

// updateUser updates an existing user's information
// @Summary Update user
// @Description Update user information including username, email, LDAP DN, password, and active status. All fields are optional - only provided fields will be updated.
// @Tags Admin - User Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id path string true "Client unique identifier" format(uuid)
// @Param request body UpdateUserRequest true "Client fields to update (all fields optional)"
// @Success 200 {object} User "Client updated successfully - returns updated user information"
// @Failure 400 {object} ErrorResponse "Bad request - invalid user ID format or invalid field values"
// @Failure 404 {object} ErrorResponse "Not found - user with specified ID does not exist"
// @Failure 409 {object} ErrorResponse "Conflict - username or email already exists for another user"
// @Router /api/v1/admin/user/{user_id} [put]
func (s *userHandler) updateUser(c fiber.Ctx) error {
	userId, err := uuid.Parse(c.Params("user_id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid user id format")
	}

	var req UpdateUserRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userSession, err := s.userAppService.UpdateUser(c.Context(), &sharedDomain.UpdateUserRequest{
		UserId:   userId,
		Active:   req.Active,
		Username: req.Username,
		LdapDn:   req.LdapDn,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		status := fiber.StatusInternalServerError
		if errors.Is(err, sharedDomain.ErrUserNotFound) {
			status = fiber.StatusNotFound
		}
		return fiber.NewError(status, err.Error())
	}

	return c.JSON(sharedrest.NewUser(userSession))
}

// createUser creates a new user in the system
// @Summary Create new user
// @Description Create a new user with username, email, password, and optional LDAP DN. Username and email must be unique.
// @Tags Admin - User Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateUserRequest true "New user information (username, email, password required)"
// @Success 204 {object} User "Client created successfully - returns created user information"
// @Failure 400 {object} ErrorResponse "Bad request - invalid input data or missing required fields"
// @Router /api/v1/admin/user [post]
func (s *userHandler) createUser(c fiber.Ctx) error {
	var req CreateUserRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userSession, err := s.userAppService.CreateUser(c.Context(), req.ToDomain())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(sharedrest.NewUser(userSession))
}

// resetUserPassword initiates a password reset process
// @Summary Request password reset
// @Description Initiate a password reset process by sending a one-time token to the user's email address. This endpoint does not require authentication and can be used when a user has forgotten their password.
// @Tags Admin - User Authentication
// @Accept json
// @Produce json
// @Param request body ResetUserPasswordRequest true "Email address for password reset"
// @Success 204 "Password reset email sent successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid email format or missing email field"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/admin/user/password/reset [post]
func (s *userHandler) resetUserPassword(c fiber.Ctx) error {
	var req ResetUserPasswordRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if err := s.userAppService.ResetUserPassword(c.Context(), req.Email); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// confirmUserPassword completes the password reset process
// @Summary Confirm password reset
// @Description Complete the password reset process using the one-time token received via email and set a new password. This endpoint does not require authentication.
// @Tags Admin - User Authentication
// @Accept json
// @Produce json
// @Param request body ConfirmUserPasswordRequest true "One-time token and new password"
// @Success 204 "Password reset completed successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid token, expired token, or invalid password format"
// @Router /api/v1/admin/user/password/confirm [post]
func (s *userHandler) confirmUserPassword(c fiber.Ctx) error {
	var req ConfirmUserPasswordRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if err := s.userAppService.ConfirmUserPassword(c.Context(), req.ToDomain()); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}
