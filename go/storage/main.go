package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
	//we don't really need that unless IRQ is involved
)

var PORT string

var rompath string
var storage *NEStorage

// var (
// 	cpuBusConnector libnesbus.ReadableWriteable
// )

func usage() {
	fmt.Printf("USAGE: %s rom.nes\n", os.Args[0])
}

func init() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	//TODO: we may check if file exists
	rompath = os.Args[1]

	PORT = os.Getenv("PORT")
	if PORT == "" {
		PORT = "8080"
	}

}

func main() {

	storage = NewStorage()

	if err := storage.Connect(rompath, time.Second); err != nil {
		storage.Storage.CpuBus.Print(storage.start, storage.end)
		panic(err)
	}
	defer storage.Close()

	http.HandleFunc("/contact", handleAnotherAddress)

	fmt.Printf("Server is listening on port %s...\n", PORT)
	if err := http.ListenAndServe(":"+PORT, nil); err != nil {
		fmt.Println("Error starting server:", err)
	}
}
