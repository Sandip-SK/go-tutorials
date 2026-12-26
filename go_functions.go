package main
import "fmt"

func familyName(fname string, age int) {
  fmt.Println("Hello", age, "year old", fname, "Refsnes")
}

func myFunction(x int, y int) int {
  return x + y
}

func myFunction2(x int, y string) (result int, txt1 string) {
  result = x + x
  txt1 = y + " World!"
  return
}

func main() {
  familyName("Liam", 3)
  familyName("Jenny", 14)
  familyName("Anja", 30)

  fmt.Println(myFunction(1, 2))
  fmt.Println(myFunction2(5, "Hello"))
}