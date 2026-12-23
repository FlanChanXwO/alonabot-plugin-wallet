<div align="center">

# 钱包

AlonaBot 的通用钱包插件，保存用户余额和流水，供签到、取图等插件发放和扣除虚拟货币。

![AlonaBot](https://img.shields.io/badge/AlonaBot-plugin-5865f2?style=flat-square)

</div>

需要 AlonaBot 0.7.0 或更高版本。

## 指令

| 指令 | 说明 |
| --- | --- |
| `/余额` | 查看自己的余额 |
| `/账单`、`/账单 2` | 按时间倒序查看流水，每页 10 条 |
| `/调账 @用户 100` | 管理员增减余额，负数为扣除。余额不足时不会扣成负数 |

账户按「平台 + 平台用户」区分，同一个用户在不同群里共用一个余额。

## 配置

| 字段 | 默认值 | 用途 |
| --- | --- | --- |
| `currency_name` | 金币 | 货币名称，也会显示在其他插件的提示里 |
| `initial_balance` | 100 | 用户第一次使用钱包时获得的余额。修改后只影响新用户 |

## 在其他插件里使用

引入 `wallet` 包即可查询余额、加款和扣款：

```go
import "github.com/shitianyaa/alonabot-plugin-wallet/wallet"

receipt, err := wallet.Debit.Call(c, wallet.Transaction{
	User:   c.User(),
	Key:    "order/42",
	Amount: 20,
	Reason: "购买加持",
})
if err != nil {
	return err // 结果未知，稍后用同一个 Key 再试
}
if !receipt.Applied {
	return c.Reply("余额不足。")
}
```

- 金额是正整数，加款用 `wallet.Credit`，扣款用 `wallet.Debit`。
- `Key` 由调用方生成，在调用插件内唯一。用同一个 `Key` 重复调用只记一次账，返回当前余额。
- 同一个 `Key` 换了用户、金额或方向时返回 `errcode.AlreadyExists`。
- 余额不足时 `Applied` 为 `false`，不留下记录，之后可以用同一个 `Key` 再试。
- 用 `rpc.Discover` 查找 `wallet.BalanceTarget`，可以判断钱包是否已安装并启用。

## 本地开发

```sh
go test ./...
alonabot check
alonabot build
```

发布时更新 `plugin.yaml` 的版本号和 [更新日志](CHANGELOG.md)，再推送同名标签（如 `v0.1.0`）。`wallet` 包是其他插件引用的公开接口，改动字段前请先确认调用方。
