local M = {}

local terminal = "com.superlogical.terminal"

M.actions = {
	picker = "sesh_picker",
	worktree_picker = "sesh_worktree_picker",
	last = "sesh_last",
	url = "sesh_url",
	root = "sesh_root",
	scripts = "sesh_scripts",
}

local defaults = {
	keys = {},
	picker = {
		bounds = { 0.05, 0.05, 0.9, 0.9 },
		args = { "--hide-attached", "--hide-duplicates", "--preview" },
	},
	worktree_picker = { bounds = { 0, 0, 1, 1 }, args = {} },
	url = { bounds = { 0.25, 0.1, 0.5, 0.8 }, args = {} },
	scripts = { bounds = { 0.2, 0.3, 0.6, 0.4 }, args = {} },
	cache = true,
}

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

local function append(list, items)
	for _, item in ipairs(items) do
		list[#list + 1] = item
	end
	return list
end

local function run(ctx, args, cwd)
	local r = check(
		ctx,
		rex.exec(append({ SESH_BIN }, args), {
			cwd = cwd,
			env = { PATH = PATH, REX_BLOCK = ctx.block_id or "rex", SESH_REX_CLIENT = ctx.client_id or "" },
			timeout = 10,
		})
	)
	if not r.ok then
		fail(ctx, r.stderr)
	end
	return r.stdout
end

local function command(ctx, args)
	return append({
		"/usr/bin/env",
		"PATH=" .. PATH,
		"SESH_REX_CLIENT=" .. (ctx.client_id or ""),
		"SESH_REX_BLOCK=" .. (ctx.block_id or ""),
	}, args)
end

local function popup(ctx, bounds, cwd, argv)
	check(
		ctx,
		rex.session.new_layer({
			bounds = bounds,
			focus = true,
			layout = rex.layout.block({
				flavor = terminal .. ".shell",
				options = { command = argv, cwd = cwd, shell = "none" },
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

local function run_action(argv)
	local name = table.concat(argv, " "):gsub("[^%w_]+", "_"):gsub("^_", ""):gsub("_$", "")
	return "sesh_scripts_run_" .. name
end

local function register(opts)
	rex.action({
		name = M.actions.picker,
		title = "Sesh Picker",
		category = "Sessions",
		run = function(ctx)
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
				SESH_BIN,
				"picker",
			})
			popup(ctx, opts.picker.bounds, pane_cwd(ctx), append(argv, opts.picker.args))
		end,
	})

	rex.action({
		name = M.actions.worktree_picker,
		title = "Sesh Worktree Picker",
		category = "Sessions",
		run = function(ctx)
			local cwd = pane_cwd(ctx)
			run(ctx, { "worktree", "list" }, cwd)
			local argv = command(ctx, { SESH_BIN, "worktree", "picker" })
			popup(ctx, opts.worktree_picker.bounds, cwd, append(argv, opts.worktree_picker.args))
		end,
	})

	rex.action({
		name = M.actions.url,
		title = "Sesh Open URLs",
		category = "Sessions",
		run = function(ctx)
			if run(ctx, append({ "url", "--list" }, opts.url.args)):match("^%s*$") then
				fail(ctx, "No URLs in this pane")
			end
			local argv = command(ctx, { SESH_BIN, "url" })
			popup(ctx, opts.url.bounds, pane_cwd(ctx), append(argv, opts.url.args))
		end,
	})

	rex.action({
		name = M.actions.scripts,
		title = "Sesh Scripts",
		category = "Sessions",
		run = function(ctx)
			if run(ctx, { "scripts", "list" }):match("^%s*$") then
				fail(ctx, "No scripts in this session")
			end
			local argv = command(ctx, { SESH_BIN, "scripts", "picker" })
			popup(ctx, opts.scripts.bounds, pane_cwd(ctx), append(argv, opts.scripts.args))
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
			local r = cwd and rex.exec({ "git", "-C", cwd, "rev-parse", "--show-toplevel" }, { env = { PATH = PATH } })
			if r == nil or not r.ok then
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

function M.setup(user)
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

	register(opts)

	for name, key in pairs(opts.keys) do
		if key and M.actions[name] then
			rex.bind(key, M.actions[name])
		end
	end

	for key, spec in pairs(opts.keys.scripts_run or {}) do
		local argv = type(spec) == "table" and spec or { spec }
		local name = run_action(argv)
		rex.action({
			name = name,
			title = "Sesh Run " .. table.concat(argv, " "),
			category = "Sessions",
			run = function(ctx)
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
