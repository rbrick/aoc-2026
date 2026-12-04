from io import StringIO
from math import cos, radians, sin


class Solution:
    def part_one(self, reader):
        lines = []

        def valid(cell):
            return cell[0] < len(lines) and cell[1] < len(lines[cell[0]])

        def at(cell):
            return lines[cell[0]][cell[1]]

        def trace(cell, direction):
            curr_cell = cell
            lines = []
            while valid(curr_cell):
                curr_cell = (curr_cell[0] + direction[0], curr_cell[1] + direction[1])
                if not valid(curr_cell):
                    break
                if at(curr_cell) == "#":
                    lines.append(curr_cell)
            return lines

        for line in reader:
            lines.append(line.strip())

        squares = 0
        for y in range(len(lines)):
            for x in range(len(lines[y])):
                cell = (y, x)
                val = lines[y][x]
                if val == ".":
                    continue
                if val == "#":
                    # diagonals of this current cell
                    for candidate in trace(cell, (1, 1)):
                        corners = [
                            at(cell),
                            at((cell[0], candidate[1])),
                            at(candidate),
                            at((candidate[0], cell[1])),
                        ]

                        if "".join(corners) == "####":
                            squares += 1
        return str(squares)

    def part_two(self, reader):
        lines = []
        
        def at(cell):
            return lines[cell[0]][cell[1]]

        def rotate(vec, deg):
            rad = radians(deg)
            c, s = cos(rad), sin(rad)
            x, y = vec[1], vec[0]

            xp = (x * c) - (y * s)
            yp = (x * s) + (y * c)
            return (round(yp, 10), round(xp, 10))

        def add(a, b):
            return (round(a[0] + b[0], 10), round(a[1] + b[1], 10))

        def sub(a, b):
            return (round(a[0] - b[0], 10), round(a[1] - b[1], 10))

        for line in reader:
            lines.append(line.strip())

        trees = set()

        for y in range(len(lines)):
            for x in range(len(lines[y])):
                cell = (y, x)
                if at(cell) == "#":
                   trees.add(cell)

        squares = 0

        for cell in trees:
            # diagonals of this current cell
            for candidate in trees:
                if cell == candidate: continue
                
                # corners = [at(cell), at((cell[0], candidate[1])), at(candidate), at((candidate[0], cell[1]))]
                center = (
                    (cell[0] + candidate[0]) / 2,
                    (cell[1] + candidate[1]) / 2,
                )
                displacement = (cell[0] - center[0], cell[1] - center[1])

                corners = [
                    cell,
                    candidate,
                    add(center, rotate(displacement, 90)),
                    sub(center, rotate(displacement, 90)),
                ]

                if all(c in trees for c in corners):
                   squares += 1

        return str(squares // 4)
