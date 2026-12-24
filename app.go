//go:build windows

package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

//go:embed ui/index.html
var indexHTML string

var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	dwmapi  = windows.NewLazySystemDLL("dwmapi.dll")
	pDPI    = user32.NewProc("GetDpiForSystem")
	pMsgBox = user32.NewProc("MessageBoxW")
	pFind   = user32.NewProc("FindWindowW")
	pFore   = user32.NewProc("SetForegroundWindow")
	pShow   = user32.NewProc("ShowWindow")
	pRect   = user32.NewProc("GetWindowRect")
	pSPI    = user32.NewProc("SystemParametersInfoW")
	pPos    = user32.NewProc("SetWindowPos")
	pDwmSet = dwmapi.NewProc("DwmSetWindowAttribute")
)

var (
	w      webview2.WebView
	busyMu sync.Mutex
	busyOp string
)

// ---------- data for the UI ----------

type UIOpts struct {
	Mode      string `json:"mode"`
	Scope     int    `json:"scope"`
	DNS       bool   `json:"dns"`
	DNSIdx    int    `json:"dnsIdx"`
	RemoveOld bool   `json:"removeOld"`
}

func (o UIOpts) options() Options {
	return Options{Mode: strings.TrimSpace(o.Mode), Scope: o.Scope, DNS: o.DNS, DNSIdx: o.DNSIdx}
}

type uiDNS struct {
	Name string `json:"name"`
	Addr string `json:"addr"`
	Port int    `json:"port"`
}

type UIState struct {
	Installed     bool        `json:"installed"`
	Running       bool        `json:"running"`
	OldSvc        bool        `json:"oldSvc"`
	OtherLocation bool        `json:"otherLocation"`
	Legacy        bool        `json:"legacy"`
	Lang          string      `json:"lang"`
	Mode          string      `json:"mode"`
	Scope         int         `json:"scope"`
	DNS           bool        `json:"dns"`
	DNSIdx        int         `json:"dnsIdx"`
	InstallDir    string      `json:"installDir"`
	Version       string      `json:"version"`
	Modes         []Mode      `json:"modes"`
	DNSTargets    []uiDNS     `json:"dnsTargets"`
	LastTest      *TestReport `json:"lastTest"`
}

func buildState() UIState {
	st := queryStatus()
	s := UIState{Installed: st.Installed, Running: st.Running, OldSvc: st.OldSvc, OtherLocation: st.OtherLocation,
		Legacy: st.Legacy, Lang: getLang(), Mode: st.Mode, Scope: st.Scope, DNS: st.DNS, DNSIdx: st.DNSIdx,
		InstallDir: installDir, Version: appVersion, Modes: modes, LastTest: loadReport()}
	if !st.Installed {
		s.Scope = ScopeListNoSNI
	}
	for _, d := range dnsTargets {
		s.DNSTargets = append(s.DNSTargets, uiDNS{Name: d.Name, Addr: d.Addr, Port: d.Port})
	}
	return s
}

func emitJS(kind string, data any) {
	b, err := json.Marshal(map[string]any{"kind": kind, "data": data})
	if err != nil || w == nil {
		return
	}
	js := "window.onEvent&&window.onEvent(" + string(b) + ")"
	w.Dispatch(func() { w.Eval(js) })
}

// runOp runs a long operation in the background and reports its start/end to the UI as events.
func runOp(op, title string, f func() (map[string]any, error)) map[string]any {
	busyMu.Lock()
	if busyOp != "" {
		busyMu.Unlock()
		return map[string]any{"error": T("err_busy")}
	}
	busyOp = op
	busyMu.Unlock()
	emitJS("op_start", map[string]any{"op": op, "title": title})
	go func() {
		var extra map[string]any
		var err error
		func() {
			defer func() {
				if r := recover(); r != nil {
					err = errors.New(T("err_panic", r))
				}
			}()
			extra, err = f()
		}()
		busyMu.Lock()
		busyOp = ""
		busyMu.Unlock()
		d := map[string]any{"op": op, "ok": err == nil, "state": buildState()}
		if err != nil {
			d["error"] = err.Error()
		}
		for k, v := range extra {
			d[k] = v
		}
		emitJS("op_end", d)
	}()
	return map[string]any{"ok": true}
}

