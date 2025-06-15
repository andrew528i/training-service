package rest

import (
	"github.com/google/uuid"
)

// TemplateMetadata represents metadata information for a template
type TemplateMetadata struct {
	Title       string `json:"title" example:"Phishing Awareness Training" description:"Template title"`
	SubTitle    string `json:"sub_title" example:"Learn to identify phishing attempts" description:"Template subtitle"`
	Description string `json:"description" example:"Interactive training module for phishing awareness" description:"Detailed template description"`
	ButtonText  string `json:"button_text" example:"Start Training" description:"Text for action button"`
} // @name TemplateMetadata

// TemplateContent represents content assets for a template
type TemplateContent struct {
	ImageUrl          string   `json:"image_url" example:"https://example.com/images/template1.jpg" description:"Main template image URL"`
	ThumbnailImageUrl string   `json:"thumbnail_image_url" example:"https://example.com/thumbnails/template1.jpg" description:"Template thumbnail image URL"`
	AndroidScreens    []string `json:"android_screens" example:"screen1.jpg,screen2.jpg" description:"List of Android screen images"`
	IosScreens        []string `json:"ios_screens" example:"screen1.jpg,screen2.jpg" description:"List of iOS screen images"`
} // @name TemplateContent

// TemplateStatistics represents usage statistics for a template
type TemplateStatistics struct {
	StartedCount   int `json:"started_count" example:"150" description:"Number of times template was started"`
	CompletedCount int `json:"completed_count" example:"120" description:"Number of times template was completed"`
} // @name TemplateStatistics

// Template represents a complete template with all its information
type Template struct {
	Id         uuid.UUID           `json:"id" example:"123e4567-e89b-12d3-a456-426614174000" description:"Unique template identifier" swaggertype:"string"`
	Metadata   *TemplateMetadata   `json:"metadata" description:"Template metadata information"`
	Content    *TemplateContent    `json:"content" description:"Template content and assets"`
	Statistics *TemplateStatistics `json:"statistics" description:"Template usage statistics"`
	Archived   bool                `json:"archived_at" example:"false" description:"Whether the template is archived"`
} // @name Template

// UpdateTemplateRequest represents the request body for updating a template
type UpdateTemplateRequest struct {
	Active   *bool             `json:"active,omitempty" example:"true" description:"Whether the template should be active (optional)"`
	Metadata *TemplateMetadata `json:"metadata,omitempty" description:"Updated template metadata (optional)"`
	Content  *TemplateContent  `json:"content,omitempty" description:"Updated template content (optional)"`
} // @name UpdateTemplateRequest

// TemplatesResponse represents the response containing a list of templates
type TemplatesResponse struct {
	Templates []Template `json:"templates" description:"List of templates"`
} // @name TemplatesResponse
