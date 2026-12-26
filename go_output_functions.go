// Print()
// Println()
// Printf()
package main
import "fmt"
func main(){
	var i, j string = "Hello", "World"
	fmt.Print(i, j)
	fmt.Println(i, j)
	fmt.Printf("%s %s\n", i, j)
	fmt.Printf("i has value: %v and type: %T\n", i, i)
  fmt.Printf("j has value: %v and type: %T", j, j)

  // Formatting Verbs
    var k = 15.5
  var txt = "Hello World!"

  fmt.Printf("%v\n", k)
  fmt.Printf("%#v\n", k)
  fmt.Printf("%v%%\n", k)
  fmt.Printf("%T\n", k)

  fmt.Printf("%v\n", txt)
  fmt.Printf("%#v\n", txt)
  fmt.Printf("%T\n", txt)
}