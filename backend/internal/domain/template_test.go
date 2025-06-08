package domain

import (
	"path"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestTemplate_StaticPath(t *testing.T) {
	factory := new(Factory)
	template := factory.Template()
	staticFilePath := t.TempDir()
	templatePath, err := template.StaticPath(staticFilePath)
	require.NoError(t, err)
	expectedTemplatePath := path.Join(staticFilePath, template.Id.String())
	require.Equal(t, expectedTemplatePath, templatePath)
}

func TestTemplate_Validate(t *testing.T) {
	template := new(Template)
	require.Equal(t, template.Id, uuid.Nil)
	require.NoError(t, template.Validate())
	require.NotEqual(t, template.Id, uuid.Nil)
}
