package main
import "fmt"; import "time"

func main() {
    ch := make(chan int, 10) // buffer = 10

    go func() {
        for i := 1; i <= 10; i++ {
            fmt.Println("Sending", i)
            ch <- i               // never blocks because buffer has space
        }
        fmt.Println("Producer done instantly")
    }()

    time.Sleep(3 * time.Second) // consumer still lazy
    for i := 0; i < 10; i++ {
        fmt.Println("Consumed", <-ch)
    }
}
// Producer finishes immediately!