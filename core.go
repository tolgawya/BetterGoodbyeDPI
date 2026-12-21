//go:build windows

package main

import (
	"bytes"
	"embed"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// payload/ holds the unmodified GoodbyeDPI x86_64 release files (goodbyedpi.exe,
// WinDivert.dll, WinDivert64.sys) and their licenses. See scripts/fetch-goodbyedpi.*.
//
//go:embed payload
var payload embed.FS

// appVersion is overridden at build time: -ldflags "-X main.appVersion=v1.2.3"
var appVersion = "dev"

const (
	appName    = "BetterGoodbyeDPI"
	svcName    = "BetterGoodbyeDPI"
	oldSvcName = "GoodbyeDPI" // the service created by GoodbyeDPI's own .cmd scripts
)

// Service names and folders used by earlier versions of this program (migrated automatically).
var legacySvcNames = []string{"DiscordDPI"}

var (
	installDir = filepath.Join(os.Getenv("ProgramData"), appName)
	legacyDirs = []string{filepath.Join(os.Getenv("ProgramData"), "DiscordDPI")}
)

func gdpiPath() string { return filepath.Join(installDir, "goodbyedpi.exe") }
func listPath() string { return filepath.Join(installDir, "blacklist.txt") }

const defaultList = "discord.com\ndiscord.gg\ndiscordapp.com\ndiscordapp.net\ndiscord.media\n" +
	"discordcdn.com\ndiscord.co\ndiscord.dev\ndiscord.new\ndiscord.gift\ndiscordstatus.com\ndis.gd\n"

// Mode is one GoodbyeDPI argument set. Group is a technique family shown as a badge in the UI;
// Note is an i18n key for a short hint (translated in ui/index.html).
type Mode struct {
	Group string `json:"group"`
	Args  string `json:"args"`
	Note  string `json:"note"`
}

// A broad catalog: different ISPs (Türk Telekom, Vodafone, Superonline, Turkcell...) need different techniques.
var modes = []Mode{
	{"TTL", "--set-ttl 3", "rec_tt"},
	{"TTL", "--set-ttl 2", ""},
	{"TTL", "--set-ttl 4", ""},
	{"TTL", "--set-ttl 5", ""},
	{"TTL", "--set-ttl 6", ""},
	{"TTL", "--auto-ttl", ""},
	{"TTL", "--auto-ttl 2-4-10", ""},
	{"TTL", "-5", ""},
	{"TTL", "-5 --set-ttl 3", ""},
	{"TTL", "-5 --set-ttl 4", ""},
	{"TTL", "-5 --set-ttl 5", ""},
	{"TTL", "-5 --set-ttl 6", ""},
	{"TTL", "-5 --max-payload 1500", ""},
	{"SEQ", "-6", ""},
	{"SEQ", "-7", ""},
	{"SEQ", "-8", ""},
	{"SEQ", "-9", "quic"},
	{"SEQ", "--wrong-seq", ""},
	{"SEQ", "--wrong-chksum", ""},
	{"SEQ", "--wrong-seq --wrong-chksum", ""},
	{"SEQ", "-6 --max-payload 1500", ""},
	{"SEQ", "-8 --max-payload 1500", ""},
	{"KARMA", "-6 --set-ttl 5", "vodafone"},
	{"KARMA", "-6 --set-ttl 3", ""},
	{"KARMA", "-6 --set-ttl 4", ""},
	{"KARMA", "-6 --set-ttl 6", ""},
	{"KARMA", "-6 -5 -e 2", "trfixed"},
	{"KARMA", "-7 --set-ttl 5", ""},
	{"KARMA", "-8 --set-ttl 5", ""},
	{"KARMA", "--wrong-chksum --set-ttl 5", ""},
	{"FAKE", "--set-ttl 3 --fake-resend 3", ""},
	{"FAKE", "--set-ttl 5 --fake-gen 5", ""},
	{"FAKE", "-6 --fake-resend 3", ""},
	{"FAKE", "-6 --fake-gen 5", ""},
	{"FAKE", "-5 --fake-gen 5 --fake-resend 2", ""},
	{"PARÇA", "-1", ""},
	{"PARÇA", "-2", ""},
	{"PARÇA", "-3", ""},
	{"PARÇA", "-4", ""},
	{"PARÇA", "-e 1", ""},
	{"PARÇA", "-e 1 --native-frag", ""},
	{"PARÇA", "-e 1 --reverse-frag", "nofake"},
	{"PARÇA", "--frag-by-sni -e 2 --reverse-frag", ""},
	{"P+F", "--set-ttl 3 --frag-by-sni -e 2 --reverse-frag", ""},
	{"P+F", "-5 --frag-by-sni", ""},
	{"P+F", "-6 --frag-by-sni", ""},
	{"P+F", "-6 --set-ttl 5 --frag-by-sni", ""},
}

// DNS redirect targets. Only plain (unencrypted) DNS on UDP/53 is redirected, to a non-standard
// port so the ISP cannot intercept it. Windows' own encrypted DoH queries are not affected.
type DNSTarget struct {
	Name, Addr string
	Port       int
	Args       []string
}

var dnsTargets = []DNSTarget{
	{"Yandex", "77.88.8.8", 1253, []string{"--dns-addr", "77.88.8.8", "--dns-port", "1253",
		"--dnsv6-addr", "2a02:6b8::feed:0ff", "--dnsv6-port", "1253"}},
	{"Quad9", "9.9.9.9", 9953, []string{"--dns-addr", "9.9.9.9", "--dns-port", "9953",
		"--dnsv6-addr", "2620:fe::fe", "--dnsv6-port", "9953"}},
}

// Scope: which connections GoodbyeDPI should touch.
const (
	ScopeList      = iota // only hosts in blacklist.txt (Discord by default)
	ScopeListNoSNI        // the list + connections whose SNI can't be read (--allow-no-sni)
	ScopeAll              // every connection (no blacklist)
)

type Options struct {
	Mode   string
	DNS    bool
	DNSIdx int
	Scope  int
}

func (o Options) Args() []string {
	a := strings.Fields(o.Mode)
	if o.Scope != ScopeAll {
		a = append(a, "--blacklist", listPath())
	}
	if o.Scope == ScopeListNoSNI {
		a = append(a, "--allow-no-sni")
	}
	if o.DNS && o.DNSIdx >= 0 && o.DNSIdx < len(dnsTargets) {
		a = append(a, dnsTargets[o.DNSIdx].Args...)
	}
	return a
}

// ---------- files ----------

func extractPayload() error {
	if _, err := payload.ReadFile("payload/goodbyedpi.exe"); err != nil {
		return errors.New("this build does not contain the GoodbyeDPI files (run scripts/fetch-goodbyedpi before building)")
	}
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return err
	}
	err := fs.WalkDir(payload, "payload", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, "payload"), "/")
		if rel == "" || strings.EqualFold(filepath.Ext(rel), ".md") {
			return nil
		}
		dst := filepath.Join(installDir, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := payload.ReadFile(p)
		if err != nil {
			return err
		}
		if old, err := os.ReadFile(dst); err == nil && bytes.Equal(old, data) {
			return nil // identical file already there (fine even if it is in use)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return errors.New(T("err_write", rel, err))
		}
		return nil
	})
	if err != nil {
		return err
	}
	migrateFiles()
	if _, err := os.Stat(listPath()); os.IsNotExist(err) {
		return os.WriteFile(listPath(), []byte(defaultList), 0o644)
	}
	return nil
}

