package main

import (
	"errors"
	"fmt"
)

func leak() {
	ch := make(chan int)
	go func() {
		// 送信を待つ
		ch <- 1
	}()

	// 何かしらの処理でエラーが発生した場合、受信が行われずゴルーチンがリークする
	if err := something(); err != nil {
		return
	}
	fmt.Println(<-ch)
}

func something() error {
	return errors.New("")
}

func main() {
	leak()
}
