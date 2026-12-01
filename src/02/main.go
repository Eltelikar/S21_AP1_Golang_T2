package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	K, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	N, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println(err)
		return
	}

	ch2 := sqr(gen(K, N))

	for val := range ch2 {
		fmt.Println(val)
	}
}

func gen(K, N int) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		defer fmt.Println("Gen goroutine done!")

		for i := K; i <= N; i++ {
			ch <- i
		}
	}()

	return ch
}

func sqr(inputCh <-chan int) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		defer fmt.Println("Square goroutine done!")

		for val := range inputCh {
			ch <- (val * val)
		}
	}()

	return ch
}
