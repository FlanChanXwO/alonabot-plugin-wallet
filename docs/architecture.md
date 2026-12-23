# 架构

## 分工

| 位置 | 负责什么 |
| --- | --- |
| `plugin.go` | 登记数据表、检查配置，再登记命令和服务 |
| `wallet/` | 公开接口，声明服务名、请求和响应，供其他插件引用 |
| `internal/command/` | 聊天命令，每条命令一个文件 |
| `internal/service/` | 实现公开接口，校验请求并转换错误码 |
| `internal/ledger/` | 账户、流水和记账规则，唯一读写数据库的地方 |

依赖只能向一个方向走：

```text
plugin.go → internal/command ─┐
          → internal/service ─┴→ internal/ledger
                              └→ wallet
```

`sh scripts/layers.sh` 按 [layers.txt](../scripts/layers.txt) 检查这些方向。新增包后把它允许引用的包写进去。

## 一笔扣款的过程

1. 其他插件调用 `wallet.Debit`，Core 把请求转给钱包，并附上调用插件的 ID。
2. `internal/service` 检查用户 ID、金额和交易号，把金额变为负数。
3. `ledger.Post` 开始事务，先按“调用插件 + 交易号”查找流水。已有相同交易时直接返回当时的结果。
4. 用户第一次使用时开户，写入初始余额和对应的流水。
5. 余额足够时更新余额并写入流水，提交事务。不足时不留下记录，返回 `Applied: false`。

## 必须保持的约定

- 余额不小于 0，数据库也有 `CHECK` 约束。
- 每次余额变化都有一条流水，一个用户全部流水的金额之和等于余额。
- 同一插件的同一交易号只记一次账。内容不同时返回 `ErrConflict`。
- 流水写入后不修改也不删除，纠错用 `/调账` 再记一笔。
- 账户以带平台标识的用户 ID（SDK 的 `c.User()`）区分，跨平台不合并。
