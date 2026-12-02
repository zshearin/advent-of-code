package main

import ( 
  "encoding/csv"
  "fmt"
  "io"
  "log"
  "os"
  "sort"
  "strconv"
)

func main() {
  file, err := os.Open("dec1.csv")
  if err != nil {
    log.Fatal(err)
  }
  defer file.Close()
  reader := csv.NewReader(file)

  numCounts := make(map[int]int) 

  for {
    row, err := reader.Read()
    if err  == io.EOF {
      break
    }
    if err != nil {
      log.Fatal(err)
    }
    
    number, err := strconv.Atoi(row[0])
    if err != nil {
      fmt.Println("invalid num:", err)
      continue
    }
    _, exists := numCounts[number]
    if exists {
      numCounts[number] = numCounts[number] +1
    } else {
      numCounts[number] = 1
    }
  }

  valuesByKeys := make(map[int][]int)

  for key, value := range numCounts {
    valuesByKeys[value] = append(valuesByKeys[value], key)
  }

  numbersIHave := []int{}
  highestCountsSorted := make([]int, 0, len(valuesByKeys))
  for key := range valuesByKeys {
    highestCountsSorted = append(highestCountsSorted, key)
  }

  sort.Ints(highestCountsSorted)

  //Star 1 vs star 2: change the order of the loop:
  for i := 0; i < len(highestCountsSorted); i++ {
  //for i := len(highestCountsSorted) -1; i >= 0; i-- {
    key := highestCountsSorted[i]
    values := valuesByKeys[key]
    for _, val := range values {
      if len(numbersIHave) == 3 {
        break
      }
      numbersIHave = append(numbersIHave, val)
    } 
    if len(numbersIHave) == 3 {
      break
    }
  }

  mult := 1
  for _, val := range numbersIHave {
     mult = mult * val 
  }
  fmt.Println("Answer: %d", mult)

}
