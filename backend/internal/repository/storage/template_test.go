package storage

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"aft/backend/internal/domain"
	"aft/shared"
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
		templates, err := s.storage.QueryTemplates(s.Ctx)
		s.Require().NoError(err)
		s.Require().Len(templates, 1)
		s.Equal(template.Id, templates[0].Id)

		s.Run("query cached templates", func() {
			templates, err = s.storage.QueryTemplates(s.Ctx)
			s.Require().NoError(err)
			s.Require().Len(templates, 1)
			s.Equal(template.Id, templates[0].Id)
		})
	})
}

func TestTemplateStorageSuite(t *testing.T) {
	suite.Run(t, new(TemplateStorageSuite))
}
