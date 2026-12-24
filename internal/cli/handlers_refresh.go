package cli

import (
	"errors"
	"fmt"

	"task-todo/internal/refresh"
)

func init() {
	register("refresh", handleRefresh)
}

func handleRefresh(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick refresh does not accept positional arguments")
	}
	dir, err := e.resolveDataDir()
	if err != nil {
		return nil, newErr("DB_UNAVAILABLE", 3, "could not resolve data directory: %v", err)
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintln(e.out, "DRY-RUN: would ask the running app to reload its data")
		}
		return map[string]any{"dry_run": true, "action": "refresh"}, nil
	}
	if terr := refresh.Trigger(dir); terr != nil {
		switch {
		case errors.Is(terr, refresh.ErrNotRunning):
			return nil, newErr("APP_NOT_RUNNING", 1, "the KanTick app is not running").
				withHint("open the app first; CLI changes are already saved in the database")
		case errors.Is(terr, refresh.ErrUnauthorized):
			return nil, newErr("REFRESH_FAILED", 1, "the running app rejected the refresh token").
				withHint("restart the app so it publishes a new token")
		default:
			return nil, newErr("REFRESH_FAILED", 1, "could not refresh the app: %v", terr)
		}
	}
	if !e.jsonOut {
		fmt.Fprintln(e.out, "Running app refreshed")
	}
	return map[string]any{"refreshed": true}, nil
}
