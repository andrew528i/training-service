package domain

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"aft/shared"
)

func TestLicense_Validate(t *testing.T) {
	license := new(Factory).License()

	require.NoError(t, license.Validate(false))
	require.ErrorIs(t, license.Validate(true), shared.ErrLicenseValidation)
}

func TestLicense_Hash(t *testing.T) {
	license := new(Factory).License()
	ctx := shared.Logger.WithContext(t.Context())

	hash, err := license.Hash(ctx)
	require.NoError(t, err)
	require.Len(t, hash, 32)

	license.ExpiresAt = license.ExpiresAt.Add(time.Second)
	hashAfter, err := license.Hash(ctx)
	require.NoError(t, err)
	require.NotEqual(t, hash, hashAfter)
}

func TestLicense_Sign_Verify(t *testing.T) {
	license := new(Factory).License()
	ctx := shared.Logger.WithContext(t.Context())
	publicKey, secretKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	require.Empty(t, license.Signature)

	t.Run("sign", func(t *testing.T) {
		err = license.Sign(ctx, secretKey)
		require.NoError(t, err)
	})

	t.Run("verify", func(t *testing.T) {
		err = license.Verify(ctx, publicKey)
		require.NoError(t, err)
	})

	t.Run("verify failure", func(t *testing.T) {
		license.ExpiresAt = license.ExpiresAt.Add(time.Second)
		err = license.Verify(ctx, publicKey)
		require.ErrorIs(t, err, shared.ErrLicenseVerification)
	})
}
