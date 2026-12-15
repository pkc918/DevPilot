package main

import "runtime"

func currentGOOS() string {
	return runtime.GOOS
}
