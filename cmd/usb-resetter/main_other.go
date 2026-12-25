//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	opt := parseOptions()
	url, _, err := startServer(opt)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("USB Resetter preview: %s\n", url)
	fmt.Println("Demo mode is on. No disks will be touched.")
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
}
