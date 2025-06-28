package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path"
	"path/filepath"

	"github.com/rs/zerolog"

	"aft/backend/internal/domain"
	sharedDomain "aft/shared/pkg/domain"
)

const metaFilename = "meta.json"

func NewTemplateArchiveService(settingsStorage sharedDomain.SettingsStorage) domain.TemplateArchiveService {
	return &templateArchiveService{
		settingsStorage: settingsStorage,
	}
}

type templateArchiveService struct {
	settingsStorage sharedDomain.SettingsStorage
}

func (s *templateArchiveService) ExtractArchive(ctx context.Context, data []byte) (*domain.Template, error) {
	reader := bytes.NewReader(data)
	zipReader, err := zip.NewReader(reader, int64(len(data)))
	if err != nil {
		return nil, err
	}

	template, err := s.handleMeta(ctx, zipReader)
	if err != nil {
		return nil, err
	}

	if err = s.handleFiles(ctx, template, zipReader); err != nil {
		return nil, err
	}

	return template, nil
}

func (s *templateArchiveService) handleMeta(ctx context.Context, reader *zip.Reader) (*domain.Template, error) {
	for _, file := range reader.File {
		if file.Name != metaFilename {
			continue
		}
		var template domain.Template
		fileReader, err := file.Open()
		if err != nil {
			return nil, err
		}
		fileData, err := io.ReadAll(fileReader)
		if err != nil {
			return nil, err
		}
		if err = json.Unmarshal(fileData, &template); err != nil {
			return nil, err
		}
		zerolog.Ctx(ctx).
			Debug().
			Str("template_id", template.Id.String()).
			Str("title", template.Metadata.Title).
			Msg("extracted archive meta")
		if err = template.Validate(); err != nil {
			return nil, err
		}
		return &template, nil
	}
	return nil, domain.ErrTemplateArchiveMetaNotFound
}

func (s *templateArchiveService) handleFiles(ctx context.Context, template *domain.Template, reader *zip.Reader) error {
	var systemSettings sharedDomain.SystemSettings
	if err := s.settingsStorage.Settings(ctx, sharedDomain.SettingsCategorySystem, &systemSettings); err != nil {
		return err
	}

	if err := systemSettings.Validate(); err != nil {
		return err
	}

	templatePath := path.Join(systemSettings.StaticVolumePath, template.Id.String())

	// clean old template
	if _, err := os.Stat(templatePath); !os.IsNotExist(err) {
		if err = os.RemoveAll(templatePath); err != nil {
			return err
		}
	}

	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		fileReader, err := file.Open()
		if err != nil {
			return err
		}
		fileData, err := io.ReadAll(fileReader)
		if err != nil {
			return err
		}

		destinationFilename := path.Join(templatePath, file.Name)

		zerolog.Ctx(ctx).
			Debug().
			Str("template_id", template.Id.String()).
			Str("source", file.Name).
			Str("destination", destinationFilename).
			Msg("extract template file")

		// destination path
		if err = os.MkdirAll(filepath.Dir(destinationFilename), os.ModePerm); err != nil {
			return err
		}

		// destination file
		f, err := os.Create(destinationFilename)
		if err != nil {
			return err
		}

		if _, err = f.Write(fileData); err != nil {
			return err
		}

		if err = fileReader.Close(); err != nil {
			return err
		}
	}
	return nil
}
