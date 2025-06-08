package adapter

import (
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"aft/backend/internal/domain"
	"aft/shared"
)

func TestTemplateArchiveAdapter_ExtractArchive(t *testing.T) {
	ctx := shared.Logger.WithContext(t.Context())
	factory := new(domain.Factory)
	template := factory.Template()

	templateArchiveData, err := factory.TemplateArchive(template)
	require.NoError(t, err)

	staticFilePath := t.TempDir()
	adapter := NewTemplateArchiveAdapter(staticFilePath)

	templateExtracted, err := adapter.ExtractArchive(ctx, templateArchiveData)
	require.NoError(t, err)

	assert.Equal(t, template.Id, templateExtracted.Id)
	assert.False(t, strings.HasPrefix(templateExtracted.Content.ImageUrl, "http"))

	templateDir := path.Join(staticFilePath, template.Id.String())
	assert.DirExists(t, templateDir)
	imageFilename := path.Join(templateDir, template.Content.ImageUrl)
	assert.FileExists(t, imageFilename)
}
