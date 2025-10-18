package main

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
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
