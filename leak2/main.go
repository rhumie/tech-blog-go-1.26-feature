package main

import (
	"errors"
	"fmt"
)

func leak() {
	ch := make(chan int)

	go func() {
		// 受信を待つ
		fmt.Println(<-ch)
	}()

	// 何かしらの処理でエラーが発生した場合、送信が行われずゴルーチンがリークする
	if err := something(); err != nil {
		return
	}

	ch <- 1
}

func something() error {
	return errors.New("")
}

func main() {
	leak()
}
