// Package command 处理用户查询余额、账单和管理员调账的聊天命令。
package command

import (
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/permission"

	"github.com/shitianyaa/alonabot-plugin-wallet/internal/ledger"
)

// Register 登记全部命令。
func Register(p *sdk.Plugin) {
	p.Command("余额").Description("查看自己的余额").Handle(showBalance)
	p.Command("账单").Description("查看自己的交易流水，可指定页码").Handle(showEntries)
	p.Command("调账").Description("管理员增减用户余额").Permission(permission.Admin).Handle(adjust)
}

func showBalance(c *sdk.CommandContext) error {
	l, err := ledger.Open(c, c.Config())
	if err != nil {
		return err
	}
	amount, err := l.Balance(c, c.User())
	if err != nil {
		return err
	}
	return c.Reply(fmt.Sprintf("%s余额：%d", c.Config().String("currency_name"), amount))
}
