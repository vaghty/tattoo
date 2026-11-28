package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/media"
)

func mediaOperator(ctx context.Context, db *pgxpool.Pool, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: server media copy|verify|prune|export|import|gc|check")
	}
	objects, _, err := media.ObjectsFromEnv()
	if err != nil {
		return err
	}
	if objects == nil {
		return errors.New("media bucket configuration is required")
	}
	store := media.Store{DB: db, Objects: objects}
	var count int64
	switch args[0] {
	case "check":
		return objects.VerifyBucket(ctx)
	case "copy":
		count, err = store.CopyLegacy(ctx)
	case "verify":
		var inventory media.Inventory
		inventory, err = store.Verify(ctx)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(inventory)
	case "prune":
		count, err = store.PruneLegacy(ctx)
	case "export":
		return store.Export(ctx, os.Stdout)
	case "import":
		count, err = objects.Import(ctx, os.Stdin)
	case "gc":
		count, err = store.Collect(ctx)
	default:
		return errors.New("usage: server media copy|verify|prune|export|import|gc|check")
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(os.Stdout, "%s: %d files\n", args[0], count)
	return err
}
