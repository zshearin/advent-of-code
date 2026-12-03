package main

import( 
  "os"
  "bufio"
  "fmt"
)

func buildArrayOfArraysFromInput(path string) ([][]bool, error) {
  file, err := os.Open(path)
  if err != nil {
    return nil, err
  }
  defer file.Close()
  var grid [][]bool
  scanner := bufio.NewScanner(file)
  
  for scanner.Scan() {
    line := scanner.Text()
    row := make([]bool, len(line))
    for col := 0; col < len(line); col++ {
      switch line[col] {
        case '#':
          row[col] = true
        case '.':
          row[col] = false
        default:
          return nil, fmt.Errorf("invalid char at index: %d %d", len(grid)+1, col+1)
      }
    }
    grid = append(grid, row)
  }
  if err := scanner.Err(); err != nil {
    return nil, err
  }

  return grid, nil
}

func isOutOfBounds(x int, y int, squareSize int) bool {
  if x < 0 || y < 0 || x >= squareSize || y >= squareSize {
    return true
  }
  return false
}

func computeSquaresWithThisTopLeftCorner(x int, y int, grid [][]bool) int {
  //start with top left corner
  //iterate through all next points that could be 2nd point 
    //2nd point being directly right of or more (i.e. over := 1)
    //  either in same row or in later row (down := 0 and -1 because
  count := 0
  for over := 1; over < len(grid); over++ {
    for down := 0; down < len(grid)-1; down++ {
      point2X := x + over
      point2Y := y + down

      if isOutOfBounds(point2X, point2Y, len(grid)) {
        continue
      }
    
      if grid[point2Y][point2X] == true {
        point3X := x+over - down      
        point3Y := y+down + over
        if isOutOfBounds(point3X, point3Y, len(grid)) {
          continue
        }
        point4X := x - down 
        point4Y := y + over 
        if isOutOfBounds(point4X, point4Y, len(grid)) {
          continue
        }

        if grid[point3Y][point3X] == true &&
            grid[point4Y][point4X] == true {
          count = count + 1
        }
      }     
    }
  }  
  return count
}


func main() {
  grid, err := buildArrayOfArraysFromInput("input.txt")
  if err != nil {
    fmt.Fprintln(os.Stderr, err)
    return
  }

  total := 0
  
  // -1 on length because last row and column can't have a square that's top left corner starts there
  for i := 0; i < len(grid)-1; i++ {
    inner := grid[i]
    for j := 0; j < len(inner)-1; j++ {
      if grid[i][j] == true {
        countForHere := computeSquaresWithThisTopLeftCorner(j,i,grid)
        total = total + countForHere
      }
    } 
  }

  fmt.Println(total)
}
