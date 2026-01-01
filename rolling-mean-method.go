package main

// Write your answer here, and then test your code.
// Your job is to implement the RollingMean() method.

import (
	"fmt"
	"strings"
)

// Change these boolean values to control whether you see 
// the expected answer and/or hints.
const showExpectedResult = false;
const showHints = false;

const WindowSize = 3

type NumericType interface {
	int64 | float64
}

type MovingAverage[T NumericType] struct {
	Position     int
	WindowValues [WindowSize]T
	WindowFilled bool
	Input        <-chan T
	Output       chan<- string
}

func NewMovingAverage[T NumericType](in <-chan T, 
    out chan<- string) *MovingAverage[T] {
	return &MovingAverage[T]{
		Input:  in,
		Output: out,
	}
}

// CalculateMean prints the window and its calculated mean.
func (ma *MovingAverage[T]) CalculateMean() string {
	values := make([]string, WindowSize)
	var sum float64
	for i, v := range ma.WindowValues {
		values[i] = fmt.Sprint(v)
		sum += float64(v)
	}
	mean := sum / WindowSize
	return fmt.Sprintf("[%s] = %.2f", strings.Join(values, ","), mean)
}

func (ma *MovingAverage[T]) RollingMean() {
    // Reset state in case this is reused
    ma.Position = 0
    ma.WindowFilled = false
    for i := range ma.WindowValues {
        ma.WindowValues[i] = 0 // clear the array (zero value)
    }

    for value := range ma.Input {
        // Put the new value into the current position of the sliding window
        ma.WindowValues[ma.Position] = value
        ma.Position++

        // When we have filled the window the first time
        if ma.Position == WindowSize {
            ma.WindowFilled = true
        }

        // Only emit a mean when we have at least one complete window
        if ma.WindowFilled {
            // Build the slice that represents the current window
            var currentWindow []T
            if ma.Position < WindowSize {
                // shouldn't happen after filling, but safe
                currentWindow = ma.WindowValues[:ma.Position]
            } else {
                // Normal case: circular window
                for i := 0; i < WindowSize; i++ {
                    idx := (ma.Position + i) % WindowSize
                    currentWindow = append(currentWindow, ma.WindowValues[idx])
                }
            }

            // Temporarily copy the current window into WindowValues in order
            // so CalculateMean() prints it nicely as [a,b,c]
            copy(ma.WindowValues[:], currentWindow)

            // Send the formatted string to output channel
            ma.Output <- ma.CalculateMean()
        }

        // Wrap around the position when we exceed the window size
        if ma.Position >= WindowSize {
            ma.Position = 0
        }
    }

    close(ma.Output)
}


func ReadResults(output <-chan string) []string {
	var results []string
	for r := range output {
		results = append(results, r)
	}
	return results
}

func main(){
	numbers := []int64{5, 7, 9, 6, 8, 10}
	input := make(chan int64)
	output := make(chan string)
	movingAvg := NewMovingAverage(input, output)
	go movingAvg.RollingMean()
	go func() {
		for _, n := range numbers {
			input <- n
		}
		close(input)
	}()

	learnerResult := ReadResults(output)
	for _, res := range learnerResult {
		fmt.Println(res)
	}
}