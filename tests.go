//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Hooks for sending structured events and log lines to the UI; set by app.go.
var (
	emit = func(kind string, data map[string]any) {}
	logf = func(format string, a ...any) {}
)

var testURLs = []string{
	"https://discord.com/api/v9/gateway",
	"https://discord.com/api/v9/gateway",
	"https://discord.com/api/v9/gateway",
	"https://gateway.discord.gg/",
	"https://dl.discordapp.net/",
}

// Sites that should always work. If one breaks while GoodbyeDPI is on, that setting is considered harmful.
// The list is tuned for Turkey; sites that are unreachable even without GoodbyeDPI are ignored.
var compatSites = []string{
	"https://s.pinimg.com/", "https://i.pinimg.com/",
	"https://www.google.com/", "https://www.youtube.com/", "https://www.instagram.com/",
	"https://www.wikipedia.org/", "https://www.cloudflare.com/", "https://www.akamai.com/",
	"https://www.microsoft.com/", "https://www.netflix.com/",
	"https://store.steampowered.com/", "https://www.epicgames.com/",
	"https://www.trendyol.com/", "https://www.hepsiburada.com/",
	"https://www.turkiye.gov.tr/", "https://www.garantibbva.com.tr/",
}

// Sites that may be blocked in Turkey. Only those that really fail without GoodbyeDPI are counted.
var bannedSites = []string{
	"https://pastebin.com/", "https://www.roblox.com/", "https://www.wattpad.com/", "https://imgur.com/",
}

func hostOf(u string) string { return strings.TrimSuffix(strings.TrimPrefix(u, "https://"), "/") }

func hostList(us []string) []string {
	h := make([]string, len(us))
	for i, u := range us {
		h[i] = hostOf(u)
	}
	return h
}

// Go's TLS client sends a large (post-quantum) ClientHello like Chromium, so results resemble the Discord app.
func probe(url string, timeout time.Duration) (bool, time.Duration) {
	tr := &http.Transport{DisableKeepAlives: true, Proxy: nil, TLSHandshakeTimeout: timeout, ForceAttemptHTTP2: true}
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr, Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	t0 := time.Now()
	resp, err := c.Get(url)
	if err != nil {
		return false, 0
	}
	resp.Body.Close()
	return true, time.Since(t0)
}

// Discord is on Cloudflare (162.159.x.x / 2606:4700:...). Any other answer means DNS is poisoned.
func dnsCheck() (ok bool, addrs []string) {
	addrs, err := net.LookupHost("discord.com")
	if err != nil || len(addrs) == 0 {
		return false, nil
	}
	for _, a := range addrs {
		if strings.HasPrefix(a, "162.159.") || strings.HasPrefix(strings.ToLower(a), "2606:4700:") {
			return true, addrs
		}
	}
	return false, addrs
}

// checkSites probes sites in parallel and retries failures once to filter out transient errors.
func checkSites(urls []string) map[string]bool {
	res := make(map[string]bool, len(urls))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for _, u := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			sem <- struct{}{}
			ok, _ := probe(u, 6*time.Second)
			if !ok {
				ok, _ = probe(u, 6*time.Second)
			}
			<-sem
			mu.Lock()
			res[u] = ok
			mu.Unlock()
		}(u)
	}
	wg.Wait()
	return res
}

type siteBase struct {
	compatOK []string // regular sites reachable without GoodbyeDPI
	banned   []string // sites unreachable without GoodbyeDPI (blocked)
}

func baseline() siteBase {
	var b siteBase
	c := checkSites(compatSites)
	for _, u := range compatSites {
		if c[u] {
			b.compatOK = append(b.compatOK, u)
		}
	}
	bn := checkSites(bannedSites)
	for _, u := range bannedSites {
		if !bn[u] {
			b.banned = append(b.banned, u)
		}
	}
	return b
}

// compare reports, with GoodbyeDPI on, which regular sites broke and which blocked sites opened.
func compare(b siteBase) (broken, unlocked []string) {
	c := checkSites(b.compatOK)
	for _, u := range b.compatOK {
		if !c[u] {
			broken = append(broken, hostOf(u))
		}
	}
	bn := checkSites(b.banned)
	for _, u := range b.banned {
		if bn[u] {
			unlocked = append(unlocked, hostOf(u))
		}
	}
	return
}

// ---------- running GoodbyeDPI temporarily ----------

type gdpiProc struct {
	cmd  *exec.Cmd
	done chan struct{}
}

