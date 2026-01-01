package main

import (
	"fmt"
	"time"
)

func main() {
	const workers = 3

	processed := make(chan int, workers) // incoming finished orders
	partial   := make(chan int, workers) // partial stats – buffer = workers
	done      := make(chan struct{})     // shutdown signal

	// 3 Stats Workers
	for i := 0; i < workers; i++ {
		go func(id int) {
			fmt.Printf("Worker %d ready\n", id)
			for {
				select {
				case job, ok := <-processed:
					if !ok {
						fmt.Printf("Worker %d exiting (no more jobs)\n", id)
						return
					}
					// we don't need the job value, just that work arrived
					_ = job

					time.Sleep(100 * time.Millisecond) // simulate work
					partial <- 10                       // +10 revenue (always succeeds because buffer = workers)

				case <-done:
					fmt.Printf("Worker %d stopped by done signal\n", id)
					return
				}
			}
		}(i)
	}

	// Accountant
	total := 0
	go func() {
		for {
			select {
			case revenue, ok := <-partial:
				if !ok {
					fmt.Printf("Accountant finished. Final revenue: %d\n", total)
					return
				}
				total += revenue
				fmt.Printf("Revenue → %d\n", total)

			case <-done:
				fmt.Println("Accountant stopped by done signal")
				return
			}
		}
	}()

	// Send 15 orders
	for i := 0; i < 15; i++ {
		processed <- i
	}

	// Graceful shutdown – the only correct order
	fmt.Println("\nClosing the shop...")
	close(done)        // 1. Tell everyone to stop taking new work
	time.Sleep(300 * time.Millisecond)
	close(processed)   // 2. Unblock workers waiting on processed
	// DO NOT close(partial) here – workers may still send last results
	time.Sleep(500 * time.Millisecond) // give workers time to finish last job
	close(partial)     // 3. Now 100% safe – buffer absorbed all final sends

	fmt.Printf("Shop closed cleanly. Final revenue: %d\n", total)
}