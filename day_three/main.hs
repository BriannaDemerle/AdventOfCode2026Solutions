module Main where

type Forest = [[Bool]]

parse' :: String -> Forest
parse' = map (map ((==) '#')) . lines

parse :: IO Forest
parse = do
  s <- readFile "input.txt"
  return (parse' s)

forestAt forest x y =
  if x >= length forest then False
  else if x < 0 then False
  else if y >= length (forest !! 0) then False
  else if y < 0 then False
  else (forest !! x) !! y 

hasSquareAtWith1 forest x y size = 
  forestAt forest x            y        &&
  forestAt forest (x + size) y          &&
  forestAt forest x          (y + size) &&
  forestAt forest (x + size) (x + size)


boolToInt True = 1
boolToInt False = 0

squaresAt1' forest x y 0 = 0
squaresAt1' forest x y size = squaresAt1' forest x y (size - 1) + (boolToInt $ hasSquareAtWith1 forest x y size)

squaresAt1 forest x y = squaresAt1' forest x y $ min (length forest - x - 1) ((length $ forest !! 0) - y - 1)

range 0 = [0]
range n = range (n - 1) ++ [n]

getAllSquares forest =
  [(x, y) | x <- xs, y <- ys ]
  where xs = range $ ((length forest) - 1)
        ys = range $ ((length (forest !! 0)) - 1)

getAnswer1 forest = sum $ map (\(x,y) -> squaresAt1 forest x y) $ getAllSquares forest

hasSquareAtWith2 forest x y dx dy = 
  forestAt forest x y &&
  forestAt forest (x + dx) (y + dy) &&
  forestAt forest (x - dy) (y + dx) &&
  forestAt forest (x + dx - dy) (y + dx + dy)

squaresAt2' forest x y dx 0 = 0
squaresAt2' forest x y 0 dy = (boolToInt $ hasSquareAtWith2 forest x y 0 dy) + squaresAt2' forest x y (length forest - x) (dy - 1)
squaresAt2' forest x y dx dy = (boolToInt $ hasSquareAtWith2 forest x y dx dy) + squaresAt2' forest x y (dx - 1) dy

squaresAt2 forest x y = squaresAt2' forest x y (length forest - x) (length (forest !! 0) - y)

getAnswer2 forest = sum $ map (\(x, y) -> squaresAt2 forest x y) $ getAllSquares forest

main :: IO ()
main = do
  input <- parse
  print $ show $ getAnswer2 input
