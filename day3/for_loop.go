package main
import "fmt"

func main() {
  for i:=0; i < 5; i++ {
    if i == 3 {
      continue
    }
   fmt.Println(i)
  }

  fruits := [3]string{"apple", "orange", "banana"}
  for idx, val := range fruits {
     fmt.Printf("%v\t%v\n", idx, val)
  }

  for _, val := range fruits {
     fmt.Printf("%v\n", val)
  }

  for idx, _ := range fruits {
     fmt.Printf("%v\n", idx)
  }

}