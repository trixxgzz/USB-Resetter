package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"

	"usb-resetter/internal/drives"
	"usb-resetter/internal/reset"
	"usb-resetter/internal/server"
)

type options struct {
	demo    bool
	preview bool
	port    string
}

func parseOptions() options {
	var opt options
	flag.BoolVar(&opt.demo, "demo", false, "use mock USB drives and simulate resets without touching disks")
	flag.BoolVar(&opt.preview, "preview", false, "serve the UI on localhost without opening a desktop window")
	flag.StringVar(&opt.port, "port", "127.0.0.1:0", "preview listen address")
	flag.Parse()
	if runtime.GOOS != "windows" {
		opt.demo = true
		opt.preview = true
	}
	return opt
}

func startServer(opt options) (string, *reset.Engine, error) {
	var lister drives.Lister
	if opt.demo {
		lister = drives.NewDemoStore()
	} else {
		lister = drives.WindowsLister{}
	}
	engine := reset.New(opt.demo, lister)
	srv := server.New(server.Config{
		Demo:    opt.demo,
		Preview: opt.preview,
		Lister:  lister,
		Engine:  engine,
	})
	url, err := srv.ListenAndServe(opt.port)
	if err != nil {
		return "", nil, err
	}
	return url, engine, nil
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "USB Resetter: %v\n", err)
	os.Exit(1)
}
