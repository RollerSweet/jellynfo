//go:build !linux

package main

// dropRoot does nothing outside the container.
func dropRoot(string) error { return nil }
