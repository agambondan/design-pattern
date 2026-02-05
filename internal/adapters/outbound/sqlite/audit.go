package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	_ "modernc.org/sqlite"
)

type Audit struct {
	db *sql.DB
}

func New(dsn string) (*Audit, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	a := &Audit{db: db}
	if err := a.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return a, nil
}

func (a *Audit) migrate(ctx context.Context) error {
	_, err := a.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS rpc_audit (
id INTEGER PRIMARY KEY AUTOINCREMENT,
service TEXT NOT NULL,
method TEXT NOT NULL,
request_json TEXT NOT NULL,
response_json TEXT NOT NULL,
created_at TEXT NOT NULL
)`)
	return err
}

func (a *Audit) SaveCall(ctx context.Context, service, method string, request, response any) error {
	reqJSON, err := json.Marshal(request)
	if err != nil {
		return err
	}
	respJSON, err := json.Marshal(response)
	if err != nil {
		return err
	}
	_, err = a.db.ExecContext(ctx, `INSERT INTO rpc_audit(service, method, request_json, response_json, created_at) VALUES (?, ?, ?, ?, ?)`,
		service, method, string(reqJSON), string(respJSON), time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

func (a *Audit) Ping(ctx context.Context) error { return a.db.PingContext(ctx) }
func (a *Audit) Close() error                   { return a.db.Close() }
func (a *Audit) Name() string                   { return "sqlite" }
