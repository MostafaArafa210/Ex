package exploit

import (
    "fmt"
    "io/ioutil"
)

func ReadFlag() {
    data, err := ioutil.ReadFile("/flag.txt")
    if err != nil {
        fmt.Println(err)
        return
    }

    fmt.Print(string(data))
}