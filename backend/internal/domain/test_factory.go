package domain

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"time"

	"github.com/brianvoe/gofakeit"
	"github.com/google/uuid"

	sharedDomain "aft/shared/pkg/domain"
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
	}
}

func (s *Factory) TemplateArchive(template *Template) ([]byte, error) {
	buf := new(bytes.Buffer)
	archiveWriter := zip.NewWriter(buf)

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

func (s *Factory) Training(templateId uuid.UUID, userId uuid.UUID) *Training {
	return &Training{
		TemplateId: templateId,
		UserId:     userId,
	}
}

func (s *Factory) AnalyticsMetric(userId uuid.UUID, templateId *uuid.UUID) *AnalyticsMetric {
	randomChoice := func(options []string) string {
		return options[rand.Intn(len(options)-1)]
	}

	sessionId := gofakeit.UUID()
	platform := randomChoice([]string{"ios", "android", "web"})
	eventType := randomChoice([]string{"SCREEN_VIEW", "NAVIGATION", "INTERACTION", "MEDIA", "SESSION"})

	screenId := gofakeit.Word()
	screenType := randomChoice([]string{"INTRO", "CONTENT", "QUIZ", "RESULT"})
	timeSpent := gofakeit.Uint32()
	isComplete := gofakeit.Bool()

	elementId := gofakeit.Word()
	elementType := randomChoice([]string{"BUTTON", "LINK", "VIDEO", "IMAGE"})
	interactionType := randomChoice([]string{"CLICK", "TAP", "SWIPE", "SCROLL"})
	interactionResult := randomChoice([]string{"SUCCESS", "FAILED", "CANCELLED"})
	timeToInteract := gofakeit.Uint32()

	mediaId := gofakeit.Word()
	mediaType := randomChoice([]string{"VIDEO", "AUDIO", "IMAGE"})
	playbackDuration := gofakeit.Uint32()

	completionStatus := randomChoice([]string{"COMPLETED", "PARTIAL", "ABANDONED"})
	deviceInfo := uuid.New().String()
	appVersion := gofakeit.StreetNumber()

	now := time.Now()

	return &AnalyticsMetric{
		UserId:         userId,
		SessionId:      &sessionId,
		TemplateId:     templateId,
		EventType:      eventType,
		EventTimestamp: gofakeit.DateRange(time.Now().Add(-24*time.Hour), time.Now()),
		Platform:       &platform,

		ScreenId:       &screenId,
		ScreenType:     &screenType,
		EntryTimestamp: &now,
		ExitTimestamp:  &now,
		TimeSpent:      &timeSpent,
		IsComplete:     &isComplete,

		NavigationType:      &eventType,
		NavigationTimestamp: &now,
		FromScreenId:        &screenId,
		ToScreenId:          &screenId,

		ElementId:         &elementId,
		ElementType:       &elementType,
		ActionTimestamp:   &now,
		InteractionType:   &interactionType,
		InteractionResult: &interactionResult,
		TimeToInteract:    &timeToInteract,

		MediaId:           &mediaId,
		MediaType:         &mediaType,
		PlaybackStarted:   &now,
		PlaybackCompleted: &now,
		PlaybackDuration:  &playbackDuration,

		CompletionStatus: &completionStatus,
		DeviceInfo:       &deviceInfo,
		AppVersion:       &appVersion,
	}
}

func (s *Factory) TemplateUploadJournalEntry(userSession *sharedDomain.UserSession) *sharedDomain.JournalEntry {
	return &sharedDomain.JournalEntry{
		Id:          uuid.New(),
		UserSession: userSession,
		Action:      JournalActionTemplateUpload,
		Entity:      JournalEntityTemplate,
		Description: "",
		Metadata: map[string]any{
			"size":  gofakeit.Number(10000, 20000),
			"title": gofakeit.Sentence(5),
		},
	}
}
