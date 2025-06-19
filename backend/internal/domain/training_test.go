package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	sharedDomain "aft/shared/pkg/domain"
)

func TestTraining_Validate(t *testing.T) {
	user := new(sharedDomain.Factory).User()
	template := new(Factory).Template()
	training := new(Factory).Training(template.Id, user.Id)

	require.Equal(t, training.Id, uuid.Nil)
	require.Empty(t, training.Status)
	require.NoError(t, training.Validate())
	require.NotEmpty(t, training.Status)
	require.NotEqual(t, training.Id, uuid.Nil)
}
