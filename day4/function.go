package main
import "fmt"

func familyName(fname string, age int) {
  fmt.Println("Hello", age, "year old", fname, "Reynolds")
}

func myFunction(x int, y int) (result int) {
  result = x + y
  return result
}
func myFunction2(x int, y int) int {
  return x + y
}

func main() {
  familyName("Liam", 3)
  familyName("Jenny", 14)
  familyName("Anja", 30)
  fmt.Println(myFunction(5, 10))
  fmt.Println(myFunction2(5, 10))
}