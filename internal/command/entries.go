package command

import (
	"fmt"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-wallet/internal/ledger"
)

// pageSize 是账单每页的条数。
const pageSize = 10

// beijing 让账单时间与部署机器的时区无关。
var beijing = time.FixedZone("CST", 8*60*60)

type pageArgs struct {
	Page int `arg:"page" default:"1"`
}

// showEntries 按时间倒序展示一页流水。
func showEntries(c *sdk.CommandContext, a pageArgs) error {
	if a.Page < 1 {
		return c.Reply("页码从 1 开始。")
	}
	l, err := ledger.Open(c, c.Config())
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
