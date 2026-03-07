package concurrency

import (
	"fmt"
	"time"
)

func BlockingDemo() {

	ch := make(chan int, 100)

	go func() {
		// feeder function
		for i := 0; ; i++ {
			fmt.Println("channel buffer fed with ", i)
			ch <- i
		}
	}()

	go func() {
		// consumer function
		for {
			time.Sleep(5 * 1e9)
			fmt.Println("consumed by 5 : ", <-ch)
		}
	}()
	go func() {
		// consumer function
		for {
			time.Sleep(4 * 1e9)
			fmt.Println("consumed by 4 : ", <-ch)
		}
	}()
	go func() {
		// consumer function
		for {
			time.Sleep(3 * 1e9)
			fmt.Println("consumed by 3 : ", <-ch)
		}
	}()
	go func() {
		// consumer function
		for {
			time.Sleep(2 * 1e9)
			fmt.Println("consumed by 2 : ", <-ch)
		}
	}()
	go func() {
		// consumer function
		for {
			time.Sleep(1 * 1e9)
			fmt.Println("consumed by 1 : ", <-ch)
		}
	}()

	time.Sleep(100 * 1e9)

}
