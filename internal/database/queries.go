package database

import (
	"github.com/CS50X-RGB/payments/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewQueries(pool *pgxpool.Pool) *db.Queries {
	return db.New(pool)
}

func NewQueriesFromTx(tx pgx.Tx) *db.Queries {
	return db.New(tx)
}
