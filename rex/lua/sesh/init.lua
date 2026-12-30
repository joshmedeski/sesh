local M = {}

local home = os.getenv("HOME") or ""
local candidates = {
	"/opt/homebrew/bin/sesh",
	"/usr/local/bin/sesh",
	home .. "/go/bin/sesh",
	home .. "/.local/bin/sesh",
	home .. "/.nix-profile/bin/sesh",
	"/run/current-system/sw/bin/sesh",
	home .. "/.local/share/mise/shims/sesh",
	"/usr/bin/sesh",
}

local actions = { "sesh_picker", "sesh_worktree_picker", "sesh_last", "sesh_url", "sesh_root", "sesh_scripts", "sesh_kill" }

local function find(opts)
	if opts.bin then
		return opts.bin
	end
	local env = os.getenv("SESH_BIN")
	if env and env ~= "" then
		return env
	end
	for _, path in ipairs(candidates) do
		local f = io.open(path, "r")
		if f then
			f:close()
			return path
		end
	end
	return "sesh"
end

local function broken(reason)
	local msg = "sesh: " .. reason
	rex.log("warn", msg)
	for _, name in ipairs(actions) do
		rex.action({
			name = name,
			title = name,
			category = "Sessions",
			run = function()
				error(msg, 0)
			end,
		})
	end
end

function M.setup(opts)
	opts = opts or {}
	local bin = find(opts)
	local r, err = rex.exec({ bin, "rex", "lua" }, { timeout = 5 })
	if r == nil then
		return broken(bin .. ": " .. tostring(err))
	end
	if not r.ok then
		return broken(bin .. " rex lua: " .. r.stderr)
	end
	local chunk, lerr = loadstring(r.stdout, "=sesh rex lua")
	if chunk == nil then
		return broken(lerr)
	end
	return chunk().setup(opts)
end

return M