func startGdpi(args []string) (*gdpiProc, error) {
	cmd := hiddenCmd(gdpiPath(), args...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &gdpiProc{cmd: cmd, done: make(chan struct{})}
	go func() { _, _ = cmd.Process.Wait(); close(p.done) }()
	return p, nil
}

func (p *gdpiProc) exited() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

func (p *gdpiProc) stop() {
	_ = p.cmd.Process.Kill()
	select {
	case <-p.done:
	case <-time.After(3 * time.Second):
	}
	time.Sleep(500 * time.Millisecond)
}

// ---------- auto test ----------

type Result struct {
	Mode     string   `json:"mode"`
	Marks    string   `json:"marks"`
	Ok       int      `json:"ok"`
	Total    int      `json:"total"`
	AvgMs    int      `json:"avgMs"`
	MaxMs    int      `json:"maxMs"`
	Broken   []string `json:"broken"`
	Unlocked []string `json:"unlocked"`
}

type Baseline struct {
	DNSOk          bool     `json:"dnsOk"`
	DNSAddrs       []string `json:"dnsAddrs"`
	DiscordBlocked bool     `json:"discordBlocked"`
	CheckOthers    bool     `json:"checkOthers"`
	CompatOK       int      `json:"compatOk"`
	CompatTotal    int      `json:"compatTotal"`
	Banned         []string `json:"banned"`
}

type TestReport struct {
	When    time.Time `json:"when"`
	Scope   int       `json:"scope"`
	DNS     bool      `json:"dns"`
	DNSIdx  int       `json:"dnsIdx"`
	Base    Baseline  `json:"base"`
	Stage1N int       `json:"stage1N"`
	Passed  int       `json:"passed"`
	Results []Result  `json:"results"`
	Best    *Result   `json:"best"`
}

func lastTestPath() string { return filepath.Join(installDir, "son_test.json") }

func saveReport(r *TestReport) {
	if b, err := json.Marshal(r); err == nil {
		_ = os.WriteFile(lastTestPath(), b, 0o644)
	}
}

func loadReport() *TestReport {
	b, err := os.ReadFile(lastTestPath())
	if err != nil {
		return nil
	}
	var r TestReport
	if json.Unmarshal(b, &r) != nil {
		return nil
	}
	return &r
}

// runTest stops the service, screens every mode with one probe, then measures the survivors with five.
// It does NOT restart the service; the caller decides using wasRunning.
func runTest(base Options, custom string) (rep *TestReport, wasRunning bool, err error) {
	rep = &TestReport{When: time.Now(), Scope: base.Scope, DNS: base.DNS, DNSIdx: base.DNSIdx}
	wasRunning = queryStatus().Running
	emit("test_phase", map[string]any{"phase": "prep", "text": T("ph_prep")})
	if err = extractPayload(); err != nil {
		return
	}
	if err = serviceStop(); err != nil {
		return
	}
	killAllGdpi()
	_ = hiddenCmd("ipconfig", "/flushdns").Run()

	// --- baseline (GoodbyeDPI off) ---
	emit("test_phase", map[string]any{"phase": "baseline", "text": T("ph_base")})
	b := &rep.Base
	b.DNSOk, b.DNSAddrs = dnsCheck()
	logf("%s", T("log_dns", map[bool]string{true: T("ok"), false: T("wrong")}[b.DNSOk], b.DNSAddrs))
	ok, _ := probe(testURLs[0], 5*time.Second)
	b.DiscordBlocked = !ok
	logf("%s", T("log_disc", map[bool]string{true: T("blocked"), false: T("open")}[b.DiscordBlocked]))
	b.CheckOthers = base.Scope != ScopeList
	var sb siteBase
	if b.CheckOthers {
		sb = baseline()
		b.CompatOK, b.CompatTotal, b.Banned = len(sb.compatOK), len(compatSites), hostList(sb.banned)
		logf("%s", T("log_sites", b.CompatOK, b.CompatTotal, b.Banned))
	}
	emit("test_baseline", map[string]any{"base": b})

	list := []string{}
	if c := strings.TrimSpace(custom); c != "" {
		list = append(list, c)
	}
	for _, m := range modes {
		list = append(list, m.Args)
	}
	rep.Stage1N = len(list)

	// --- stage 1: quick screening ---
	emit("test_stage1_start", map[string]any{"list": list})
	logf("%s", T("log_s1", len(list)))
	var passed []string
	for i, mode := range list {
		o := base
		o.Mode = mode
		res := map[string]any{"i": i, "mode": mode}
		p, e := startGdpi(o.Args())
		if e != nil {
			res["state"] = "invalid"
			emit("test_stage1", res)
			logf("  %-44s %v", mode, e)
			continue
		}
		time.Sleep(1200 * time.Millisecond)
		if p.exited() {
			res["state"] = "invalid"
			emit("test_stage1", res)
			logf("  %-44s %s", mode, T("log_invalid"))
			continue
		}
		if i == 0 && base.DNS {
			_ = hiddenCmd("ipconfig", "/flushdns").Run()
			if ok, a := dnsCheck(); !ok {
				logf("  %s %v", T("note_dns"), a)
				emit("test_note", map[string]any{"level": "warn", "text": T("note_dns")})
			}
		}
		ok, d := probe(testURLs[0], 4*time.Second)
		p.stop()
		if ok {
			res["state"], res["ms"] = "ok", int(d.Milliseconds())
			passed = append(passed, mode)
			logf("  %-44s ✓ %d ms", mode, d.Milliseconds())
		} else {
			res["state"] = "fail"
			logf("  %-44s ✗", mode)
		}
		emit("test_stage1", res)
	}
	killAllGdpi()
	rep.Passed = len(passed)
	if len(passed) == 0 {
		saveReport(rep)
		return
	}

	// --- stage 2: measure the survivors ---
	emit("test_stage2_start", map[string]any{"list": passed, "checkOthers": b.CheckOthers})
	logf("%s", T("log_s2", len(passed)))
	for i, mode := range passed {
		o := base
		o.Mode = mode
		p, e := startGdpi(o.Args())
		if e != nil {
			continue
		}
		time.Sleep(1500 * time.Millisecond)
		r := Result{Mode: mode, Total: len(testURLs), Broken: []string{}, Unlocked: []string{}}
		var total, max time.Duration
		for _, u := range testURLs {
			if ok, d := probe(u, 6*time.Second); ok {
				r.Ok++
				total += d
				if d > max {
					max = d
				}
				r.Marks += "+"
			} else {
				r.Marks += "x"
			}
		}
		if b.CheckOthers && r.Ok > 0 {
			br, un := compare(sb)
			if br != nil {
				r.Broken = br
			}
			if un != nil {
				r.Unlocked = un
			}
		}
		p.stop()
		if r.Ok > 0 {
			r.AvgMs = int((total / time.Duration(r.Ok)).Milliseconds())
		}
		r.MaxMs = int(max.Milliseconds())
		rep.Results = append(rep.Results, r)
		logf("  %-44s %s %d/%d  avg %d ms  broken %v  unlocked %v", mode, r.Marks, r.Ok, r.Total, r.AvgMs, r.Broken, r.Unlocked)
		emit("test_stage2", map[string]any{"i": i, "result": r})
	}
	killAllGdpi()

	// Ranking: breaks no site > more Discord successes > unlocks more blocked sites > faster
	sorted := append([]Result(nil), rep.Results...)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, c := sorted[i], sorted[j]
		if len(a.Broken) != len(c.Broken) {
			return len(a.Broken) < len(c.Broken)
		}
		if a.Ok != c.Ok {
			return a.Ok > c.Ok
		}
		if len(a.Unlocked) != len(c.Unlocked) {
			return len(a.Unlocked) > len(c.Unlocked)
		}
		return a.AvgMs < c.AvgMs
	})
	if len(sorted) > 0 && sorted[0].Ok > 0 {
		best := sorted[0]
		rep.Best = &best
		logf("%s", T("log_best", best.Mode))
	}
	saveReport(rep)
	return
}

// ---------- site check (effect of the installed setting) ----------

type SiteRow struct {
	Host string `json:"host"`
	Base bool   `json:"base"` // reachable without GoodbyeDPI
	Now  bool   `json:"now"`  // reachable with GoodbyeDPI on
}

func siteCheck() (compat, banned []SiteRow, err error) {
	st := queryStatus()
	if !st.Installed || !st.Running {
		return nil, nil, errors.New(T("err_notrun"))
	}
	emit("site_phase", map[string]any{"text": T("site_off")})
	if err = serviceStop(); err != nil {
		return
	}
	cb := checkSites(compatSites)
	bb := checkSites(bannedSites)
	if err = serviceStart(); err != nil {
		return
	}
	time.Sleep(1500 * time.Millisecond)
	emit("site_phase", map[string]any{"text": T("site_on")})
	cn := checkSites(compatSites)
	bn := checkSites(bannedSites)
	for _, u := range compatSites {
		compat = append(compat, SiteRow{hostOf(u), cb[u], cn[u]})
	}
	for _, u := range bannedSites {
		banned = append(banned, SiteRow{hostOf(u), bb[u], bn[u]})
	}
	logf("%s", T("msg_sites"))
	return
}