// migrateFiles copies the user's site list and last test report from an older install folder.
func migrateFiles() {
	for _, dir := range legacyDirs {
		for _, f := range []string{"blacklist.txt", "son_test.json"} {
			dst := filepath.Join(installDir, f)
			if _, err := os.Stat(dst); err == nil {
				continue
			}
			if b, err := os.ReadFile(filepath.Join(dir, f)); err == nil {
				_ = os.WriteFile(dst, b, 0o644)
			}
		}
	}
}

// ---------- helpers ----------

func hiddenCmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return c
}

func killAllGdpi() {
	_ = hiddenCmd("taskkill", "/IM", "goodbyedpi.exe", "/F").Run()
	time.Sleep(800 * time.Millisecond)
}

// ---------- Windows service ----------

func withMgr(f func(m *mgr.Mgr) error) error {
	m, err := mgr.Connect()
	if err != nil {
		return errors.New(T("err_mgr", err))
	}
	defer m.Disconnect()
	return f(m)
}

func serviceExists(m *mgr.Mgr, name string) bool {
	s, err := m.OpenService(name)
	if err != nil {
		return false
	}
	s.Close()
	return true
}

// activeSvc returns the service this program currently manages: the new name, or a legacy one.
func activeSvc(m *mgr.Mgr) (name string, legacy bool) {
	if serviceExists(m, svcName) {
		return svcName, false
	}
	for _, n := range legacySvcNames {
		if serviceExists(m, n) {
			return n, true
		}
	}
	return svcName, false
}

func stopService(m *mgr.Mgr, name string) error {
	s, err := m.OpenService(name)
	if err != nil {
		return nil // not installed
	}
	defer s.Close()
	st, err := s.Query()
	if err != nil || st.State == svc.Stopped {
		return nil
	}
	_, _ = s.Control(svc.Stop)
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); {
		if st, err = s.Query(); err == nil && st.State == svc.Stopped {
			return nil
		}
		time.Sleep(300 * time.Millisecond)
	}
	return errors.New(T("err_stop", name))
}

