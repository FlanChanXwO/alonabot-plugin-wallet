// Package wallet 声明钱包对其他插件开放的记账接口。
//
// 调用方引用本包即可获得请求、响应类型和三个 RPC。钱包未安装或已停用时，
// rpc.Discover 的结果不含 Balance 的目标，调用返回 errcode.NotFound。
package wallet

import "github.com/AlonaBot/AlonaBot/sdk/rpc"

// PluginID 是钱包插件的标识。
const PluginID = "alonabot-plugin-wallet"

// BalanceTarget 是查询余额的服务目标，可在 rpc.Discover 的结果中查找它来判断钱包是否可用。
const BalanceTarget = PluginID + "/balance"

var (
	// Balance 查询余额，首次使用的用户按配置获得初始余额。
	Balance = rpc.JSON[BalanceRequest, BalanceResponse](BalanceTarget)
	// Credit 增加余额。
	Credit = rpc.JSON[Transaction, Receipt](PluginID + "/credit")
	// Debit 扣减余额。余额不足时不扣款，Receipt.Applied 为 false。
	Debit = rpc.JSON[Transaction, Receipt](PluginID + "/debit")
)

// BalanceRequest 指定要查询的用户。
type BalanceRequest struct {
	User string `json:"user"` // 带平台标识的用户 ID，即 SDK 的 c.User()。
}

// BalanceResponse 返回余额和货币名称。
type BalanceResponse struct {
	Balance  int64  `json:"balance"`
	Currency string `json:"currency"`
}

// Transaction 描述一笔入账或扣款。
//
// 钱包以调用插件和 Key 去重。结果未知时用相同内容重试，只会记账一次；
// 相同 Key 搭配不同的用户或金额返回 errcode.AlreadyExists。
type Transaction struct {
	User   string `json:"user"`   // 带平台标识的用户 ID。
	Key    string `json:"key"`    // 调用插件自定的交易号。
	Amount int64  `json:"amount"` // 必须大于 0。
	Reason string `json:"reason"` // 显示在用户账单中。
}

// Receipt 返回一笔交易的结果。重复的交易返回首次记账后的余额。
type Receipt struct {
	Applied  bool   `json:"applied"`
	Balance  int64  `json:"balance"`
	Currency string `json:"currency"`
}
