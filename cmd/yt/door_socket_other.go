//go:build !linux && !darwin

package main

// Native Windows handle selection belongs to GoDoors.
func doorSocket() (func(), error) { return func() {}, nil }
