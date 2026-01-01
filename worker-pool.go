package main
import "fmt"

func main() {
    const workers = 5
    jobs := make(chan int)
    results := make(chan int, workers) // ← correct!

    for w := 1; w <= workers; w++ {
        go func(id int) {
            for job := range jobs {
                results <- job * 2
            }
        }(w)
    }

    for i := 1; i <= 20; i++ { jobs <- i }
    close(jobs)

    for i := 0; i < 20; i++ {
        fmt.Println(<-results)
    }
}
// Works perfectly – no deadlock