func msg(s string) map[string]any { return map[string]any{"msg": s} }

func bindAll() {
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	must(w.Bind("ddpi_getState", func() UIState { return buildState() }))
	must(w.Bind("ddpi_setLang", func(l string) string { setLang(l); return getLang() }))

	must(w.Bind("ddpi_install", func(o UIOpts) map[string]any {
		opt := o.options()
		if opt.Mode == "" {
			return map[string]any{"error": T("err_emptymode")}
		}
		return runOp("install", T("op_install"), func() (map[string]any, error) {
			logf("%s", T("log_install", opt.Mode, opt.Scope, opt.DNS, opt.DNSIdx))
			if err := install(opt, o.RemoveOld); err != nil {
				return nil, err
			}
			return msg(T("msg_installed", opt.Mode)), nil
		})
	}))
	must(w.Bind("ddpi_start", func() map[string]any {
		return runOp("start", T("op_start"), func() (map[string]any, error) { return msg(T("msg_started")), serviceStart() })
	}))
	must(w.Bind("ddpi_stop", func() map[string]any {
		return runOp("stop", T("op_stop"), func() (map[string]any, error) { return msg(T("msg_stopped")), serviceStop() })
	}))
	must(w.Bind("ddpi_remove", func() map[string]any {
		return runOp("remove", T("op_remove"), func() (map[string]any, error) { return msg(T("msg_removed")), uninstall() })
	}))
	must(w.Bind("ddpi_editList", func() map[string]any {
		return runOp("list", T("op_list"), func() (map[string]any, error) {
			if err := installFiles(); err != nil {
				return nil, err
			}
			if err := exec.Command("notepad.exe", listPath()).Run(); err != nil {
				return nil, err
			}
			if queryStatus().Running {
				if err := serviceStop(); err != nil {
					return nil, err
				}
				if err := serviceStart(); err != nil {
					return nil, err
				}
				return msg(T("msg_listrestart")), nil
			}
			return msg(T("msg_list")), nil
		})
	}))
	must(w.Bind("ddpi_checkSites", func() map[string]any {
		return runOp("sites", T("op_sites"), func() (map[string]any, error) {
			c, b, err := siteCheck()
			if err != nil {
				return nil, err
			}
			return map[string]any{"msg": T("msg_sites"), "compat": c, "banned": b}, nil
		})
	}))
	must(w.Bind("ddpi_runTest", func(o UIOpts, custom string) map[string]any {
		return runOp("test", T("op_test"), func() (map[string]any, error) {
			rep, wasRunning, err := runTest(o.options(), custom)
			// Bring the service back with its previous settings so the user is not left without Discord.
			if wasRunning {
				if e := serviceStart(); e != nil && err == nil {
					err = errors.New(T("err_restart", e))
				}
			}
			if err != nil {
				return nil, err
			}
			m := T("msg_test")
			if rep.Best != nil {
				m += T("msg_testbest", rep.Best.Mode)
			}
			return map[string]any{"msg": m, "report": rep}, nil
		})
	}))
}

// ---------- window ----------

func dpiScale() float64 {
	if pDPI.Find() == nil {
		if d, _, _ := pDPI.Call(); d > 0 {
			return float64(d) / 96
		}
	}
	return 1
}

