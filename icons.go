package main

import (
	"bytes"
	"embed"
	"image"
	"image/png"
	"path/filepath"
	"strings"
	"sync"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"
)

//go:embed resources/icon.png
var appIconPNG []byte

//go:embed resources/process-icons
var processIconFS embed.FS

var appIconBitmap *ui.Bitmap
var trayIconBytes []byte
var trayIconOnce sync.Once

type processIconAsset struct {
	svg    *ui.SVG
	bitmap *ui.Bitmap
}

type iconSet struct {
	network  *ui.SVG
	refresh  *ui.SVG
	folder   *ui.SVG
	copy     *ui.SVG
	window   *ui.SVG
	close    *ui.SVG
	chevron  *ui.SVG
	download *ui.SVG
	warning  *ui.SVG
	search   *ui.SVG
	terminal *ui.SVG
	stack    *ui.SVG
	settings *ui.SVG
	check    *ui.SVG
	power    *ui.SVG
}

var processIcons map[string]processIconAsset
var appIcons iconSet

func init() {
	processIcons = make(map[string]processIconAsset)
	entries, err := processIconFS.ReadDir("resources/process-icons")
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			data, readErr := processIconFS.ReadFile("resources/process-icons/" + entry.Name())
			if readErr != nil {
				continue
			}
			name := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
			switch strings.ToLower(filepath.Ext(entry.Name())) {
			case ".svg":
				if parsed, parseErr := ui.ParseSVG(data); parseErr == nil {
					processIcons[name] = processIconAsset{svg: parsed}
				}
			case ".png":
				if decoded, decodeErr := ui.DecodeBitmap(data); decodeErr == nil {
					processIcons[name] = processIconAsset{bitmap: decoded}
				}
			}
		}
	}
	if decoded, decodeErr := ui.DecodeBitmap(appIconPNG); decodeErr == nil {
		appIconBitmap = decoded
	}
	trayIconBytes = buildTrayIconPNG()
	appIcons = iconSet{
		network:  mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="5" cy="12" r="2"/><circle cx="19" cy="5" r="2"/><circle cx="19" cy="19" r="2"/><path d="M7 12l10-6M7 12l10 6"/></svg>`),
		refresh:  mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 7v5h-5"/><path d="M4 17v-5h5"/><path d="M6.1 9a7 7 0 0 1 11.5-2L20 9"/><path d="M17.9 15a7 7 0 0 1-11.5 2L4 15"/></svg>`),
		folder:   mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h5l2 2h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>`),
		copy:     mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15h-1a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>`),
		window:   mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M8 4v16M12 9h5M12 13h5"/></svg>`),
		close:    mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>`),
		chevron:  mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 6l6 6-6 6"/></svg>`),
		download: mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3v12m0 0l-4-4m4 4l4-4"/><path d="M5 20h14"/></svg>`),
		warning:  mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.3 3.8L2.5 17.2A2 2 0 0 0 4.2 20h15.6a2 2 0 0 0 1.7-2.8L13.7 3.8a2 2 0 0 0-3.4 0z"/><path d="M12 9v4M12 17h.01"/></svg>`),
		search:   mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7"/><path d="M20 20l-4-4"/></svg>`),
		terminal: mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M7 9l3 3-3 3M13 15h4"/></svg>`),
		stack:    mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="5" y="5" width="14" height="14" rx="2"/><path d="M9 2h11a2 2 0 0 1 2 2v11"/></svg>`),
		settings: mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/></svg>`),
		check:    mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M8 12.5l2.6 2.6L16.5 9"/></svg>`),
		power:    mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 3v9"/><path d="M6.7 6.7a7.5 7.5 0 1 0 10.6 0"/></svg>`),
	}
}

// trayIconPNG scales the shared application icon to the 32px raster the
// tray APIs expect. macOS and Windows keep the icon's original colors, as
// the Swift status item did.
func trayIconPNG() []byte {
	trayIconOnce.Do(func() {
		if len(trayIconBytes) == 0 {
			trayIconBytes = buildTrayIconPNG()
		}
	})
	return trayIconBytes
}

func buildTrayIconPNG() []byte {
	source, err := png.Decode(bytes.NewReader(appIconPNG))
	if err != nil {
		return nil
	}
	const size = 32
	target := image.NewNRGBA(image.Rect(0, 0, size, size))
	xdraw.CatmullRom.Scale(
		target,
		target.Bounds(),
		source,
		source.Bounds(),
		xdraw.Over,
		nil,
	)
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, target); err != nil {
		return nil
	}
	return encoded.Bytes()
}

func mustSVG(markup string) *ui.SVG {
	return ui.MustParseSVG([]byte(markup))
}

