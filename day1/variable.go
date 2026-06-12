package main
import "fmt"

func main(){
	var stu1 string = "Sandip" // type specified string
	var stu2 = "Sandy" // type inferred by the compiler
	x:= 25 // type is inferred

	fmt.Println(stu1)
	fmt.Println(stu2)
	fmt.Println(x)


	// Variables can be declared without initialization, in which case they will have the zero value of their type
	var stu3 string // zero value is an empty string
	var roll int // zero value is 0
	var c bool // zero value is false

	fmt.Println(stu3)
	fmt.Println(roll)
	fmt.Println(c)
}