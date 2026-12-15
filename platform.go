package main

import "github.com/egoist/mygo"

type Platform interface {
	RevealPath(path string)
	CopyText(text string)
	OpenExternal(url string) error
}

type MyGoPlatform struct{}

func (MyGoPlatform) RevealPath(path string) {
	mygo.Shell.ShowItemInFolder(path)
}

func (MyGoPlatform) CopyText(text string) {
	mygo.Clipboard.WriteText(text)
}

func (MyGoPlatform) OpenExternal(url string) error {
	return mygo.Shell.OpenExternal(url)
}

type noopPlatform struct{}

func (noopPlatform) RevealPath(string)         {}
func (noopPlatform) CopyText(string)           {}
func (noopPlatform) OpenExternal(string) error { return nil }

type WindowActions struct {
	ShowMain func()
}
