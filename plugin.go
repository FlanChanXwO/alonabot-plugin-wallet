// Package plugin 组装钱包插件：登记账本的数据表，再登记聊天命令和对其他插件开放的记账服务。
package plugin

import (
	"context"
	"embed"
	"errors"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"

	"github.com/shitianyaa/alonabot-plugin-wallet/internal/command"
	"github.com/shitianyaa/alonabot-plugin-wallet/internal/ledger"
	"github.com/shitianyaa/alonabot-plugin-wallet/internal/service"
)

//go:embed plugin.yaml plugin_config_schema.json
var files embed.FS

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

	command.Register(p)
	service.Register(p)
	return p
}
