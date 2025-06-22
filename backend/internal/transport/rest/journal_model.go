package rest

import (
	"time"

	"github.com/google/uuid"
)

// JournalEntry represents a single audit log entry in the system
type JournalEntry struct {
	Id          uuid.UUID      `json:"id" example:"123e4567-e89b-12d3-a456-426614174000" description:"Unique journal entry identifier" swaggertype:"string"`
	User        User           `json:"user" description:"Client who performed the action"`
	Action      string         `json:"action" example:"CREATE" description:"Action performed (CREATE, UPDATE, DELETE, LOGIN, etc.)"`
	Entity      string         `json:"entity" example:"USER" description:"Entity type affected (USER, TEMPLATE, LICENSE, etc.)"`
	Description string         `json:"description" example:"Client john_doe created new template 'Phishing Training'" description:"Human-readable description of the action"`
	Metadata    map[string]any `json:"metadata" description:"Additional metadata related to the action"`
	CreatedAt   time.Time      `json:"created_at" example:"2024-01-01T12:00:00Z" description:"Timestamp when the action occurred"`
} // @name JournalEntry

// JournalEntriesResponse represents the response containing a list of journal entries
type JournalEntriesResponse struct {
	Entries    []JournalEntry `json:"entries" description:"List of journal entries"`
	Pagination Pagination     `json:"pagination" description:"Pagination information"`
} // @name JournalEntriesResponse
