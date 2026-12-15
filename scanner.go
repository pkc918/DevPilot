package main

import (
	"os"
	"path/filepath"
	"strings"
)

type PortScanResult struct {
	Ports      []PortUsage
	RawCount   int
	Diagnostic string
}

type PortScanner interface {
	Scan() (PortScanResult, error)
	Terminate(pids []int) error
}

type ClassifyEnv struct {
	GOOS            string
	CurrentUser     string
	CurrentUID      string
	HomeDir         string
	UserProfile     string
	WindowsDir      string
	ProgramData     string
	ProgramFiles    string
	ProgramFilesX86 string
}

func DefaultClassifyEnv() ClassifyEnv {
	username, uid, home := systemIdentity()
	if username == "" {
		username = os.Getenv("USERNAME")
	}
	if username == "" {
		username = os.Getenv("USER")
	}
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	userProfile := os.Getenv("USERPROFILE")
	if userProfile == "" {
		userProfile = home
	}
	winDir := os.Getenv("WINDIR")
	if winDir == "" {
		winDir = `C:\Windows`
	}
	programData := os.Getenv("PROGRAMDATA")
	if programData == "" {
		programData = `C:\ProgramData`
	}
	programFiles := os.Getenv("PROGRAMFILES")
	if programFiles == "" {
		programFiles = `C:\Program Files`
	}
	programFilesX86 := os.Getenv("PROGRAMFILES(X86)")
	if programFilesX86 == "" {
		programFilesX86 = `C:\Program Files (x86)`
	}
	return ClassifyEnv{
		GOOS:            currentGOOS(),
		CurrentUser:     username,
		CurrentUID:      uid,
		HomeDir:         home,
		UserProfile:     userProfile,
		WindowsDir:      winDir,
		ProgramData:     programData,
		ProgramFiles:    programFiles,
		ProgramFilesX86: programFilesX86,
	}
}

func ClassifyProjectService(usage PortUsage, env ClassifyEnv) bool {
	if usage.Protocol != ProtocolTCP || usage.State != "LISTEN" || usage.PID <= 0 {
		return false
	}
	if !IsLocalListenAddress(usage.Address) {
		return false
	}
	if !isOwnedByCurrentUser(usage, env) {
		return false
	}
	return isUserExecutable(usage.ExecutablePath, usage.WorkingDirectory, env)
}

func isOwnedByCurrentUser(usage PortUsage, env ClassifyEnv) bool {
	if env.GOOS == "windows" {
		owner := normalizeWindowsUser(usage.User)
		current := normalizeWindowsUser(env.CurrentUser)
		if owner != "" && owner == current {
			return true
		}
		if usage.User == "" && env.UserProfile != "" && usage.WorkingDirectory != "" {
			cwd := normalizeWindowsPath(usage.WorkingDirectory)
			profile := normalizeWindowsPath(env.UserProfile)
			return pathStartsWithWindowsDir(cwd, profile)
		}
		return false
	}
	user := strings.TrimSpace(usage.User)
	if user == "" {
		return false
	}
	if strings.EqualFold(user, env.CurrentUser) {
		return true
	}
	return env.CurrentUID != "" && user == env.CurrentUID
}

func normalizeWindowsUser(user string) string {
	user = strings.TrimSpace(user)
	user = strings.ReplaceAll(user, "/", `\`)
	if index := strings.LastIndex(user, `\`); index >= 0 {
		user = user[index+1:]
	}
	return strings.ToLower(user)
}

func isUserExecutable(executablePath, workingDirectory string, env ClassifyEnv) bool {
	switch env.GOOS {
	case "windows":
		return isWindowsUserExecutable(executablePath, workingDirectory, env)
	case "darwin":
		return isDarwinUserExecutable(executablePath, env.HomeDir)
	default:
		return isLinuxUserExecutable(executablePath)
	}
}

func isWindowsUserExecutable(executablePath, workingDirectory string, env ClassifyEnv) bool {
	systemPrefixes := []string{
		env.WindowsDir,
		env.ProgramData,
		env.ProgramFiles,
		env.ProgramFilesX86,
	}
	if workingDirectory != "" {
		return isWindowsDevelopmentDirectory(workingDirectory, systemPrefixes)
	}
	if executablePath == "" {
		return true
	}
	normalized := normalizeWindowsPath(executablePath)
	for _, prefix := range systemPrefixes {
		if pathStartsWithWindowsDir(normalized, normalizeWindowsPath(prefix)) {
			return false
		}
	}
	return true
}

func isWindowsDevelopmentDirectory(path string, systemPrefixes []string) bool {
	normalized := normalizeWindowsPath(path)
	if strings.Contains(normalized, `\appdata\`) {
		return false
	}
	for _, prefix := range systemPrefixes {
		if pathStartsWithWindowsDir(normalized, normalizeWindowsPath(prefix)) {
			return false
		}
	}
	return true
}

func normalizeWindowsPath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.TrimRight(path, `\/`)
	path = strings.ReplaceAll(path, "/", `\`)
	return strings.ToLower(path)
}

func pathStartsWithWindowsDir(path, parent string) bool {
	if parent == "" {
		return false
	}
	return path == parent || strings.HasPrefix(path, parent+`\`)
}

func isDarwinUserExecutable(executablePath, homeDir string) bool {
	if executablePath == "" {
		return true
	}
	lower := strings.ToLower(filepath.Clean(executablePath))
	appPrefixes := []string{"/applications/"}
	if homeDir != "" {
		appPrefixes = append(appPrefixes, strings.ToLower(filepath.Clean(homeDir))+"/applications/")
	}
	for _, prefix := range appPrefixes {
		if strings.HasPrefix(lower+"/", prefix) {
			return false
		}
	}
	systemPrefixes := []string{
		"/usr/sbin/",
		"/usr/libexec/",
		"/system/library/",
		"/system/applications/",
		"/sbin/",
		"/library/apple/",
	}
	for _, prefix := range systemPrefixes {
		if strings.HasPrefix(lower+"/", prefix) {
			return false
		}
	}
	return true
}

func isLinuxUserExecutable(executablePath string) bool {
	if executablePath == "" {
		return true
	}
	lower := filepath.Clean(executablePath)
	systemPrefixes := []string{
		"/usr/sbin/",
		"/usr/libexec/",
		"/sbin/",
		"/lib/systemd/",
		"/snap/",
		"/var/lib/",
	}
	for _, prefix := range systemPrefixes {
		if strings.HasPrefix(lower+"/", prefix) {
			return false
		}
	}
	return true
}

func CleanProcessName(name string) string {
	name = strings.TrimSpace(name)
	if len(name) >= 4 && strings.EqualFold(name[len(name)-4:], ".exe") {
		name = name[:len(name)-4]
	}
	return name
}
