package belajar_golang_goroutine

import (
	"fmt"
	"testing"
	"time"
)

func RunHelloWorld() {
	fmt.Println("Hello world")
}

func DisplayNumber(number int) {
	fmt.Println("Display", number)
}

func TestCreateGoroutine(t *testing.T) {
	go RunHelloWorld() // running secara acynchronous, tidak ditunggu sampai selesai
	fmt.Println("Aw")

	time.Sleep(1 * time.Second) // bengong untuk melihat go routine nya jalan
}

func TestManyGoroutine(t *testing.T) {
	for i := range 1000 {
		go DisplayNumber(i) // ini pakai go routine, nanti hasilnya tidak urut
		// tidak urut karena running nya asynchronous
		// go routine ini ibarat aplikasi di dalam aplikasinya.
	}
	time.Sleep(5 * time.Second)
}

func GiveMeResponse(channel chan string) {
	time.Sleep(2 * time.Second)
	channel <- "Annas"
}

func TestChannelAsParameter(t *testing.T) {
	channel := make(chan string)
	defer close(channel)

	go GiveMeResponse(channel)

	data := <-channel
	fmt.Println(data)

	time.Sleep(5 * time.Second)
}

func OnlyIn(channel chan<- string) { // hanya dapat mengirim data
	time.Sleep(2 * time.Second)
	channel <- "Annas"
}

func OnlyOut(channel <-chan string) { // hanya dapat menerima data
	data := <-channel
	fmt.Println(data)
}

func TestInOutChannel(t *testing.T) {
	channel := make(chan string)
	defer close(channel)

	go OnlyIn(channel)
	go OnlyOut(channel)

	time.Sleep(5 * time.Second)
}
