package rest

import (
	sharedrest "aft/shared/pkg/transport/rest"
)

type User = sharedrest.User // @name User

type UserSignInRequest = sharedrest.UserSignInRequest // @name UserSignInRequest

type UserSignInResponse = sharedrest.UserSignInResponse // @name UserSignInResponse

type UserRefreshTokenRequest = sharedrest.UserRefreshTokenRequest // @name UserRefreshTokenRequest

type SearchLdapUsersRequest = sharedrest.SearchLdapUsersRequest // @name SearchLdapUsersRequest

type LdapUser sharedrest.LdapUser // @name LdapUser

type SearchLdapUsersResponse = sharedrest.SearchLdapUsersResponse // @name SearchLdapUsersResponse

type UpdateUserRequest = sharedrest.UpdateUserRequest // @name UpdateUserRequest

type CreateUserRequest = sharedrest.CreateUserRequest // @name CreateUserRequest

type ResetUserPasswordRequest = sharedrest.ResetUserPasswordRequest // @name ResetUserPasswordRequest

type ConfirmUserPasswordRequest = sharedrest.ConfirmUserPasswordRequest // @name ConfirmUserPasswordRequest

type UsersResponse = sharedrest.UsersResponse // @name UsersResponse
