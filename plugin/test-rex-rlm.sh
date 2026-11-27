#!/bin/bash
# 用独立 Rex 和 rlm 环境验证安装、规则匹配、重启和停用。
set -euo pipefail
repo=$(cd "$(dirname "$0")/.." && pwd -P)
rex=${REX_BIN:-"/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex"}
re=${RE_BIN:-"$repo/re"}
rlm=${RLM_BIN:-$(command -v rlm)}
[[ -x "$rlm" ]]
[[ -x "$rex" && -x "$re" ]]
run=$(mktemp -d /tmp/rlm-re.XXXXXX)
run=$(cd "$run" && pwd -P)
sock="unix://$run/s.sock"
server=
cleanup() {
  local status=$?
  stop
  if [[ "$status" != 0 || "${KEEP:-0}" == 1 ]]; then
    printf '测试目录：%s\n' "$run" >&2
  else
    rm -rf -- "$run"
  fi
}
direct_add() { REX_SERVER="$sock" REX_BIN_DIR="$run/rex-cli" "$re" add "$@"; }
r() { "$rex" --server "$sock" --autostart=false "$@"; }
rl() {
  "$rlm" --rex "$rex" -S "$sock" --lang en --dir "$run/scripts" \
    --config-dir "$run/cfg" --data-dir "$run/data" --state "$run/rlm-state" \
    --bin "$run/bin" --extra-dir "$run/rex-scripts" --rex-config "$run/init.lua" "$@"
}
start() {
  "$rex" server run --listen "$sock" --state-dir "$run/state" --config "$run/init.lua" \
    --no-fs >"$run/server-$1.log" 2>&1 &
  server=$!
  for ((i=0; i<50; i++)); do
    if r ls --json >/dev/null 2>&1; then return 0; fi
    sleep .1
  done
  cat "$run/server-$1.log" >&2
  return 1
}
stop() {
  if [[ -n "$server" ]]; then
    kill -TERM "$server" 2>/dev/null || true
    wait "$server" 2>/dev/null || true
    server=
  fi
}
record() {
  local block=$1 filter=$2
  for ((i=0; i<50; i++)); do
    r block call -b "$block" program_resume_records >"$run/records.json"
    if jq -e "$filter" "$run/records.json" >/dev/null; then return 0; fi
    sleep .1
  done
  cat "$run/records.json" >&2
  return 1
}
launch() {
  local label=$1 dir=$2 cmd block
  r new "$label" --cwd "$dir" --shell none -- /bin/bash --noprofile --norc -i >&2
  block=$(r block ls --session "$label" --quiet --short=false)
  printf -v cmd '%q ' "$re" "$run/fixture" 'argument with spaces'
  r send -b "$block" "$cmd" >&2
  r send-key -b "$block" enter >&2
  printf '%s\n' "$block"
}

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
mkdir -p "$run/rex-cli" "$run/home" "$run/xdg" "$run/allowed" "$run/standalone" "$run/outside"
printf 'rex.set("resume.defaults", false)\n' >"$run/init.lua"
cp "$run/init.lua" "$run/original.lua"
cat >"$run/fixture" <<'FIXTURE'
#!/bin/bash
[[ $# -eq 1 && "$1" == 'argument with spaces' && -z "${OSC7577_TOKEN+x}" ]] || exit 3
printf 'started\n' >>fixture.log
IFS= read -r _
FIXTURE
chmod 700 "$run/fixture"
export HOME="$run/home" ZDOTDIR="$run/home" XDG_CONFIG_HOME="$run/xdg"
export XDG_STATE_HOME="$run/xdg" XDG_DATA_HOME="$run/xdg"
ln -s "$rex" "$run/rex-cli/rex"
unset REX_SERVER REX_SESSION REX_BLOCK REX_CLIENT REX_CONFIG OSC7577_TOKEN
"$re" rex install --config "$run/init.lua"
cmp "$run/original.lua" "$run"/init.lua.re-backup-*
cp "$run/init.lua" "$run/installed.lua"
"$re" rex install --config "$run/init.lua"
cmp "$run/installed.lua" "$run/init.lua"
start initial

rl setup
rl install "$repo/plugin/re"
rl ls --source local/re | grep -q '^re '
rl enable re
rules="$XDG_CONFIG_HOME/rlm/re.json"
[[ ! -e "$rules" ]]
r new rlm --cwd "$run/allowed" --shell none -- /bin/bash --noprofile --norc -i >/dev/null
rlm_session=$(r ls --json | jq -er '.sessions[] | select(.label == "rlm") | .session_id')
block=$(r block ls --session rlm --quiet --short=false)
(
  export REX_SESSION="$rlm_session" REX_BLOCK="$block"
  rl run re add "$run/fixture" 'argument with spaces'
  rl run re add "$run/fixture" 'argument with spaces'
)
jq -e --arg path "$run/fixture" '.rules[0].argv == [$path,"argument with spaces"]' "$rules" >/dev/null
standalone="$XDG_CONFIG_HOME/re/re.lua"
[[ ! -e "$standalone" ]]
jq -e '(.rules | length) == 1 and (.rules[0].dirs | length) == 1' "$rules" >/dev/null
cp "$rules" "$run/rlm-before.json"
(cd "$run/standalone" && direct_add "$run/fixture" 'argument with spaces') | grep -F "Rex configuration reloaded."
cp "$standalone" "$run/standalone-before.lua"
(cd "$run/standalone" && direct_add "$run/fixture" 'argument with spaces') >"$run/duplicate.log"
grep -F "Resume rule already exists" "$run/duplicate.log"
if grep -F "Rex configuration reloaded" "$run/duplicate.log"; then exit 1; fi
cmp "$standalone" "$run/standalone-before.lua"
direct_add --no-reload --dir "$run/standalone" /usr/bin/printf '%s' ']=] "你好"'
! direct_add --dir / "$run/fixture" 'argument with spaces'
cmp "$rules" "$run/rlm-before.json"
cp "$standalone" "$run/standalone-before.lua"
rl run re add --dir "$run/allowed" /bin/sleep 60
cmp "$standalone" "$run/standalone-before.lua"
jq -e '(.rules | length) == 2 and .rules[1].argv == ["/bin/sleep","60"]' "$rules" >/dev/null
rule_id="$(jq -r '.rules[0].id' "$rules")"
id="re_$rule_id"
standalone_id="re_cli_$rule_id"
direct_add --dir "$run/standalone" /bin/date | grep -F "Rex configuration reloaded."
r config check "$run/init.lua" >"$run/config-check.log"
grep "$id" "$run/config-check.log"
grep "$standalone_id" "$run/config-check.log"

chosen=$(launch chosen "$run/allowed")
record "$chosen" "any(.records[]; .trusted and .chosen and .rule == \"$id\")"
direct=$(launch direct "$run/standalone")
record "$direct" "any(.records[]; .trusted and .chosen and .rule == \"$standalone_id\")"
outside=$(launch outside "$run/outside")
record "$outside" 'any(.records[]; .trusted != true and .untrusted_reason == "dir_not_allowed")'

stop
start restored
chosen=$(r block ls --session chosen --quiet --short=false)
record "$chosen" "any(.records[]; .trusted and .chosen and .rule == \"$id\")"
direct=$(r block ls --session direct --quiet --short=false)
record "$direct" "any(.records[]; .trusted and .chosen and .rule == \"$standalone_id\")"
for ((i=0; i<50; i++)); do
  if [[ $(wc -l <"$run/allowed/fixture.log") -eq 2 && $(wc -l <"$run/standalone/fixture.log") -eq 2 ]]; then break; fi
  sleep .1
done
[[ $(wc -l <"$run/allowed/fixture.log") -eq 2 ]]
[[ $(wc -l <"$run/standalone/fixture.log") -eq 2 ]]
[[ $(wc -l <"$run/outside/fixture.log") -eq 1 ]]
grep "resuming saved program.*rule=$id" "$run/server-restored.log"

rl disable re
record "$chosen" 'all(.records[]; .trusted != true)'
record "$direct" "any(.records[]; .trusted and .chosen and .rule == \"$standalone_id\")"
printf '通过：独立与 rlm 规则互不串写、分别匹配、都能重启恢复；停用插件不影响独立规则。\n'
