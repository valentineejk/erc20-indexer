package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	abi "github.com/valentineejk/erc20-indexer"
	dbq "github.com/valentineejk/erc20-indexer/internal/queries"
)

type Repository struct {
	// Define fields here
	tdb     *pgxpool.Pool
	queries *dbq.Queries
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		tdb:     db,
		queries: dbq.New(db),
	}
}

func (q *Repository) SaveEvent(ctx context.Context, event *abi.Erc20Transfer) error {
	return q.queries.SaveTransfer(ctx, dbq.SaveTransferParams{
		Timestamp:    pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		Sender:       event.From.String(),
		Recipient:    event.To.String(),
		Amount:       pgtype.Numeric{Int: event.Value, Valid: true},
		TxHash:       event.Raw.TxHash.String(),
		TokenAddress: event.Raw.Address.String()})
}

func (q *Repository) LastEvents(ctx context.Context, limit int32) ([]dbq.Erc20Transfer, error) {
	return q.queries.GetLastEvents(ctx, limit)
}