func MatchProcessBrand(text, executablePath string, multiple bool) string {
	if multiple {
		return ""
	}
	normalizedText := strings.ToLower(strings.TrimSpace(text))
	normalizedPath := strings.ToLower(strings.TrimSpace(executablePath))
	searchable := normalizedText + " " + normalizedPath

	ordered := []struct {
		needle string
		brand  string
	}{
		{"orbstack", "orbstack"},
		{"webstorm", "webstorm"},
		{"intellij", "intellijidea"},
		{"idea", "intellijidea"},
		{"pycharm", "pycharm"},
		{"goland", "goland"},
		{"clion", "clion"},
		{"datagrip", "datagrip"},
		{"phpstorm", "phpstorm"},
		{"rubymine", "rubymine"},
		{"rider", "rider"},
		{"jetbrains", "jetbrains"},
		{"google chrome", "googlechrome"},
		{"chrome helper", "googlechrome"},
		{"chrome.exe", "googlechrome"},
		{"googlechrome", "googlechrome"},
		{"visual studio code", "vscode"},
		{"vscode", "vscode"},
		{"code helper", "vscode"},
		{"code.exe", "vscode"},
		{"wechat", "wechat"},
		{"weixin", "wechat"},
		{"微信", "wechat"},
		{"google", "google"},
		{"docker", "docker"},
	}
	for _, candidate := range ordered {
		if strings.Contains(searchable, candidate.needle) {
			return candidate.brand
		}
	}
	name := firstProcessToken(normalizedText)
	switch name {
	case "node", "nodejs", "npm", "npx", "pnpm", "yarn", "vite", "next", "nextjs":
		return "node"
	case "go", "golang", "gopls", "air":
		return "go"
	case "rust", "rustc", "cargo", "rust-analyzer":
		return "rust"
	case "python", "python3", "uv", "pytest", "gunicorn", "uvicorn":
		return "python"
	case "ruby", "rails", "bundle":
		return "ruby"
	case "java", "gradle", "mvn", "kotlin":
		return "java"
	case "php", "composer":
		return "php"
	case "postgres", "postgresql", "psql":
		return "postgres"
	case "redis", "redis-server":
		return "redis"
	case "mysql", "mysqld":
		return "mysql"
	case "code", "code.exe":
		return "vscode"
	case "chrome", "chrome.exe":
		return "googlechrome"
	default:
		return ""
	}
}

func firstProcessToken(value string) string {
	value = strings.ReplaceAll(value, "\\", "/")
	if index := strings.LastIndex(value, "/"); index >= 0 {
		value = value[index+1:]
	}
	value = strings.TrimSuffix(value, ".exe")
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '-'
	})
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

func processBrandColor(brand string) s.Color {
	switch brand {
	case "node":
		return s.RGB(87, 158, 48)
	case "go":
		return s.RGB(0, 173, 199)
	case "rust":
		return s.RGB(125, 69, 33)
	case "python":
		return s.RGB(54, 110, 171)
	case "ruby":
		return s.RGB(204, 15, 18)
	case "java":
		return s.RGB(59, 99, 158)
	case "php":
		return s.RGB(79, 87, 153)
	case "docker":
		return s.RGB(23, 130, 219)
	case "postgres":
		return s.RGB(51, 110, 158)
	case "redis":
		return s.RGB(214, 26, 28)
	case "mysql":
		return s.RGB(64, 122, 153)
	case "webstorm":
		return s.RGB(0, 189, 237)
	case "intellijidea":
		return s.RGB(255, 46, 115)
	case "pycharm":
		return s.RGB(33, 199, 77)
	case "goland":
		return s.RGB(0, 184, 212)
	case "clion":
		return s.RGB(0, 189, 163)
	case "datagrip":
		return s.RGB(26, 199, 94)
	case "phpstorm":
		return s.RGB(148, 77, 245)
	case "rubymine":
		return s.RGB(222, 23, 56)
	case "rider":
		return s.RGB(255, 115, 41)
	case "jetbrains":
		return s.RGB(255, 59, 125)
	case "google":
		return s.RGB(66, 133, 245)
	case "googlechrome":
		return s.RGB(66, 133, 245)
	case "vscode":
		return s.RGB(0, 122, 204)
	case "wechat":
		return s.RGB(26, 184, 59)
	default:
		return textPrimary
	}
}

func processIconElement(text, executablePath string, multiple bool, size float32) ui.Element {
	if multiple {
		return ui.Icon(appIcons.stack).Style(
			s.Width(size),
			s.Height(size),
			s.TextColor(textMuted),
		)
	}
	brand := MatchProcessBrand(text, executablePath, false)
	if asset, ok := processIcons[brand]; ok && brand != "" {
		if asset.bitmap != nil {
			return ui.Image(asset.bitmap).Fit(ui.Contain).Style(s.Width(size), s.Height(size))
		}
		if asset.svg != nil {
			return ui.Icon(asset.svg).Style(
				s.Width(size),
				s.Height(size),
				s.TextColor(processBrandColor(brand)),
			)
		}
	}
	initial := "?"
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			initial = strings.ToUpper(string(r))
			break
		}
	}
	return ui.Box().Style(
		s.Width(size),
		s.Height(size),
		s.Radius(4),
		s.Background(cardBorder),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		ui.Text(initial).Style(
			s.FontSize(10),
			s.FontWeight(s.Semibold),
			s.TextColor(textMuted),
		)
	})
}
