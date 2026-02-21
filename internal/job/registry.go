package job

import "github.com/hibiken/asynq"

func RegisterHandlers(mux *asynq.ServeMux, handlers *Handlers) {
	mux.HandleFunc(TypeResourceCreated, handlers.HandleResourceCreated)
	mux.HandleFunc(TypeWelcomeEmail, handlers.HandleWelcomeEmail)
}
