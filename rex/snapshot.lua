local list, err = rex.call("session.attach_all", { event_scope = "session" })
if err ~= nil then error(err, 0) end

local function tiled_block(w)
  local first
  for _, l in ipairs(w.layers or {}) do
    if l.kind == "tiled" then
      for _, b in ipairs(l.blocks or {}) do
        if b.block_id == w.focused_block_id then return b.block_id end
        first = first or b.block_id
      end
    end
  end
  return first or w.focused_block_id
end

local function block_ids(w)
  local ids
  for _, l in ipairs(w.layers or {}) do
    for _, b in ipairs(l.blocks or {}) do
      ids = ids or {}
      ids[#ids + 1] = b.block_id
    end
  end
  return ids
end

local sessions = {}
for _, s in ipairs(list.sessions or {}) do
  local item = { id = s.session_id, label = s.label }
  local view = rex.call("session.view", { session_id = s.session_id })
  if view ~= nil then
    item.active_window_id = view.active_window_id
    for _, w in ipairs(view.windows or {}) do
      item.windows = item.windows or {}
      item.windows[#item.windows + 1] = { window_id = w.window_id, label = w.label, block_ids = block_ids(w) }
      if w.window_id == view.active_window_id then item.block_id = tiled_block(w) end
    end
  end
  if item.block_id ~= nil then
    local args = { session_id = s.session_id, block_id = item.block_id, args = {}, method = "size" }
    local size = rex.call("block.method", args)
    item.rows = size and size.rows
    for _, d in ipairs((size and size.desired) or {}) do
      if item.shown_at == nil or d.updated_at > item.shown_at then item.shown_at = d.updated_at end
    end
    args.method = "process"
    local proc = rex.call("block.method", args)
    if proc ~= nil and proc.foreground ~= nil then item.cwd = proc.foreground.cwd end
  end
  sessions[#sessions + 1] = item
end
return { sessions = sessions }
