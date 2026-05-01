package concurrency

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func StartProcessWithContext() {

	timedFunction := func(ctx context.Context, runDuration int64, cancelTriggerDuration int64, wg *sync.WaitGroup) {
		defer func() {
			wg.Done()
		}()

		ctx_, cancel := context.WithCancel(ctx)
		result := make(chan string, 1)
		err := make(chan error, 1)
		go func() {
			defer func() {
				err <- errors.New("Timeout Triggered :" + fmt.Sprint(runDuration))
				cancel()
			}()
			time.Sleep(time.Duration(cancelTriggerDuration))
		}()

		go func() {
			defer func() {
				result <- "exectuted"
			}()
			time.Sleep(time.Duration(runDuration))
		}()

		select {
		case <-ctx_.Done():
			fmt.Println("context error :", ctx_.Err().Error(), " error message from timer :", (<-err).Error())
			return
		case <-result:
			fmt.Println("function executed successfully: ", runDuration)
			return
		}
	}

	wg := new(sync.WaitGroup)
	for i := 1; i <= 10000; i++ {
		ctx := context.Background()
		wg.Add(1)
		go timedFunction(ctx, int64(i*1e4), int64(5000*1e4), wg)
	}

	wg.Wait()

}
