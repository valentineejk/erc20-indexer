package handler

import (
	"context"

	dbq "github.com/valentineejk/erc20-indexer/internal/queries"
	"github.com/valentineejk/erc20-indexer/internal/repository/database"
)

type Handler struct {
	repo *database.Repository
}

func NewHandler(repo *database.Repository) *Handler {
	return &Handler{
		repo: repo,
	}
}

func (h *Handler) LastEvents(ctx context.Context, limit int32) ([]dbq.Erc20Transfer, error) {
	return h.repo.LastEvents(ctx, limit)
}
