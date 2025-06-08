package domain

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"

	"github.com/brianvoe/gofakeit"
	"github.com/google/uuid"
)

//go:embed test/image.jpeg
var imageData []byte

type Factory struct{}

func (s *Factory) Template() *Template {
	return &Template{
		Id: uuid.New(),
		Metadata: &TemplateMetadata{
			Title:       gofakeit.Sentence(3),
			SubTitle:    gofakeit.Sentence(5),
			Description: gofakeit.Sentence(8),
			ButtonText:  gofakeit.Word(),
		},
		Content: &TemplateContent{
			ImageUrl:          gofakeit.ImageURL(480, 480),
			ThumbnailImageUrl: gofakeit.ImageURL(860, 640),
			AndroidScreens:    []string{gofakeit.ImageURL(480, 640)},
			IosScreens:        []string{gofakeit.ImageURL(480, 640)},
		},
		Statistics: &TemplateStatistics{
			StartedCount:   gofakeit.Number(1, 10),
			CompletedCount: gofakeit.Number(1, 10),
		},
	}
}

func (s *Factory) TemplateArchive(template *Template) ([]byte, error) {
	buf := new(bytes.Buffer)
	archiveWriter := zip.NewWriter(buf)
	template.Statistics = nil

	writeFile := func(filename string, content []byte) error {
		file, err := archiveWriter.Create(filename)
		if err != nil {
			return err
		}
		_, err = file.Write(content)
		return err
	}

	// assets
	imageFilename := "asset/image.jpg"
	template.Content.ImageUrl = imageFilename
	if err := writeFile(imageFilename, imageData); err != nil {
		return nil, err
	}

	// index.html
	indexData := fmt.Sprintf(`<h1>This is template</h1>
<br>
<h2>%s</h2>
<img src="%s">`, template.Metadata.Title, imageFilename)
	if err := writeFile("index.html", []byte(indexData)); err != nil {
		return nil, err
	}

	// meta.json
	templateJson, err := json.Marshal(template)
	if err != nil {
		return nil, err
	}
	if err = writeFile("meta.json", templateJson); err != nil {
		return nil, err
	}

	// finalize result
	if err = archiveWriter.Close(); err != nil {
		return nil, err
	}

	archiveData, err := io.ReadAll(buf)
	if err != nil {
		return nil, err
	}

	return archiveData, nil
}
