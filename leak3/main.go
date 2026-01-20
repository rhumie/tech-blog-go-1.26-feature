package main

import (
	"fmt"
)

func leak() {
	ch := make(chan int)
	go func() {
		for x := range ch {
			fmt.Println(x)
		}
	}()
	ch <- 1
}

func main() {
	leak()
}
