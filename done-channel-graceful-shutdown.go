package main
import "fmt"; import "os"

func main() {
    jobs := make(chan int, 10)
    done := make(chan struct{}, 1) // size 1 so close() never blocks

    go func() {
        for i := 1; i <= 50; i++ {
            select {
            case jobs <- i: 
            case <-done: return
            }
        }
    }()

    fmt.Println("Press Enter to stop...")
    os.Stdin.Read(make([]byte, 1))
    done <- struct{}{} // or close(done)
    fmt.Println("Stopped")
}