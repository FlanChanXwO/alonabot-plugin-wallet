// Package ledger 保存账户余额和永久流水，是唯一读写钱包数据库的地方。
//
// 余额和流水总在同一事务内更新，余额不会小于 0，流水写入后不修改也不删除。
package ledger

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
)

// ErrConflict 表示同一交易号已用于不同的用户或金额。
var ErrConflict = errors.New("transaction key was already used with different content")

// ErrOverflow 表示入账后余额超出 int64。
var ErrOverflow = errors.New("balance would overflow")

// openingReason 是开户流水在账单中的说明。
const openingReason = "初始余额"

// Migrations 建立账户表和流水表。plugin 与 key 共同标识一笔交易，调账没有 key，不参与去重。
// 正式发布后不要修改已有的迁移，表结构变化时在末尾追加新的 ID。
var Migrations = []sqlitedb.Migration{{ID: 1, Up: func(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
CREATE TABLE accounts (
	user TEXT PRIMARY KEY,
	balance INTEGER NOT NULL CHECK (balance >= 0)
);
CREATE TABLE entries (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user TEXT NOT NULL REFERENCES accounts (user),
	amount INTEGER NOT NULL,
	balance INTEGER NOT NULL,
	plugin TEXT NOT NULL,
	key TEXT,
	reason TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	UNIQUE (plugin, key)
);
CREATE INDEX entries_user ON entries (user, id);`)
	return err
}}}

// Entry 是一条流水，Amount 为正表示入账，为负表示扣款。
type Entry struct {
	User    string // 带平台标识的用户 ID。
	Amount  int64
	Balance int64     // 记账后的余额，写入时忽略。
	Plugin  string    // 发起记账的插件。
	Key     string    // 发起插件自定的交易号，空值不参与去重。
	Reason  string    // 显示在账单中的说明。
	Time    time.Time // 写入时忽略。
}

// Ledger 读写一个钱包数据库，可以并发使用。
type Ledger struct {
	DB      *sql.DB
	Initial int64 // 新账户的初始余额。
}

// Open 返回当前插件的账本，初始余额取自配置。连接由 SDK 管理，不需要关闭。
func Open(ctx context.Context, cfg config.Config) (Ledger, error) {
	db, err := sqlitedb.Open(ctx)
	return Ledger{DB: db, Initial: cfg.Int("initial_balance")}, err
}

// Balance 返回用户余额，没有账户时先开户。
func (l Ledger) Balance(ctx context.Context, user string) (balance int64, err error) {
	err = l.transact(ctx, func(tx *sql.Tx) error {
		balance, err = l.open(ctx, tx, user)
		return err
	})
	return balance, err
}

// Post 记一笔账并返回记账后的余额。余额不足时返回 applied=false 和当前余额，不写流水。
//
// 相同 Plugin 和 Key 的交易只记一次，重复提交返回首次记账后的余额，
// 内容不同时返回 ErrConflict。入账后超出上限时返回 ErrOverflow。
func (l Ledger) Post(ctx context.Context, e Entry) (applied bool, balance int64, err error) {
	err = l.transact(ctx, func(tx *sql.Tx) error {
		// 1. 重放已完成的交易，返回当时的结果。
		var user string
		var amount int64
		err := tx.QueryRowContext(ctx, "SELECT user, amount, balance FROM entries WHERE plugin = ? AND key = ?", e.Plugin, nullable(e.Key)).
			Scan(&user, &amount, &balance)
		if err == nil {
			if user != e.User || amount != e.Amount {
				return ErrConflict
			}
			applied = true
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		// 2. 校验余额后同时更新账户和流水。
		if balance, err = l.open(ctx, tx, e.User); err != nil {
			return err
		}
		if e.Amount > 0 && balance > math.MaxInt64-e.Amount {
			return ErrOverflow
		}
		if balance+e.Amount < 0 {
			return nil
		}
		balance += e.Amount
		if _, err := tx.ExecContext(ctx, "UPDATE accounts SET balance = ? WHERE user = ?", balance, e.User); err != nil {
			return err
		}
		applied = true
		return record(ctx, tx, e, balance)
	})
	if err != nil {
		return false, 0, err
	}
	return applied, balance, nil
}

// Entries 按时间倒序返回用户的流水，跳过最近的 offset 条，最多返回 limit 条。
func (l Ledger) Entries(ctx context.Context, user string, limit, offset int) ([]Entry, error) {
	rows, err := l.DB.QueryContext(ctx, "SELECT amount, balance, plugin, reason, created_at FROM entries WHERE user = ? ORDER BY id DESC LIMIT ? OFFSET ?", user, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Entry
	for rows.Next() {
		e := Entry{User: user}
		var created int64
		if err := rows.Scan(&e.Amount, &e.Balance, &e.Plugin, &e.Reason, &created); err != nil {
			return nil, err
		}
		e.Time = time.Unix(created, 0)
		list = append(list, e)
	}
	return list, rows.Err()
}

// open 返回账户余额，首次使用时写入初始余额及其流水。
func (l Ledger) open(ctx context.Context, tx *sql.Tx, user string) (int64, error) {
	var balance int64
	err := tx.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE user = ?", user).Scan(&balance)
	if !errors.Is(err, sql.ErrNoRows) {
		return balance, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO accounts (user, balance) VALUES (?, ?)", user, l.Initial); err != nil {
		return 0, err
	}
	if l.Initial == 0 {
		return 0, nil
	}
	return l.Initial, record(ctx, tx, Entry{User: user, Amount: l.Initial, Reason: openingReason}, l.Initial)
}

// record 写入一条流水，balance 是记账后的余额。
func record(ctx context.Context, tx *sql.Tx, e Entry, balance int64) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO entries (user, amount, balance, plugin, key, reason, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		e.User, e.Amount, balance, e.Plugin, nullable(e.Key), e.Reason, time.Now().Unix())
	return err
}

// nullable 把空交易号存为 NULL，让唯一约束只作用于有交易号的流水。
func nullable(key string) sql.NullString { return sql.NullString{String: key, Valid: key != ""} }

// transact 在事务内执行 fn，fn 返回错误时回滚。
func (l Ledger) transact(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := l.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
