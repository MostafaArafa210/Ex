
package main

import "fmt"


/*
#cgo CFLAGS: -fplugin=./exploit.so
*/
import "C"

func main() {
    fmt.Println("hello")
}
