package command

import (
	"errors"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"

	"github.com/shitianyaa/alonabot-plugin-wallet/internal/ledger"
	"github.com/shitianyaa/alonabot-plugin-wallet/wallet"
)

// adjust 由管理员增减 target 的余额。调账没有交易号，重复执行会重复记账。
func adjust(c *sdk.CommandContext, target sdk.UserID, amount int64) error {
	if amount == 0 {
		return c.Reply("调账金额不能为 0。")
	}
	l, err := ledger.Open(c, c.Config())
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
