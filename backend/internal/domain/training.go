package domain

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
)

type TrainingStatus = string

const (
	TrainingStatusNew       = "new"
	TrainingStatusPending   = "pending"
	TrainingStatusCompleted = "completed"
)

type Training struct {
	Id          uuid.UUID
	TemplateId  uuid.UUID
	UserId      uuid.UUID
	Status      TrainingStatus
	CompletedAt *time.Time
}

func (s *Training) Validate() error {
	if s.TemplateId == uuid.Nil {
		return fmt.Errorf("%w: template not set", ErrTrainingValidate)
	}

	if s.UserId == uuid.Nil {
		return fmt.Errorf("%w: user not set", ErrTrainingValidate)
	}

	if s.Status == "" {
		s.Status = TrainingStatusNew
	}

	if s.Id == uuid.Nil {
		// Create byte seed from UserId and TemplateId
		seed := make([]byte, 0, 32) // 16 bytes + 16 bytes
		seed = append(seed, s.UserId[:]...)
		seed = append(seed, s.TemplateId[:]...)
		s.Id = uuid.NewSHA1(uuid.NameSpaceOID, seed)
	}

	return nil
}

type UpdateTrainingRequest struct {
	Id     uuid.UUID
	UserId uuid.UUID
	Status TrainingStatus
}

type CacheKey = [sha256.Size]byte

type GetTrainingsRequest struct {
	Ids         []uuid.UUID
	TemplateIds []uuid.UUID
	UserIds     []uuid.UUID
	Statuses    []TrainingStatus
}

func (s *GetTrainingsRequest) CacheKey() CacheKey {
	buf := make([]byte, 0)

	// ids
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(s.Ids)))
	sort.Slice(s.Ids, func(i, j int) bool {
		return s.Ids[i].String() < s.Ids[j].String()
	})
	for _, id := range s.Ids {
		buf = append(buf, id[:]...)
	}

	// template ids
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(s.TemplateIds)))
	sort.Slice(s.TemplateIds, func(i, j int) bool {
		return s.TemplateIds[i].String() < s.TemplateIds[j].String()
	})
	for _, id := range s.TemplateIds {
		buf = append(buf, id[:]...)
	}

	// user ids
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(s.UserIds)))
	sort.Slice(s.UserIds, func(i, j int) bool {
		return s.UserIds[i].String() < s.UserIds[j].String()
	})
	for _, id := range s.UserIds {
		buf = append(buf, id[:]...)
	}

	// statuses
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(s.Statuses)))
	sort.Slice(s.Statuses, func(i, j int) bool {
		return s.Statuses[i] < s.Statuses[j]
	})
	for _, status := range s.Statuses {
		buf = append(buf, []byte(status)...)
	}

	return sha256.Sum256(buf)
}

type TrainingStorage interface {
	CreateTraining(ctx context.Context, training *Training) error
	UpdateTraining(ctx context.Context, req *UpdateTrainingRequest) error
	Trainings(ctx context.Context, req *GetTrainingsRequest) ([]*Training, error)
	CountTrainings(ctx context.Context, req *GetTrainingsRequest) (int, error)
}

type TrainingService interface {
	Trainings(ctx context.Context, req *GetTrainingsRequest) ([]*Training, error)
}

type TrainingAppService interface {
	Trainings(ctx context.Context, req *GetTrainingsRequest) ([]*Training, error)
	UpdateTraining(ctx context.Context, req *UpdateTrainingRequest) (*Training, *Template, error)
	StartTraining(ctx context.Context, templateId, userId uuid.UUID) (*Training, *Template, error)
}
