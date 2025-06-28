package rest

import (
	"github.com/google/uuid"

	"aft/shared/pkg/domain"
)

func NewUser(userSession *domain.UserSession) *User {
	return &User{
		Id:       userSession.User.Id,
		Username: userSession.UserCredentials.Username,
		Email:    userSession.UserCredentials.Email,
		LdapDn:   userSession.UserCredentials.LdapDn,
		Active:   &userSession.User.Active,
	}
}

// User represents a user in the system
type User struct {
	Id       uuid.UUID `json:"id" example:"123e4567-e89b-12d3-a456-426614174000" description:"Unique user identifier" swaggertype:"string"`
	Username string    `json:"username" example:"john_doe" description:"Username for the user"`
	Email    string    `json:"email" example:"john.doe@example.com" description:"User email address"`
	LdapDn   string    `json:"ldap_dn" example:"cn=john.doe,ou=users,dc=example,dc=com" description:"LDAP Distinguished Name"`
	Active   *bool     `json:"active,omitempty" example:"true" description:"Whether the user is active (optional)"`
} // @name User

// UserSignInRequest represents the request body for user sign-in
type UserSignInRequest struct {
	Login    string `json:"login" example:"john_doe" description:"Username or email for authentication" validate:"required"`
	Password string `json:"password" example:"password123" description:"User password" validate:"required"`
} // @name UserSignInRequest

func NewUserSession(userSession *domain.UserSession) *UserSession {
	return &UserSession{
		User:         NewUser(userSession),
		Token:        userSession.Token,
		RefreshToken: userSession.RefreshToken,
	}
}

// UserSession represents the response for successful user sign-in
type UserSession struct {
	User         *User  `json:"user" description:"User information"`
	Token        string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." description:"JWT access token"`
	RefreshToken string `json:"refresh_token,omitempty" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." description:"JWT refresh token"`
} // @name UserSession

// UserRefreshTokenRequest represents the request body for token refresh
type UserRefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." description:"Valid refresh token" validate:"required"`
} // @name UserRefreshTokenRequest

// SearchLdapUsersRequest represents the request body for searching LDAP users
type SearchLdapUsersRequest struct {
	Login string `json:"login" example:"john" description:"Login pattern to search for in LDAP" validate:"required"`
} // @name SearchLdapUsersRequest

func (r *SearchLdapUsersRequest) ToDomain() *domain.LdapSearchRequest {
	return &domain.LdapSearchRequest{
		Login: r.Login,
	}
}

// LdapUser represents a user found in LDAP directory
type LdapUser struct {
	Username string `json:"username" example:"john_doe" description:"LDAP username"`
	Email    string `json:"email" example:"john.doe@example.com" description:"LDAP email address"`
	LdapDn   string `json:"ldap_dn" example:"cn=john.doe,ou=users,dc=example,dc=com" description:"LDAP Distinguished Name"`
} // @name LdapUser

func NewLdapUser(domainUser *domain.LdapUser) *LdapUser {
	return &LdapUser{
		Username: domainUser.Username,
		Email:    domainUser.Email,
		LdapDn:   domainUser.LdapDn,
	}
}

// SearchLdapUsersResponse represents the response for LDAP user search
type SearchLdapUsersResponse struct {
	Users []*LdapUser `json:"users" description:"List of LDAP users found"`
} // @name SearchLdapUsersResponse

func NewSearchLdapUsersResponse(domainUsers []*domain.LdapUser) *SearchLdapUsersResponse {
	users := make([]*LdapUser, 0, len(domainUsers))
	for _, domainUser := range domainUsers {
		users = append(users, NewLdapUser(domainUser))
	}
	return &SearchLdapUsersResponse{
		Users: users,
	}
}

// UpdateUserRequest represents the request body for updating a user
type UpdateUserRequest struct {
	Active   *bool   `json:"active,omitempty" example:"true" description:"Whether the user should be active (optional)"`
	Username *string `json:"username,omitempty" example:"john_doe_updated" description:"New username (optional)"`
	LdapDn   *string `json:"ldap_dn,omitempty" example:"cn=john.doe,ou=users,dc=example,dc=com" description:"LDAP Distinguished Name (optional)"`
	Email    *string `json:"email,omitempty" example:"john.doe.updated@example.com" description:"New email address (optional)"`
	Password *string `json:"password,omitempty" example:"newpassword123" description:"New password (optional)"`
} // @name UpdateUserRequest

// CreateUserRequest represents the request body for creating a new user
type CreateUserRequest struct {
	Username string  `json:"username" example:"jane_doe" description:"Username for the new user" validate:"required"`
	Email    string  `json:"email" example:"jane.doe@example.com" description:"Email address for the new user" validate:"required"`
	LdapDn   *string `json:"ldap_dn,omitempty" example:"cn=jane.doe,ou=users,dc=example,dc=com" description:"LDAP Distinguished Name (optional)"`
	Password string  `json:"password" example:"password123" description:"Password for the new user" validate:"required"`
} // @name CreateUserRequest

func (r *CreateUserRequest) ToDomain() *domain.CreateUserRequest {
	return &domain.CreateUserRequest{
		Username: r.Username,
		Password: r.Password,
		Email:    r.Email,
		LdapDn:   r.LdapDn,
	}
}

// ResetUserPasswordRequest represents request body to request password reset
type ResetUserPasswordRequest struct {
	Email string `json:"email" example:"john.doe@example.com" description:"Email address of the user requesting password reset" validate:"required"`
} // @name ResetUserPasswordRequest

// ConfirmUserPasswordRequest represents request body for resetting user password
type ConfirmUserPasswordRequest struct {
	OneTimeToken string `json:"one_time_token" example:"abc123def456ghi789" description:"One-time token received via email for password reset" validate:"required"`
	NewPassword  string `json:"new_password" example:"newSecurePassword123" description:"New password for the user account" validate:"required"`
} // @name ConfirmUserPasswordRequest

func (r *ConfirmUserPasswordRequest) ToDomain() *domain.ConfirmUserPasswordRequest {
	return &domain.ConfirmUserPasswordRequest{
		Password:     r.NewPassword,
		OneTimeToken: r.OneTimeToken,
	}
}

func NewUsersResponse(userSessions []*domain.UserSession, pagination Pagination) *UsersResponse {
	apiUsers := make([]*User, 0, len(userSessions))

	for _, userSession := range userSessions {
		apiUsers = append(apiUsers, NewUser(userSession))
	}

	return &UsersResponse{
		Users:      apiUsers,
		Pagination: pagination,
	}
}

// UsersResponse represents the response containing a list of users
type UsersResponse struct {
	Users      []*User    `json:"users" description:"List of users"`
	Pagination Pagination `json:"pagination" description:"Pagination information"`
} // @name UsersResponse
