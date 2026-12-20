package storage

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ServerSessionMerge updates one server_sessions row inside a transaction. The
// callback receives the stored value (or "" when the row is new) and returns the
// merged value. Rows are locked for the transaction so two replicas cannot
// read-modify-write the same anchor blob and silently drop each other's
// questions.
type ServerSessionMerge struct {
	Kind      string
	Key       string
	ExpiresAt string
	Merge     func(existing string) (string, error)
}

// ServerSessionMerger is the optional transactional merge seam.
type ServerSessionMerger interface {
	MergeServerSessions(ctx context.Context, updates []ServerSessionMerge) ([]string, error)
}

var _ ServerSessionMerger = (*SQLiteStore)(nil)
var _ ServerSessionMerger = (*PostgresStore)(nil)

func (s *SQLiteStore) MergeServerSessions(ctx context.Context, updates []ServerSessionMerge) ([]string, error) {
	return mergeServerSessions(ctx, s.db, updates, false)
}

func (s *PostgresStore) MergeServerSessions(ctx context.Context, updates []ServerSessionMerge) ([]string, error) {
	return mergeServerSessions(ctx, s.db, updates, true)
}

func mergeServerSessions(ctx context.Context, db *sql.DB, updates []ServerSessionMerge, postgres bool) ([]string, error) {
	if len(updates) == 0 {
		return nil, nil
	}
	for _, u := range updates {
		if u.Kind == "" || u.Key == "" || u.Merge == nil {
			return nil, fmt.Errorf("merge server sessions: kind, key and merge callback are required")
		}
	}
	if postgres && uniqueServerSessionUpdates(updates) {
		return mergeServerSessionsPostgres(ctx, db, updates)
	}
	return mergeServerSessionsRowByRow(ctx, db, updates, postgres)
}

// uniqueServerSessionUpdates reports whether every (kind, key) appears once.
// The batched Postgres path updates one value per pair; duplicate pairs keep
// the sequential path so each callback sees the previous result.
func uniqueServerSessionUpdates(updates []ServerSessionMerge) bool {
	type pair struct{ kind, key string }
	seen := make(map[pair]struct{}, len(updates))
	for _, u := range updates {
		p := pair{u.Kind, u.Key}
		if _, exists := seen[p]; exists {
			return false
		}
		seen[p] = struct{}{}
	}
	return true
}

