package tests

import (
	"os"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/suite"

	"aft/backend/internal/domain"
	"aft/backend/pkg/api_client"
)

type AdminTemplateSuite struct {
	ApiSuite
}

func (s *AdminTemplateSuite) TestTemplate_Upload_Get() {
	userApi, _ := s.UserApi()
	factory := new(domain.Factory)

	// Generate test templates
	template1 := factory.Template()
	template2 := factory.Template()

	// Generate template archives
	archive1, err := factory.TemplateArchive(template1)
	s.Require().NoError(err)

	archive2, err := factory.TemplateArchive(template2)
	s.Require().NoError(err)

	s.Run("upload", func() {
		// Create temporary files with proper names
		tmpFile1, err := os.CreateTemp("", "template1-*.zip")
		s.Require().NoError(err)
		defer os.Remove(tmpFile1.Name())
		defer tmpFile1.Close()

		tmpFile2, err := os.CreateTemp("", "template2-*.zip")
		s.Require().NoError(err)
		defer os.Remove(tmpFile2.Name())
		defer tmpFile2.Close()

		// Write archive data to files
		_, err = tmpFile1.Write(archive1)
		s.Require().NoError(err)
		_, err = tmpFile1.Seek(0, 0)
		s.Require().NoError(err)

		_, err = tmpFile2.Write(archive2)
		s.Require().NoError(err)
		_, err = tmpFile2.Seek(0, 0)
		s.Require().NoError(err)

		// Upload templates
		uploadResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateUploadPost(s.Ctx).
			Files([]*os.File{tmpFile1, tmpFile2}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Len(uploadResult.Templates, 2)

		// Verify uploaded template data
		s.Require().Equal(template1.Metadata.Title, *uploadResult.Templates[0].Metadata.Title)
		s.Require().Equal(template1.Metadata.SubTitle, *uploadResult.Templates[0].Metadata.SubTitle)
		s.Require().Equal(template1.Metadata.Description, *uploadResult.Templates[0].Metadata.Description)
		s.Require().Equal(template1.Metadata.ButtonText, *uploadResult.Templates[0].Metadata.ButtonText)
		s.Require().False(*uploadResult.Templates[0].Archived)

		s.Require().Equal(template2.Metadata.Title, *uploadResult.Templates[1].Metadata.Title)
		s.Require().Equal(template2.Metadata.SubTitle, *uploadResult.Templates[1].Metadata.SubTitle)
		s.Require().Equal(template2.Metadata.Description, *uploadResult.Templates[1].Metadata.Description)
		s.Require().Equal(template2.Metadata.ButtonText, *uploadResult.Templates[1].Metadata.ButtonText)
		s.Require().False(*uploadResult.Templates[1].Archived)
	})

	s.Run("list", func() {
		// Get templates list
		getResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().GreaterOrEqual(len(getResult.Templates), 2)

		// Verify at least our uploaded templates are in the list
		foundTemplate1 := false
		foundTemplate2 := false
		for _, template := range getResult.Templates {
			if *template.Metadata.Title == template1.Metadata.Title {
				foundTemplate1 = true
				s.Require().Equal(template1.Metadata.SubTitle, *template.Metadata.SubTitle)
				s.Require().Equal(template1.Metadata.Description, *template.Metadata.Description)
				s.Require().Equal(template1.Metadata.ButtonText, *template.Metadata.ButtonText)
				s.Require().False(*template.Archived)
			}
			if *template.Metadata.Title == template2.Metadata.Title {
				foundTemplate2 = true
				s.Require().Equal(template2.Metadata.SubTitle, *template.Metadata.SubTitle)
				s.Require().Equal(template2.Metadata.Description, *template.Metadata.Description)
				s.Require().Equal(template2.Metadata.ButtonText, *template.Metadata.ButtonText)
				s.Require().False(*template.Archived)
			}
		}
		s.Require().True(foundTemplate1, "template1 should be found in the list")
		s.Require().True(foundTemplate2, "template2 should be found in the list")
	})
}

func (s *AdminTemplateSuite) TestTemplate_Update() {
	userApi, _ := s.UserApi()
	factory := new(domain.Factory)

	// Upload a template first
	template := factory.Template()
	archive, err := factory.TemplateArchive(template)
	s.Require().NoError(err)

	tmpFile, err := os.CreateTemp("", "template-*.zip")
	s.Require().NoError(err)
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	_, err = tmpFile.Write(archive)
	s.Require().NoError(err)
	_, err = tmpFile.Seek(0, 0)
	s.Require().NoError(err)

	uploadResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateUploadPost(s.Ctx).
		Files([]*os.File{tmpFile}).
		Execute()
	s.Require().NoError(err)
	s.Require().Equal(fiber.StatusOK, resp.StatusCode)
	s.Require().Len(uploadResult.Templates, 1)

	templateId := *uploadResult.Templates[0].Id

	s.Run("metadata", func() {
		newTitle := "Updated Template Title"
		newSubTitle := "Updated Subtitle"
		newDescription := "Updated description for testing"
		newButtonText := "Updated Button"

		updateResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateIdPut(s.Ctx, templateId).
			Request(api_client.UpdateTemplateRequest{
				Metadata: &api_client.TemplateMetadata{
					Title:       &newTitle,
					SubTitle:    &newSubTitle,
					Description: &newDescription,
					ButtonText:  &newButtonText,
				},
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(templateId, *updateResult.Id)
		s.Require().Equal(newTitle, *updateResult.Metadata.Title)
		s.Require().Equal(newSubTitle, *updateResult.Metadata.SubTitle)
		s.Require().Equal(newDescription, *updateResult.Metadata.Description)
		s.Require().Equal(newButtonText, *updateResult.Metadata.ButtonText)
		s.Require().False(*updateResult.Archived)
	})

	s.Run("content", func() {
		newImageUrl := "https://example.com/new-image.jpg"
		newThumbnailUrl := "https://example.com/new-thumb.jpg"
		newAndroidScreens := []string{"android1.jpg", "android2.jpg"}
		newIosScreens := []string{"ios1.jpg", "ios2.jpg"}

		updateResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateIdPut(s.Ctx, templateId).
			Request(api_client.UpdateTemplateRequest{
				Content: &api_client.TemplateContent{
					ImageUrl:          &newImageUrl,
					ThumbnailImageUrl: &newThumbnailUrl,
					AndroidScreens:    newAndroidScreens,
					IosScreens:        newIosScreens,
				},
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(templateId, *updateResult.Id)
		s.Require().Equal(newImageUrl, *updateResult.Content.ImageUrl)
		s.Require().Equal(newThumbnailUrl, *updateResult.Content.ThumbnailImageUrl)
		s.Require().Equal(newAndroidScreens, updateResult.Content.AndroidScreens)
		s.Require().Equal(newIosScreens, updateResult.Content.IosScreens)
		s.Require().False(*updateResult.Archived)
	})

	s.Run("active", func() {
		// First archive the template
		active := false
		updateResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateIdPut(s.Ctx, templateId).
			Request(api_client.UpdateTemplateRequest{
				Active: &active,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(templateId, *updateResult.Id)
		s.Require().True(*updateResult.Archived)

		// Then reactivate the template
		active = true
		updateResult, resp, err = userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateIdPut(s.Ctx, templateId).
			Request(api_client.UpdateTemplateRequest{
				Active: &active,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(templateId, *updateResult.Id)
		s.Require().False(*updateResult.Archived)
	})
}

func (s *AdminTemplateSuite) TestTemplate_Archive() {
	userApi, _ := s.UserApi()
	factory := new(domain.Factory)

	// Upload templates first
	template1 := factory.Template()
	template2 := factory.Template()

	archive1, err := factory.TemplateArchive(template1)
	s.Require().NoError(err)

	archive2, err := factory.TemplateArchive(template2)
	s.Require().NoError(err)

	tmpFile1, err := os.CreateTemp("", "template1-*.zip")
	s.Require().NoError(err)
	defer os.Remove(tmpFile1.Name())
	defer tmpFile1.Close()

	tmpFile2, err := os.CreateTemp("", "template2-*.zip")
	s.Require().NoError(err)
	defer os.Remove(tmpFile2.Name())
	defer tmpFile2.Close()

	_, err = tmpFile1.Write(archive1)
	s.Require().NoError(err)
	_, err = tmpFile1.Seek(0, 0)
	s.Require().NoError(err)

	_, err = tmpFile2.Write(archive2)
	s.Require().NoError(err)
	_, err = tmpFile2.Seek(0, 0)
	s.Require().NoError(err)

	uploadResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateUploadPost(s.Ctx).
		Files([]*os.File{tmpFile1, tmpFile2}).
		Execute()
	s.Require().NoError(err)
	s.Require().Equal(fiber.StatusOK, resp.StatusCode)
	s.Require().Len(uploadResult.Templates, 2)

	template1Id := *uploadResult.Templates[0].Id
	template2Id := *uploadResult.Templates[1].Id

	s.Run("archive first template", func() {
		active := false
		archiveResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateIdPut(s.Ctx, template1Id).
			Request(api_client.UpdateTemplateRequest{
				Active: &active,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(template1Id, *archiveResult.Id)
		s.Require().True(*archiveResult.Archived)
		s.Require().Equal(template1.Metadata.Title, *archiveResult.Metadata.Title)
	})

	s.Run("verify archived status", func() {
		// Get all templates - both archived and active should appear
		getResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)

		var template1Found, template2Found bool
		for _, template := range getResult.Templates {
			if *template.Id == template1Id {
				template1Found = true
				s.Require().True(*template.Archived)
			}
			if *template.Id == template2Id {
				template2Found = true
				s.Require().False(*template.Archived)
			}
		}
		s.Require().True(template1Found)
		s.Require().True(template2Found)
	})

	s.Run("archive second template", func() {
		active := false
		archiveResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateIdPut(s.Ctx, template2Id).
			Request(api_client.UpdateTemplateRequest{
				Active: &active,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(template2Id, *archiveResult.Id)
		s.Require().True(*archiveResult.Archived)
		s.Require().Equal(template2.Metadata.Title, *archiveResult.Metadata.Title)
	})

	s.Run("filter archived", func() {
		// Get only archived templates
		templatesResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)

		// Both templates should now be archived
		var template1Found, template2Found bool
		for _, template := range templatesResult.Templates {
			s.Require().True(*template.Archived)
			if *template.Id == template1Id {
				template1Found = true
			}
			if *template.Id == template2Id {
				template2Found = true
			}
		}
		s.Require().True(template1Found)
		s.Require().True(template2Found)
	})

	s.Run("reactivate template", func() {
		// Reactivate the first template
		active := true
		reactivateResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateIdPut(s.Ctx, template1Id).
			Request(api_client.UpdateTemplateRequest{
				Active: &active,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(template1Id, *reactivateResult.Id)
		s.Require().False(*reactivateResult.Archived)
		s.Require().Equal(template1.Metadata.Title, *reactivateResult.Metadata.Title)

		// Verify the reactivated template appears in active templates
		activeResult, resp, err := userApi.AdminTemplateManagementAPI.ApiV1AdminTemplateGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)

		var template1Found bool
		for _, template := range activeResult.Templates {
			if *template.Id == template1Id {
				s.Require().False(*template.Archived)
				template1Found = true
				break
			}
		}
		s.Require().True(template1Found)
	})
}

func TestAdminTemplateSuite(t *testing.T) {
	suite.Run(t, new(AdminTemplateSuite))
}
