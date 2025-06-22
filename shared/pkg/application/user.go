package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"aft/shared/pkg/domain"
)

func NewUserAppService(
	tokenLifetime time.Duration,
	refreshTokenLifetime time.Duration,
	userService domain.UserService,
	userAuthenticatorServiceFactory domain.UserAuthenticatorServiceFactory,
	userStorage domain.UserStorage,
	userCredentialsStorage domain.UserCredentialsStorage,
	ldapAdapterFactory domain.LdapAdapterFactory,
) domain.UserAppService {
	return &userAppService{
		tokenLifetime:                   tokenLifetime,
		refreshTokenLifetime:            refreshTokenLifetime,
		userService:                     userService,
		userAuthenticatorServiceFactory: userAuthenticatorServiceFactory,
		userStorage:                     userStorage,
		userCredentialsStorage:          userCredentialsStorage,
		ldapAdapterFactory:              ldapAdapterFactory,
	}
}

type userAppService struct {
	tokenLifetime                   time.Duration
	refreshTokenLifetime            time.Duration
	userService                     domain.UserService
	userAuthenticatorServiceFactory domain.UserAuthenticatorServiceFactory
	userStorage                     domain.UserStorage
	userCredentialsStorage          domain.UserCredentialsStorage
	ldapAdapterFactory              domain.LdapAdapterFactory
}

func (s *userAppService) SignInUser(ctx context.Context, login string, password string) (*domain.UserSession, error) {
	userAuthenticator := s.userAuthenticatorServiceFactory(login, password)
	user, err := s.userService.AuthenticateUser(ctx, userAuthenticator)
	if err != nil {
		return nil, err
	}

	if !user.Active {
		return nil, domain.ErrUserInactive
	}

	userCredentials, err := userAuthenticator.UserCredentials(ctx)
	if err != nil {
		return nil, err
	}

	token, err := s.userService.IssueUserToken(ctx, user, s.tokenLifetime)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.userService.IssueUserToken(ctx, user, s.refreshTokenLifetime)
	if err != nil {
		return nil, err
	}

	return &domain.UserSession{
		User:            user,
		UserCredentials: userCredentials,
		Token:           token,
		RefreshToken:    refreshToken,
	}, nil
}

func (s *userAppService) RefreshUserToken(ctx context.Context, refreshToken string) (*domain.UserSession, error) {
	userSession, err := s.userService.VerifyUserToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	token, err := s.userService.IssueUserToken(ctx, userSession.User, s.tokenLifetime)
	if err != nil {
		return nil, err
	}

	refreshToken, err = s.userService.IssueUserToken(ctx, userSession.User, s.refreshTokenLifetime)
	if err != nil {
		return nil, err
	}

	userSession.Token = token
	userSession.RefreshToken = refreshToken

	return userSession, nil
}

func (s *userAppService) Users(ctx context.Context, req *domain.GetUsersRequest) ([]*domain.UserSession, error) {
	users, err := s.userStorage.Users(ctx, req)
	if err != nil {
		return nil, err
	}

	usersMap := make(map[uuid.UUID]*domain.User, len(users))
	userIds := make([]uuid.UUID, len(users))
	for i := range users {
		userIds[i] = users[i].Id
		usersMap[users[i].Id] = users[i]
	}

	credentialsReq := &domain.GetUserCredentialsRequest{UserIds: userIds}
	usersCredentials, err := s.userCredentialsStorage.UserCredentials(ctx, credentialsReq)
	if err != nil {
		return nil, err
	}

	usersWithCredentials := make([]*domain.UserSession, 0, len(users))

	for _, userCredentials := range usersCredentials {
		user, ok := usersMap[userCredentials.UserId]
		if !ok {
			continue
		}

		usersWithCredentials = append(usersWithCredentials, &domain.UserSession{
			User:            user,
			UserCredentials: userCredentials,
		})
	}

	return usersWithCredentials, nil
}

func (s *userAppService) UpdateUser(ctx context.Context, req *domain.UpdateUserRequest) (*domain.UserSession, error) {
	// Get current user
	users, err := s.userStorage.Users(ctx, &domain.GetUsersRequest{
		Ids: []uuid.UUID{req.UserId},
	})
	if err != nil {
		return nil, err
	}

	if len(users) != 1 {
		return nil, domain.ErrUserNotFound
	}

	user := users[0]

	// Get current user credentials
	credentialsList, err := s.userCredentialsStorage.UserCredentials(ctx, &domain.GetUserCredentialsRequest{
		UserIds: []uuid.UUID{req.UserId},
	})
	if err != nil {
		return nil, err
	}

	if len(credentialsList) != 1 {
		return nil, domain.ErrUserNotFound
	}

	credentials := credentialsList[0]

	// Update user fields
	if req.Active != nil {
		user.Active = *req.Active
	}

	// Update credentials fields
	if req.Username != nil {
		credentials.Username = *req.Username
	}

	if req.Email != nil {
		credentials.Email = *req.Email
	}

	if req.LdapDn != nil {
		credentials.LdapDn = *req.LdapDn
	}

	if req.Password != nil {
		if err := credentials.SetPassword(ctx, *req.Password); err != nil {
			return nil, err
		}
	}

	// Save updates
	if err := s.userStorage.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	if err := s.userCredentialsStorage.UpdateUserCredentials(ctx, credentials); err != nil {
		return nil, err
	}

	return &domain.UserSession{
		User:            user,
		UserCredentials: credentials,
	}, nil
}

func (s *userAppService) CreateUser(ctx context.Context, req *domain.CreateUserRequest) (*domain.UserSession, error) {
	// Create new user
	user := &domain.User{
		Authenticator: domain.AuthenticatorUser,
		Active:        true,
	}
	if err := user.Validate(); err != nil {
		return nil, err
	}

	// Create user credentials
	credentials := &domain.UserCredentials{
		UserId:   user.Id,
		Username: req.Username,
		Email:    req.Email,
	}

	if req.LdapDn != nil {
		credentials.LdapDn = *req.LdapDn
	}

	// Set password if no LDAP DN provided
	if req.LdapDn == nil || *req.LdapDn == "" {
		if err := credentials.SetPassword(ctx, req.Password); err != nil {
			return nil, err
		}
	}

	if err := credentials.Validate(); err != nil {
		return nil, err
	}

	// Save to storage
	if err := s.userStorage.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	if err := s.userCredentialsStorage.CreateUserCredentials(ctx, credentials); err != nil {
		return nil, err
	}

	return &domain.UserSession{
		User:            user,
		UserCredentials: credentials,
	}, nil
}

func (s *userAppService) SearchLdapUsers(ctx context.Context, req *domain.LdapSearchRequest) ([]*domain.LdapUser, error) {
	ldapAdapter := s.ldapAdapterFactory()
	return ldapAdapter.SearchUsers(ctx, req)
}

func (s *userAppService) GetUserSession(ctx context.Context, token string) (*domain.UserSession, error) {
	return s.userService.VerifyUserToken(ctx, token)
}
