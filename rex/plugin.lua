local M = {}

local terminal = "com.superlogical.terminal"

M.actions = {
	picker = "sesh_picker",
	worktree_picker = "sesh_worktree_picker",
	last = "sesh_last",
	url = "sesh_url",
	root = "sesh_root",
	scripts = "sesh_scripts",
	kill = "sesh_kill",
	browse = "sesh_browse",
}

M.pickers = { "picker", "worktree_picker", "url", "scripts" }

local defaults = {
	keys = {},
	mode = "terminal",
	picker = { bounds = { 0.05, 0.05, 0.9, 0.9 }, kill_key = "ctrl+x" },
	worktree_picker = { bounds = { 0, 0, 1, 1 } },
	url = { bounds = { 0.25, 0.1, 0.5, 0.8 } },
	scripts = { bounds = { 0.2, 0.3, 0.6, 0.4 } },
	cache = true,
}

local default_args = {
	picker = {
		ui = { "--hide-attached", "--hide-duplicates" },
		terminal = { "--hide-attached", "--hide-duplicates", "--preview" },
	},
}

local modes = { ui = true, terminal = true }

local function fail(ctx, msg)
	if ctx.client_id then
		rex.exec.start(
			{ "sh", "-c", 'sleep 3; rex -C "$1" do client.notice.dismiss', "sh", ctx.client_id },
			{ detach = true, env = { PATH = PATH } }
		)
	end
	local lines = {}
	for line in (msg or ""):gmatch("[^\n]+") do
		line = line:match("^%s*(.-)%s*$")
		if line ~= "" and line ~= "ERROR" then
			lines[#lines + 1] = line
		end
	end
	error(#lines > 0 and table.concat(lines, " ") or "sesh failed", 0)
end

local function check(ctx, result, err)
	if result == nil then
		fail(ctx, err)
	end
	return result
end

local function pane_cwd(ctx)
	if ctx.block_id == nil then
		return nil
	end
	local p = rex.block.call(terminal, "process", { block_id = ctx.block_id })
	if p and p.foreground and p.foreground.cwd then
		return p.foreground.cwd
	end
	local r = rex.block.call(terminal, "pwd", { block_id = ctx.block_id })
	local path = r and r.pwd and r.pwd:match("^file://[^/]*(/.*)$")
	return path and path:gsub("%%(%x%x)", function(h)
		return string.char(tonumber(h, 16))
	end) or nil
end

function M.host_client(ctx)
	if not ctx.server then
		return ctx.client_id
	end
	local me = rex.call("server.whoami", {})
	local list = rex.call("client.list", { kinds = { "app" } })
	if me == nil or list == nil then
		return nil
	end
	for _, field in ipairs({ "remote_addr", "pid", "node" }) do
		local value, found, count = me.principal[field], nil, 0
		for _, c in ipairs(list.clients or {}) do
			if value and c.info and c.info.kind == "app" and c.principal[field] == value then
				found, count = c.client_id, count + 1
			end
		end
		if count == 1 then
			return found
		end
	end
	return nil
end

local function append(list, items)
	for _, item in ipairs(items) do
		list[#list + 1] = item
	end
	return list
end

local quiet_stderr =
	[[exec 3>&1; err=$("$@" 2>&1 >&3); code=$?; [ "$code" -eq 0 ] || printf '%s\n' "$err"; exit "$code"]]

local function exec_on_host(ctx, argv, cwd)
	if rex.exec.session == nil then
		return nil, "Sesh needs Rex 1.0.2 or later to work in a session on " .. ctx.server
	end
	local r, err = rex.exec.session(append({ "sh", "-c", quiet_stderr, "sh" }, argv), {
		cwd = cwd,
		block = ctx.block_id,
		env = { REX_BLOCK = ctx.block_id or "rex", SESH_REX_CLIENT = M.host_client(ctx), TMUX = false },
		timeout = 10,
	})
	if r == nil then
		return nil, err
	end
	if r.code == 127 then
		return nil, argv[1] .. " isn't on the PATH of " .. ctx.server
	end
	if r.timed_out then
		return nil, argv[1] .. " timed out on " .. ctx.server
	end
	return { ok = r.ok, stdout = r.output, stderr = r.output }
end

local function exec(ctx, argv, cwd)
	if ctx.server then
		return exec_on_host(ctx, argv, cwd)
	end
	return rex.exec(argv, {
		cwd = cwd,
		env = { PATH = PATH, REX_BLOCK = ctx.block_id or "rex", SESH_REX_CLIENT = ctx.client_id or "" },
		timeout = 10,
	})
end

local function sesh(ctx, args)
	return append({ ctx.server and "sesh" or SESH_BIN }, args)
end

local function run(ctx, args, cwd)
	local r = check(ctx, exec(ctx, sesh(ctx, args), cwd))
	if not r.ok then
		fail(ctx, r.stderr)
	end
	return r.stdout
end

local function command(ctx, args)
	local argv = { "/usr/bin/env" }
	if not ctx.server then
		argv[2] = "PATH=" .. PATH
	end
	append(argv, {
		"SESH_REX_CLIENT=" .. (M.host_client(ctx) or ""),
		"SESH_REX_BLOCK=" .. (ctx.block_id or ""),
	})
	return append(argv, args)
end

local function popup(ctx, bounds, cwd, argv)
	check(
		ctx,
		rex.session.new_layer({
			bounds = bounds,
			focus = true,
			layout = rex.layout.block({
				flavor = terminal .. ".shell",
				options = { command = argv, cwd = cwd, shell = not ctx.server and "none" or nil },
			}),
		})
	)
end

local function active_window(ctx)
	local view = check(ctx, rex.session.view({ session_id = ctx.session_id }))
	for _, w in ipairs(view.windows or {}) do
		if w.window_id == view.active_window_id then
			return w.window_id, w.label
		end
	end
	return view.active_window_id, nil
end

local restore_label =
	[[s=$1 w=$2 l=$3; shift 3; trap 'rex window rename -s "$s" "$w" "$l" >/dev/null' EXIT HUP TERM; "$@"]]

local function run_json(ctx, args, cwd)
	local value, err = rex.json.decode(run(ctx, args, cwd))
	if value == nil and err then
		fail(ctx, err)
	end
	return value or {}
end

local function pick(ctx, title, placeholder, items)
	local choice, why = rex.ui.pick({
		title = title,
		placeholder = placeholder,
		items = items,
	})
	if choice == nil and why ~= "cancelled" then
		fail(ctx, "Sesh: " .. tostring(why))
	end
	return choice
end

local icons = { rex = "terminal", zoxide = "folder", config = "gear", tmuxinator = "package" }

local running = { running = true, tmux = true }

local home = os.getenv("HOME") or ""

local function tilde(path)
	if home ~= "" and path:sub(1, #home) == home then
		return "~" .. path:sub(#home + 1)
	end
	return path
end

local max_items = 2000

function M.session_items(sessions)
	local items, seen = {}, {}
	for _, s in ipairs(sessions) do
		if #items == max_items then
			break
		end
		if s.Name and not seen[s.Name] then
			seen[s.Name] = true
			local path = s.Path and tilde(s.Path)
			local src = running[s.Src] and "rex" or s.Src
			items[#items + 1] = {
				id = s.Name,
				title = s.Name,
				subtitle = path ~= s.Name and path or nil,
				icon = icons[src] or "tag",
				detail = src,
			}
		end
	end
	return items
end

function M.without_killed(sessions, killed)
	local out = {}
	for _, s in ipairs(sessions) do
		if not (running[s.Src] and killed[s.Name]) then
			out[#out + 1] = s
		end
	end
	return out
end

function M.running_sessions(sessions)
	local out = {}
	for _, s in ipairs(sessions) do
		if running[s.Src] then
			out[#out + 1] = s
		end
	end
	return out
end

function M.worktree_items(entries)
	local items, kinds = {}, {}
	for _, w in ipairs(entries) do
		local id = tostring(w.Number)
		if #items < max_items and not kinds[id] then
			kinds[id] = w.RefType
			items[#items + 1] = {
				id = id,
				title = "#" .. id .. " " .. (w.Title or w.Name or ""),
				subtitle = w.Path and tilde(w.Path),
				icon = w.RefType == "pull_request" and "branch" or "tag",
				detail = w.State and w.State:lower(),
			}
		end
	end
	return items, kinds
end

function M.url_items(text)
	local items, seen = {}, {}
	for line in text:gmatch("[^\n]+") do
		local url = line:match("^%s*(.-)%s*$")
		if url ~= "" and not seen[url] and #items < max_items then
			seen[url] = true
			items[#items + 1] = { id = url, icon = "link" }
		end
	end
	return items
end

function M.script_items(scripts)
	local items = {}
	for _, s in ipairs(scripts) do
		if #items == max_items then
			break
		end
		local description = s.description ~= "" and s.description or nil
		items[#items + 1] = {
			id = s.name,
			subtitle = description or s.command,
			icon = "terminal",
			detail = s.source,
		}
	end
	return items
end

local function run_action(argv)
	local name = table.concat(argv, " "):gsub("[^%w_]+", "_"):gsub("^_", ""):gsub("_$", "")
	return "sesh_scripts_run_" .. name
end

local open_picker = nil

local function pick_session(ctx, killing, items)
	local current = { switch = false }
	open_picker = current
	local name, why
	if killing then
		name, why = rex.ui.pick({ title = "Kill session", placeholder = "Filter sessions to kill", items = items })
	else
		name, why = rex.ui.pick({
			title = "Sesh",
			placeholder = "Filter sessions or type a path",
			items = items,
			allow_other = true,
		})
	end
	if open_picker == current then
		open_picker = nil
	end
	if name == nil and why ~= "cancelled" then
		fail(ctx, "Sesh: " .. tostring(why))
	end
	if type(name) == "table" then
		name = name.text
	end
	return name, name == nil and current.switch
end

local function session_palette(ctx, opts, source, killing)
	local cwd = pane_cwd(ctx)
	local killed = {}
	while true do
		local list = append({ "list", "--json" }, opts.picker.mode == "ui" and opts.picker.args or default_args.picker.ui)
		local only = killing and "running" or source
		if only then
			append(list, { "--source", only })
		end
		local sessions = M.without_killed(run_json(ctx, list, cwd), killed)
		if killing then
			sessions = M.running_sessions(sessions)
			if #sessions == 0 then
				if next(killed) then
					return
				end
				fail(ctx, "No other sessions to kill")
			end
		end
		local name, switch = pick_session(ctx, killing, M.session_items(sessions))
		if switch then
			killing = not killing
		elseif name == nil then
			return
		elseif killing then
			run(ctx, { "kill", "--", name }, cwd)
			killed[name] = true
		else
			run(ctx, { "connect", "--", name }, cwd)
			return
		end
	end
end

local function register(opts)
	rex.action({
		name = M.actions.picker,
		title = "Sesh Picker…",
		category = "Sessions",
		args = { source = "string?" },
		run = function(ctx, args)
			if opts.picker.mode == "terminal" then
				local cwd = pane_cwd(ctx)
				local window_id, label = active_window(ctx)
				check(
					ctx,
					rex.session.set_window_label({
						session_id = ctx.session_id,
						window_id = window_id,
						label = "Sesh picker",
					})
				)
				local argv = command(ctx, {
					"/bin/sh",
					"-c",
					restore_label,
					"sh",
					ctx.session_id,
					window_id,
					label or "",
				})
				append(argv, sesh(ctx, { "picker" }))
				append(argv, opts.picker.args)
				if args and args.source then
					append(argv, { "--source", args.source })
				end
				return popup(ctx, opts.picker.bounds, cwd, argv)
			end
			session_palette(ctx, opts, args and args.source, false)
		end,
	})

	rex.action({
		name = M.actions.kill,
		title = "Sesh Kill Session…",
		category = "Sessions",
		args = { switch = "boolean?" },
		run = function(ctx, args)
			if not (args and args.switch) then
				return session_palette(ctx, opts, nil, true)
			end
			if open_picker then
				open_picker.switch = true
				rex.client.queue("client.palette.toggle")
			end
		end,
	})

	rex.action({
		name = M.actions.worktree_picker,
		title = "Sesh Worktree Picker…",
		category = "Sessions",
		run = function(ctx)
			local cwd = pane_cwd(ctx)
			if opts.worktree_picker.mode == "terminal" then
				run(ctx, { "worktree", "list" }, cwd)
				local argv = command(ctx, sesh(ctx, { "worktree", "picker" }))
				return popup(ctx, opts.worktree_picker.bounds, cwd, append(argv, opts.worktree_picker.args))
			end
			local list = append({ "worktree", "list", "--json" }, opts.worktree_picker.args)
			local items, kinds = M.worktree_items(run_json(ctx, list, cwd))
			if #items == 0 then
				fail(ctx, "No worktrees for this repository")
			end
			local number = pick(ctx, "Sesh worktrees", "Filter by number or title", items)
			if number then
				local connect = { "worktree", "connect", number }
				if kinds[number] == "pull_request" then
					append(connect, { "--pr" })
				end
				run(ctx, connect, cwd)
			end
		end,
	})

	rex.action({
		name = M.actions.url,
		title = "Sesh Open URLs…",
		category = "Sessions",
		run = function(ctx)
			local items = M.url_items(run(ctx, append({ "url", "--list" }, opts.url.args)))
			if #items == 0 then
				fail(ctx, "No URLs in this pane")
			end
			if opts.url.mode == "terminal" then
				local argv = command(ctx, sesh(ctx, { "url" }))
				return popup(ctx, opts.url.bounds, pane_cwd(ctx), append(argv, opts.url.args))
			end
			local url = pick(ctx, "Sesh URLs", "Filter URLs", items)
			if url then
				run(ctx, { "url", "--", url })
			end
		end,
	})

	rex.action({
		name = M.actions.scripts,
		title = "Sesh Scripts…",
		category = "Sessions",
		run = function(ctx)
			local items = M.script_items(run_json(ctx, { "scripts", "list", "--json" }))
			if #items == 0 then
				fail(ctx, "No scripts in this session")
			end
			if opts.scripts.mode == "terminal" then
				local argv = command(ctx, sesh(ctx, { "scripts", "picker" }))
				return popup(ctx, opts.scripts.bounds, pane_cwd(ctx), append(argv, opts.scripts.args))
			end
			local name = pick(ctx, "Sesh scripts", "Filter scripts", items)
			if name then
				run(ctx, append({ "scripts", "run", name }, opts.scripts.args))
			end
		end,
	})

	rex.action({
		name = M.actions.browse,
		title = "Sesh Open Issue in Browser",
		category = "Sessions",
		run = function(ctx)
			if not ctx.server then
				run(ctx, { "worktree", "browse" })
				return
			end
			local url = run(ctx, { "worktree", "browse", "--print" }):gsub("%s+$", "")
			run({ client_id = ctx.client_id }, { "url", "--", url })
		end,
	})

	rex.action({
		name = M.actions.last,
		title = "Sesh Last Session",
		category = "Sessions",
		run = function(ctx)
			run(ctx, { "last" })
		end,
	})

	rex.action({
		name = M.actions.root,
		title = "Sesh Git Root Session",
		category = "Sessions",
		run = function(ctx)
			local cwd = pane_cwd(ctx)
			if cwd == nil then
				fail(ctx, "Not in a git repository")
			end
			local r = check(ctx, exec(ctx, { "git", "-C", cwd, "rev-parse", "--show-toplevel" }))
			if not r.ok then
				fail(ctx, "Not in a git repository")
			end
			run(ctx, { "connect", (r.stdout:gsub("%s+$", "")) })
		end,
	})
end

local function start_cache_listener()
	local running = rex.exec({ "pgrep", "-f", CACHE_TAG }, { env = { PATH = PATH } })
	if running ~= nil and not running.ok then
		rex.exec.start(
			{ "rex", "do", "-", "--all", CACHE_TAG },
			{ detach = true, stdin = CACHE_SCRIPT, env = { PATH = PATH } }
		)
	end
end

local function merge(base, over)
	local out = {}
	for k, v in pairs(base) do
		out[k] = v
	end
	for k, v in pairs(type(over) == "table" and over or {}) do
		out[k] = v
	end
	return out
end

local function check_mode(mode, where)
	if not modes[mode] then
		error("sesh: " .. where .. ' must be "ui" or "terminal", got ' .. tostring(mode), 0)
	end
end

function M.options(user)
	user = user or {}
	local opts = {}
	for name, value in pairs(defaults) do
		if type(value) == "table" then
			opts[name] = merge(value, user[name])
		elseif user[name] ~= nil then
			opts[name] = user[name]
		else
			opts[name] = value
		end
	end
	check_mode(opts.mode, "mode")
	for _, name in ipairs(M.pickers) do
		local picker = opts[name]
		picker.mode = picker.mode or opts.mode
		check_mode(picker.mode, name .. ".mode")
		picker.args = picker.args or (default_args[name] or {})[picker.mode] or {}
	end
	return opts
end

function M.setup(user)
	local opts = M.options(user)

	register(opts)

	for name, key in pairs(opts.keys) do
		if key and M.actions[name] then
			rex.bind(key, M.actions[name])
		end
	end

	if opts.picker.kill_key then
		rex.bind("palette/" .. opts.picker.kill_key, M.actions.kill, { switch = true })
	end

	for key, spec in pairs(opts.keys.scripts_run or {}) do
		local argv = type(spec) == "table" and spec or { spec }
		local name = run_action(argv)
		rex.action({
			name = name,
			title = "Sesh Run " .. table.concat(argv, " "),
			category = "Sessions",
			run = function(ctx)
				if argv.popup then
					local found = false
					for _, s in ipairs(run_json(ctx, { "scripts", "list", "--json" })) do
						found = found or s.name == argv[1]
					end
					if not found then
						fail(ctx, "No " .. argv[1] .. " script in this session")
					end
					local cmd = command(ctx, append(sesh(ctx, { "scripts", "run", "--foreground" }), argv))
					return popup(ctx, argv.popup, pane_cwd(ctx), cmd)
				end
				run(ctx, append({ "scripts", "run" }, argv))
			end,
		})
		rex.bind(key, name)
	end

	if opts.cache then
		start_cache_listener()
	end
	return M
end

return M
