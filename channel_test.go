package belajar_golang_goroutine

import (
	"fmt"
	"testing"
)

func TestCreateChannel(t *testing.T) {
	channel := make(chan string) // membuat channel
	defer close(channel)         // pastikan ditutup

	channel <- "Annas" // mengirim data ke channel

	var data string  // deklarasi
	data = <-channel // mengambil data dari channel, dimassukkan ke var data

	// atau
	datanama := <-channel

	fmt.Println(<-channel) // langsung dikirim ke parameter dari channel
}
