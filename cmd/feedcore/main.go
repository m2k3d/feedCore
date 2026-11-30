package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/m2k3d/feedCore/src/scheduling"
	"github.com/m2k3d/feedCore/src/storage"
)

const usage = `Usage:
  feedcore schedule set <interval>
  feedcore schedule show
  feedcore db check
  feedcore run

Use a positive duration such as 30m or 2h.
`

var errInvalidCommand = errors.New("invalid command. Run feedcore -h or --help for usage")

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(usage)
		return
	}

	if err := run(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 1 && args[0] == "run" {
		return runScheduler()
	}
	if len(args) == 2 && args[0] == "db" && args[1] == "check" {
		return withPostgres(func(ctx context.Context, db *sql.DB) error {
			var count int64
			if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sources").Scan(&count); err != nil {
				return fmt.Errorf("read sources: %w", err)
			}
			_, err := fmt.Printf("PostgreSQL ready. Sources: %d\n", count)
			return err
		})
	}

	if len(args) < 2 || args[0] != "schedule" {
		return errInvalidCommand
	}

	switch args[1] {
	case "set":
		if len(args) != 3 {
			return errInvalidCommand
		}
		path, err := scheduleConfigPath()
		if err != nil {
			return err
		}
		if err := scheduling.SaveInterval(path, args[2]); err != nil {
			return err
		}
		return nil

	case "show":
		if len(args) != 2 {
			return errInvalidCommand
		}
		path, err := scheduleConfigPath()
		if err != nil {
			return err
		}
		interval, err := scheduling.LoadInterval(path)
		if errors.Is(err, fs.ErrNotExist) {
			return errors.New("collection interval is not set. Run feedcore schedule set 30m")
		}
		if err != nil {
			return err
		}
		if _, err := fmt.Println(interval); err != nil {
			return err
		}
		return nil

	default:
		return errInvalidCommand
	}
}

func runScheduler() error {
	path, err := scheduleConfigPath()
	if err != nil {
		return err
	}
	interval, err := scheduling.LoadInterval(path)
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New("collection interval is not set. Run feedcore schedule set 30m")
	}
	if err != nil {
		return err
	}

	return withPostgres(func(ctx context.Context, _ *sql.DB) error {
		return scheduling.Run(ctx, interval, func(context.Context) {
			log.Print("scheduled task started")
		})
	})
}

func withPostgres(use func(context.Context, *sql.DB) error) (err error) {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		return errors.New("set DATABASE_URL to connect to an existing PostgreSQL database")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := storage.OpenPostgres(ctx, dsn)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, db.Close())
	}()
	return use(ctx, db)
}

func scheduleConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate user configuration directory: %w", err)
	}
	return filepath.Join(dir, "feedcore", "schedule.json"), nil
}