func deleteService(m *mgr.Mgr, name string) error {
	_ = stopService(m, name)
	s, err := m.OpenService(name)
	if err != nil {
		return nil
	}
	err = s.Delete()
	s.Close()
	for i := 0; i < 40 && serviceExists(m, name); i++ {
		time.Sleep(250 * time.Millisecond)
	}
	return err
}

func startService(m *mgr.Mgr, name string) error {
	s, err := m.OpenService(name)
	if err != nil {
		return errors.New(T("err_noinst"))
	}
	defer s.Close()
	if st, err := s.Query(); err == nil && st.State == svc.Running {
		return nil
	}
	if err := s.Start(); err != nil {
		return errors.New(T("err_start", err))
	}
	for i := 0; i < 50; i++ {
		if st, err := s.Query(); err == nil && st.State == svc.Running {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return errors.New(T("err_norun"))
}

type Status struct {
	Installed, Running, OldSvc, OtherLocation, Legacy bool
	Mode                                              string
	DNS                                               bool
	DNSIdx, Scope                                     int
}

func queryStatus() Status {
	var st Status
	_ = withMgr(func(m *mgr.Mgr) error {
		st.OldSvc = serviceExists(m, oldSvcName)
		name, legacy := activeSvc(m)
		s, err := m.OpenService(name)
		if err != nil {
			return nil
		}
		defer s.Close()
		st.Installed, st.Legacy = true, legacy
		if q, err := s.Query(); err == nil {
			st.Running = q.State == svc.Running
		}
		if c, err := s.Config(); err == nil {
			bp := c.BinaryPathName
			st.OtherLocation = legacy || !strings.Contains(strings.ToLower(bp), strings.ToLower(installDir))
			st.DNS = strings.Contains(bp, "--dns-addr")
			for i, d := range dnsTargets {
				if strings.Contains(bp, "--dns-addr "+d.Addr) {
					st.DNSIdx = i
				}
			}
			switch {
			case !strings.Contains(bp, "--blacklist"):
				st.Scope = ScopeAll
			case strings.Contains(bp, "--allow-no-sni"):
				st.Scope = ScopeListNoSNI
			default:
				st.Scope = ScopeList
			}
			// the method is everything between the exe path and the first option we add ourselves
			rest := bp
			if i := strings.Index(strings.ToLower(rest), "goodbyedpi.exe"); i >= 0 {
				rest = rest[i+len("goodbyedpi.exe"):]
			}
			rest = strings.TrimPrefix(rest, `"`)
			for _, mk := range []string{"--blacklist", "--allow-no-sni", "--dns-addr"} {
				if i := strings.Index(rest, mk); i >= 0 {
					rest = rest[:i]
				}
			}
			st.Mode = strings.TrimSpace(rest)
		}
		return nil
	})
	return st
}

func install(o Options, removeOld bool) error {
	return withMgr(func(m *mgr.Mgr) error {
		if err := stopService(m, svcName); err != nil {
			return err
		}
		migrated := false
		for _, n := range legacySvcNames {
			if serviceExists(m, n) {
				if err := deleteService(m, n); err != nil {
					return errors.New(T("err_delete", err))
				}
				migrated = true
			}
		}
		if removeOld {
			_ = deleteService(m, oldSvcName)
		}
		killAllGdpi()
		if err := extractPayload(); err != nil {
			return err
		}
		if err := deleteService(m, svcName); err != nil {
			return errors.New(T("err_delete", err))
		}
		s, err := m.CreateService(svcName, gdpiPath(), mgr.Config{
			StartType:   mgr.StartAutomatic,
			DisplayName: appName,
			Description: T("svc_desc"),
		}, o.Args()...)
		if err != nil {
			return errors.New(T("err_create", err))
		}
		s.Close()
		if err := startService(m, svcName); err != nil {
			return err
		}
		if migrated {
			for _, d := range legacyDirs {
				_ = os.RemoveAll(d) // the driver file may still be locked; leftovers are harmless
			}
			logf("%s", T("migrated"))
		}
		return nil
	})
}

func serviceStart() error {
	return withMgr(func(m *mgr.Mgr) error { n, _ := activeSvc(m); return startService(m, n) })
}

func serviceStop() error {
	return withMgr(func(m *mgr.Mgr) error { n, _ := activeSvc(m); return stopService(m, n) })
}

func uninstall() error {
	err := withMgr(func(m *mgr.Mgr) error {
		for _, n := range append([]string{svcName}, legacySvcNames...) {
			if err := deleteService(m, n); err != nil {
				return err
			}
		}
		_ = deleteService(m, "WinDivert")
		_ = deleteService(m, "WinDivert14")
		return nil
	})
	if err != nil {
		return err
	}
	killAllGdpi()
	for _, d := range append([]string{installDir}, legacyDirs...) {
		_ = os.RemoveAll(d) // if the driver is still loaded its .sys may remain; harmless
	}
	return nil
}
