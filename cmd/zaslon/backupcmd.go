package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/electronduke5/zaslon/internal/app"
	"github.com/electronduke5/zaslon/internal/backup"
	"github.com/electronduke5/zaslon/internal/ui"
)

// zaslon backup: copy chats now, or print where the copies are.
func backupCmd(args []string) error {
	if len(args) > 0 {
		if args[0] == "dir" {
			fmt.Println(app.BackupDir())
			return nil
		}
		return errors.New("usage: zaslon backup [dir]")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ru := ui.Lang == "ru"
	st, err := app.BackupNow(ctx)
	if errors.Is(err, app.ErrBackupBusy) {
		if ru {
			return errors.New("копирование уже идёт, попробуйте через минуту")
		}
		return err
	}
	if err != nil {
		return err
	}
	size := app.HumanSize(backup.Size(app.BackupDir()), ru)
	if ru {
		fmt.Printf("Чатов: %d, обновлено сейчас: %d (%s), не удалось: %d, за %s\nПапка: %s (%s)\n",
			st.Files, st.Copied, app.HumanSize(st.Bytes, true), st.Failed, st.Elapsed.Round(1e8), app.BackupDir(), size)
	} else {
		fmt.Printf("Chats: %d, updated now: %d (%s), failed: %d, in %s\nFolder: %s (%s)\n",
			st.Files, st.Copied, app.HumanSize(st.Bytes, false), st.Failed, st.Elapsed.Round(1e8), app.BackupDir(), size)
	}
	return nil
}
