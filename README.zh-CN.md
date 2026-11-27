# re: 用 OSC 7577 重新启动终端程序

[English](README.md)

```sh
re <cmd> [args...]
re herdr
re lazygit -p "$HOME/code-space"
re /usr/bin/printf '<%s>\n' 'a b' ''
```

`re` 直接启动可执行文件，不拼接 shell 命令、不重新解释引号或参数。在支持 OSC 7577 的终端里，它把原命令、参数和当前目录交给终端作为重启建议。Rex 信任该记录时，重启 Server 会重新执行 `re`，由 `re` 打开目标程序。

重启不等于恢复进程内存。Herdr Server 还在时，`re herdr` 会重新连接；其他程序需要自身的会话文件、会话 ID 或重连参数才能回到之前的状态。

## 在 macOS 上安装

```sh
brew install elonnzhang/tap/re
```

也可以从 [GitHub Releases](https://github.com/elonnzhang/re-osc7577/releases) 下载二进制。可选的 rlm 插件在源码目录中，Homebrew 不会安装它。

## 构建

```sh
go test ./...
go build -o re .
./re --help
```

没有 `OSC7577_TOKEN` 时工具正常运行目标命令，不注册恢复。参数或目录不符合协议，或者报文超过 2048 字节时，目标命令也照常运行，只是不能注册。工具会尽可能传回子进程的退出状态。它不解析 shell alias、函数、管道或重定向。

## Rex 信任规则

测试恢复时，请从 Rex 的 shell 直接运行构建好的二进制，不要用 `go run`。后者会使用临时路径，Rex 也可能把它判定为包装进程。

每条规则选一个来源。两种方式都精确匹配命令和参数，覆盖当前目录及其子目录；可用 `--dir DIR` 指定其他目录。

**独立使用，不依赖 rlm。** 在目标工作目录运行以下命令，使用固定路径下的 `re` 二进制：

```sh
re rex install   # 在 Rex 的 init.lua 中导入独立规则，只需一次
re add herdr     # 允许在当前目录及子目录恢复这条命令
re herdr         # 启动 Herdr，并向 Rex 注册恢复命令
```

`re add` 写入 `$XDG_CONFIG_HOME/re/re.lua`（默认 `~/.config/re/re.lua`）。`re rex install` 只加导入段，已有 `init.lua` 会先备份，重复执行不会重复插入。命令优先使用 `REX_CONFIG`，否则用 Rex 默认路径；也可通过 `--config PATH` 指定。它不会自动重载。可以手改独立规则文件中的 JSON；`re add` 会校验数据并保留外层加载代码。自定义 Lua 请放在单独的文件里。独立模式新增规则后会立即重载本机正在运行的 Rex，不会启动或重启服务。批量添加可以用 `re add --no-reload …`，最后重载一次。如果重载失败，已保存的规则不会丢，修正问题后运行 `rex config reload`。

**通过 rlm。** 在项目目录安装 [re 插件](plugin/re/README.zh-CN.md)，再从 Rex 窗格添加规则：

```sh
rlm install "$PWD/plugin/re"
rlm run re add herdr
rlm enable re
```

插件只读自己的 `$XDG_CONFIG_HOME/rlm/re.json`（默认 `~/.config/rlm/re.json`），不读独立文件。首次启用后，新增规则用 `rex config reload` 生效。旧规则仍留在 rlm 文件里。

要避免重启后从 PATH 找到另一个版本，请用目标程序的绝对路径。不要把密钥放进参数，Rex 会持久化恢复参数。

检查当前 pane 的记录：

```sh
rex block call -b "$REX_BLOCK" program_resume_records
```

`trusted: true` 且 `chosen: true` 表示 Rex 选定了这一条。重启客户端只是重连；要验证冷恢复需要重启测试 Server。

## 隔离测试

```sh
./test-rex.sh generic    # 重启前后核对 argv，包括空串和 shell 特殊字符
./test-rex.sh escaped    # 验证外部 add 命令重启后不会变成规则管理命令
./test-rex.sh            # 重启后重连同一个 Herdr 终端，再正常退出并检查记录
./plugin/test-rex-rlm.sh # 验证 rlm 插件的安装、规则和恢复
```

测试使用一次性 Unix socket、临时配置和状态目录，不修改日常配置。测试脚本需要 macOS、Rex.app 和 `jq`，Herdr 用例还需要 `herdr`。可用 `REX_BIN` 和 `HERDR_BIN` 覆盖对应二进制。

参考：[OSC 7577](https://www.superlogical.com/rex/docs/build/program-resume) · [Rex 信任规则](https://www.superlogical.com/rex/docs/customize/resume-rules) · [Herdr 会话恢复](https://herdr.dev/tui/docs/session-state/)
