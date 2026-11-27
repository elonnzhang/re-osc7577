#!/bin/bash
# Uses a fresh Rex server socket, HOME, state, and config. No running user
# service is targeted. The temp directory is retained for its test logs.
set -euo pipefail
mode=${1:-herdr}
[[ "$mode" == herdr || "$mode" == generic || "$mode" == escaped ]]
root=$(cd -- "$(dirname -- "$0")" && pwd -P)
rex_bin=${REX_BIN:-"/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex"}
herdr_bin=${HERDR_BIN:-$(command -v herdr || true)}
re="$root/re"
[[ -x "$rex_bin" && -x "$re" ]]
if [[ "$mode" == herdr ]]; then [[ -x "$herdr_bin" ]]; fi
tmp=$(mktemp -d /tmp/re7577.XXXXXXXX)
tmp=$(cd "$tmp" && pwd -P)
printf 'Test logs: %s\n' "$tmp"
session="re7577-${tmp##*.}"
mkdir -p "$tmp/home" "$tmp/config" "$tmp/share" "$tmp/herdr-state" "$tmp/runtime" "$tmp/bin" "$tmp/work"
chmod 700 "$tmp/runtime"
if [[ "$mode" == herdr ]]; then ln -s "$herdr_bin" "$tmp/bin/herdr"; fi
printf 'rex.set("resume.defaults", false)\nrex.set("resume.trust.reherdr", { command = { "%s", "herdr" }, dir = "%s" })\n' "$re" "$tmp/work" >"$tmp/init.lua"
printf '[experimental]\nallow_nested = true\n' >"$tmp/herdr.toml"
export HOME="$tmp/home" XDG_CONFIG_HOME="$tmp/config" XDG_DATA_HOME="$tmp/share"
export XDG_STATE_HOME="$tmp/herdr-state" XDG_RUNTIME_DIR="$tmp/runtime" ZDOTDIR="$tmp/home"
export PATH="$tmp/bin:/usr/bin:/bin:/usr/sbin:/sbin" SHELL=/bin/bash
export TMPDIR="$tmp/runtime"
export HERDR_CONFIG_PATH="$tmp/herdr.toml" HERDR_SESSION="$session"
unset HERDR_SOCKET_PATH HERDR_CLIENT_SOCKET_PATH HERDR_WORKSPACE_ID HERDR_TAB_ID HERDR_PANE_ID
unset REX_SERVER REX_SESSION REX_BLOCK OSC7577_TOKEN
endpoint="unix://$tmp/r.sock"
server_pid=""
r() { "$rex_bin" --server "$endpoint" --autostart=false "$@"; }
stop_rex() {
  if [[ -n "$server_pid" ]]; then
    kill -TERM "$server_pid" 2>/dev/null || true
    wait "$server_pid" 2>/dev/null || true
    server_pid=""
  fi
}
cleanup() {
  stop_rex
  if [[ "$mode" == herdr ]]; then
    "$herdr_bin" session stop "$session" >"$tmp/herdr-stop.log" 2>&1 || true
  fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
start_rex() {
  "$rex_bin" server run --listen "$endpoint" --state-dir "$tmp/state" \
    --config "$tmp/init.lua" --no-fs --log-level debug >"$tmp/rex-$1.log" 2>&1 &
  server_pid=$!
  for ((i=0; i<40; i++)); do
    if r ls --json >/dev/null 2>&1; then return; fi
    if ! kill -0 "$server_pid" 2>/dev/null; then break; fi
    sleep .15
  done
  cat "$tmp/rex-$1.log" >&2
  return 1
}
records() { r block call -b "$1" program_resume_records; }
await_record() {
  local block="$1" dest="$2" i
  for ((i=0; i<40; i++)); do
    records "$block" >"$dest"
    if jq -e '.records | length > 0' "$dest" >/dev/null; then return; fi
    sleep .15
  done
  return 1
}
await_file() {
  local file="$1" i
  for ((i=0; i<40; i++)); do
    if cmp -s "$tmp/expected" "$file"; then return; fi
    sleep .15
  done
  cmp "$tmp/expected" "$file"
}
if [[ "$mode" == generic || "$mode" == escaped ]]; then
  fixture="$tmp/bin/fixture"
  cat >"$fixture" <<'FIXTURE'
#!/bin/bash
set -eu
[[ -z "${OSC7577_TOKEN+x}" ]] || exit 3
number=first
[[ ! -f observed.first ]] || number=second
{ printf '%s\0' "$@"; } >"observed.$number"
IFS= read -r _
FIXTURE
  chmod 700 "$fixture"
  args=('a b' "x'y" '' '$HOME; literal' '--flag')
  printf '%s\0' "${args[@]}" >"$tmp/expected"
  launch_target=("$fixture")
  rule_id=regeneric
  if [[ "$mode" == escaped ]]; then
    ln -s "$fixture" "$tmp/bin/add"
    launch_target=(-- add)
    "$re" rex install --config "$tmp/init.lua"
    "$re" add --no-reload --dir "$tmp/work" add "${args[@]}"
    rule_id=$(awk -F '"' '/"id"/ { print "re_cli_" $4; exit }' "$XDG_CONFIG_HOME/re/re.lua")
    [[ -n "$rule_id" ]]
  else
  cat >>"$tmp/init.lua" <<RULE
rex.set("resume.trust.regeneric", {
  command = { "$re", "$fixture", "a b", "x'y", "", "\$HOME; literal", "--flag" },
  dir = "$tmp/work",
})
RULE
  fi
  start_rex initial
  r new test --cwd "$tmp/work" --shell none --json -- /bin/bash --noprofile --norc -i >"$tmp/new.json"
  block=$(r block ls --all --quiet --short=false)
  [[ -n "$block" && "$block" != *$'\n'* ]]
  printf -v launch '%q ' "$re" "${launch_target[@]}" "${args[@]}"
  r send -b "$block" "$launch"
  r send-key -b "$block" enter
  await_record "$block" "$tmp/before.json"
  cat "$tmp/before.json"
  jq -e --arg rule "$rule_id" 'any(.records[]; .trusted and .chosen and .rule == $rule)' "$tmp/before.json" >/dev/null
  await_file "$tmp/work/observed.first"
  stop_rex
  start_rex restored
  block=$(r block ls --all --quiet --short=false)
  [[ -n "$block" && "$block" != *$'\n'* ]]
  await_record "$block" "$tmp/after.json"
  jq -e --arg rule "$rule_id" 'any(.records[]; .trusted and .chosen and .rule == $rule)' "$tmp/after.json" >/dev/null
  if [[ "$mode" == escaped ]]; then
    jq -e 'any(.records[]; .command[1:3] == ["--","add"])' "$tmp/after.json" >/dev/null
  fi
  await_file "$tmp/work/observed.second"
  grep -i 'resuming saved program' "$tmp/rex-restored.log"
  printf 'PASS: original and restarted argv are byte-identical; token never reached the child.\n'
  exit 0
fi
start_rex initial
r new test --cwd "$tmp/work" --shell none --json -- /bin/bash --noprofile --norc -i >"$tmp/new.json"
block=$(r block ls --all --quiet --short=false)
[[ -n "$block" && "$block" != *$'\n'* ]]
r send -b "$block" "$re herdr"
r send-key -b "$block" enter
if ! await_record "$block" "$tmp/before.json"; then
  r capture -b "$block" --trim >&2
  exit 3
fi
cat "$tmp/before.json"
before_pid=$(jq -er '.records[] | select(.chosen == true) | .owner.pid' "$tmp/before.json")
pgrep -x -P "$before_pid" herdr >"$tmp/herdr-client-before.pid"
jq -e --arg re "$re" 'any(.records[]; .trusted == true and .chosen == true and .command == [$re,"herdr"])' "$tmp/before.json" >/dev/null
"$herdr_bin" pane list >"$tmp/herdr-before.json"
stop_rex
start_rex restored
block=$(r block ls --all --quiet --short=false)
[[ -n "$block" && "$block" != *$'\n'* ]]
if ! await_record "$block" "$tmp/after.json"; then
  r capture -b "$block" --trim >&2
  cat "$tmp/rex-restored.log" >&2
  exit 4
fi
cat "$tmp/after.json"
after_pid=$(jq -er '.records[] | select(.chosen == true) | .owner.pid' "$tmp/after.json")
[[ "$before_pid" != "$after_pid" ]]
pgrep -x -P "$after_pid" herdr >"$tmp/herdr-client-after.pid"
jq -e --arg re "$re" 'any(.records[]; .trusted == true and .chosen == true and .command == [$re,"herdr"])' "$tmp/after.json" >/dev/null
"$herdr_bin" pane list >"$tmp/herdr-after.json"
# Compare stable identities, not transient focus or viewport fields.
for phase in before after; do
  jq -ec '[.result.panes[] | [.pane_id, .terminal_id]] | select(length > 0) | sort' \
    "$tmp/herdr-$phase.json" >"$tmp/herdr-$phase.ids"
done
cmp "$tmp/herdr-before.ids" "$tmp/herdr-after.ids"
cat "$tmp/herdr-after.ids"
grep -i 'resuming saved program' "$tmp/rex-restored.log"
printf 'PASS: Rex restarted re and the same Herdr pane survived.\n'
# Herdr's documented detach shortcut exits the child without stopping its server.
# A fresh Herdr home can show the first-run welcome screen after attaching.
if r capture -b "$block" --trim | grep 'continue' >/dev/null; then
  r send-key -b "$block" enter
  sleep .3
  r send-key -b "$block" escape
  sleep .2
fi
r send-key -b "$block" ctrl+b
sleep .2
r send-key -b "$block" q
for ((i=0; i<40; i++)); do
  if ! kill -0 "$after_pid" 2>/dev/null &&
    records "$block" | jq -e '.records | length == 0' >/dev/null; then
    "$herdr_bin" pane list >/dev/null
    printf 'PASS: clean detach removed the Rex resume record; Herdr stayed live.\n'
    exit 0
  fi
  sleep .15
done
r capture -b "$block" --trim >&2
exit 5
