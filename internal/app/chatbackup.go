package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"

	"github.com/electronduke5/zaslon/internal/backup"
)

// Chat backup: once an hour the protection process copies changed chats of
// Claude Code, Codex and Claude desktop (Code tab, Cowork) into BackupDir,
// compressed. See internal/backup.

const (
	backupEvery = time.Hour
	backupFirst = 2 * time.Minute // not right at login, when everything starts at once
)

func BackupDir() string { return filepath.Join(Dir(), "chat-backup") }

var ErrBackupBusy = errors.New("chat backup is already running")

// BackupNow runs one backup. Only one runs at a time (the app and
// `zaslon backup` share a lock file).
func BackupNow(ctx context.Context) (backup.Stats, error) {
	if err := os.MkdirAll(BackupDir(), 0o700); err != nil {
		return backup.Stats{}, err
	}
	lock := flock.New(filepath.Join(BackupDir(), ".lock"))
	ok, err := lock.TryLock()
	if err != nil {
		return backup.Stats{}, err
	}
	if !ok {
		return backup.Stats{}, ErrBackupBusy
	}
	defer lock.Unlock()
	home, err := os.UserHomeDir()
	if err != nil {
		return backup.Stats{}, err
	}
	return backup.Run(ctx, BackupDir(), backup.Sources(home))
}

// HumanSize prints bytes as "12 МБ" / "1.4 ГБ" style text.
func HumanSize(n int64, ru bool) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	if ru {
		units = []string{"Б", "КБ", "МБ", "ГБ", "ТБ"}
	}
	f, i := float64(n), 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i >= 3 {
		return fmt.Sprintf("%.1f %s", f, units[i])
	}
	return fmt.Sprintf("%.0f %s", f, units[i])
}

// backupLoop runs backups while enabled() says so, until ctx ends.
func backupLoop(ctx context.Context, enabled func() bool) {
	t := time.NewTimer(backupFirst)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if enabled() {
			st, err := BackupNow(ctx)
			switch {
			case err != nil && !errors.Is(err, context.Canceled):
				Logf("копия чатов: ошибка: %v", err)
			case st.Copied > 0 || st.Failed > 0:
				Logf("копия чатов: обновлено файлов %d (%s), не удалось %d, всего чатов %d",
					st.Copied, HumanSize(st.Bytes, true), st.Failed, st.Files)
			}
		}
		t.Reset(backupEvery)
	}
}
