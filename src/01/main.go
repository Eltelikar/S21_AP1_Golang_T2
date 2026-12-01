package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	var result []string

	N, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	M, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println(err)
		return
	}

	for i := range N {
		wg.Go(func() {
			timeSleep := rand.IntN(M)
			time.Sleep(time.Duration(timeSleep) * time.Millisecond)

			result = append(result, "")
			copy(result[1:], result[:len(result)-1])
			result[0] = fmt.Sprintf("#%d: SleepTime - %d", i, timeSleep)
		})

	}

	wg.Wait()

	for _, str := range result {
		fmt.Println(str)
	}
}
