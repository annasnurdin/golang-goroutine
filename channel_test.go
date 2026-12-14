package belajar_golang_goroutine

import (
	"fmt"
	"testing"
	"time"
)

func TestCreateChannel(t *testing.T) {
	channel := make(chan string) // membuat channel
	defer close(channel)         // pastikan ditutup

	go func() {
		time.Sleep(3 * time.Second)
		channel <- "Annas"
		fmt.Println("Selesai mengirim data ke channel")
	}()

	data := <-channel
	fmt.Println(data)

	time.Sleep(3 * time.Second)
}

func TestBufferedChannel(t *testing.T) {
	channel := make(chan string, 1) // tambahkan buffer channelnya
	defer close(channel)

	channel <- "Annas"

	fmt.Println("selesai")
}
