package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rjeczalik/notify"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}
	notifyCh := make(chan notify.EventInfo, 1)

	err := notify.Watch("./...", notifyCh, notify.Create, notify.Write, notify.Remove)
	if err != nil {
		log.Println(err)
		return
	}

	defer notify.Stop(notifyCh)

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)

	process := NewProcess(args)

	err = process.Start()
	if err != nil {
		log.Println(err)
	}

	delay := 16 * time.Millisecond
	timer := time.NewTimer(delay)
	timer.Stop()

	for {
		select {
		case <-timer.C:
			err = process.Restart()
			if err != nil {
				log.Println(err)
			}
		case <-notifyCh:
			timer.Stop()
			timer.Reset(delay)
		case <-signalCh:
			err = process.Stop()
			if err != nil {
				log.Println(err)
			}
			os.Exit(0)
		}
	}
}
