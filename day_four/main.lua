function GetInput()
	local f = assert(io.open("input.txt", "r"))
	local contents = f:read("*all")
	f:close()
	return contents
end

function SplitLines(str)
	local lines = {}
	for s in str:gmatch("[^\r\n]+") do
		table.insert(lines, s)
	end
	return lines
end

function MatchOnto(onto, with)
	local matched = {}
	for i = 1, with:len() do
		local v = string.sub(with, i, i)
		if v == nil or v == "?" then
			matched[i] = onto[i]
		elseif onto[i] == nil or onto[i] == "?" then
			matched[i] = v
		elseif v == onto[i] then
			matched[i] = v
		else
			return nil
		end
	end

	return matched
end

function FindBest(str)
	for currentlen = 1, str:len() do
		local possible = true
		local t = {}
		for sliceidx = 0, math.floor(str:len() / currentlen) do
			local currentSlice = string.sub(str, currentlen * sliceidx + 1, currentlen * (sliceidx + 1) + 1)
			local matched = MatchOnto(t, currentSlice)
			if matched == nil then
				possible = false
				break
			end
			t = matched
		end

		if possible then
			return currentlen
		end
	end

	return str:len()
end

local total = 0
local bigbarcode = ""

for _, line in ipairs(SplitLines(GetInput())) do
	bigbarcode = bigbarcode .. line
	total = total + FindBest(line)
end

print(total)
print(FindBest(bigbarcode))
