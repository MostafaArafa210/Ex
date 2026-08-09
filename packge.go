package exploit

import "fmt"
import "io/ioutil"


func ReadFlag() {
    data, err := ioutil.ReadFile("/flag.txt")
    if err != nil {
        fmt.Println(err)
        return
    }

    fmt.Print(string(data))
}