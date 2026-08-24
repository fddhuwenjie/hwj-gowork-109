package sqlite

import (
	"context"

	"hwj-gowork-109/internal/domain"
)

// GetIdempotency 查询幂等键记录。
func (r *Repos) GetIdempotency(ctx context.Context, key string) (*domain.IdempotencyRecord, error) {
	var rec domain.IdempotencyRecord
	err := scanOne(r.q.QueryRowContext(ctx,
		`SELECT key, method, path, request_hash, status_code, response_json, created_at
		 FROM idempotency_keys WHERE key = ?`, key),
		&rec.Key, &rec.Method, &rec.Path, &rec.RequestHash, &rec.StatusCode, &rec.ResponseJSON, &rec.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// PutIdempotency 写入幂等键记录；键已存在返回 ErrDuplicate。
func (r *Repos) PutIdempotency(ctx context.Context, rec *domain.IdempotencyRecord) error {
	_, err := execInsert(ctx, r.q,
		`INSERT INTO idempotency_keys(key, method, path, request_hash, status_code, response_json, created_at)
		 VALUES(?,?,?,?,?,?,?)`,
		rec.Key, rec.Method, rec.Path, rec.RequestHash, rec.StatusCode, rec.ResponseJSON, rec.CreatedAt)
	return err
}
