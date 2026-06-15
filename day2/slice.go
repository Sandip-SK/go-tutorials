// slice_name := []datatype{values}
// myslice := []int{}

package main
import "fmt"

func main(){
	myslice := []int{1,2,3}
	fmt.Println(len(myslice))
	fmt.Println(cap(myslice))
	fmt.Println(myslice)

	// make slice from array
	arr1 := [6]int{10, 11, 12, 13, 14,15}
	myslice1 := arr1[2:4]

	fmt.Printf("myslice = %v\n", myslice1)
	fmt.Printf("length = %d\n", len(myslice1))
	fmt.Printf("capacity = %d\n", cap(myslice1))

	// change elements of a slice
	prices := []int{10,20,30}
	prices[2] = 50
	fmt.Println(prices[0])
	fmt.Println(prices[2])

	// append elements to a slice slice_name = append(slice_name, element1, element2, ...)
	myslice1 = append(myslice1, 20, 21)
  fmt.Printf("myslice1 = %v\n", myslice1)
  fmt.Printf("length = %d\n", len(myslice1))
  fmt.Printf("capacity = %d\n", cap(myslice1))
}