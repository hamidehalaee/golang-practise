package main
import "fmt"

func main() {
	results := make(chan int)          // ← unbuffered! (or buffer too small)
	for i := 0; i < 5; i++ {
		go func() {
			// do work...
			results <- 42                  // ← this send needs a receiver RIGHT NOW
		}()
	}
	close(jobs)
	for i := 0; i < 5; i++ {            // main tries to receive 5 times
		fmt.Println(<-results)
	}
}