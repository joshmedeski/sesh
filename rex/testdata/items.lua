rex = {}
local M = dofile(arg[1])
local s = M.session_items({
  { Name = "a", Path = os.getenv("HOME") .. "/c/a", Src = "running" },
  { Name = "a", Path = "/x", Src = "config" },
  { Name = "~/c/b", Path = os.getenv("HOME") .. "/c/b", Src = "zoxide" },
  { Name = "c", Src = "custom" },
  { Name = "d", Src = "tmux" },
})
assert(#s == 4, "dedupe by name")
assert(s[4].detail == "rex")
assert(s[1].subtitle == "~/c/a" and s[1].icon == "terminal" and s[1].detail == "rex")
assert(s[2].subtitle == nil and s[2].icon == "folder")
assert(s[3].icon == "tag" and s[3].subtitle == nil)
local w, kinds = M.worktree_items({ { Number = 12, RefType = "pull_request", Title = "Fix", State = "OPEN" }, { Number = 3, RefType = "issue", Name = "3" } })
assert(w[1].id == "12" and w[1].title == "#12 Fix" and w[1].detail == "open" and kinds["12"] == "pull_request")
assert(w[2].title == "#3 3" and kinds["3"] == "issue")
local u = M.url_items("https://a\n  https://b \nhttps://a\n\n")
assert(#u == 2 and u[2].id == "https://b")
local sc = M.script_items({ { name = "build", source = "just", command = "just build", description = "" }, { name = "t", source = "npm", command = "npm t", description = "Tests" } })
assert(sc[1].subtitle == "just build" and sc[2].subtitle == "Tests" and sc[1].detail == "just")


local o = M.options()
assert(o.picker.mode == "terminal" and o.picker.args[3] == "--preview" and o.url.args[1] == nil)
o = M.options({ mode = "ui", url = { mode = "terminal", args = { "--history", "9" } } })
assert(o.picker.mode == "ui" and o.picker.args[3] == nil)
assert(o.url.mode == "terminal" and o.url.args[2] == "9" and o.url.bounds[3] == 0.5)
o = M.options({ worktree_picker = { mode = "ui" }, scripts = { bounds = { 0, 0, 1, 1 } } })
assert(o.worktree_picker.mode == "ui" and o.scripts.bounds[3] == 1 and o.scripts.mode == "terminal")
local ok, err = pcall(M.options, { scripts = { mode = "tui" } })
assert(not ok and err:find("scripts.mode"), err)
ok, err = pcall(M.options, { mode = "popup" })
assert(not ok and err:find("^sesh: mode"), err)
print("options ok")

local actions, layer = {}, nil
local listed = '[{"name":"hud"}]'
rex = {
  exec = function() return { ok = true, stdout = listed } end,
  json = { decode = function(s) return s == "[]" and {} or { { name = "hud" } } end },
  action = function(a) actions[a.name] = a end,
  bind = function() end,
  layout = { block = function(b) return b end },
  session = { new_layer = function(l) layer = l return true end },
}
M.setup({ cache = false, keys = { scripts_run = { ["cmd+h"] = { "hud", popup = { 0.1, 0.1, 0.8, 0.8 } } } } })
actions.sesh_scripts_run_hud.run({ client_id = "c", block_id = nil })
local argv = layer.layout.options.command
assert(layer.bounds[3] == 0.8 and layer.focus)
assert(table.concat(argv, " "):find("scripts run %-%-foreground hud$"), table.concat(argv, " "))
listed, layer = "[]", nil
ok, err = pcall(actions.sesh_scripts_run_hud.run, {})
assert(not ok and err:find("No hud script") and layer == nil, err)
print("scripts_run popup ok")

local calls, prompts, binds, queued, script = {}, {}, {}, {}, {}
local all = {
  { Name = "a", Src = "running" },
  { Name = "b", Src = "tmux" },
  { Name = "z", Src = "zoxide" },
}
actions = {}
rex = {
  exec = function(argv)
    calls[#calls + 1] = table.concat(argv, " ", 2)
    return { ok = true, stdout = "x" }
  end,
  json = { decode = function() return all end },
  action = function(a) actions[a.name] = a end,
  bind = function(key, name, args) binds[key] = { name = name, args = args } end,
  client = { queue = function(name) queued[#queued + 1] = name end },
  ui = { pick = function(p)
    prompts[#prompts + 1] = p
    local answer = table.remove(script, 1)
    if answer == "ctrl+x" then
      actions.sesh_kill.run({}, { switch = true })
      return nil, "cancelled"
    end
    if answer == nil then return nil, "cancelled" end
    return answer
  end },
}
M.setup({ cache = false, mode = "ui" })
assert(binds["palette/ctrl+x"].name == "sesh_kill" and binds["palette/ctrl+x"].args.switch == true)

actions.sesh_kill.run({}, { switch = true })
assert(#queued == 0 and #prompts == 0, "ctrl+x in another palette does nothing")

script = { "ctrl+x", "a", "ctrl+x", "z" }
actions.sesh_picker.run({}, {})
assert(#prompts == 4 and #queued == 2 and queued[1] == "client.palette.toggle")
assert(prompts[1].title == "Sesh" and #prompts[1].items == 3 and prompts[1].allow_other)
assert(prompts[2].title == "Kill session" and #prompts[2].items == 2 and not prompts[2].allow_other)
assert(#prompts[3].items == 1 and prompts[3].items[1].id == "b", "killed row is gone")
assert(prompts[4].title == "Sesh" and #prompts[4].items == 2)
assert(calls[2]:find("%-%-source running$") and calls[3] == "kill -- a", calls[3])
assert(calls[#calls] == "connect -- z")

calls, prompts, script = {}, {}, { "a", "b" }
actions.sesh_kill.run({}, {})
assert(#prompts == 2 and calls[2] == "kill -- a" and calls[4] == "kill -- b")

calls, prompts, script = {}, {}, {}
actions.sesh_picker.run({}, {})
assert(#prompts == 1 and #calls == 1, "escape closes the picker")

binds = {}
M.setup({ cache = false, picker = { kill_key = false } })
assert(next(binds) == nil)
print("kill ok")

local host_calls, host_clients = {}, nil
actions, layer = {}, nil
local reply = { ok = true, code = 0, output = "" }
rex = {
  exec = setmetatable({
    session = function(argv, o)
      host_calls[#host_calls + 1] = { argv = table.concat(argv, " ", 5), opts = o }
      return reply
    end,
    start = function() end,
  }, { __call = function() error("ran on the client") end }),
  call = function(method)
    if method == "server.whoami" then return { principal = { remote_addr = "ip:2", node = "laptop" } } end
    return { clients = host_clients }
  end,
  block = { call = function() return { foreground = { cwd = "/srv/app" } } end },
  action = function(a) actions[a.name] = a end,
  bind = function() end,
  layout = { block = function(b) return b end },
  session = {
    new_layer = function(l) layer = l return true end,
    view = function() return { active_window_id = "w", windows = {} } end,
    set_window_label = function() return true end,
  },
}
local function client(id, addr, node, kind)
  return { client_id = id, info = kind and { kind = kind }, principal = { remote_addr = addr, node = node } }
end
local ctx = { server = "devbox", client_id = "local-id", block_id = "b", session_id = "s" }
host_clients = { client("other", "ip:1", "laptop", "app"), client("mine", "ip:2", "laptop", "app") }
assert(M.host_client(ctx) == "mine", "matches the connection")
assert(M.host_client({ client_id = "local-id" }) == "local-id", "local sessions keep the client")
host_clients = { client("mine", "ip:9", "laptop", "app"), client("cli", "ip:2", "laptop", "cli") }
assert(M.host_client(ctx) == "mine", "falls back to the only app on the same machine")
host_clients = { client("x", "ip:8", "laptop", "app"), client("y", "ip:9", "laptop", "app") }
assert(M.host_client(ctx) == nil, "never guesses between two apps")

host_clients = { client("mine", "ip:2", "laptop", "app") }
M.setup({ cache = false })
actions.sesh_last.run(ctx)
assert(host_calls[1].argv == "sesh last", host_calls[1].argv)
assert(host_calls[1].opts.env.REX_BLOCK == "b" and host_calls[1].opts.env.SESH_REX_CLIENT == "mine")
assert(host_calls[1].opts.env.PATH == nil)

reply = { ok = true, code = 0, output = "https://github.com/o/r/issues/1\n" }
local remote_exec, opened = rex.exec, nil
rex.exec = setmetatable({ session = remote_exec.session, start = remote_exec.start }, {
  __call = function(_, a) opened = table.concat(a, " ") return { ok = true, stdout = "" } end,
})
actions.sesh_browse.run(ctx)
assert(host_calls[2].argv == "sesh worktree browse --print", host_calls[2].argv)
assert(opened:find(" url -- https://github.com/o/r/issues/1", 1, true), opened)
local before = #host_calls
actions.sesh_browse.run({ client_id = "local-id", block_id = "b" })
assert(opened:find(" worktree browse", 1, true) and #host_calls == before, opened)
rex.exec = remote_exec
table.remove(host_calls, 2)

reply = { ok = true, code = 0, output = "/srv/app\n" }
actions.sesh_root.run(ctx)
assert(host_calls[2].argv == "git -C /srv/app rev-parse --show-toplevel", host_calls[2].argv)
assert(host_calls[3].argv == "sesh connect /srv/app", host_calls[3].argv)

actions.sesh_picker.run(ctx, {})
argv = table.concat(layer.layout.options.command, " ")
assert(argv:find("SESH_REX_CLIENT=mine", 1, true) and argv:find(" sesh picker ", 1, true), argv)
assert(not argv:find("PATH=", 1, true) and layer.layout.options.shell == nil, argv)

reply = { ok = false, code = 127, output = "not found" }
ok, err = pcall(actions.sesh_last.run, ctx)
assert(not ok and err == "sesh isn't on the PATH of devbox", err)
reply = { ok = false, code = 1, output = "ERROR\n boom" }
ok, err = pcall(actions.sesh_last.run, ctx)
assert(not ok and err == "boom", err)
rex.exec.session = nil
ok, err = pcall(actions.sesh_last.run, ctx)
assert(not ok and err:find("needs Rex 1.0.2", 1, true), err)
print("remote host ok")
