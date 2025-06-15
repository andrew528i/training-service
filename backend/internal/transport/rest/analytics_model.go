package rest

import "time"

// Metric represents a comprehensive analytics metric entry for user interactions and behavior tracking
type Metric struct {
	ID             string    `json:"id,omitempty" example:"metric_123456" description:"Unique metric identifier"`
	UserID         string    `json:"user_id" example:"user_789" description:"ID of the user who generated this metric" binding:"required"`
	SessionID      string    `json:"session_id,omitempty" example:"session_abc123" description:"Session identifier for grouping related metrics"`
	TemplateID     string    `json:"template_id,omitempty" example:"template_def456" description:"ID of the template being used"`
	EventType      string    `json:"event_type" example:"SCREEN_VIEW" description:"Type of event (SCREEN_VIEW, NAVIGATION, INTERACTION, MEDIA_PLAY, etc.)" binding:"required"`
	EventTimestamp time.Time `json:"event_timestamp,omitempty" example:"2024-01-01T12:00:00Z" description:"Timestamp when the event occurred"`
	Platform       string    `json:"platform,omitempty" example:"android" description:"Platform where the event occurred (android, ios, web)"`

	// Screen usage metrics
	ScreenID       *string    `json:"screen_id,omitempty" example:"screen_intro" description:"Unique identifier of the screen"`
	ScreenType     *string    `json:"screen_type,omitempty" example:"training" description:"Type of screen (training, quiz, info, etc.)"`
	EntryTimestamp *time.Time `json:"entry_timestamp,omitempty" example:"2024-01-01T12:00:00Z" description:"When user entered the screen"`
	ExitTimestamp  *time.Time `json:"exit_timestamp,omitempty" example:"2024-01-01T12:05:00Z" description:"When user exited the screen"`
	TimeSpent      *uint32    `json:"time_spent,omitempty" example:"300" description:"Time spent on screen in seconds"`
	IsComplete     *bool      `json:"is_complete,omitempty" example:"true" description:"Whether the screen was completed"`

	// Navigation metrics
	NavigationType      *string    `json:"navigation_type,omitempty" example:"FORWARD" description:"Type of navigation (FORWARD, BACKWARD, JUMP)"`
	NavigationTimestamp *time.Time `json:"navigation_timestamp,omitempty" example:"2024-01-01T12:05:00Z" description:"When navigation occurred"`
	FromScreenID        *string    `json:"from_screen_id,omitempty" example:"screen_intro" description:"Screen navigated from"`
	ToScreenID          *string    `json:"to_screen_id,omitempty" example:"screen_quiz" description:"Screen navigated to"`

	// Interactive element metrics
	ElementID         *string    `json:"element_id,omitempty" example:"button_next" description:"ID of the interactive element"`
	ElementType       *string    `json:"element_type,omitempty" example:"button" description:"Type of element (button, link, input, etc.)"`
	ActionTimestamp   *time.Time `json:"action_timestamp,omitempty" example:"2024-01-01T12:02:30Z" description:"When the interaction occurred"`
	InteractionType   *string    `json:"interaction_type,omitempty" example:"click" description:"Type of interaction (click, tap, swipe, etc.)"`
	InteractionResult *string    `json:"interaction_result,omitempty" example:"success" description:"Result of the interaction (success, error, timeout)"`
	TimeToInteract    *uint32    `json:"time_to_interact,omitempty" example:"15" description:"Time taken to interact with element in seconds"`

	// Media metrics
	MediaID           *string    `json:"media_id,omitempty" example:"video_training_001" description:"ID of the media content"`
	MediaType         *string    `json:"media_type,omitempty" example:"video" description:"Type of media (video, audio, image)"`
	PlaybackStarted   *time.Time `json:"playback_started,omitempty" example:"2024-01-01T12:03:00Z" description:"When media playback started"`
	PlaybackCompleted *time.Time `json:"playback_completed,omitempty" example:"2024-01-01T12:08:00Z" description:"When media playback completed"`
	PlaybackDuration  *uint32    `json:"playback_duration,omitempty" example:"300" description:"Duration of media playback in seconds"`

	// Session metrics
	CompletionStatus *string `json:"completion_status,omitempty" example:"completed" description:"Status of session completion (started, in_progress, completed, abandoned)"`
	DeviceInfo       *string `json:"device_info,omitempty" example:"iPhone 14 Pro" description:"Device information"`
	AppVersion       *string `json:"app_version,omitempty" example:"1.2.3" description:"Application version"`

	CreatedAt time.Time `json:"created_at,omitempty" example:"2024-01-01T12:00:00Z" description:"When the metric was recorded"`
} // @name Metric

// MetricsResponse represents the response containing a list of metrics with pagination
type MetricsResponse struct {
	Metrics    []Metric   `json:"metrics" description:"List of analytics metrics"`
	Pagination Pagination `json:"pagination" description:"Pagination information"`
} // @name MetricsResponse
