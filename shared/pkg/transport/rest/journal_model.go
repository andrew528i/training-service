package rest

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	sharedDomain "aft/shared/pkg/domain"
)

// JournalEntry represents a single audit log entry in the system
type JournalEntry struct {
	Id          uuid.UUID `json:"id" example:"123e4567-e89b-12d3-a456-426614174000" description:"Unique journal entry identifier" swaggertype:"string"`
	User        User      `json:"user" description:"Client who performed the action"`
	Action      string    `json:"action" example:"user_sign_in" description:"Action performed (user_sign_in, user_create, etc.)"`
	Entity      string    `json:"entity" example:"user" description:"Entity type affected (user, settings, license, etc.)"`
	Description string    `json:"description" example:"User john_doe signed in successfully" description:"Human-readable description of the action"`
	CreatedAt   time.Time `json:"created_at" example:"2024-01-01T12:00:00Z" description:"Timestamp when the action occurred"`
} // @name JournalEntry

// JournalEntriesResponse represents the response containing a list of journal entries
type JournalEntriesResponse struct {
	Entries    []JournalEntry `json:"entries" description:"List of journal entries"`
	Pagination Pagination     `json:"pagination" description:"Pagination information"`
} // @name JournalEntriesResponse

// NewJournalEntry converts domain JournalEntry to REST JournalEntry
func NewJournalEntry(domainEntry *sharedDomain.JournalEntry) *JournalEntry {
	return &JournalEntry{
		Id:          domainEntry.Id,
		User:        *NewUser(domainEntry.UserSession),
		Action:      domainEntry.Action,
		Entity:      domainEntry.Entity,
		Description: domainEntry.Description,
		CreatedAt:   domainEntry.CreatedAt,
	}
}

// NewJournalEntriesResponse creates a JournalEntriesResponse from domain entries and pagination
func NewJournalEntriesResponse(domainEntries []*sharedDomain.JournalEntry, pagination Pagination) *JournalEntriesResponse {
	entries := make([]JournalEntry, 0, len(domainEntries))
	for _, domainEntry := range domainEntries {
		entries = append(entries, *NewJournalEntry(domainEntry))
	}

	return &JournalEntriesResponse{
		Entries:    entries,
		Pagination: pagination,
	}
}

// NewGetJournalEntriesRequestFromQuery creates a domain GetJournalEntriesRequest from fiber query params
func NewGetJournalEntriesRequestFromQuery(c fiber.Ctx) (*sharedDomain.GetJournalEntriesRequest, error) {
	req := &sharedDomain.GetJournalEntriesRequest{}

	// Parse user ID
	if userIdStr := c.Query("user_id"); userIdStr != "" {
		if userId, err := uuid.Parse(userIdStr); err == nil {
			req.UserId = userId
		} else {
			return nil, err
		}
	}

	// Parse action
	if action := c.Query("action"); action != "" {
		req.Action = action
	}

	// Parse date filters
	if fromDate := c.Query("from_date"); fromDate != "" {
		if parsedTime, err := time.Parse(time.RFC3339, fromDate); err == nil {
			req.CreatedAtGte = &parsedTime
		} else {
			return nil, err
		}
	}

	if toDate := c.Query("to_date"); toDate != "" {
		if parsedTime, err := time.Parse(time.RFC3339, toDate); err == nil {
			req.CreatedAtLte = &parsedTime
		} else {
			return nil, err
		}
	}

	// Parse pagination
	pagination := NewPaginationFromRequest(c)
	req.Limit = pagination.Limit()
	req.Offset = pagination.Offset()

	return req, nil
}
