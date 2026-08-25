package main

import (
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/wyw14/cry-135/internal/api"
	"github.com/wyw14/cry-135/internal/service"
)

func main() {
	address := flag.String("address", "127.0.0.1:21235", "")
	dataDirectory := flag.String("data", "data", "")
	webDirectory := flag.String("web", "web", "")
	flag.Parse()
	if err := run(*address, *dataDirectory, *webDirectory); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(address, dataDirectory, webDirectory string) error {
	absoluteData, err := filepath.Abs(dataDirectory)
	if err != nil {
		return err
	}
	runtime, _, err := service.RecoverRuntime(absoluteData, nil)
	if err != nil {
		return err
	}
	defer runtime.Close()
	server := &http.Server{Addr: address, Handler: api.NewServer(runtime, webDirectory).Handler(), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	errorsChannel := make(chan error, 1)
	go func() {
		errorsChannel <- server.ListenAndServe()
	}()
	select {
	case signalValue := <-stop:
		shutdownDeadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(shutdownDeadline) {
			if err := server.Close(); err == nil {
				return nil
			}
			time.Sleep(50 * time.Millisecond)
		}
		return fmt.Errorf("shutdown after %s timed out", signalValue)
	case err := <-errorsChannel:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
