local M = {}

M.levels = {}
M.current_level = 1
M.best_steps = {}

local SAVE_FILE = sys.get_save_file("defold_sokoban_v2", "records")

function M.init()
	M.load_levels()
	local saved = sys.load(SAVE_FILE)
	if saved and saved.best_steps then
		M.best_steps = saved.best_steps
	end
end

function M.load_levels()
	M.levels = {}
	local raw_data, err = sys.load_resource("/assets/levels.txt")
	if not raw_data then
		print("讀取關卡失敗:", err)
		return
	end

	local current_grid = {}
	for line in raw_data:gmatch("([^\r\n]*)[\r\n]?") do
		if line:sub(1, 1) ~= ";" then
			if line:match("^%s*$") then
				if #current_grid > 0 then
					table.insert(M.levels, current_grid)
					current_grid = {}
				end
			else
				table.insert(current_grid, line)
			end
		end
	end
	if #current_grid > 0 then
		table.insert(M.levels, current_grid)
	end
end

function M.get_best(level_idx)
	return M.best_steps[level_idx] or -1
end

function M.record_win(steps)
	local prev = M.get_best(M.current_level)
	if prev == -1 or steps < prev then
		M.best_steps[M.current_level] = steps
		sys.save(SAVE_FILE, { best_steps = M.best_steps })
		return true
	end
	return false
end

function M.is_last_level()
	return M.current_level >= #M.levels
end

return M
