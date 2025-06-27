package storage

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"
)

type JournalStorageSuite struct {
	shared.Suite[any]
	storage domain.JournalStorage
}

func (s *JournalStorageSuite) SetupSuite() {
	s.ClickhouseEnabled = true
	s.Suite.SetupSuite()
	s.storage = NewJournalStorage(s.ClickhouseConn)
}

func (s *JournalStorageSuite) TestCreateJournalEntry_GetJournalEntries() {
	userSession1 := new(domain.Factory).UserSession()
	userSession2 := new(domain.Factory).UserSession()

	entry1 := new(domain.Factory).UserSignInJournalEntry(userSession1)
	entry2 := new(domain.Factory).UserChangePasswordJournalEntry(userSession2)
	entry3 := new(domain.Factory).UserCreateJournalEntry(userSession2)

	s.Run("create journal entries", func() {
		err := s.storage.CreateJournalEntry(s.Ctx, entry1)
		s.NoError(err)
		s.NotEqual(uuid.Nil, entry1.Id)

		err = s.storage.CreateJournalEntry(s.Ctx, entry2)
		s.NoError(err)
		s.NotEqual(uuid.Nil, entry2.Id)

		err = s.storage.CreateJournalEntry(s.Ctx, entry3)
		s.NoError(err)
		s.NotEqual(uuid.Nil, entry3.Id)
	})

	s.Run("get all journal entries", func() {
		journalReq := &domain.GetJournalEntriesRequest{}
		entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Len(entries, 3)

		s.True(entries[0].CreatedAt.After(entries[1].CreatedAt) || entries[0].CreatedAt.Equal(entries[1].CreatedAt))
		s.True(entries[1].CreatedAt.After(entries[2].CreatedAt) || entries[1].CreatedAt.Equal(entries[2].CreatedAt))
	})

	s.Run("filter by user_id", func() {
		journalReq := &domain.GetJournalEntriesRequest{
			UserId: userSession1.User.Id,
		}
		entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Len(entries, 1)

		for _, entry := range entries {
			s.Equal(userSession1.User.Id, entry.UserSession.User.Id)
		}

		journalReq.UserId = userSession2.User.Id
		entries, err = s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Len(entries, 2)
		s.Equal(userSession2.User.Id, entries[0].UserSession.User.Id)
	})

	s.Run("filter by action", func() {
		journalReq := &domain.GetJournalEntriesRequest{
			Action: domain.JournalActionUserSignIn,
		}
		entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Len(entries, 1)
		s.Equal(domain.JournalActionUserSignIn, entries[0].Action)
	})

	s.Run("combined filters", func() {
		journalReq := &domain.GetJournalEntriesRequest{
			UserId: userSession2.User.Id,
			Action: domain.JournalActionUserChangePassword,
		}
		entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Len(entries, 1)
		s.Equal(userSession2.User.Id, entries[0].UserSession.User.Id)
		s.Equal(domain.JournalActionUserChangePassword, entries[0].Action)
	})

	s.Run("pagination", func() {
		journalReq := &domain.GetJournalEntriesRequest{}

		allEntries, err := s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Len(allEntries, 3)

		journalReq.Limit = 1
		entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Len(entries, 1)

		journalReq.Limit = 1
		journalReq.Offset = 1
		entries, err = s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Len(entries, 1)

		journalReq.Offset = 10
		entries, err = s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Empty(entries)
	})

	s.Run("non-existing user", func() {
		journalReq := &domain.GetJournalEntriesRequest{
			UserId: uuid.New(),
		}
		entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Empty(entries)
	})

	s.Run("non-existing action", func() {
		journalReq := &domain.GetJournalEntriesRequest{
			Action: "non_existing_action",
		}
		entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
		s.Require().NoError(err)
		s.Require().Empty(entries)
	})

	s.Run("date range filtering", func() {
		now := time.Now()
		oneHourAgo := now.Add(-1 * time.Hour)
		twoHoursAgo := now.Add(-2 * time.Hour)
		threeHoursAgo := now.Add(-3 * time.Hour)

		oldEntry := &domain.JournalEntry{
			UserSession: userSession1,
			Action:      domain.JournalActionUserCreate,
			Entity:      domain.JournalEntityUser,
			Description: "Old user creation",
			CreatedAt:   threeHoursAgo,
		}

		middleEntry := &domain.JournalEntry{
			UserSession: userSession2,
			Action:      domain.JournalActionUserCreate,
			Entity:      domain.JournalEntityUser,
			Description: "Middle user creation",
			CreatedAt:   twoHoursAgo,
		}

		recentEntry := &domain.JournalEntry{
			UserSession: userSession1,
			Action:      domain.JournalActionUserCreate,
			Entity:      domain.JournalEntityUser,
			Description: "Recent user creation",
			CreatedAt:   oneHourAgo,
		}

		err := s.storage.CreateJournalEntry(s.Ctx, oldEntry)
		s.NoError(err)
		err = s.storage.CreateJournalEntry(s.Ctx, middleEntry)
		s.NoError(err)
		err = s.storage.CreateJournalEntry(s.Ctx, recentEntry)
		s.NoError(err)

		s.Run("filter_by_created_at_gte", func() {
			filterTime := twoHoursAgo.Add(-1 * time.Second)
			journalReq := &domain.GetJournalEntriesRequest{
				Action:       domain.JournalActionUserCreate,
				CreatedAtGte: &filterTime,
			}
			entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
			s.Require().NoError(err)
			s.Require().GreaterOrEqual(len(entries), 2)

			if len(entries) >= 2 {
				s.True(entries[0].CreatedAt.After(entries[1].CreatedAt) || entries[0].CreatedAt.Equal(entries[1].CreatedAt))
			}
			for _, entry := range entries {
				s.True(entry.CreatedAt.After(filterTime) || entry.CreatedAt.Equal(filterTime))
			}
		})

		s.Run("filter_by_created_at_lte", func() {
			filterTime := twoHoursAgo.Add(1 * time.Second)
			journalReq := &domain.GetJournalEntriesRequest{
				Action:       domain.JournalActionUserCreate,
				CreatedAtLte: &filterTime,
			}
			entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
			s.Require().NoError(err)
			s.Require().Len(entries, 2)

			for _, entry := range entries {
				s.True(entry.CreatedAt.Before(filterTime) || entry.CreatedAt.Equal(filterTime))
			}
		})

		s.Run("filter_by_date_range", func() {
			fromTime := threeHoursAgo.Add(30 * time.Minute)
			toTime := oneHourAgo.Add(-30 * time.Minute)

			journalReq := &domain.GetJournalEntriesRequest{
				Action:       domain.JournalActionUserCreate,
				CreatedAtGte: &fromTime,
				CreatedAtLte: &toTime,
			}
			entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
			s.Require().NoError(err)
			s.Require().Len(entries, 1)

			s.Equal(middleEntry.Description, entries[0].Description)
			s.True(entries[0].CreatedAt.After(fromTime) || entries[0].CreatedAt.Equal(fromTime))
			s.True(entries[0].CreatedAt.Before(toTime) || entries[0].CreatedAt.Equal(toTime))
		})

		s.Run("date_range_with_no_results", func() {
			futureTime := now.Add(1 * time.Hour)
			journalReq := &domain.GetJournalEntriesRequest{
				Action:       domain.JournalActionUserCreate,
				CreatedAtGte: &futureTime,
			}
			entries, err := s.storage.JournalEntries(s.Ctx, journalReq)
			s.Require().NoError(err)
			s.Require().Empty(entries)
		})
	})
}

func TestJournalStorageSuite(t *testing.T) {
	suite.Run(t, new(JournalStorageSuite))
}
