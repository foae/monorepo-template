package handler

import (
	"monorepo-template/backend/services/example/core"
)

type Handler struct {
	svc     *core.Service
	envMode string
}

func New(svc *core.Service, envMode string) *Handler {
	return &Handler{
		svc:     svc,
		envMode: envMode,
	}
}
