# 扩展指南

## 新增命令

以显示余额最多的用户为例。

先在 `internal/ledger/ledger.go` 增加查询：

```go
// Top 返回余额最多的 limit 个账户，只填写 User 和 Balance。
func (l Ledger) Top(ctx context.Context, limit int) ([]Entry, error) {
	rows, err := l.DB.QueryContext(ctx, "SELECT user, balance FROM accounts ORDER BY balance DESC, user LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.User, &e.Balance); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}
```

再新建 `internal/command/top.go`：

```go
package command

import (
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-wallet/internal/ledger"
)

// showTop 展示余额最多的十个账户。
func showTop(c *sdk.CommandContext) error {
	l, err := ledger.Open(c, c.Config())
	if err != nil {
		return err
	}
	accounts, err := l.Top(c, 10)
	if err != nil {
		return err
	}
	lines := []string{"富豪榜"}
	for i, a := range accounts {
		lines = append(lines, fmt.Sprintf("%d. %s · %d", i+1, a.User, a.Balance))
	}
	return c.Reply(strings.Join(lines, "\n"))
}
```

最后在 `internal/command/command.go` 的 `Register` 中登记：

```go
p.Command("富豪榜").Description("查看余额最多的用户").Handle(showTop)
```

命令越来越多、开始涉及另一项业务（例如转账红包）时，为它新建 `internal/<功能>/` 包，提供自己的 `Register`，再在 `plugin.go` 调用。

## 新增服务

1. 在 `wallet/wallet.go` 声明请求、响应和 `rpc.JSON` 变量，注释写清失败时的结果。
2. 在 `internal/service/service.go` 的 `Register` 中用 `.Permission(caller.Any)` 向其他插件开放服务并登记处理函数，校验来自其他插件的内容。
3. 规则和 SQL 写在 `internal/ledger`。
4. 在 README 的“在其他插件里使用”补充用法。

服务名和字段发布后就有插件依赖它，不能改名或改变含义。

## 新增配置

1. 在 `plugin_config_schema.json` 添加字段，`description` 和 `hint` 直接写中文。
2. 需要校验范围时，在 `plugin.go` 的 `OnStart` 检查，配置有误时插件会拒绝启动。
3. 在处理函数中用 `c.Config()` 读取。`New` 执行时还不能读取配置。
4. 更新 README 的配置表。

## 修改数据表

在 `ledger.Migrations` 末尾追加一项，`ID` 加 1。已经发布的迁移不能修改，否则已有用户的数据库不会更新。
