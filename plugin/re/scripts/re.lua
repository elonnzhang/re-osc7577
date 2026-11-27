-- re.lua: 添加和加载 re 的 OSC 7577 恢复规则
-- @description.en Adds and loads scoped OSC 7577 resume rules for re
-- @kind command config
-- @call terminal.process
-- @call exec:re

local M = {}
local source = debug.getinfo(1, "S").source
local bundled = source:match("^@?(.+)/plugin/re/scripts/re%.lua$")
bundled = bundled and (bundled .. "/re")

local function fail(field)
  error("re_invalid_" .. field, 0)
end

local function object(value, fields, field)
  if type(value) ~= "table" then fail(field) end
  for key in pairs(value) do
    if not fields[key] then fail(field) end
  end
end

local function array(value, limit, field)
  if type(value) ~= "table" then fail(field) end
  local count = 0
  for key in pairs(value) do
    if type(key) ~= "number" or key < 1 or key % 1 ~= 0 or key > limit then fail(field) end
    count = count + 1
  end
  if count == 0 then fail(field) end
  for i = 1, count do
    if value[i] == nil then fail(field) end
  end
  return count
end

local function text(value, field)
  if type(value) ~= "string" or value:find("%c") then fail(field) end
  return value
end

local function absolute(value, field)
  local path = text(value, field)
  if path:sub(1, 1) ~= "/" or #path < 2 or path:find("/%.%.?/") or path:match("/%.%.?$") then
    fail(field)
  end
  return path
end

local function read_rules()
  local config = os.getenv("XDG_CONFIG_HOME")
  if not config or config == "" then
    local home = os.getenv("HOME")
    config = home and (home .. "/.config")
  end
  local path = absolute(config, "config_dir") .. "/rlm/re.json"
  local f, err, code = io.open(path, "r")
  if not f then
    if code == 2 or (err and err:find("no such file or directory", 1, true)) then return nil end
    fail("rules_file")
  end
  local data = f:read("*a")
  f:close()
  if not data then fail("rules_file") end
  local ok, value = pcall(rex.json.decode, data)
  if not ok or type(value) ~= "table" then fail("rules_file") end
  return value
end

function M.setup(opts)
  -- 空选项使用 rlm run re add 写入的文件；旧版手填的选项保持兼容。
  if opts == nil or (type(opts) == "table" and next(opts) == nil) then
    opts = read_rules()
    if not opts then return end
  end
  -- 在写入任何规则前校验整份配置；没有默认放行项。
  object(opts, { binary = true, rules = true }, "options")
  local binary = absolute(opts.binary, "binary")
  local count = array(opts.rules, 64, "rules")
  local seen, pending = {}, {}
  for i = 1, count do
    local rule = opts.rules[i]
    object(rule, { id = true, argv = true, dirs = true }, "rule")
    local id = text(rule.id, "id")
    if #id > 40 or not id:match("^[a-z][a-z0-9_]*$") or seen[id] then fail("id") end
    seen[id] = true

    local argc = array(rule.argv, 63, "argv")
    local target = text(rule.argv[rule.argv[1] == "--" and 2 or 1], "target")
    if target:sub(1, 1) == "/" then
      absolute(target, "target")
    elseif not target:match("^[a-zA-Z0-9_][a-zA-Z0-9_.+-]*$") then
      fail("target")
    end
    local command = { binary }
    for j = 1, argc do command[#command + 1] = text(rule.argv[j], "argv") end

    local dirc = array(rule.dirs, 64, "dirs")
    local dirs = {}
    for j = 1, dirc do dirs[j] = absolute(rule.dirs[j], "dirs") end
    pending[i] = { name = "resume.trust.re_" .. id, rule = { command = command, dir = dirs } }
  end

  for _, item in ipairs(pending) do rex.set(item.name, item.rule) end
end

if rex.args == nil then return M end

local args = rex.args.argv or {}
if args[1] ~= "add" or #args < 2 then fail("usage_add") end
local config = read_rules()
local binary = absolute(config and config.binary or bundled, "binary")
local argv = { binary, "add", "--source", "rlm" }
if args[2] ~= "--dir" then
  if not rex.block_id then fail("specify_dir_block") end
  local process = rex.block.call("com.superlogical.terminal", "process", { block_id = rex.block_id })
  local foreground = process and (process.foreground or process.child)
  local pwd = foreground and foreground.cwd
  if type(pwd) ~= "string" then fail("specify_dir") end
  argv[#argv + 1] = "--dir"
  argv[#argv + 1] = absolute(pwd, "specify_dir")
end
for i = 2, #args do argv[#argv + 1] = args[i] end
local result = rex.exec(argv)
if not result or not result.ok then
  error((result and result.stderr and result.stderr ~= "" and result.stderr) or "re_add_failed", 0)
end
return { saved = true, next = "rlm enable re (first time) or rex config reload" }
