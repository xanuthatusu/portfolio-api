package job

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

const (
	TypeResourceCreated = "resource:created"
	TypeWelcomeEmail    = "email:welcome"
)

type ResourceCreatedPayload struct {
	TenantID   uuid.UUID `json:"tenant_id"`
	ResourceID uuid.UUID `json:"resource_id"`
}

type WelcomeEmailPayload struct {
	TenantID uuid.UUID `json:"tenant_id"`
	UserID   uuid.UUID `json:"user_id"`
	Email    string    `json:"email"`
}

func NewResourceCreatedTask(tenantID, resourceID uuid.UUID) (*asynq.Task, error) {
	payload, err := json.Marshal(ResourceCreatedPayload{
		TenantID:   tenantID,
		ResourceID: resourceID,
	})
	if err != nil {
		return nil, fmt.Errorf("marshaling payload: %w", err)
	}
	return asynq.NewTask(TypeResourceCreated, payload), nil
}

func NewWelcomeEmailTask(tenantID, userID uuid.UUID, email string) (*asynq.Task, error) {
	payload, err := json.Marshal(WelcomeEmailPayload{
		TenantID: tenantID,
		UserID:   userID,
		Email:    email,
	})
	if err != nil {
		return nil, fmt.Errorf("marshaling payload: %w", err)
	}
	return asynq.NewTask(TypeWelcomeEmail, payload), nil
}
