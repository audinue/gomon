package main

import (
	"errors"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/rjeczalik/notify"
)

type Process struct {
	cmd  *exec.Cmd
	name string
	arg  []string
}

func NewProcess(args []string) Process {
	return Process{
		cmd:  nil,
		name: args[0],
		arg:  args[1:],
	}
}

func (p *Process) Start() error {
	p.cmd = exec.Command(p.name, p.arg...)
	p.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	p.cmd.Stdout = os.Stdout
	p.cmd.Stderr = os.Stderr
	return p.cmd.Start()
}

func (p *Process) Stop() error {
	pgid, err := syscall.Getpgid(p.cmd.Process.Pid)
	if err != nil {
		return err
	}
	err = syscall.Kill(-pgid, syscall.SIGTERM)
	if err != nil {
		return err
	}
	_, err = p.cmd.Process.Wait()
	if err != nil {
		return err
	}
	return nil
}

func (p *Process) Restart() error {
	return errors.Join(p.Stop(), p.Start())
}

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
