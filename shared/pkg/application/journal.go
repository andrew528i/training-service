package application

import (
	"context"

	"github.com/google/uuid"

	"aft/shared"
	"aft/shared/pkg/domain"
)

func NewJournalAppService(
	journalStorage domain.JournalStorage,
	userAppService domain.UserAppService,
) domain.JournalAppService {
	return &journalAppService{
		journalStorage: journalStorage,
		userAppService: userAppService,
	}
}

type journalAppService struct {
	journalStorage domain.JournalStorage
	userAppService domain.UserAppService
}

func (s *journalAppService) CreateJournalEntry(ctx context.Context, entry *domain.JournalEntry) error {
	return s.journalStorage.CreateJournalEntry(ctx, entry)
}

func (s *journalAppService) JournalEntries(ctx context.Context, req *domain.GetJournalEntriesRequest) ([]*domain.JournalEntry, error) {
	entries, err := s.journalStorage.JournalEntries(ctx, req)
	if err != nil {
		return nil, err
	}

	// enrich entities with user session
	usersReq := &domain.GetUsersRequest{Ids: shared.Map(entries, func(e *domain.JournalEntry) uuid.UUID {
		return e.UserSession.User.Id
	})}
	users, err := s.userAppService.Users(ctx, usersReq)
	if err != nil {
		return nil, err
	}
	userMap := make(map[uuid.UUID]*domain.UserSession)
	for i := range users {
		userMap[users[i].User.Id] = users[i]
	}

	for i := range entries {
		entries[i].UserSession = userMap[entries[i].UserSession.User.Id]
	}

	return entries, nil
}
