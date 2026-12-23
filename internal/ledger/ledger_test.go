package ledger

import (
	"errors"
	"math"
	"path/filepath"
	"sync"
	"testing"

	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
)

func TestLedger(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "wallet.sqlite")
	db, err := sqlitedb.OpenFile(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrations[0].Up(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	l := Ledger{DB: db, Initial: 100}

	// 100 金币并发扣 20 笔 10 金币，只能成功 10 笔。
	var group sync.WaitGroup
	var mu sync.Mutex
	succeeded := 0
	for i := range 20 {
		group.Go(func() {
			ok, _, err := l.Post(ctx, Entry{User: "qq:1", Amount: -10, Plugin: "shop", Key: string(rune('a' + i))})
			if err != nil {
				t.Error(err)
			}
			if ok {
				mu.Lock()
				succeeded++
				mu.Unlock()
			}
		})
	}
	group.Wait()
	if succeeded != 10 {
		t.Fatalf("debits succeeded = %d, want 10", succeeded)
	}

	// 重启后重放同一笔入账，只记账一次；内容不同则拒绝，不同插件互不影响。
	credit := Entry{User: "qq:1", Amount: 80, Plugin: "checkin", Key: "day-1"}
	if ok, after, err := l.Post(ctx, credit); !ok || after != 80 || err != nil {
		t.Fatal(ok, after, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if l.DB, err = sqlitedb.OpenFile(ctx, path); err != nil {
		t.Fatal(err)
	}
	defer l.DB.Close()
	if ok, after, err := l.Post(ctx, credit); !ok || after != 80 || err != nil {
		t.Fatal(ok, after, err)
	}
	conflicting := credit
	conflicting.Amount = 81
	if _, _, err := l.Post(ctx, conflicting); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	other := credit
	other.Plugin = "other"
	if _, after, err := l.Post(ctx, other); after != 160 || err != nil {
		t.Fatal(after, err)
	}

	// 溢出和余额不足都不改变余额。
	if _, _, err := l.Post(ctx, Entry{User: "qq:1", Amount: math.MaxInt64, Plugin: "x", Key: "1"}); !errors.Is(err, ErrOverflow) {
		t.Fatal(err)
	}
	if ok, after, err := l.Post(ctx, Entry{User: "qq:1", Amount: -161, Plugin: "x", Key: "2"}); ok || after != 160 || err != nil {
		t.Fatal(ok, after, err)
	}
	entries, err := l.Entries(ctx, "qq:1", 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	var sum int64
	for _, e := range entries {
		sum += e.Amount
	}
	if sum != 160 || len(entries) != 13 {
		t.Fatalf("sum = %d, entries = %d", sum, len(entries))
	}
}
