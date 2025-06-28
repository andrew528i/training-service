package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"aft/shared/pkg/domain"
)

func NewUserAppService(
	tokenLifetime time.Duration,
	refreshTokenLifetime time.Duration,
	userService domain.UserService,
	userAuthenticatorServiceFactory domain.UserAuthenticatorServiceFactory,
	emailService domain.EmailService,
	userStorage domain.UserStorage,
	userCredentialsStorage domain.UserCredentialsStorage,
	ldapAdapterFactory domain.LdapAdapterFactory,
	journalStorage domain.JournalStorage,
) domain.UserAppService {
	return &userAppService{
		tokenLifetime:                   tokenLifetime,
		refreshTokenLifetime:            refreshTokenLifetime,
		userService:                     userService,
		userAuthenticatorServiceFactory: userAuthenticatorServiceFactory,
		emailService:                    emailService,
		userStorage:                     userStorage,
		userCredentialsStorage:          userCredentialsStorage,
		ldapAdapterFactory:              ldapAdapterFactory,
		journalStorage:                  journalStorage,
	}
}

type userAppService struct {
	tokenLifetime                   time.Duration
	refreshTokenLifetime            time.Duration
	userService                     domain.UserService
	userAuthenticatorServiceFactory domain.UserAuthenticatorServiceFactory
	emailService                    domain.EmailService
	userStorage                     domain.UserStorage
	userCredentialsStorage          domain.UserCredentialsStorage
	ldapAdapterFactory              domain.LdapAdapterFactory
	journalStorage                  domain.JournalStorage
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

	userSession := &domain.UserSession{
		User:            user,
		UserCredentials: userCredentials,
		Token:           token,
		RefreshToken:    refreshToken,
	}

	_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewUserSignInJournalEntry(userSession))

	return userSession, nil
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

	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewUserListJournalEntry(userSession))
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

	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		if req.Password != nil {
			_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewUserChangePasswordJournalEntry(userSession, credentials.Username))
		}

		if req.LdapDn != nil {
			_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewUserChangeLdapDnJournalEntry(userSession, credentials.Username))
		}

		if req.Username != nil {
			_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewUserChangeUsernameJournalEntry(userSession, credentials.Username))
		}

		if req.Email != nil {
			_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewUserChangeEmailJournalEntry(userSession, credentials.Username))
		}

		if req.Active != nil {
			if *req.Active {
				_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewUserActivateJournalEntry(userSession, credentials.Username))
			} else {
				_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewUserDeactivateJournalEntry(userSession, credentials.Username))
			}
		}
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

	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewUserCreateJournalEntry(userSession, credentials.Username))
	}

	return &domain.UserSession{
		User:            user,
		UserCredentials: credentials,
	}, nil
}

func (s *userAppService) SearchLdapUsers(ctx context.Context, req *domain.LdapSearchRequest) ([]*domain.LdapUser, error) {
	ldapAdapter := s.ldapAdapterFactory()
	ldapUsers, err := ldapAdapter.SearchUsers(ctx, req)
	if err != nil {
		return nil, err
	}

	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewUserSearchLdapJournalEntry(userSession, req.Login))
	}

	return ldapUsers, nil
}

func (s *userAppService) GetUserSession(ctx context.Context, token string) (*domain.UserSession, error) {
	return s.userService.VerifyUserToken(ctx, token)
}

func (s *userAppService) ResetUserPassword(ctx context.Context, email string) error {
	credentialsReq := &domain.GetUserCredentialsRequest{Email: email}
	userCredentials, err := s.userCredentialsStorage.UserCredentials(ctx, credentialsReq)
	if err != nil {
		return err
	}

	if len(userCredentials) != 1 {
		return fmt.Errorf("%w: expected one user credentials: %v", domain.ErrUserResetPassword, userCredentials)
	}

	credentials := userCredentials[0]
	err = s.userCredentialsStorage.RotateOneTimeToken(ctx, credentialsReq)
	if err != nil {
		return err
	}

	return s.emailService.SendPasswordResetMessage(ctx, credentials)
}

func (s *userAppService) ConfirmUserPassword(ctx context.Context, req *domain.ConfirmUserPasswordRequest) error {
	credentialsReq := &domain.GetUserCredentialsRequest{}
	userCredentials, err := s.userCredentialsStorage.UserCredentials(ctx, credentialsReq)
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrUserResetPassword, err)
	}

	if len(userCredentials) != 1 {
		return fmt.Errorf("%w: expected one user credentials: %v", domain.ErrUserResetPassword, userCredentials)
	}

	credentials := userCredentials[0]

	if err = credentials.SetPassword(ctx, req.Password); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrUserResetPassword, err)
	}

	if err = s.userCredentialsStorage.UpdateUserCredentials(ctx, credentials); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrUserResetPassword, err)
	}

	return nil
}
