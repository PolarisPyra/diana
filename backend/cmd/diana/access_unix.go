//go:build unix

package main

import "syscall"

// writable is os.access(dir, W_OK).
func writable(dir string) bool { return syscall.Access(dir, 0x2) == nil }
