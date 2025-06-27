package storage

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"aft/backend/internal/domain"
	"aft/shared"

	"github.com/google/uuid"
)

type TemplateStorageSuite struct {
	shared.Suite[any]
	storage domain.TemplateStorage
}

func (s *TemplateStorageSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.Suite.SetupSuite()
	s.storage = NewTemplateStorage(s.PostgresConn)
}

func (s *TemplateStorageSuite) TestCreateTemplate_QueryTemplates() {
	template := new(domain.Factory).Template()

	s.Run("create template", func() {
		err := s.storage.CreateTemplate(s.Ctx, template)
		s.Require().NoError(err)
	})

	s.Run("query templates", func() {
		templates, err := s.storage.Templates(s.Ctx, &domain.GetTemplatesRequest{
			IncludeArchived: false,
		})
		s.Require().NoError(err)
		s.Require().Len(templates, 1)
		s.Equal(template.Id, templates[0].Id)

		s.Run("query cached templates", func() {
			templates, err = s.storage.Templates(s.Ctx, &domain.GetTemplatesRequest{
				IncludeArchived: false,
			})
			s.Require().NoError(err)
			s.Require().Len(templates, 1)
			s.Equal(template.Id, templates[0].Id)
		})
	})
}

func (s *TemplateStorageSuite) TestUpdateTemplate() {
	initialTemplate := new(domain.Factory).Template()

	s.Run("create initial template", func() {
		err := s.storage.CreateTemplate(s.Ctx, initialTemplate)
		s.Require().NoError(err)
	})

	s.Run("update metadata only", func() {
		newMetadata := &domain.TemplateMetadata{
			Title:       "Updated Template",
			SubTitle:    "Updated subtitle",
			Description: "Updated description",
			ButtonText:  "Updated button",
		}

		req := &domain.UpdateTemplateRequest{
			Id:       initialTemplate.Id,
			Metadata: newMetadata,
		}

		updatedTemplate, err := s.storage.UpdateTemplate(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().NotNil(updatedTemplate)

		s.Equal(initialTemplate.Id, updatedTemplate.Id)
		s.Equal(newMetadata.Title, updatedTemplate.Metadata.Title)
		s.Equal(newMetadata.SubTitle, updatedTemplate.Metadata.SubTitle)
		s.Equal(newMetadata.Description, updatedTemplate.Metadata.Description)
		s.Equal(newMetadata.ButtonText, updatedTemplate.Metadata.ButtonText)

		// Content should remain unchanged
		s.Equal(initialTemplate.Content.ImageUrl, updatedTemplate.Content.ImageUrl)
		s.Equal(initialTemplate.Content.ThumbnailImageUrl, updatedTemplate.Content.ThumbnailImageUrl)
		s.Equal(initialTemplate.ArchivedAt, updatedTemplate.ArchivedAt)
	})

	s.Run("update content only", func() {
		newContent := &domain.TemplateContent{
			ImageUrl:          "https://example.com/new-image.jpg",
			ThumbnailImageUrl: "https://example.com/new-thumb.jpg",
			AndroidScreens:    []string{"screen1.jpg", "screen2.jpg"},
			IosScreens:        []string{"ios1.jpg", "ios2.jpg"},
		}

		req := &domain.UpdateTemplateRequest{
			Id:      initialTemplate.Id,
			Content: newContent,
		}

		updatedTemplate, err := s.storage.UpdateTemplate(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().NotNil(updatedTemplate)

		s.Equal(initialTemplate.Id, updatedTemplate.Id)
		s.Equal(newContent.ImageUrl, updatedTemplate.Content.ImageUrl)
		s.Equal(newContent.ThumbnailImageUrl, updatedTemplate.Content.ThumbnailImageUrl)
		s.Equal(newContent.AndroidScreens, updatedTemplate.Content.AndroidScreens)
		s.Equal(newContent.IosScreens, updatedTemplate.Content.IosScreens)

		// Metadata should remain from previous update
		s.Equal("Updated Template", updatedTemplate.Metadata.Title)
		s.Equal("Updated description", updatedTemplate.Metadata.Description)
		s.Equal(initialTemplate.ArchivedAt, updatedTemplate.ArchivedAt)
	})

	s.Run("update archived_at only", func() {
		now := time.Now()
		req := &domain.UpdateTemplateRequest{
			Id:               initialTemplate.Id,
			ArchivedAt:       &now,
			UpdateArchivedAt: true,
		}

		updatedTemplate, err := s.storage.UpdateTemplate(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().NotNil(updatedTemplate)

		s.Equal(initialTemplate.Id, updatedTemplate.Id)
		s.Require().NotNil(updatedTemplate.ArchivedAt)
		s.WithinDuration(now, *updatedTemplate.ArchivedAt, time.Second)

		// Other fields should remain from previous updates
		s.Equal("Updated Template", updatedTemplate.Metadata.Title)
		s.Equal("https://example.com/new-image.jpg", updatedTemplate.Content.ImageUrl)
	})

	s.Run("update all fields", func() {
		newMetadata := &domain.TemplateMetadata{
			Title:       "Fully Updated Template",
			SubTitle:    "Fully updated subtitle",
			Description: "Fully updated description",
			ButtonText:  "Fully updated button",
		}

		newContent := &domain.TemplateContent{
			ImageUrl:          "https://example.com/final-image.jpg",
			ThumbnailImageUrl: "https://example.com/final-thumb.jpg",
			AndroidScreens:    []string{"final1.jpg", "final2.jpg"},
			IosScreens:        []string{"final_ios1.jpg", "final_ios2.jpg"},
		}

		futureTime := time.Now().Add(24 * time.Hour)
		req := &domain.UpdateTemplateRequest{
			Id:               initialTemplate.Id,
			Metadata:         newMetadata,
			Content:          newContent,
			ArchivedAt:       &futureTime,
			UpdateArchivedAt: true,
		}

		updatedTemplate, err := s.storage.UpdateTemplate(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().NotNil(updatedTemplate)

		s.Equal(initialTemplate.Id, updatedTemplate.Id)
		s.Equal(newMetadata.Title, updatedTemplate.Metadata.Title)
		s.Equal(newMetadata.SubTitle, updatedTemplate.Metadata.SubTitle)
		s.Equal(newMetadata.Description, updatedTemplate.Metadata.Description)
		s.Equal(newMetadata.ButtonText, updatedTemplate.Metadata.ButtonText)
		s.Equal(newContent.ImageUrl, updatedTemplate.Content.ImageUrl)
		s.Equal(newContent.ThumbnailImageUrl, updatedTemplate.Content.ThumbnailImageUrl)
		s.Equal(newContent.AndroidScreens, updatedTemplate.Content.AndroidScreens)
		s.Equal(newContent.IosScreens, updatedTemplate.Content.IosScreens)
		s.Require().NotNil(updatedTemplate.ArchivedAt)
		s.WithinDuration(futureTime, *updatedTemplate.ArchivedAt, time.Second)
	})

	s.Run("update non-existent template", func() {
		nonExistentId := uuid.New()
		req := &domain.UpdateTemplateRequest{
			Id: nonExistentId,
			Metadata: &domain.TemplateMetadata{
				Title: "Should not work",
			},
		}

		_, err := s.storage.UpdateTemplate(s.Ctx, req)
		s.Require().Error(err)
	})

	s.Run("update with nil values should not change fields", func() {
		// Create a fresh template for this test
		freshTemplate := new(domain.Factory).Template()
		err := s.storage.CreateTemplate(s.Ctx, freshTemplate)
		s.Require().NoError(err)

		// Update with all nil values
		req := &domain.UpdateTemplateRequest{
			Id:         freshTemplate.Id,
			Metadata:   nil,
			Content:    nil,
			ArchivedAt: nil,
		}

		updatedTemplate, err := s.storage.UpdateTemplate(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().NotNil(updatedTemplate)

		// All fields should remain unchanged
		s.Equal(freshTemplate.Id, updatedTemplate.Id)
		s.Equal(freshTemplate.Metadata.Title, updatedTemplate.Metadata.Title)
		s.Equal(freshTemplate.Metadata.Description, updatedTemplate.Metadata.Description)
		s.Equal(freshTemplate.Content.ImageUrl, updatedTemplate.Content.ImageUrl)
		s.Equal(freshTemplate.Content.ThumbnailImageUrl, updatedTemplate.Content.ThumbnailImageUrl)
		s.Equal(freshTemplate.ArchivedAt, updatedTemplate.ArchivedAt)
	})

	s.Run("cache is cleared after update", func() {
		// First query to populate cache
		templates, err := s.storage.Templates(s.Ctx, &domain.GetTemplatesRequest{
			IncludeArchived: false,
		})
		s.Require().NoError(err)
		s.Require().NotEmpty(templates)

		// Update a template
		req := &domain.UpdateTemplateRequest{
			Id: templates[0].Id,
			Metadata: &domain.TemplateMetadata{
				Title:       "Cache Test Template",
				Description: "Testing cache invalidation",
			},
		}

		_, err = s.storage.UpdateTemplate(s.Ctx, req)
		s.Require().NoError(err)

		// Query again to verify cache was cleared and data is fresh
		templatesAfterUpdate, err := s.storage.Templates(s.Ctx, &domain.GetTemplatesRequest{
			IncludeArchived: false,
		})
		s.Require().NoError(err)
		s.Require().NotEmpty(templatesAfterUpdate)

		// Find the updated template
		var foundUpdated bool
		for _, template := range templatesAfterUpdate {
			if template.Id == templates[0].Id {
				s.Equal("Cache Test Template", template.Metadata.Title)
				foundUpdated = true
				break
			}
		}
		s.True(foundUpdated, "Updated template should be found in fresh query")
	})
}

func TestTemplateStorageSuite(t *testing.T) {
	suite.Run(t, new(TemplateStorageSuite))
}
