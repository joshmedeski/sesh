local function refresh()
	rex.exec.start({ SESH_BIN, "cache", "refresh" }, { detach = true, env = { PATH = PATH, REX_BLOCK = "rex", TMUX = false } })
end

for _, event in ipairs({ "session_created", "session_destroyed", "session_label_changed", "client_connected" }) do
	rex.on(event, refresh)
end
