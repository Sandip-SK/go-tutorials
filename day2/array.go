/*
var array_name = [length]datatype{values} // here length is defined

or

var array_name = [...]datatype{values} // here length is inferred
*/

package main
import "fmt"

func main(){
	var arr1 = [3]int{1, 2, 3}
	arr2 := [5]int{4, 5, 6, 7, 8}
	fmt.Println(arr1)
	fmt.Println(arr2)

	// array with infered length
	var arr3 = [...]int{1,2,3}
	arr4 := [...]int{4,5,6,7,8}
	fmt.Println(arr3)
	fmt.Println(arr4)

	// find length of array
	arr5 := [4]string{"Volvo", "BMW", "Ford", "Mazda"}
  	arr6 := [...]int{1,2,3,4,5,6}

	fmt.Println(len(arr5))
	fmt.Println(len(arr6))

}