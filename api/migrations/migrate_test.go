package migrations

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

// This version was applied by the persistent dev watcher during implementation.
// Future changes belong in additive migrations, even before a release commit.
func TestAppliedMoneyMigrationIsImmutable(t *testing.T) {
	body, err := files.ReadFile("012_money.sql")
	if err != nil {
		t.Fatal(err)
	}
	const applied = "a6492a5a8d1b233013358a8f85cb8fac4d5ec7399eb93be94841272b29281172"
	if got := fmt.Sprintf("%x", sha256.Sum256(body)); got != applied {
		t.Fatalf("012_money.sql changed: got %s; add a new migration instead", got)
	}
}
