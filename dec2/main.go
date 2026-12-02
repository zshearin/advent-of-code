package main

import (
  "fmt"
  "os"
)

func computeDistance(start int, end int) int {
  distance := end - start
  if distance <= 0 {
    return 6 + distance
  }
  return distance 
}

func  main() {
  myMap := map[rune]int{
    'r': 0,
    'o': 1,
    'y': 2,
    'g': 3,
    'b': 4,
    'v': 5,
  }


  if len(os.Args) < 2 {
    fmt.Println("need input")
    return
  }

  input := os.Args[1]

  curPos := myMap['r'] 

  totalDistance := 0

  for _, char := range input {
    nextPos := myMap[char]
    curDistance := computeDistance(curPos, nextPos)
    totalDistance = totalDistance + curDistance
    curPos = nextPos
  }

  fmt.Printf("distance: %d\n", totalDistance)
}
