package job

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"github.com/rs/zerolog"
)

type Handlers struct {
	logger zerolog.Logger
}

func NewHandlers(logger zerolog.Logger) *Handlers {
	return &Handlers{logger: logger}
}

func (h *Handlers) HandleResourceCreated(ctx context.Context, t *asynq.Task) error {
	var payload ResourceCreatedPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshaling payload: %w", err)
	}

	h.logger.Info().
		Str("tenant_id", payload.TenantID.String()).
		Str("resource_id", payload.ResourceID.String()).
		Msg("processing resource created job")

	// TODO: implement actual processing logic
	return nil
}

func (h *Handlers) HandleWelcomeEmail(ctx context.Context, t *asynq.Task) error {
	var payload WelcomeEmailPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshaling payload: %w", err)
	}

	h.logger.Info().
		Str("tenant_id", payload.TenantID.String()).
		Str("user_id", payload.UserID.String()).
		Str("email", payload.Email).
		Msg("processing welcome email job")

	// TODO: implement actual email sending logic
	return nil
}
