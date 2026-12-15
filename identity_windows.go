//go:build windows

package main

import "os"

func systemIdentity() (username, uid, home string) {
	username = os.Getenv("USERNAME")
	home = os.Getenv("USERPROFILE")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	return username, "", home
}
