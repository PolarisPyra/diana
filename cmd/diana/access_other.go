//go:build !unix

package main

import "os"

// writable approximates os.access(dir, W_OK) by creating a file.
func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".diana-w-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}
