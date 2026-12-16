package main

import (
	"log"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type desktopApp struct {
	state      *AppState
	mainWindow *mygo.Window
	trayPanel  *mygo.Window
	tray       *mygo.Tray
	quitting   bool
}

func main() {
	mygo.App.SetName(AppName)

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	AppVersion = normalizeAppVersion(mygo.App.Version(), AppVersion)
	mygo.App.SetVersion(AppVersion)

	app := newDesktopApp()
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		app.quitting = true
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		app.hideTrayPanel()
		if app.tray != nil {
			app.tray.Destroy()
			app.tray = nil
		}
	})
	mygo.App.OnQuitCanceled(func() {
		app.quitting = false
	})
	mygo.App.OnWindowAllClosed(func() {
		// When a tray exists, OnClose hides the main window instead of
		// closing it. Reaching this callback therefore means there is
		// no tray, so closing the last window should quit cleanly.
		if app.tray == nil {
			app.quitting = true
			mygo.App.Quit()
		}
	})
	mygo.App.OnSecondInstance(func([]string, string) {
		app.showMain()
	})
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			app.showMain()
		}
	})
	mygo.App.SetMenu(app.applicationMenu())
	mygo.App.WhenReady(app.ready)

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func newDesktopApp() *desktopApp {
	var settingsStore SettingsStore
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
		settingsStore = NewJSONSettingsStore(filepath.Join(dir, "settings.json"))
	}
	state := NewAppState(AppDeps{
		Platform:      MyGoPlatform{},
		SettingsStore: settingsStore,
	})
	app := &desktopApp{state: state}
	state.SetWindowActions(WindowActions{
		ShowMain: app.showMain,
	})
	return app
}

func (a *desktopApp) ready() {
	a.mainWindow = mygo.NewWindow(mygo.WindowOptions{
		Title:                AppName,
		Width:                1080,
		Height:               700,
		MinWidth:             820,
		MinHeight:            640,
		TitleBarStyle:        mygo.TitleBarHidden,
		TitleBarHeight:       45,
		TrafficLightPosition: &mygo.Point{X: 16, Y: 16},
		BackgroundColor:      "#151515",
		CornerRadius:         16,
		StateKey:             "main",
		Content:              ui.View(a.state.mainView),
	})
	a.mainWindow.OnClose(func(e *mygo.CloseEvent) {
		if a.quitting || a.tray == nil {
			return
		}
		e.PreventDefault()
		a.mainWindow.Hide()
	})

	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "devpilot-status",
		Icon:           trayIconPNG(),
		IconIsTemplate: false,
		ToolTip:        "DevPilot — 本地开发端口监控",
	})
	if err != nil {
		log.Printf("mygo: 无法创建托盘图标：%v", err)
		return
	}
	a.tray = tray

	trayMenu := a.trayMenu()
	if runtime.GOOS == "linux" {
		// GNOME's AppIndicator extension opens the menu on right click
		// and sends primary clicks to OnClick.
		tray.SetMenu(trayMenu)
		tray.OnClick(a.toggleTrayPanel)
		return
	}

	tray.OnClick(a.toggleTrayPanel)
	tray.OnRightClick(func() {
		a.hideTrayPanel()
		tray.SetMenu(a.trayMenu())
		defer tray.SetMenu(nil)
		tray.PopUpMenu()
	})
}

func (a *desktopApp) showMain() {
	a.hideTrayPanel()
	if a.mainWindow == nil {
		return
	}
	mygo.App.Focus()
	a.mainWindow.Restore()
	a.mainWindow.Show()
	a.mainWindow.Focus()
}

func (a *desktopApp) toggleTrayPanel() {
	if a.tray == nil {
		return
	}
	if a.trayPanel != nil {
		a.hideTrayPanel()
		return
	}
	a.showTrayPanel()
}

func (a *desktopApp) showTrayPanel() {
	if a.tray == nil || a.trayPanel != nil {
		return
	}
	panel := mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:         a.tray,
		Placement:    mygo.PlacementBottom,
		Gap:          4,
		Width:        420,
		Height:       220,
		FitContent:   true,
		MinHeight:    120,
		MaxHeight:    700,
		Focusable:    true,
		Hidden:       true,
		Shadow:       true,
		Popover:      true,
		CornerRadius: 14,
		Content:      ui.View(a.state.trayView),
	})
	a.trayPanel = panel
	panel.OnClosed(func() {
		if a.trayPanel == panel {
			a.trayPanel = nil
		}
	})
	panel.Show()
}

func (a *desktopApp) hideTrayPanel() {
	if a.trayPanel == nil {
		return
	}
	a.trayPanel.Close()
}

func (a *desktopApp) trayMenu() *mygo.Menu {
	items := []*mygo.MenuItem{
		{Label: "打开主窗口", Click: menuAction(a.showMain)},
	}
	if runtime.GOOS == "linux" {
		items = append(items, &mygo.MenuItem{
			Label: "显示项目服务",
			Click: menuAction(a.showTrayPanel),
		})
	}
	items = append(items,
		&mygo.MenuItem{Label: "刷新端口", Click: menuAction(func() { a.state.Refresh(true, 0) })},
		&mygo.MenuItem{Label: "设置与更新…", Click: menuAction(a.state.OpenSettings)},
		mygo.Separator(),
		&mygo.MenuItem{Role: mygo.RoleQuit},
	)
	return mygo.NewMenu(items)
}

func (a *desktopApp) applicationMenu() *mygo.Menu {
	appItems := []*mygo.MenuItem{
		{Label: "关于 DevPilot", Click: menuAction(a.state.OpenSettings)},
		mygo.Separator(),
		{Label: "检查更新…", Click: menuAction(a.state.OpenUpdateCheck)},
		{Label: "设置…", Accelerator: "CmdOrCtrl+,", Click: menuAction(a.state.OpenSettings)},
		mygo.Separator(),
		{Role: mygo.RoleServices},
		mygo.Separator(),
		{Role: mygo.RoleHide},
		{Role: mygo.RoleHideOthers},
		{Role: mygo.RoleUnhide},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	}
	appMenu := &mygo.MenuItem{Label: AppName, Submenu: appItems}
	if runtime.GOOS == "darwin" {
		appMenu.Role = mygo.RoleAppMenu
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		appMenu,
		{Role: mygo.RoleEditMenu},
		{
			Label: "窗口",
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleMinimize},
				{Role: mygo.RoleZoom},
				mygo.Separator(),
				{Role: mygo.RoleClose},
			},
		},
	})
}

func menuAction(fn func()) func(*mygo.MenuItem, *mygo.Window) {
	return func(*mygo.MenuItem, *mygo.Window) {
		fn()
	}
}
