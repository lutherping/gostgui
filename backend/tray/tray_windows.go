package tray

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"GOST-Manager/backend/utils"

	"golang.org/x/sys/windows"
)

const (
	wmTrayCallback = 0x0400 + 101 // WM_USER + 101
	wmTrayUpdate   = 0x0400 + 102
	wmCommand      = 0x0111
	wmDestroy      = 0x0002
	wmLButtonUp    = 0x0202
	wmLButtonDbl   = 0x0203
	wmRButtonUp    = 0x0205

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfString     = 0x00000000
	mfSeparator  = 0x00000800
	mfGrayed     = 0x00000001
	tpmRightBtn  = 0x0002
	tpmBottomAlg = 0x0020
	imageIcon    = 1
	lrLoadFromFl = 0x00000010

	menuIDShow     = 1001
	menuIDStart    = 1002
	menuIDStop     = 1003
	menuIDRestart  = 1004
	menuIDExit     = 1005
	menuIDSysProxy = 1006
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	shell32              = windows.NewLazySystemDLL("shell32.dll")
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procPostMessageW     = user32.NewProc("PostMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	procAppendMenuW      = user32.NewProc("AppendMenuW")
	procTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
	procDestroyMenu      = user32.NewProc("DestroyMenu")
	procSetForegroundWnd = user32.NewProc("SetForegroundWindow")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procLoadImageW       = user32.NewProc("LoadImageW")
	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

type point struct {
	X int32
	Y int32
}

type msgStruct struct {
	HWnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             windows.Handle
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            windows.Handle
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     windows.Handle
}

// Callbacks connects Windows System Tray actions to the Wails application controller.
type Callbacks struct {
	OnShowWindow      func()
	OnStartProxy      func()
	OnStopProxy       func()
	OnRestartProxy    func()
	OnToggleSysProxy  func()
	OnExitApp         func()
	IsProxyRunning    func() bool
	IsSysProxyEnabled func() bool
}

// SystemTray manages the Windows notification area icon and right-click context menu.
type SystemTray struct {
	mu          sync.Mutex
	hwnd        windows.Handle
	nid         notifyIconDataW
	iconActive  windows.Handle
	iconIdle    windows.Handle
	tooltip     string
	runningFlag bool
	cb          Callbacks
	started     bool
}

var activeTray *SystemTray

// NewSystemTray creates a Windows system tray controller.
func NewSystemTray(cb Callbacks) *SystemTray {
	t := &SystemTray{
		tooltip: "GOST Manager - 已停止",
		cb:      cb,
	}
	activeTray = t
	return t
}

// Start launches the dedicated Win32 message pump goroutine and adds the tray icon.
func (t *SystemTray) Start() {
	t.mu.Lock()
	if t.started {
		t.mu.Unlock()
		return
	}
	t.started = true
	t.mu.Unlock()

	go t.runLoop()
}

// UpdateState updates the tray tooltip and active/idle icon color.
func (t *SystemTray) UpdateState(proxyRunning bool, chainName string) {
	t.mu.Lock()
	t.runningFlag = proxyRunning
	if proxyRunning {
		if chainName != "" {
			t.tooltip = "GOST Manager - 运行中 (" + chainName + ")"
		} else {
			t.tooltip = "GOST Manager - 运行中"
		}
	} else {
		t.tooltip = "GOST Manager - 已停止"
	}
	hwnd := t.hwnd
	t.mu.Unlock()

	if hwnd != 0 {
		_, _, _ = procPostMessageW.Call(uintptr(hwnd), wmTrayUpdate, 0, 0)
	}
}

// Stop removes the tray icon and exits the Win32 message loop cleanly.
func (t *SystemTray) Stop() {
	t.mu.Lock()
	hwnd := t.hwnd
	t.hwnd = 0
	t.mu.Unlock()

	if hwnd != 0 {
		_, _, _ = procPostMessageW.Call(uintptr(hwnd), wmDestroy, 0, 0)
	}
}

func (t *SystemTray) runLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	activeIcoPath, idleIcoPath := ensureTrayIcons()
	t.iconActive = loadIcoFile(activeIcoPath)
	t.iconIdle = loadIcoFile(idleIcoPath)

	hInstMod, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("GOSTManagerTrayWndClass")

	wc := wndClassExW{
		WndProc:   syscall.NewCallback(trayWndProc),
		Instance:  windows.Handle(hInstMod),
		ClassName: className,
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	wndTitle, _ := syscall.UTF16PtrFromString("GOSTManagerTrayHiddenWindow")
	hwndRaw, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(wndTitle)),
		0,
		0, 0, 0, 0,
		0, 0, uintptr(hInstMod), 0,
	)
	if hwndRaw == 0 {
		return
	}

	t.mu.Lock()
	t.hwnd = windows.Handle(hwndRaw)
	t.nid = notifyIconDataW{
		HWnd:             t.hwnd,
		UID:              1,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: wmTrayCallback,
		HIcon:            t.selectIconLocked(),
	}
	t.nid.CbSize = uint32(unsafe.Sizeof(t.nid))
	copyUTF16Tip(&t.nid.SzTip, t.tooltip)
	nidCopy := t.nid
	t.mu.Unlock()

	_, _, _ = procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nidCopy)))

	var m msgStruct
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nidCopy)))
}

