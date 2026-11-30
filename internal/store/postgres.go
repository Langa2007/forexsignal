package store

import (
	"context"
	"encoding/json"
	"github.com/Langa2007/forex-signal-platform/internal/analysis"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct{ pool *pgxpool.Pool }

func NewPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	p, e := pgxpool.New(ctx, dsn)
	if e != nil {
		return nil, e
	}
	if e = p.Ping(ctx); e != nil {
		p.Close()
		return nil, e
	}
	_, e = p.Exec(ctx, `CREATE TABLE IF NOT EXISTS signals(id TEXT PRIMARY KEY, symbol TEXT NOT NULL, strategy TEXT NOT NULL, direction TEXT NOT NULL, generated_at TIMESTAMPTZ NOT NULL, payload JSONB NOT NULL)`)
	if e != nil {
		p.Close()
		return nil, e
	}
	return &Postgres{p}, nil
}
func (p *Postgres) SaveSignal(ctx context.Context, s analysis.Signal) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	_, e = p.pool.Exec(ctx, `INSERT INTO signals(id,symbol,strategy,direction,generated_at,payload) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(id) DO NOTHING`, s.ID, s.Symbol, s.Strategy, s.Direction, s.GeneratedAt, b)
	return e
}
func (p *Postgres) LatestSignals(ctx context.Context, n int) ([]analysis.Signal, error) {
	if n < 1 || n > 100 {
		n = 20
	}
	rows, e := p.pool.Query(ctx, `SELECT payload FROM signals ORDER BY generated_at DESC LIMIT $1`, n)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []analysis.Signal{}
	for rows.Next() {
		var b []byte
		if e = rows.Scan(&b); e != nil {
			return nil, e
		}
		var s analysis.Signal
		if e = json.Unmarshal(b, &s); e != nil {
			return nil, e
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
