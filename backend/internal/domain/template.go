package domain

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"path"
	"sort"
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
	Id         uuid.UUID
	Metadata   *TemplateMetadata
	Content    *TemplateContent
	Statistics *TemplateStatistics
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

type UpdateTemplateRequest struct {
	Id               uuid.UUID
	Metadata         *TemplateMetadata
	Content          *TemplateContent
	ArchivedAt       *time.Time
	UpdateArchivedAt bool
}

type QueryTemplatesRequest struct {
	Title string
}

type GetTemplatesRequest struct {
	Ids             []uuid.UUID
	IncludeArchived bool
}

func (s *GetTemplatesRequest) CacheKey() CacheKey {
	buf := make([]byte, 0)

	// ids
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(s.Ids)))
	sort.Slice(s.Ids, func(i, j int) bool {
		return s.Ids[i].String() < s.Ids[j].String()
	})
	for _, id := range s.Ids {
		buf = append(buf, id[:]...)
	}

	// include archived
	if s.IncludeArchived {
		buf = append(buf, 1)
	} else {
		buf = append(buf, 0)
	}

	return sha256.Sum256(buf)
}

type TemplateStorage interface {
	CreateTemplate(ctx context.Context, template *Template) error
	Templates(ctx context.Context, req *GetTemplatesRequest) ([]*Template, error)
	UpdateTemplate(ctx context.Context, req *UpdateTemplateRequest) (*Template, error)
}

type TemplateAppService interface {
	UploadTemplates(ctx context.Context, files [][]byte) ([]*Template, error)
	Templates(ctx context.Context) ([]*Template, error)
	UpdateTemplate(ctx context.Context, req *UpdateTemplateRequest) (*Template, error)
}