// mergeServerSessionsPostgres merges up to batchSize rows with a fixed number
// of statements per batch instead of three round trips per row. Sorted locking
// keeps concurrent replicas in the same order. The first insert ensures rows
// exist; SELECT FOR UPDATE then returns the current committed value so a
// concurrent replica's merge is not overwritten; one UPDATE writes every
// merged value.
func mergeServerSessionsPostgres(ctx context.Context, db *sql.DB, updates []ServerSessionMerge) ([]string, error) {
	const batchSize = 100
	order := make([]int, len(updates))
	for i := range updates {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := updates[order[i]], updates[order[j]]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Key < b.Key
	})
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("merge server sessions: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Format(time.RFC3339)
	out := make([]string, len(updates))
	type pair struct{ kind, key string }
	for start := 0; start < len(order); start += batchSize {
		end := start + batchSize
		if end > len(order) {
			end = len(order)
		}
		chunk := order[start:end]

		// Ensure all rows exist in one statement. Existing rows keep their
		// value; ON CONFLICT DO NOTHING only creates missing pairs.
		insertArgs := make([]any, 0, len(chunk)*4)
		insertValues := make([]string, 0, len(chunk))
		for _, idx := range chunk {
			u := updates[idx]
			base := len(insertArgs)
			insertValues = append(insertValues, fmt.Sprintf("($%d, $%d, '', $%d, $%d)", base+1, base+2, base+3, base+4))
			insertArgs = append(insertArgs, u.Kind, u.Key, u.ExpiresAt, now)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO server_sessions (kind, key, value, expires_at, updated_at)
			VALUES `+strings.Join(insertValues, ", ")+`
			ON CONFLICT (kind, key) DO NOTHING
		`, insertArgs...); err != nil {
			return nil, fmt.Errorf("merge server sessions: ensure rows: %w", err)
		}

		// Lock every row in the batch in deterministic order and read the
		// committed values after any concurrent writer commits.
		selectArgs := make([]any, 0, len(chunk)*2)
		selectValues := make([]string, 0, len(chunk))
		for _, idx := range chunk {
			u := updates[idx]
			base := len(selectArgs)
			selectValues = append(selectValues, fmt.Sprintf("($%d, $%d)", base+1, base+2))
			selectArgs = append(selectArgs, u.Kind, u.Key)
		}
		rows, err := tx.QueryContext(ctx, `
			SELECT kind, key, value FROM server_sessions
			WHERE (kind, key) IN (`+strings.Join(selectValues, ", ")+`)
			ORDER BY kind, key
			FOR UPDATE
		`, selectArgs...)
		if err != nil {
			return nil, fmt.Errorf("merge server sessions: select rows: %w", err)
		}
		existing := make(map[pair]string, len(chunk))
		for rows.Next() {
			var kind, key, value string
			if err := rows.Scan(&kind, &key, &value); err != nil {
				rows.Close()
				return nil, fmt.Errorf("merge server sessions: scan rows: %w", err)
			}
			existing[pair{kind, key}] = value
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("merge server sessions: rows: %w", err)
		}
		rows.Close()

		updateArgs := make([]any, 0, len(chunk)*4+1)
		updateValues := make([]string, 0, len(chunk))
		for _, idx := range chunk {
			u := updates[idx]
			merged, err := u.Merge(existing[pair{u.Kind, u.Key}])
			if err != nil {
				return nil, fmt.Errorf("merge server sessions: merge: %w", err)
			}
			out[idx] = merged
			base := len(updateArgs)
			updateValues = append(updateValues, fmt.Sprintf("($%d::text, $%d::text, $%d::text, $%d::text)", base+1, base+2, base+3, base+4))
			updateArgs = append(updateArgs, u.Kind, u.Key, merged, u.ExpiresAt)
		}
		updateArgs = append(updateArgs, now)
		nowParam := len(updateArgs)
		if _, err := tx.ExecContext(ctx, `
			UPDATE server_sessions AS s
			SET value = v.value, expires_at = v.expires_at, updated_at = $`+fmt.Sprint(nowParam)+`
			FROM (VALUES `+strings.Join(updateValues, ", ")+`) AS v(kind, key, value, expires_at)
			WHERE s.kind = v.kind AND s.key = v.key
		`, updateArgs...); err != nil {
			return nil, fmt.Errorf("merge server sessions: update rows: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("merge server sessions: commit: %w", err)
	}
	return out, nil
}

func mergeServerSessionsRowByRow(ctx context.Context, db *sql.DB, updates []ServerSessionMerge, postgres bool) ([]string, error) {
	rebind := func(q string) string {
		if postgres {
			return rebindDollars(q)
		}
		return q
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("merge server sessions: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Format(time.RFC3339)
	selectQuery := rebind(`SELECT value FROM server_sessions WHERE kind = ? AND key = ?`)
	if postgres {
		selectQuery += ` FOR UPDATE`
	}
	out := make([]string, len(updates))
	for i, u := range updates {
		// Ensure a row exists so the read below can lock it. SQLite's
		// BEGIN IMMEDIATE already serialises writers; Postgres locks the row.
		if _, err := tx.ExecContext(ctx, rebind(`
			INSERT INTO server_sessions (kind, key, value, expires_at, updated_at)
			VALUES (?, ?, '', ?, ?)
			ON CONFLICT (kind, key) DO NOTHING
		`), u.Kind, u.Key, u.ExpiresAt, now); err != nil {
			return nil, fmt.Errorf("merge server sessions: ensure row: %w", err)
		}
		var existing string
		if err := tx.QueryRowContext(ctx, selectQuery, u.Kind, u.Key).Scan(&existing); err != nil {
			return nil, fmt.Errorf("merge server sessions: read current: %w", err)
		}
		merged, err := u.Merge(existing)
		if err != nil {
			return nil, fmt.Errorf("merge server sessions: merge: %w", err)
		}
		if merged != existing {
			if _, err := tx.ExecContext(ctx, rebind(`
				UPDATE server_sessions SET value = ?, expires_at = ?, updated_at = ?
				WHERE kind = ? AND key = ?
			`), merged, u.ExpiresAt, now, u.Kind, u.Key); err != nil {
				return nil, fmt.Errorf("merge server sessions: update: %w", err)
			}
		}
		out[i] = merged
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("merge server sessions: commit: %w", err)
	}
	return out, nil
}
