// Goroutines are lightweight threads managed by the Go programming language runtime that allow functions to run concurrently. They are more efficient than traditional OS threads because they require less memory and have faster startup time.

// Every Go program starts with a main goroutine, and when it finishes execution, all other goroutines are terminated.

// Managed by Go runtime (not OS directly)
// Enable easy concurrency using the go keyword
// Multiple goroutines can run simultaneously
// Syntax
// func functionName() { 
//     // statements    
// }
// // Run as Goroutine
// go functionName()

package main
import (
    "fmt"
    "time"
)

func display(str string) {
    for i := 0; i < 3; i++ {
        fmt.Println(str)
    }
}

func main() {
    go display("Hello, Goroutine!")
    
    time.Sleep(time.Second)// Wait for goroutine
    display("Hello, Main!")
}