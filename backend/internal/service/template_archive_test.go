package service

import (
	"context"
	"path"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"aft/backend/internal/domain"
	"aft/shared"
	sharedDomain "aft/shared/pkg/domain"
)

func newMockedSettings(staticPath string) *mockedSettings {
	return &mockedSettings{staticPath: staticPath}
}

type mockedSettings struct {
	sharedDomain.SettingsStorage
	staticPath string
}

func (s *mockedSettings) SystemSettings(ctx context.Context) (*sharedDomain.SystemSettings, error) {
	return &sharedDomain.SystemSettings{
		Ldap:             false,
		StaticBaseUrl:    gofakeit.URL(),
		StaticVolumePath: s.staticPath,
	}, nil
}

func TestTemplateArchivehService_ExtractArchive(t *testing.T) {
	ctx := shared.Logger.WithContext(t.Context())
	factory := new(domain.Factory)
	template := factory.Template()

	templateArchiveData, err := factory.TemplateArchive(template)
	require.NoError(t, err)

	settingsStorage := newMockedSettings(t.TempDir())
	systemSettings, err := settingsStorage.SystemSettings(ctx)
	require.NoError(t, err)

	adapter := NewTemplateArchiveService(settingsStorage)

	templateExtracted, err := adapter.ExtractArchive(ctx, templateArchiveData)
	require.NoError(t, err)

	assert.Equal(t, template.Id, templateExtracted.Id)
	assert.False(t, strings.HasPrefix(templateExtracted.Content.ImageUrl, "http"))

	templateDir := path.Join(systemSettings.StaticVolumePath, template.Id.String())
	assert.DirExists(t, templateDir)
	imageFilename := path.Join(templateDir, template.Content.ImageUrl)
	assert.FileExists(t, imageFilename)
}
