package db

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	commonRepoPg "github.com/rendau/ruto/internal/domain/common/repo/pg"
	"github.com/rendau/ruto/internal/domain/seenpath/model"
)

const (
	// maxRowsPerEndpoint stops the table from growing forever under URL scans:
	// once an endpoint has this many paths, only the known ones keep counting.
	maxRowsPerEndpoint = 5000

	listLimit = 5000

	addSQL = `
		INSERT INTO seen_path (endpoint_id, method, path, app_id, hits, hits_not_found, first_seen_at, last_seen_at, sample)
		SELECT $1, $2, $3, $4, $5, $6, $7, $7, $8
		WHERE EXISTS (SELECT 1 FROM seen_path WHERE endpoint_id = $1 AND method = $2 AND path = $3)
		   OR (SELECT count(*) FROM seen_path WHERE endpoint_id = $1) < $9
		ON CONFLICT (endpoint_id, method, path) DO UPDATE SET
			app_id         = EXCLUDED.app_id,
			hits           = seen_path.hits + EXCLUDED.hits,
			hits_not_found = seen_path.hits_not_found + EXCLUDED.hits_not_found,
			sample         = CASE WHEN EXCLUDED.last_seen_at >= seen_path.last_seen_at THEN EXCLUDED.sample ELSE seen_path.sample END,
			last_seen_at   = GREATEST(seen_path.last_seen_at, EXCLUDED.last_seen_at)`

	listSQL = `
		SELECT app_id, endpoint_id, method, path, hits, hits_not_found, first_seen_at, last_seen_at, sample
		FROM seen_path
		WHERE app_id = $1
		ORDER BY hits DESC, path, method
		LIMIT $2`

	listByPathsSQL = `
		SELECT app_id, endpoint_id, method, path, hits, hits_not_found, first_seen_at, last_seen_at, sample
		FROM seen_path
		WHERE app_id = $1
		  AND (method, path) IN (SELECT * FROM unnest($2::text[], $3::text[]))
		ORDER BY path, method, endpoint_id`

	deleteByAppSQL = `DELETE FROM seen_path WHERE app_id = $1`

	// app_id keeps a caller with access to one app from deleting rows of another.
	deleteItemsSQL = `
		DELETE FROM seen_path
		WHERE app_id = $1
		  AND (endpoint_id, method, path) IN (SELECT * FROM unnest($2::text[], $3::text[], $4::text[]))`
)

// Repo joins the transaction stored in ctx, so a change request deletes rows
// together with its other operations (and its dry run deletes nothing).
type Repo struct {
	*commonRepoPg.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepoPg.NewBase(con)}
}

// Add merges the counters into the stored ones. It is all-or-nothing, so a
// gateway may safely resend the whole report after a failure. Rows go in key
// order, so concurrent reports of several gateways lock them in the same
// order and do not deadlock.
func (r *Repo) Add(ctx context.Context, items []*model.SeenPath) error {
	if len(items) == 0 {
		return nil
	}

	sorted := slices.SortedFunc(slices.Values(items), func(a, b *model.SeenPath) int {
		return cmp.Or(
			cmp.Compare(a.EndpointId, b.EndpointId),
			cmp.Compare(a.Method, b.Method),
			cmp.Compare(a.Path, b.Path),
		)
	})

	batch := &pgx.Batch{}
	for _, item := range sorted {
		batch.Queue(addSQL,
			item.EndpointId, item.Method, item.Path, item.AppId,
			item.Hits, item.HitsNotFound, item.LastSeenAt, item.Sample,
			maxRowsPerEndpoint,
		)
	}

	err := pgx.BeginFunc(ctx, r.Con, func(tx pgx.Tx) error {
		return tx.SendBatch(ctx, batch).Close()
	})
	if err != nil {
		return fmt.Errorf("send batch: %w", err)
	}

	return nil
}

func (r *Repo) ListByApp(ctx context.Context, appId string) ([]*model.SeenPath, error) {
	return r.list(ctx, listSQL, appId, listLimit)
}

func (r *Repo) ListByPaths(ctx context.Context, appId string, keys []*model.PathKey) ([]*model.SeenPath, error) {
	if len(keys) == 0 {
		return nil, nil
	}

	return r.list(ctx, listByPathsSQL, appId,
		lo.Map(keys, func(v *model.PathKey, _ int) string { return v.Method }),
		lo.Map(keys, func(v *model.PathKey, _ int) string { return v.Path }),
	)
}

func (r *Repo) list(ctx context.Context, query string, args ...any) ([]*model.SeenPath, error) {
	rows, err := r.Txm.GetConnection(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}

	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*model.SeenPath, error) {
		item := &model.SeenPath{}
		scanErr := row.Scan(
			&item.AppId, &item.EndpointId, &item.Method, &item.Path,
			&item.Hits, &item.HitsNotFound, &item.FirstSeenAt, &item.LastSeenAt, &item.Sample,
		)
		return item, scanErr
	})
	if err != nil {
		return nil, fmt.Errorf("collect rows: %w", err)
	}

	return items, nil
}

func (r *Repo) DeleteItems(ctx context.Context, appId string, keys []*model.SeenPathKey) error {
	if len(keys) == 0 {
		return nil
	}

	_, err := r.Txm.GetConnection(ctx).Exec(ctx, deleteItemsSQL, appId,
		lo.Map(keys, func(v *model.SeenPathKey, _ int) string { return v.EndpointId }),
		lo.Map(keys, func(v *model.SeenPathKey, _ int) string { return v.Method }),
		lo.Map(keys, func(v *model.SeenPathKey, _ int) string { return v.Path }),
	)
	if err != nil {
		return fmt.Errorf("exec: %w", err)
	}

	return nil
}

func (r *Repo) DeleteByApp(ctx context.Context, appId string) error {
	if _, err := r.Txm.GetConnection(ctx).Exec(ctx, deleteByAppSQL, appId); err != nil {
		return fmt.Errorf("exec: %w", err)
	}
	return nil
}