func (t *SystemTray) selectIconLocked() windows.Handle {
	if t.runningFlag && t.iconActive != 0 {
		return t.iconActive
	}
	if t.iconIdle != 0 {
		return t.iconIdle
	}
	return t.iconActive
}

func trayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	t := activeTray
	if t == nil {
		ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return ret
	}

	switch msg {
	case wmTrayCallback:
		switch uint32(lParam) {
		case wmLButtonUp, wmLButtonDbl:
			if t.cb.OnShowWindow != nil {
				go t.cb.OnShowWindow()
			}
		case wmRButtonUp:
			t.showContextMenu(windows.Handle(hwnd))
		}
		return 0

	case wmTrayUpdate:
		t.mu.Lock()
		t.nid.HIcon = t.selectIconLocked()
		copyUTF16Tip(&t.nid.SzTip, t.tooltip)
		nidCopy := t.nid
		t.mu.Unlock()
		_, _, _ = procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nidCopy)))
		return 0

	case wmCommand:
		cmdID := int(wParam & 0xffff)
		switch cmdID {
		case menuIDShow:
			if t.cb.OnShowWindow != nil {
				go t.cb.OnShowWindow()
			}
		case menuIDStart:
			if t.cb.OnStartProxy != nil {
				go t.cb.OnStartProxy()
			}
		case menuIDStop:
			if t.cb.OnStopProxy != nil {
				go t.cb.OnStopProxy()
			}
		case menuIDRestart:
			if t.cb.OnRestartProxy != nil {
				go t.cb.OnRestartProxy()
			}
		case menuIDSysProxy:
			if t.cb.OnToggleSysProxy != nil {
				go t.cb.OnToggleSysProxy()
			}
		case menuIDExit:
			if t.cb.OnExitApp != nil {
				go t.cb.OnExitApp()
			}
		}
		return 0

	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

func (t *SystemTray) showContextMenu(hwnd windows.Handle) {
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	isRunning := false
	if t.cb.IsProxyRunning != nil {
		isRunning = t.cb.IsProxyRunning()
	}

	appendMenuText(hMenu, mfString, menuIDShow, "显示主窗口")
	_, _, _ = procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)

	startFlags := uintptr(mfString)
	stopFlags := uintptr(mfString)
	if isRunning {
		startFlags |= mfGrayed
	} else {
		stopFlags |= mfGrayed
	}
	appendMenuText(hMenu, startFlags, menuIDStart, "启动 GOST 引擎")
	appendMenuText(hMenu, stopFlags, menuIDStop, "停止 GOST 引擎")
	appendMenuText(hMenu, mfString, menuIDRestart, "重启 / 热重载引擎")
	if t.cb.OnToggleSysProxy != nil {
		sysLabel := "开启 Windows 系统代理"
		if t.cb.IsSysProxyEnabled != nil && t.cb.IsSysProxyEnabled() {
			sysLabel = "✓ 关闭 Windows 系统代理"
		}
		appendMenuText(hMenu, mfString, menuIDSysProxy, sysLabel)
	}
	_, _, _ = procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	appendMenuText(hMenu, mfString, menuIDExit, "退出程序")

	var pt point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	_, _, _ = procSetForegroundWnd.Call(uintptr(hwnd))
	_, _, _ = procTrackPopupMenu.Call(hMenu, tpmRightBtn|tpmBottomAlg, uintptr(pt.X), uintptr(pt.Y), 0, uintptr(hwnd), 0)
}

