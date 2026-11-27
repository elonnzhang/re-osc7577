# re 的 rlm 插件

[English](README.md)

用 rlm 管理 `re` 的 OSC 7577 恢复规则。插件只把规则加载到 Rex，不启动程序，也不改 Rex 的内置规则。

在 `re` 项目目录构建好二进制后：

```sh
rlm install "$PWD/plugin/re"
rlm run re add herdr
rlm enable re
```

如果 Rex 还没接入 rlm，启用前先运行一次 `rlm setup`。以后新增规则，运行 `rex config reload` 即可，不必再启用插件。

```sh
rlm run re add herdr                   # 由 Lua 插件读取当前 Rex 窗格目录
rlm run re add --dir "$HOME/code-space" herdr
```

rlm 插件读写 `$XDG_CONFIG_HOME/rlm/re.json`，默认是 `~/.config/rlm/re.json`。直接运行 `re add` 会写入独立文件，插件不会加载它；已有 rlm 规则原样保留。命令和参数逐项精确匹配，不支持通配；在同一目录重复添加不会产生重复规则。如果 Lua 读不到当前窗格的目录，用 `--dir`。请直接运行构建好的二进制，不要用 `go run`，也不要把密钥写进参数。

如果旧版插件曾通过 JSON 选项启用，旧选项仍优先。执行一次 `rlm enable re '{}'`，即可切换到文件。

```sh
rex config check
rex block call -b "$REX_BLOCK" program_resume_records
rlm disable re
```

记录同时显示 `trusted: true` 和 `chosen: true`，才是 Rex 选定的恢复命令。停用插件只撤下规则，不停止程序。
