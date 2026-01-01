package main
import "fmt"; import "time"

func main() {
    ch := make(chan int)

    go func() {
        for i := 1; i <= 10; i++ {
            fmt.Println("Sending", i)
            ch <- i               // blocks until consumer takes it
        }
        fmt.Println("Producer done")
    }()

    time.Sleep(3 * time.Second) // consumer is lazy
    for i := 0; i < 5; i++ {
        fmt.Println("Consumed", <-ch)
        time.Sleep(1 * time.Second)
    }
}
// Producer prints only 5 numbers then waits forever