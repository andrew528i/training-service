package storage

import (
	"time"

	"github.com/google/uuid"

	"aft/backend/internal/domain"
)

type templateMetadataDto struct {
	Title       string `json:"title"`
	SubTitle    string `json:"sub_title"`
	Description string `json:"description"`
	ButtonText  string `json:"button_text"`
}

type templateContentDto struct {
	ImageUrl          string   `json:"image_url"`
	ThumbnailImageUrl string   `json:"thumbnail_image_url"`
	AndroidScreens    []string `json:"android_screens"`
	IosScreens        []string `json:"ios_screens"`
}

type templateDto struct {
	Id         uuid.UUID            `db:"id"`
	Metadata   *templateMetadataDto `db:"metadata"`
	Content    *templateContentDto  `db:"content"`
	ArchivedAt *time.Time           `db:"archived_at"`
}

// Converter methods
func (dto *templateDto) toDomain() (*domain.Template, error) {
	template := &domain.Template{
		Id:         dto.Id,
		ArchivedAt: dto.ArchivedAt,
	}

	if dto.Metadata != nil {
		template.Metadata = &domain.TemplateMetadata{
			Title:       dto.Metadata.Title,
			SubTitle:    dto.Metadata.SubTitle,
			Description: dto.Metadata.Description,
			ButtonText:  dto.Metadata.ButtonText,
		}
	}

	if dto.Content != nil {
		template.Content = &domain.TemplateContent{
			ImageUrl:          dto.Content.ImageUrl,
			ThumbnailImageUrl: dto.Content.ThumbnailImageUrl,
			AndroidScreens:    dto.Content.AndroidScreens,
			IosScreens:        dto.Content.IosScreens,
		}
	}

	// Initialize statistics (not stored in database, computed on demand)
	template.Statistics = &domain.TemplateStatistics{
		StartedCount:   0,
		CompletedCount: 0,
	}

	return template, nil
}

func toDto(template *domain.Template) (*templateDto, error) {
	dto := &templateDto{
		Id:         template.Id,
		ArchivedAt: template.ArchivedAt,
	}

	if template.Metadata != nil {
		dto.Metadata = &templateMetadataDto{
			Title:       template.Metadata.Title,
			SubTitle:    template.Metadata.SubTitle,
			Description: template.Metadata.Description,
			ButtonText:  template.Metadata.ButtonText,
		}
	}

	if template.Content != nil {
		dto.Content = &templateContentDto{
			ImageUrl:          template.Content.ImageUrl,
			ThumbnailImageUrl: template.Content.ThumbnailImageUrl,
			AndroidScreens:    template.Content.AndroidScreens,
			IosScreens:        template.Content.IosScreens,
		}
	}

	return dto, nil
}
