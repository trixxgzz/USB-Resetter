//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"usb-resetter/internal/admin"

	"github.com/jchv/go-webview2"
)

func main() {
	opt := parseOptions()
	if !opt.demo && !admin.IsAdmin() {
		if err := admin.RelaunchElevated(); err != nil {
			messageBox("USB Resetter", "Administrator access is required to reset USB drives.\n\n"+err.Error())
			os.Exit(1)
		}
		return
	}

	url, _, err := startServer(opt)
	if err != nil {
		fatal(err)
	}

	if opt.preview {
		fmt.Println(url)
		select {}
	}

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "USB Resetter",
			Width:  1180,
			Height: 780,
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		messageBox("USB Resetter", "Microsoft Edge WebView2 Runtime is required.\n\nWindows 10/11 usually includes it. Install the Evergreen WebView2 Runtime from Microsoft, then reopen USB Resetter.")
		os.Exit(1)
	}
	defer w.Destroy()
	w.SetSize(1180, 780, webview2.HintMin)
	w.Navigate(url)
	w.Run()
}

func messageBox(title, text string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(title)
	c, _ := syscall.UTF16PtrFromString(text)
	proc.Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), 0x10)
}
