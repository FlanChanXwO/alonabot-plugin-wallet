// Package service 实现 wallet 包声明的记账服务，供其他插件调用。
//
// 这里只校验请求并转换错误码，记账规则在 ledger 中。
package service

import (
	"errors"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission/caller"

	"github.com/shitianyaa/alonabot-plugin-wallet/internal/ledger"
	"github.com/shitianyaa/alonabot-plugin-wallet/wallet"
)

// Register 登记全部服务。
func Register(p *sdk.Plugin) {
	p.RPC(wallet.Balance).Permission(caller.Any).Handle(balance)
	p.RPC(wallet.Credit).Permission(caller.Any).Handle(func(c *sdk.RPCContext, t wallet.Transaction) (wallet.Receipt, error) {
		return post(c, t, t.Amount)
	})
	p.RPC(wallet.Debit).Permission(caller.Any).Handle(func(c *sdk.RPCContext, t wallet.Transaction) (wallet.Receipt, error) {
		return post(c, t, -t.Amount)
	})
}

func balance(c *sdk.RPCContext, in wallet.BalanceRequest) (wallet.BalanceResponse, error) {
	if _, _, err := message.ParseUID(in.User); err != nil {
		return wallet.BalanceResponse{}, err
	}
	l, err := ledger.Open(c, c.Config())
	if err != nil {
		return wallet.BalanceResponse{}, err
	}
	amount, err := l.Balance(c, in.User)
	return wallet.BalanceResponse{Balance: amount, Currency: c.Config().String("currency_name")}, err
}

// post 记一笔账，amount 是带方向的金额。交易归属于发起调用的插件，不同插件的 Key 互不影响。
func post(c *sdk.RPCContext, t wallet.Transaction, amount int64) (wallet.Receipt, error) {
	if _, _, err := message.ParseUID(t.User); err != nil {
		return wallet.Receipt{}, err
	}
	if t.Amount <= 0 || t.Key == "" {
		return wallet.Receipt{}, errcode.InvalidArgument.New("amount must be positive and key must not be empty")
	}
	l, err := ledger.Open(c, c.Config())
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
