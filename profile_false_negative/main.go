package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
)

// グローバルに保持される channel
var gch = make(chan int)

func leak() {
	go func() {
		for x := range gch {
			fmt.Println(x)
		}
	}()
	gch <- 1
}

func main() {
	leak()
	if err := http.ListenAndServe("127.0.0.1:6060", nil); err != nil {
		panic(err)
	}
}
