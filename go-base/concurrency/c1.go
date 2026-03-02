package concurrency

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func ConcurrentInit() {
	fmt.Println(runtime.NumCPU())
}

func ConcurrentInit2() {
	fmt.Println("ConcurrentInit2 called")
	runtime.GOMAXPROCS(3)
	go func() {
		fmt.Println("Hello from goroutine1")
		time.Sleep(5 * 1e9)
		fmt.Println("Bye from Goroutine1")
	}()
	go func() {
		fmt.Println("Hello from goroutine2")
		time.Sleep(2 * 1e9)
		fmt.Println("Bye from Goroutine2")
	}()

	time.Sleep(10 * 1e9)
	fmt.Println("Bye From Concurrent 2")
}

func ConcurrentInit3() {
	fmt.Println("ConcurrentInit3 called")

	defer fmt.Println("ConcurrentInit3 defer called")
	wg := new(sync.WaitGroup)
	wg.Add(3)
	go func(wg *sync.WaitGroup) {
		fmt.Println("Hello from goroutine1")
		time.Sleep(3 * 1e9)
		fmt.Println("Bye from Goroutine1")
		wg.Done()
	}(wg)
	go func(wg *sync.WaitGroup) {
		wg.Done()
		fmt.Println("Hello from goroutine2")
		time.Sleep(5 * 1e9)
		fmt.Println("Bye from Goroutine2")
	}(wg)
	wg.Wait()
	fmt.Println("Bye From Concurrent 3")
}