func appendMenuText(hMenu uintptr, flags uintptr, id uintptr, label string) {
	ptr, _ := syscall.UTF16PtrFromString(label)
	_, _, _ = procAppendMenuW.Call(hMenu, flags, id, uintptr(unsafe.Pointer(ptr)))
}

func copyUTF16Tip(dst *[128]uint16, text string) {
	for i := range dst {
		dst[i] = 0
	}
	u16, err := syscall.UTF16FromString(text)
	if err != nil {
		return
	}
	maxLen := len(dst) - 1
	if len(u16) < maxLen {
		maxLen = len(u16)
	}
	copy(dst[:maxLen], u16[:maxLen])
}

func loadIcoFile(path string) windows.Handle {
	if path == "" {
		return 0
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0
	}
	h, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(p)), imageIcon, 32, 32, lrLoadFromFl)
	return windows.Handle(h)
}

func ensureTrayIcons() (string, string) {
	paths, err := utils.GetAppPaths()
	if err != nil {
		return "", ""
	}
	activePath := filepath.Join(paths.RuntimeDir, "tray_active.ico")
	idlePath := filepath.Join(paths.RuntimeDir, "tray_idle.ico")

	if _, err := os.Stat(activePath); err != nil {
		_ = os.WriteFile(activePath, buildBadgeICO(color.RGBA{R: 16, G: 185, B: 129, A: 255}, color.RGBA{R: 59, G: 130, B: 246, A: 255}), 0600)
	}
	if _, err := os.Stat(idlePath); err != nil {
		_ = os.WriteFile(idlePath, buildBadgeICO(color.RGBA{R: 99, G: 102, B: 241, A: 255}, color.RGBA{R: 71, G: 85, B: 105, A: 255}), 0600)
	}
	return activePath, idlePath
}

// buildBadgeICO renders a crisp anti-aliased 32x32 PNG-backed Windows ICO icon in pure Go.
func buildBadgeICO(primary, accent color.RGBA) []byte {
	const size = 32
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	cx, cy := 15.5, 15.5
	radius := 13.5

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist <= radius {
				t := (float64(x) + float64(y)) / float64(2*size)
				r := uint8(float64(primary.R)*(1-t) + float64(accent.R)*t)
				g := uint8(float64(primary.G)*(1-t) + float64(accent.G)*t)
				b := uint8(float64(primary.B)*(1-t) + float64(accent.B)*t)

				// Inner ring / node chain glyph
				if (math.Abs(dist-7.2) < 1.5 && dx > -4) || (math.Sqrt((dx-5)*(dx-5)+dy*dy) < 2.6) {
					img.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 250})
				} else {
					img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
				}
			}
		}
	}

	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, img)
	pngData := pngBuf.Bytes()

	var ico bytes.Buffer
	// ICONDIR header (6 bytes)
	_ = binary.Write(&ico, binary.LittleEndian, uint16(0))
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1)) // 1 = icon
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1)) // 1 image
	// ICONDIRENTRY (16 bytes)
	ico.WriteByte(size)
	ico.WriteByte(size)
	ico.WriteByte(0)
	ico.WriteByte(0)
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1))
	_ = binary.Write(&ico, binary.LittleEndian, uint16(32))
	_ = binary.Write(&ico, binary.LittleEndian, uint32(len(pngData)))
	_ = binary.Write(&ico, binary.LittleEndian, uint32(6+16))
	ico.Write(pngData)
	return ico.Bytes()
}
