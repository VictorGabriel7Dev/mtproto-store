//go:build unix

package main

import "syscall"

func makeFIFO(p string) error { return syscall.Mkfifo(p, 0600) }
