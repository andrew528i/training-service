package domain

import (
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"aft/shared"
)

func TestUserCredentials_SetPassword_VerifyPassword(t *testing.T) {
	userId := uuid.New()
	credentials := new(Factory).UserCredentials(userId)
	credentials.LdapDn = "" // Ensure no LDAP for password tests

	ctx := shared.Logger.WithContext(t.Context())
	password := gofakeit.Password(true, true, true, true, false, 12)

	require.Empty(t, credentials.PasswordHash)
	require.Empty(t, credentials.PasswordSalt)

	t.Run("set", func(t *testing.T) {
		err := credentials.SetPassword(ctx, password)
		require.NoError(t, err)

		require.NotEmpty(t, credentials.PasswordHash)
		require.NotEmpty(t, credentials.PasswordSalt)
		require.Len(t, credentials.PasswordSalt, 16) // UUID marshaled to 16 bytes
	})

	t.Run("verify", func(t *testing.T) {
		err := credentials.VerifyPassword(ctx, password)
		require.NoError(t, err)
	})

	t.Run("verify wrong password", func(t *testing.T) {
		wrongPassword := gofakeit.Password(true, true, true, true, false, 12)
		err := credentials.VerifyPassword(ctx, wrongPassword)
		require.ErrorIs(t, err, ErrUserCredentialsVerify)
		require.Contains(t, err.Error(), "invalid password")
	})

	t.Run("verify empty", func(t *testing.T) {
		emptyCredentials := new(Factory).UserCredentials(uuid.New())
		err := emptyCredentials.VerifyPassword(ctx, password)
		require.ErrorIs(t, err, ErrUserCredentialsVerify)
		require.Contains(t, err.Error(), "password required")
	})

	t.Run("set with ldap", func(t *testing.T) {
		ldapCredentials := new(Factory).UserCredentials(uuid.New())
		ldapCredentials.LdapDn = gofakeit.Username() + ",ou=users,dc=example,dc=com"

		err := ldapCredentials.SetPassword(ctx, password)
		require.ErrorIs(t, err, ErrUserCredentialsSetPassword)
		require.Contains(t, err.Error(), "ldap is already set")
	})

	t.Run("different password hashes", func(t *testing.T) {
		credentials1 := new(Factory).UserCredentials(uuid.New())
		credentials2 := new(Factory).UserCredentials(uuid.New())

		password1 := gofakeit.Password(true, true, true, true, false, 10)
		password2 := gofakeit.Password(true, true, true, true, false, 15)

		err := credentials1.SetPassword(ctx, password1)
		require.NoError(t, err)

		err = credentials2.SetPassword(ctx, password2)
		require.NoError(t, err)

		require.NotEqual(t, credentials1.PasswordHash, credentials2.PasswordHash)
		require.NotEqual(t, credentials1.PasswordSalt, credentials2.PasswordSalt)
	})

	t.Run("different salt", func(t *testing.T) {
		credentials1 := new(Factory).UserCredentials(uuid.New())
		credentials2 := new(Factory).UserCredentials(uuid.New())
		samePassword := gofakeit.Password(true, true, true, true, false, 16)

		err := credentials1.SetPassword(ctx, samePassword)
		require.NoError(t, err)

		err = credentials2.SetPassword(ctx, samePassword)
		require.NoError(t, err)

		require.NotEqual(t, credentials1.PasswordHash, credentials2.PasswordHash)
		require.NotEqual(t, credentials1.PasswordSalt, credentials2.PasswordSalt)

		require.NoError(t, credentials1.VerifyPassword(ctx, samePassword))
		require.NoError(t, credentials2.VerifyPassword(ctx, samePassword))
	})
}
