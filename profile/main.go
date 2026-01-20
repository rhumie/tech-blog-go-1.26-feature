package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
)

func leak() {
	ch := make(chan int)
	defer close(ch)
	go func() {
		for x := range ch {
			fmt.Println(x)
		}
	}()
	ch <- 1
}

func main() {
	leak()
	if err := http.ListenAndServe("127.0.0.1:6060", nil); err != nil {
		panic(err)
	}
}
