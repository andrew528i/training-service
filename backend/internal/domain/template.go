package domain

import (
	"context"
	"path"
	"time"

	"github.com/google/uuid"
)

type TemplateMetadata struct {
	Title       string
	SubTitle    string
	Description string
	ButtonText  string
}

type TemplateContent struct {
	ImageUrl          string
	ThumbnailImageUrl string
	AndroidScreens    []string
	IosScreens        []string
}

type TemplateStatistics struct {
	StartedCount   int
	CompletedCount int
}

type Template struct {
	Id       uuid.UUID
	Metadata *TemplateMetadata
	Content  *TemplateContent
	//Statistics *TemplateStatistics
	ArchivedAt *time.Time
}

func (s *Template) Validate() error {
	if s.Id == uuid.Nil {
		s.Id = uuid.New()
	}

	return nil
}

func (s *Template) StaticPath(staticFilePath string) (templatePath string, err error) {
	if err = s.Validate(); err != nil {
		return
	}

	templatePath = path.Join(staticFilePath, s.Id.String())
	return
}

type TemplateArchiveService interface {
	ExtractArchive(ctx context.Context, data []byte) (*Template, error)
}

type TemplateStorage interface {
	CreateTemplate(ctx context.Context, template *Template) error
	Templates(ctx context.Context) ([]*Template, error)
}

type TemplateAppService interface {
	UploadTemplates(ctx context.Context, files [][]byte) ([]*Template, error)
	GetTemplates(ctx context.Context) ([]*Template, error)
}
