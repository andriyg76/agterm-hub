// Package store is the record: the hubs, the tasks, one log of everything said or reported, and the messages on their way.
package store

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite" // the driver
)

//go:embed schema.sql
var schema string

// versions has one script for each version of the schema, run in order from the one a file is at.
var versions = []string{schema}

// lockWait is how long a statement waits for another process, which can only be a reader or a backup.
const lockWait = 5 * time.Second

// ErrNewer is a record that a later version of the program wrote.
var ErrNewer = errors.New("the record was written by a newer version of agterm-hub")

// Store reads and writes the record. One process has one, and it is the only writer.
type Store struct {
	machine string
	write   *sqlx.DB // one connection, so writes queue in this process
	read    *sqlx.DB
	rev     atomic.Uint64
	now     func() float64
}

// Open opens the record, makes it when there is none and brings an older one up to date.
func Open(ctx context.Context, path, machine string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("make the folder of the record: %w", err)
	}
	// sqlite would create the file with the mode of the umask, and its -wal and -shm copy the mode of this one.
	// one that is there is left alone: closing a descriptor of it drops the locks this process holds on it
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600) //nolint:gosec // the path is the program's own
	switch {
	case err == nil:
		if err = f.Close(); err != nil {
			return nil, fmt.Errorf("create the record: %w", err)
		}
	case !errors.Is(err, os.ErrExist):
		return nil, fmt.Errorf("create the record: %w", err)
	}

	res := &Store{machine: machine, now: Now}
	if res.write, err = connect(path, "_txlock=immediate"); err != nil {
		return nil, err
	}
	res.write.SetMaxOpenConns(1)
	if err = res.upgrade(ctx); err != nil {
		return nil, errors.Join(err, res.write.Close())
	}
	if res.read, err = connect(path, "_pragma=query_only(1)"); err != nil {
		return nil, errors.Join(err, res.write.Close())
	}
	return res, nil
}

// OpenReadOnly opens a record that is there without ever changing it, for a command that runs beside the server.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	db, err := connect(path, "mode=ro")
	if err != nil {
		return nil, err
	}
	var version int
	if err = db.GetContext(ctx, &version, "PRAGMA user_version"); err != nil {
		return nil, errors.Join(fmt.Errorf("read the record: %w", err), db.Close())
	}
	if version != len(versions) {
		return nil, errors.Join(fmt.Errorf("the record has version %d and this program reads %d", version, len(versions)), db.Close())
	}
	return &Store{read: db, now: Now}, nil
}

// Close closes the record.
func (s *Store) Close() error {
	var errs []error
	for _, db := range []*sqlx.DB{s.read, s.write} {
		if db != nil {
			errs = append(errs, db.Close())
		}
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("close the record: %w", err)
	}
	return nil
}

// Rev changes with every write, so an answer made at one Rev is good for as long as it stays.
func (s *Store) Rev() uint64 { return s.rev.Load() }

// Machine is the name of this Mac in the record.
func (s *Store) Machine() string { return s.machine }

// Now is the present time as the record keeps it.
func Now() float64 { return float64(time.Now().UnixMicro()) / 1e6 }

// tx runs fn in one write transaction, which holds the lock from its start, so what fn reads stays true.
func (s *Store) tx(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	tx, err := s.write.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin a write: %w", err)
	}
	if err = fn(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit a write: %w", err)
	}
	s.rev.Add(1)
	return nil
}

func (s *Store) upgrade(ctx context.Context) error {
	if _, err := s.write.ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		return fmt.Errorf("set the journal of the record: %w", err)
	}
	return s.tx(ctx, func(tx *sqlx.Tx) error {
		var version int
		if err := tx.GetContext(ctx, &version, "PRAGMA user_version"); err != nil {
			return fmt.Errorf("read the version of the record: %w", err)
		}
		if version > len(versions) {
			return ErrNewer
		}
		for _, script := range versions[version:] {
			if _, err := tx.ExecContext(ctx, script); err != nil {
				return fmt.Errorf("upgrade the record: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version=%d", len(versions))); err != nil {
			return fmt.Errorf("set the version of the record: %w", err)
		}
		return nil
	})
}

func connect(path, params string) (*sqlx.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(%d)&%s", (&url.URL{Path: path}).EscapedPath(), lockWait.Milliseconds(), params)
	db, err := sqlx.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open the record: %w", err)
	}
	return db, nil
}
