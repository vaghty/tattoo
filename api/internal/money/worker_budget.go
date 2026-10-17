package money

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrWorkerCapacity = errors.New("money.worker_pool_requires_two_connections")
var ErrWorkerPoolChanged = errors.New("money.worker_pool_changed")

// ValidateWorkerPool also protects operator/direct callers that bypass serve
// configuration. A worker retains one session connection and needs another.
func ValidateWorkerPool(pool *pgxpool.Pool) error {
	if pool == nil || pool.Config().MaxConns < 2 {
		return ErrWorkerCapacity
	}
	return nil
}

// AcquireWorker is shared by money and campaign Process calls. authConfig owns
// one *Store per pool and gives campaign that same pointer; do not copy Store or
// construct independent stores over its pool. No global registry owns the pool.
func (s *Store) AcquireWorker(ctx context.Context) (func(), error) {
	if s == nil || s.DB == nil {
		return nil, ErrWorkerCapacity
	}
	s.workerOnce.Do(func() {
		s.workerPool = s.DB
		if ValidateWorkerPool(s.DB) == nil {
			s.workerSlots = make(chan struct{}, min(2, int(s.DB.Config().MaxConns)-1))
		}
	})
	if s.workerPool != s.DB {
		return nil, ErrWorkerPoolChanged
	}
	if s.workerSlots == nil {
		return nil, ErrWorkerCapacity
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case s.workerSlots <- struct{}{}:
		return func() { <-s.workerSlots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
