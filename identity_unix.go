//go:build !windows

package main

import (
	"os"
	"os/user"
	"strconv"
)

func systemIdentity() (username, uid, home string) {
	if current, err := user.Current(); err == nil {
		username = current.Username
		uid = current.Uid
		home = current.HomeDir
	}
	if username == "" {
		username = os.Getenv("USER")
	}
	if uid == "" {
		uid = strconv.Itoa(os.Getuid())
	}
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	return username, uid, home
}
