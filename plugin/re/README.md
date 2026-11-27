# re plugin for rlm

[简体中文](README.zh-CN.md)

Manage scoped OSC 7577 trust rules for `re`. The plugin only loads the rules into Rex; it does not start programs or change built-in rules.

From the `re` project, with a built `re` binary:

```sh
rlm install "$PWD/plugin/re"
rlm run re add herdr
rlm enable re
```

If Rex is not connected to rlm yet, run `rlm setup` once before enabling the plugin. For later additions, run `rex config reload` instead of enabling again.

```sh
rlm run re add herdr                 # Use the current Rex pane's directory
rlm run re add --dir "$HOME/code-space" herdr
```

The plugin reads and writes `$XDG_CONFIG_HOME/rlm/re.json`, or `~/.config/rlm/re.json` if the variable is unset. Standalone `re add` writes a different file and is not loaded by this plugin. Existing rlm rules stay in place. Arguments match exactly; there are no wildcards. Repeating a rule in the same directory is safe. If the Lua command cannot resolve the pane's directory, pass `--dir`. Use the built binary, not `go run`, and do not store secrets in arguments.

If you previously enabled the plugin with JSON options, those options still take precedence. Run `rlm enable re '{}'` once to switch to the file.

```sh
rex config check
rex block call -b "$REX_BLOCK" program_resume_records
rlm disable re
```

A pane is set to resume when its record shows both `trusted: true` and `chosen: true`. Disabling the plugin removes its trust rules without stopping programs.
