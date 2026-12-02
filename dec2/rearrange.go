package main

import (
  "os"
  "sort"
  "fmt"
)

//This just sorts the list into longest order - output of this just use the other program 
func main() {
  //represents distances away from the starting point of 'r'
  myMap := map[rune]int{
    'r': 6, 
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
  chars := []rune(input)

  // just always pick the farthest away
  sort.Slice(chars,  func(i, j int) bool {
    return myMap[chars[i]] > myMap[chars[j]]
  })

  result := string(chars)
  fmt.Printf(result)
}
