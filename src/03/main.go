package main

import (
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

func main() {
	K, err := strconv.ParseUint(os.Args[1], 10, 0)
	if err != nil {
		fmt.Println(err)
		return
	}

	var wg sync.WaitGroup
	sigCh := make(chan os.Signal, 1)

	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	wg.Go(func() {
		var t uint64

		for i := 0; ; i++ {
			select {
			case <-sigCh:
				fmt.Println("Gracefull ending!")
				return
			default:
				time.Sleep(time.Duration(K) * time.Second)
				t += K
				fmt.Printf("Tick %d since %d\n", i, t)
			}
		}
	})

	wg.Wait()
}
