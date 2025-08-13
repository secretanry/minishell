package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	shell := NewShell(sigChan)

	go func() {
		if err := shell.Run(sigChan); err != nil {
			fmt.Fprintf(os.Stderr, "Shell error: %v\n", err)
			os.Exit(1)
		}
	}()

	<-sigChan
	fmt.Println("\nShutting down mini shell...")
	shell.Shutdown()
}
