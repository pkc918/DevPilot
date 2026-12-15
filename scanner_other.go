//go:build !darwin && !linux && !windows

package main

import "fmt"

type unsupportedScanner struct{}

func newPlatformScanner() PortScanner {
	return unsupportedScanner{}
}

func (unsupportedScanner) Scan() (PortScanResult, error) {
	return PortScanResult{}, fmt.Errorf("当前平台不受支持")
}

func (unsupportedScanner) Terminate([]int) error {
	return fmt.Errorf("当前平台不受支持")
}
