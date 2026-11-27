# re: Relaunch terminal programs with OSC 7577

[简体中文](README.zh-CN.md)

`re` runs an executable directly and tells compatible terminals how to relaunch it. It preserves the original arguments and working directory without turning them into shell code.

```sh
re herdr
re lazygit -p "$HOME/code-space"
re /usr/bin/printf '<%s>\n' 'a b' ''
```

When Rex Server restarts, it can relaunch `re` if its trust rules permit the recorded command. This starts a new process, not a memory snapshot. If Herdr Server is still running, `re herdr` reconnects to the live session. Other commands need their own session file, ID, or reconnect option to recover state.

## Install on macOS

```sh
brew install elonnzhang/tap/re
```

Or download a binary from [GitHub Releases](https://github.com/elonnzhang/re-osc7577/releases). The optional rlm plugin is in the source checkout and is not installed by Homebrew.

## Build

```sh
go test ./...
go build -o re .
./re --help
```

Usage: `re <cmd> [args...]`. Without `OSC7577_TOKEN`, or if the report cannot be encoded within 2048 bytes, the command still runs but no resume record is registered. `re` passes the child's exit status back to the shell when available. It does not interpret aliases, functions, pipes, or redirects.

## Rex trust rules

Run the built binary directly from your Rex shell when testing recovery. Do not use `go run`: it creates a temporary executable and introduces a parent process that can cause Rex to reject the record as wrapped.

Choose one source for each rule. Both match the exact command and arguments in the selected directory and its descendants; use `--dir DIR` to override the current directory.

**Standalone (no rlm).** Use the built binary at a stable path:

```sh
re rex install   # Import standalone rules from Rex's init.lua (once)
re add herdr     # Permit this exact command in the current directory and its descendants
re herdr         # Start Herdr with a recoverable command
```

`re add` writes `$XDG_CONFIG_HOME/re/re.lua` (default: `~/.config/re/re.lua`). `re rex install` adds only the import, backs up an existing `init.lua`, and is safe to repeat. It uses `REX_CONFIG` or the standard Rex config path; pass `--config PATH` for a custom file. It does not reload a running server. You can edit the JSON block in the standalone rules file; `re add` validates it and preserves the surrounding loader. Keep custom Lua in a separate file. After saving a new rule, standalone `re add` reloads the running local Rex server without starting or restarting it. Use `re add --no-reload …` to batch changes and reload once. If reload fails, the rule stays saved; retry with `rex config reload`.

**Via rlm.** Install the [re plugin](plugin/re/README.md) from the project directory, then add a rule from a Rex pane:

```sh
rlm install "$PWD/plugin/re"
rlm run re add herdr
rlm enable re
```

The plugin reads its own `$XDG_CONFIG_HOME/rlm/re.json` (default: `~/.config/rlm/re.json`). It does not read the standalone file. After the first enable, run `rex config reload` for subsequent additions. Existing rules in the rlm file remain there.

Use an absolute target path to avoid depending on PATH after restart. Do not put secrets in rule arguments; Rex persists them.

Check the current pane's record:

```sh
rex block call -b "$REX_BLOCK" program_resume_records
```

Look for both `trusted: true` and `chosen: true`. Reopening the Rex client only reconnects. Testing relaunch requires restarting a test server.

## Isolated tests

```sh
./test-rex.sh generic    # Verify exact arguments across a restart.
./test-rex.sh escaped    # Verify external add survives a restart without invoking re add.
./test-rex.sh            # Reattach Herdr, then verify clean exit.
./plugin/test-rex-rlm.sh # Verify plugin installation, rules, and relaunch.
```

These tests use temporary sockets, configuration, and state. They require macOS, Rex, and `jq`; the Herdr test also requires `herdr`, and the plugin test requires `rlm`. Use `REX_BIN`, `HERDR_BIN`, or `RLM_BIN` to select the binaries.

[OSC 7577](https://www.superlogical.com/rex/docs/build/program-resume) · [Rex trust rules](https://www.superlogical.com/rex/docs/customize/resume-rules) · [Herdr session restore](https://herdr.dev/tui/docs/session-state/)
