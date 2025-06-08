package adapter

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path"
	"path/filepath"

	"aft/backend/internal/domain"
)

const metaFilename = "meta.json"

func NewTemplateArchiveAdapter(staticFilePath string) domain.TemplateArchiveAdapter {
	return &templateArchiveAdapter{
		staticFilePath: staticFilePath,
	}
}

type templateArchiveAdapter struct {
	staticFilePath string
}

func (s *templateArchiveAdapter) ExtractArchive(ctx context.Context, data []byte) (*domain.Template, error) {
	reader := bytes.NewReader(data)
	zipReader, err := zip.NewReader(reader, int64(len(data)))
	if err != nil {
		return nil, err
	}

	template, err := s.handleMeta(zipReader)
	if err != nil {
		return nil, err
	}

	if err = s.handleFiles(template, zipReader); err != nil {
		return nil, err
	}

	return template, nil
}

func (s *templateArchiveAdapter) handleMeta(reader *zip.Reader) (*domain.Template, error) {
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
		if err = template.Validate(); err != nil {
			return nil, err
		}
		return &template, nil
	}
	return nil, domain.ErrTemplateArchiveMetaNotFound
}

func (s *templateArchiveAdapter) handleFiles(template *domain.Template, reader *zip.Reader) error {
	templatePath := path.Join(s.staticFilePath, template.Id.String())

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
