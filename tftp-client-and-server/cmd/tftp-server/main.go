package main

import (
	"flag"
	"log"
	"os"

	"github.com/apkuznetsov/computer-networks-2019/tftp"
)

// tftp-server раздаёт один и тот же файл всем RRQ-запросам (учебная реализация
// TFTP из пакета tftp). Файл payload берётся из флага -p, адрес — из -a.
func main() {
	address := flag.String("a", "127.0.0.1:69", "listen address")
	payload := flag.String("p", "payload.png", "file to serve to clients")
	flag.Parse()

	p, err := os.ReadFile(*payload)
	if err != nil {
		log.Fatal(err)
	}

	s := tftp.Server{Payload: p}

	if err := s.ListenAndServe(*address); err != nil {
		log.Fatal(err)
	}
}