func darkTitleBar(hwnd uintptr) {
	if pDwmSet.Find() != nil {
		return
	}
	on := int32(1)
	pDwmSet.Call(hwnd, 20, uintptr(unsafe.Pointer(&on)), 4) // DWMWA_USE_IMMERSIVE_DARK_MODE
	caption := uint32(0x00000000)                           // black caption bar (Windows 11)
	pDwmSet.Call(hwnd, 35, uintptr(unsafe.Pointer(&caption)), 4)
	border := uint32(0x00262222)
	pDwmSet.Call(hwnd, 34, uintptr(unsafe.Pointer(&border)), 4)
	text := uint32(0x00F6F4F4)
	pDwmSet.Call(hwnd, 36, uintptr(unsafe.Pointer(&text)), 4)
}

type rect struct{ L, T, R, B int32 }

func centerWindow(hwnd uintptr) {
	var wr, work rect
	pRect.Call(hwnd, uintptr(unsafe.Pointer(&wr)))
	pSPI.Call(0x0030, 0, uintptr(unsafe.Pointer(&work)), 0) // SPI_GETWORKAREA
	ww, wh := wr.R-wr.L, wr.B-wr.T
	x := work.L + (work.R-work.L-ww)/2
	y := work.T + (work.B-work.T-wh)/2
	if y < work.T {
		y = work.T
	}
	pPos.Call(hwnd, 0, uintptr(x), uintptr(y), 0, 0, 0x0001|0x0004|0x0010) // NOSIZE|NOZORDER|NOACTIVATE
}

func msgBox(text string) {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString(appName)
	pMsgBox.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
}

// enableCrashLog makes Go write unhandled crashes to a file; a GUI program has no console to show them.
// Nothing is written while the program works normally.
func enableCrashLog(path string) {
	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if st, err := os.Stat(path); err == nil && st.Size() > 1<<20 {
		flags = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	}
	f, err := os.OpenFile(path, flags, 0o644)
	if err != nil {
		return
	}
	defer f.Close() // SetCrashOutput keeps its own handle
	_ = debug.SetCrashOutput(f, debug.CrashOptions{})
}

func main() {
	// Single instance: if already open, bring that window to the front.
	name, _ := windows.UTF16PtrFromString("Global\\BetterGoodbyeDPI_UI")
	if _, err := windows.CreateMutex(nil, false, name); err == windows.ERROR_ALREADY_EXISTS {
		cls, _ := windows.UTF16PtrFromString("webview")
		ttl, _ := windows.UTF16PtrFromString(appName)
		if h, _, _ := pFind.Call(uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(ttl))); h != 0 {
			pShow.Call(h, 9) // SW_RESTORE
			pFore.Call(h)
		}
		return
	}

	// Avoid a white flash before the page loads.
	os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", "FF000000")
	data := filepath.Join(os.Getenv("LOCALAPPDATA"), appName, "WebView2")
	_ = os.MkdirAll(data, 0o755)
	enableCrashLog(filepath.Join(os.Getenv("LOCALAPPDATA"), appName, "crash.log"))

	sc := dpiScale()
	px := func(v float64) uint { return uint(v * sc) }
	w = webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  data,
		WindowOptions: webview2.WindowOptions{
			Title: appName, Width: px(1176), Height: px(879), IconId: 1, Center: true,
		},
	})
	if w == nil {
		msgBox(T("err_webview"))
		return
	}
	defer w.Destroy()

	hwnd := uintptr(w.Window())
	darkTitleBar(hwnd)
	w.SetSize(int(px(1160)), int(px(840)), webview2.HintNone)
	w.SetSize(int(px(960)), int(px(700)), webview2.HintMin)
	centerWindow(hwnd)

	emit = func(kind string, d map[string]any) { emitJS(kind, d) }
	logf = func(format string, a ...any) { emitJS("log", map[string]any{"s": fmt.Sprintf(format, a...)}) }
	bindAll()

	// Keep the UI in sync if the service is changed from outside.
	go func() {
		for range time.Tick(4 * time.Second) {
			busyMu.Lock()
			idle := busyOp == ""
			busyMu.Unlock()
			if idle {
				emitJS("state", map[string]any{"state": buildState()})
			}
		}
	}()

	w.SetHtml(indexHTML)
	w.Run()
}
