class Solution:
    def islandsAndTreasure(self, grid: List[List[int]]) -> None:
        q = []

        ROWS, COLS = len(grid), len(grid[0])

        for i in range(ROWS):
            for j in range(COLS):
                if grid[i][j] == 0:
                    q.append(Point(i, j))

        dist = 1
        DIRECTIONS = [(1,0),(-1,0),(0,1),(0,-1)]
        while len(q) > 0:
            size = len(q)

            for i in range(size):
                p = q[i]

                for a, b in DIRECTIONS:
                    x, y = p.x + a, p.y + b

                    if x < 0 or x >= ROWS: continue
                    if y < 0 or y >= COLS: continue
                    if grid[x][y] < 2147483647: continue

                    grid[x][y] = dist
                    q.append(Point(x, y))

            q = q[size:]
            dist += 1

class Point:
    def __init__(self, x:int, y:int):
        self.x = x
        self.y = y