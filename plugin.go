// Package plugin 提供钱包插件的命令和记账服务。
package plugin

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/rpc"
	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"

	"github.com/shitianyaa/alonabot-plugin-wallet/internal/ledger"
	"github.com/shitianyaa/alonabot-plugin-wallet/wallet"
)

//go:embed plugin.yaml plugin_config_schema.json i18n
var files embed.FS

const pageSize = 10

// beijing 让账单时间与部署机器的时区无关。
var beijing = time.FixedZone("CST", 8*60*60)

// New 创建独立的钱包插件实例。
func New() *sdk.Plugin {
	p := sdk.NewPlugin(component.FromFS(files))
	sqlitedb.Migrations(p, ledger.Migrations)
	p.OnStart(func(context.Context) error {
		if p.Config().Int("initial_balance") < 0 {
			return errors.New("initial_balance must not be negative")
		}
		return nil
	})

	p.Command("余额").Description("Show your balance").Handle(showBalance)
	p.Command("账单").Description("Show your transactions, optionally by page").Handle(showEntries)
	p.Command("调账").Description("Adjust a user's balance").Permission(permission.Admin).Handle(adjust)

	p.RPC(wallet.Balance).Access(rpc.AccessPublic).Handle(balance)
	p.RPC(wallet.Credit).Access(rpc.AccessPublic).Handle(func(c *sdk.RPCContext, t wallet.Transaction) (wallet.Receipt, error) {
		return post(c, t, t.Amount)
	})
	p.RPC(wallet.Debit).Access(rpc.AccessPublic).Handle(func(c *sdk.RPCContext, t wallet.Transaction) (wallet.Receipt, error) {
		return post(c, t, -t.Amount)
	})
	return p
}

func open(ctx context.Context, cfg config.Config) (ledger.Ledger, error) {
	db, err := sqlitedb.Open(ctx)
	return ledger.Ledger{DB: db, Initial: cfg.Int("initial_balance")}, err
}

func balance(c *sdk.RPCContext, in wallet.BalanceRequest) (wallet.BalanceResponse, error) {
	if _, _, err := message.ParseUID(in.User); err != nil {
		return wallet.BalanceResponse{}, err
	}
	l, err := open(c, c.Config())
	if err != nil {
		return wallet.BalanceResponse{}, err
	}
	amount, err := l.Balance(c, in.User)
	return wallet.BalanceResponse{Balance: amount, Currency: c.Config().String("currency_name")}, err
}

func post(c *sdk.RPCContext, t wallet.Transaction, amount int64) (wallet.Receipt, error) {
	if _, _, err := message.ParseUID(t.User); err != nil {
		return wallet.Receipt{}, err
	}
	if t.Amount <= 0 || t.Key == "" {
		return wallet.Receipt{}, errcode.InvalidArgument.New("amount must be positive and key must not be empty")
	}
	l, err := open(c, c.Config())
	if err != nil {
		return wallet.Receipt{}, err
	}
	applied, after, err := l.Post(c, ledger.Entry{User: t.User, Amount: amount, Plugin: c.Caller(), Key: t.Key, Reason: t.Reason})
	switch {
	case errors.Is(err, ledger.ErrConflict):
		return wallet.Receipt{}, errcode.AlreadyExists.New(err.Error())
	case errors.Is(err, ledger.ErrOverflow):
		return wallet.Receipt{}, errcode.InvalidArgument.New(err.Error())
	}
	return wallet.Receipt{Applied: applied, Balance: after, Currency: c.Config().String("currency_name")}, err
}

func showBalance(c *sdk.CommandContext) error {
	l, err := open(c, c.Config())
	if err != nil {
		return err
	}
	amount, err := l.Balance(c, c.User())
	if err != nil {
		return err
	}
	return c.Reply(fmt.Sprintf("%s余额：%d", c.Config().String("currency_name"), amount))
}

type pageArgs struct {
	Page int `arg:"page" default:"1"`
}

func showEntries(c *sdk.CommandContext, a pageArgs) error {
	if a.Page < 1 {
		return c.Reply("页码从 1 开始。")
	}
	l, err := open(c, c.Config())
	if err != nil {
		return err
	}
	// 多取一条，用来判断是否还有下一页。
	entries, err := l.Entries(c, c.User(), pageSize+1, (a.Page-1)*pageSize)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return c.Reply("这一页没有交易记录。")
	}
	lines := []string{fmt.Sprintf("%s账单 · 第 %d 页", c.Config().String("currency_name"), a.Page)}
	for _, e := range entries[:min(len(entries), pageSize)] {
		lines = append(lines, fmt.Sprintf("%s  %+d  %s（余额 %d）", e.Time.In(beijing).Format("01-02 15:04"), e.Amount, e.Reason, e.Balance))
	}
	if len(entries) > pageSize {
		lines = append(lines, fmt.Sprintf("发送 /账单 %d 查看下一页", a.Page+1))
	}
	return c.Reply(strings.Join(lines, "\n"))
}

func adjust(c *sdk.CommandContext, target sdk.UserID, amount int64) error {
	if amount == 0 {
		return c.Reply("调账金额不能为 0。")
	}
	l, err := open(c, c.Config())
	if err != nil {
		return err
	}
	applied, after, err := l.Post(c, ledger.Entry{
		User:   message.UID(c.AdapterID(), string(target)),
		Amount: amount,
		Plugin: wallet.PluginID,
		Reason: "管理员 " + c.User() + " 调账",
	})
	if errors.Is(err, ledger.ErrOverflow) {
		return c.Reply("调账后余额超出上限，未调整。")
	}
	if err != nil {
		return err
	}
	if !applied {
		return c.Reply(fmt.Sprintf("该用户余额只有 %d，未调整。", after))
	}
	return c.Reply(fmt.Sprintf("已调整 %+d，该用户现有 %d %s。", amount, after, c.Config().String("currency_name")))
}
