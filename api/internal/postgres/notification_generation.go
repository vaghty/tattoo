package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// LockNotificationOwnerGeneration serializes committed generation allocation
// and initial fanout high-water capture for exactly one realm/owner. The
// caller must not perform external I/O while holding this transaction lock.
// Registration takes its active session row first, then this lock, then
// installation and token locks. Fanout snapshot takes its job row first,
// then this lock; it MUST release this lock before creating delivery rows
// whose session foreign key takes an implicit key-share lock.
func LockNotificationOwnerGeneration(ctx context.Context, tx pgx.Tx, realm string, actor int64) error {
	if (realm != "provider" && realm != "customer") || actor < 1 {
		return errors.New("notification.invalid_owner_scope")
	}
	key := fmt.Sprintf("notification-generation-owner:%s:%d", realm, actor)
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, key)
	return err
}
