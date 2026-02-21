package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/rs/zerolog/log"

	"portfolio-api/internal/job"
	"portfolio-api/internal/model"
	"portfolio-api/internal/repository"
	"portfolio-api/internal/tenant"
)

type ResourceService struct {
	repo      *repository.ResourceRepository
	jobClient *asynq.Client
}

func NewResourceService(repo *repository.ResourceRepository, jobClient *asynq.Client) *ResourceService {
	return &ResourceService{repo: repo, jobClient: jobClient}
}

type CreateResourceInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateResourceInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s *ResourceService) List(ctx context.Context) ([]model.Resource, error) {
	return s.repo.List(ctx)
}

func (s *ResourceService) GetByID(ctx context.Context, id uuid.UUID) (*model.Resource, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ResourceService) Create(ctx context.Context, input CreateResourceInput) (*model.Resource, error) {
	res := &model.Resource{
		Name:        input.Name,
		Description: input.Description,
		Status:      "active",
	}
	if err := s.repo.Create(ctx, res); err != nil {
		return nil, fmt.Errorf("creating resource: %w", err)
	}

	tenantID := tenant.MustFromContext(ctx)
	task, err := job.NewResourceCreatedTask(tenantID, res.ID)
	if err == nil {
		if _, err := s.jobClient.Enqueue(task); err != nil {
			log.Warn().Err(err).Msg("failed to enqueue resource created job")
		}
	}

	return res, nil
}

func (s *ResourceService) Update(ctx context.Context, id uuid.UUID, input UpdateResourceInput) (*model.Resource, error) {
	res, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("getting resource: %w", err)
	}
	if res == nil {
		return nil, fmt.Errorf("resource not found")
	}

	res.Name = input.Name
	res.Description = input.Description
	res.Status = input.Status

	if err := s.repo.Update(ctx, res); err != nil {
		return nil, fmt.Errorf("updating resource: %w", err)
	}
	return res, nil
}

func (s *ResourceService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
