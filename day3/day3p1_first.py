class Solution:
    def part_one(self, reader):
        lines = []
        
        def valid(cell):
            return cell[0] < len(lines) and cell[1] < len(lines[cell[0]])
        
        def at(cell):
            return lines[cell[0]][cell[1]]
        
        for line in reader:
            lines.append(line.strip())
            
        squares = 0
        for y in range(len(lines)):
            for x in range(len(lines[y])):
                cell = (y, x)
                val = lines[y][x]

                if val == '.': continue
                if val == '#':      
                   stack = list()                   
                   stack.append(cell)
                   
                   step = 1
                   while len(stack) > 0:
                       current = stack.pop()
                       corners = [
                           current,
                           (current[0] + step, current[1]),
                           (current[0], current[1] + step),
                           (current[0] + step, current[1] + step)
                       ]
                       
                       has_square = True
                       all_valid = True
                       for corner in corners:
                           if not valid(corner) or at(corner) != '#': 
                               has_square = False
                               all_valid = valid(corner)
                               break
                       
                       if has_square:
                           squares+=1
                           if all_valid:
                               stack.append(current)
                               step += 1
                       elif all_valid:
                           stack.append(current)
                           step += 1
                           
        return str(squares)
