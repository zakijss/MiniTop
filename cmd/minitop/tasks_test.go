package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zakijss/minideck/ui"
)

func TestDescribe(t *testing.T) {
	for _, tc := range []struct {
		comm string
		args []string
		name string
		prot bool
	}{
		{"tailscaled", []string{"/mnt/SDCARD/App/MiniScale/bin/tailscaled", "--tun=userspace-networking"}, "MiniScale (Tailscale)", false},
		{"minitape", []string{"/mnt/SDCARD/App/MiniTape/minitape", "daemon"}, "MiniTape player", false},
		{"MainUI", []string{"./MainUI"}, "Onion menu", true},
		{"sh", []string{"/bin/sh", "/mnt/SDCARD/.tmp_update/runtime.sh"}, "Onion runtime", true},
		{"sh", []string{"sh", "/mnt/SDCARD/App/MiniScale/miniscale.sh", "saver"}, "MiniScale (saver)", false},
		{"dropbear", []string{"dropbear", "-R"}, "dropbear", true},
		{"dropbearmulti", []string{"./dropbearmulti", "dropbear", "-s"}, "dropbearmulti", false},
		{"sleep", []string{"sleep", "300"}, "sleep", false},
		{"minifin-player", []string{"/mnt/SDCARD/App/MiniFin/minifin-player", "--url", "x"}, "MiniFin video player", false},
	} {
		name, prot := describe(Proc{Comm: tc.comm, Args: tc.args})
		if name != tc.name || (prot != "") != tc.prot {
			t.Errorf("%v: got %q protected=%q", tc.args, name, prot)
		}
	}
}

func TestStartupToggle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TASKS_SYSDIR", dir)
	os.MkdirAll(filepath.Join(dir, "startup"), 0755)
	os.WriteFile(filepath.Join(dir, "startup", "custom.sh"), []byte("#!/bin/sh\n# Mounts the extra drive. More text.\necho hi\n"), 0644)
	items := StartItems()
	if len(items) != 1 || !items[0].On || items[0].Desc != "Mounts the extra drive." {
		t.Fatalf("items: %+v", items)
	}
	if err := items[0].Toggle(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "startup", "custom.sh.off")); err != nil {
		t.Fatal("not turned off")
	}
	items = StartItems()
	if items[0].On {
		t.Fatal("still on")
	}
	items[0].Toggle()
	if _, err := os.Stat(filepath.Join(dir, "startup", "custom.sh")); err != nil {
		t.Fatal("not turned back on")
	}

	// an older copy that is off doesn't replace a newer one when turned on,
	// and a newer one that is off does replace an older one
	sh := filepath.Join(dir, "startup", "custom.sh")
	for _, offNewer := range []bool{false, true} {
		os.WriteFile(sh+".off", []byte("#!/bin/sh\n# Off copy.\n"), 0644)
		os.WriteFile(sh, []byte("#!/bin/sh\n# On copy.\n"), 0644)
		old, now := time.Now().Add(-time.Hour), time.Now()
		if offNewer {
			old, now = now, old
		}
		os.Chtimes(sh+".off", old, old)
		os.Chtimes(sh, now, now)
		for _, it := range StartItems() {
			if !it.On {
				if err := it.Toggle(); err != nil {
					t.Fatal(err)
				}
			}
		}
		want := "# On copy."
		if offNewer {
			want = "# Off copy."
		}
		if b, _ := os.ReadFile(sh); !strings.Contains(string(b), want) {
			t.Errorf("off copy newer %v: custom.sh is %q", offNewer, b)
		}
		if _, err := os.Stat(sh + ".off"); err == nil {
			t.Errorf("off copy newer %v: the older copy is still there", offNewer)
		}
	}
}

// Holding a button acts once, except on the d-pad, which scrolls.
func TestActs(t *testing.T) {
	for _, tc := range []struct {
		ev   ui.Event
		want bool
	}{
		{ui.Event{Button: ui.A, Pressed: true}, true},
		{ui.Event{Button: ui.A, Pressed: true, Repeat: true}, false},
		{ui.Event{Button: ui.A}, false}, // release
		{ui.Event{Button: ui.L1, Pressed: true, Repeat: true}, false},
		{ui.Event{Button: ui.R1, Pressed: true, Repeat: true}, false},
		{ui.Event{Button: ui.X, Pressed: true, Repeat: true}, false},
		{ui.Event{Button: ui.B, Pressed: true, Repeat: true}, false},
		{ui.Event{Button: ui.Down, Pressed: true, Repeat: true}, true},
		{ui.Event{Button: ui.Up, Pressed: true, Repeat: true}, true},
		{ui.Event{Button: ui.Left, Pressed: true, Repeat: true}, true},
		{ui.Event{Button: ui.Right, Pressed: true, Repeat: true}, true},
	} {
		if got := acts(tc.ev); got != tc.want {
			t.Errorf("%+v: got %v", tc.ev, got)
		}
	}
}

func TestClockLine(t *testing.T) {
	for in, want := range map[string]string{
		"2026/11/11 10:00:01 github.com: i/o timeout\n2026/11/11 10:00:02 only 1 server(s) answered: clock not changed\n": "Only 1 server(s) answered: clock not changed",
		"no servers answered": "No servers answered",
		"":                    "",
	} {
		if got := clockLine([]byte(in)); got != want {
			t.Errorf("clockLine(%q) = %q, want %q", in, got, want)
		}
	}
}

// fakeProc writes a /proc fixture: /proc/stat with total CPU ticks, and
// per process stat, cmdline and comm. procs are pid, ppid, comm, cmdline
// (NUL-separated, "" for a kernel thread), utime and RSS pages.
type fakeProc struct {
	pid, ppid int
	comm, cmd string
	utime     int
	rss       int
}

func writeProc(t *testing.T, dir string, total int, ps []fakeProc) {
	t.Helper()
	os.WriteFile(filepath.Join(dir, "stat"), []byte(fmt.Sprintf("cpu  %d 0 0 0 0 0 0 0 0 0\ncpu0 1 0 0 0\n", total)), 0o644)
	os.WriteFile(filepath.Join(dir, "meminfo"), []byte("MemTotal: 100352 kB\nMemAvailable: 46080 kB\n"), 0o644)
	for _, p := range ps {
		d := filepath.Join(dir, fmt.Sprint(p.pid))
		os.MkdirAll(d, 0o755)
		// state ppid pgrp session tty tpgid flags minflt cminflt majflt cmajflt utime stime cutime cstime prio nice threads itreal starttime vsize rss
		stat := fmt.Sprintf("%d (%s) S %d 0 0 0 0 0 0 0 0 0 %d 0 0 0 20 0 1 0 %d 1000 %d 0\n", p.pid, p.comm, p.ppid, p.utime, 500+p.pid, p.rss)
		os.WriteFile(filepath.Join(d, "stat"), []byte(stat), 0o644)
		os.WriteFile(filepath.Join(d, "cmdline"), []byte(p.cmd), 0o644)
		os.WriteFile(filepath.Join(d, "comm"), []byte(p.comm+"\n"), 0o644)
	}
}

// Sample reads a device-like /proc: kernel threads are left out, Onion's
// programs are protected, CPU comes from the ticks between two samples and
// the busiest is listed first.
func TestSampleFixture(t *testing.T) {
	dir := t.TempDir()
	old := procDir
	procDir = dir
	t.Cleanup(func() { procDir = old })
	ps := []fakeProc{
		{1, 0, "init", "init\x00", 0, 50},
		{2, 0, "kthreadd", "", 0, 0},
		{300, 1, "MainUI", "./MainUI\x00", 10, 3000},
		{310, 1, "keymon", "./bin/keymon\x00", 0, 100},
		{400, 1, "retroarch", "/mnt/SDCARD/RetroArch/retroarch\x00-v\x00", 100, 9000},
		{500, 1, "sh", "sh\x00/mnt/SDCARD/.tmp_update/runtime.sh\x00", 0, 200},
		{600, 1, "tailscaled", "/mnt/SDCARD/App/MiniScale/bin/tailscaled\x00", 5, 4000},
	}
	writeProc(t, dir, 1000, ps)
	smp := newSampler()
	smp.Sample()
	ps[2].utime += 20  // MainUI: 20 of 200 ticks
	ps[4].utime += 100 // retroarch: 100 of 200
	writeProc(t, dir, 1200, ps)
	got := smp.Sample()
	byPID := map[int]Proc{}
	for _, p := range got {
		byPID[p.PID] = p
	}
	if _, ok := byPID[2]; ok || len(got) != 6 {
		t.Fatalf("listed %v", pids(got))
	}
	if got[0].PID != 400 || got[0].CPU != 50 || byPID[300].CPU != 10 {
		t.Errorf("CPU: first %d at %.0f%%, MainUI %.0f%%", got[0].PID, got[0].CPU, byPID[300].CPU)
	}
	for _, pid := range []int{1, 300, 310, 500} {
		if !onion(byPID[pid]) {
			t.Errorf("%d (%s) not protected: %q", pid, byPID[pid].Name, byPID[pid].Protected)
		}
	}
	for _, pid := range []int{400, 600} {
		if byPID[pid].Protected != "" {
			t.Errorf("%s protected: %q", byPID[pid].Name, byPID[pid].Protected)
		}
	}
	if p := byPID[300]; p.Name != "Onion menu" || p.RSS != 3000*int64(os.Getpagesize()) || p.start != 800 {
		t.Errorf("MainUI: %+v", p)
	}
	if memLine(meminfo()) != "45 MB free" {
		t.Errorf("memory: %q", memLine(meminfo()))
	}
	// End refuses a protected program without looking it up or signalling
	if err := End(byPID[300]); !errors.Is(err, errRefused) {
		t.Errorf("End(MainUI) = %v", err)
	}
}

// End asks first and forces only programs it may force, and never signals a
// PID that now belongs to another program.
func TestEnd(t *testing.T) {
	termWait, gentleWait = 300*time.Millisecond, 300*time.Millisecond
	start := func(script string) (*exec.Cmd, Proc) {
		t.Helper()
		c := exec.Command("sh", "-c", script)
		if err := c.Start(); err != nil {
			t.Skip("no sh:", err)
		}
		t.Cleanup(func() { c.Process.Kill(); c.Wait() })
		time.Sleep(100 * time.Millisecond) // let the trap be set
		for _, p := range newSampler().Sample() {
			if p.PID == c.Process.Pid {
				return c, p
			}
		}
		t.Skip("no /proc")
		return nil, Proc{}
	}
	alive := func(p Proc) bool { return running(p.PID, p.start) }

	// quits on SIGTERM; left a zombie (not waited for) counts as gone
	_, p := start("sleep 30")
	if err := End(p); err != nil || alive(p) {
		t.Fatalf("sleep: %v, alive %v", err, alive(p))
	}
	// ignores SIGTERM: forced
	_, p = start("trap '' TERM; while :; do sleep 0.1; done")
	if err := End(p); err != nil || alive(p) {
		t.Fatalf("forced: %v, alive %v", err, alive(p))
	}
	// the same, as MiniFin's player: never forced
	_, p = start("trap '' TERM; while :; do sleep 0.1; done")
	p.Comm = "minifin-player"
	if err := End(p); !errors.Is(err, errStillRunning) || !alive(p) {
		t.Fatalf("player: %v, alive %v", err, alive(p))
	}
	// the PID now belongs to another program: left alone
	_, p = start("sleep 30")
	p.start++
	if err := End(p); err != nil || !running(p.PID, p.start-1) {
		t.Fatalf("reused PID: %v", err)
	}
}

func TestMemLine(t *testing.T) {
	m := parseMeminfo("MemTotal:         100352 kB\nMemFree:  1 kB\nMemAvailable:      46080 kB\nSwapTotal:        131072 kB\nSwapFree:         128000 kB\n")
	if got, want := memLine(m), "45 MB free · 3 MB swap"; got != want {
		t.Errorf("memLine = %q, want %q", got, want)
	}
	if got := memLine(nil); got != "" {
		t.Errorf("unreadable: %q", got)
	}
	delete(m, "SwapTotal")
	if got, want := memLine(m), "45 MB free"; got != want {
		t.Errorf("no swap: %q, want %q", got, want)
	}
}

func TestToggleNote(t *testing.T) {
	if got := toggleNote(StartItem{Name: "clocksync", On: true}); !strings.Contains(got, "off from the next boot") {
		t.Errorf("off: %q", got)
	}
	if got := toggleNote(StartItem{Name: "clocksync"}); got != "clocksync is on from the next boot" {
		t.Errorf("on: %q", got)
	}
}

// The clocksync row says how its last run went, or what it does when it
// hasn't run since boot.
func TestClockStatus(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TASKS_SYSDIR", dir)
	old := clockLog
	clockLog = filepath.Join(dir, "clocksync.log")
	t.Cleanup(func() { clockLog = old })
	script, err := os.ReadFile("../../startup/clocksync.sh")
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(dir, "startup"), 0o755)
	os.WriteFile(filepath.Join(dir, "startup", "clocksync.sh"), script, 0o755)
	desc := func() string { t.Helper(); return StartItems()[0].Desc }
	if got := desc(); got != "Sets the clock over HTTPS at boot." {
		t.Errorf("not run: %q", got)
	}
	for log, want := range map[string]string{
		"2026/11/28 08:00:01 servers say 2026-11-28T08:00:04Z (clock off by 3.1 s)\n2026/11/28 08:00:01 clock set\n":      "Last run: Clock set",
		"2026/11/28 08:00:01 servers say 2026-11-28T08:00:01Z (clock off by 0.4 s)\n":                                     "Last run: Clock was right",
		"2026/11/28 08:01:00 github.com: i/o timeout\n2026/11/28 08:01:00 only 1 server(s) answered: clock not changed\n": "Not set: only 1 server(s) answered",
		"": "Sets the clock over HTTPS at boot.",
	} {
		os.WriteFile(clockLog, []byte(log), 0o644)
		if got := desc(); got != want {
			t.Errorf("%q: %q, want %q", log, got, want)
		}
	}
}

// Running keeps the same program selected when the list is sampled again
// and its row moves.
func TestRunningKeepsSelection(t *testing.T) {
	t.Setenv("MINIDECK_UI_NULL", "1")
	scr, err := ui.Open()
	if err != nil {
		t.Fatal(err)
	}
	tk := &tasks{scr: scr, procs: sample}
	tk.drawRunning()
	tk.run1.Sel = 4 // filebrowser, PID 55
	busy := append([]Proc{}, sample...)
	busy[4].CPU = 90
	tk.procs = append([]Proc{busy[4]}, append(busy[:4:4], busy[5:]...)...)
	tk.drawRunning()
	if tk.run1.Sel != 0 || tk.shown[0].PID != 55 {
		t.Errorf("selected row %d, PID %d", tk.run1.Sel, tk.shown[tk.run1.Sel].PID)
	}
	tk.procs = sample[:2] // it ended: the selection stays on a row
	tk.drawRunning()
	if tk.run1.Sel < 0 || tk.run1.Sel >= len(tk.shown) {
		t.Errorf("selected row %d of %d", tk.run1.Sel, len(tk.shown))
	}
}

// The Running subtitle fits the header at its longest: two-digit free
// memory and swap in use, a busy CPU and the longest order.
func TestRunningSubFits(t *testing.T) {
	m := parseMeminfo("MemTotal: 103320 kB\nMemAvailable: 101000 kB\nSwapTotal: 131072 kB\nSwapFree: 30000 kB\n")
	for _, c := range []Settings{{}, {Sort: "memory"}, {Sort: "name"}} {
		sub := runningSub(m, 100, c)
		if w := ui.Measure(ui.Small, sub); w > ui.W-50 {
			t.Errorf("%q is %d px, the header has %d", sub, w, ui.W-50)
		}
	}
	if got := runningSub(nil, 5, Settings{}); got != "CPU 5% · by CPU" {
		t.Errorf("no meminfo: %q", got)
	}
}

// Memory by app adds up each app's programs: by the App folder in the
// program file or the command line, Onion's together, the rest alone.
func TestByApp(t *testing.T) {
	t.Setenv("TASKS_SDCARD", "/mnt/SDCARD")
	ps := []Proc{
		{PID: 1, Name: "MiniTape player", RSS: 10 << 20, Args: []string{"./minitape", "daemon"}, Exe: "/mnt/SDCARD/App/MiniTape/minitape"},
		{PID: 2, Name: "Script: launch.sh", RSS: 1 << 20, Args: []string{"sh", "/mnt/SDCARD/App/MiniTape/launch.sh"}},
		{PID: 3, Name: "MiniScale (Tailscale)", RSS: 30 << 20, Args: []string{"/mnt/SDCARD/App/MiniScale/bin/tailscaled"}},
		{PID: 4, Name: "Onion menu", RSS: 5 << 20, Protected: "Onion needs it for the Onion menu", Args: []string{"./MainUI"}},
		{PID: 5, Name: "Onion buttons", RSS: 2 << 20, Protected: "Onion needs it for the buttons", Args: []string{"./bin/keymon"}},
		{PID: 6, Name: "Audio player (ffplay)", RSS: 4 << 20, Args: []string{"ffplay"}},
		{PID: 7, Name: "RetroArch (game)", Comm: "retroarch", RSS: 20 << 20, Args: []string{"./retroarch"}},
		{PID: 8, Name: "MiniTop (this app)", RSS: 3 << 20, Protected: "this app", Args: []string{"./minitop"}},
	}
	got := byApp(ps)
	want := []AppMem{{"MiniScale", 30 << 20, 1}, {"RetroArch", 20 << 20, 1}, {"MiniTape", 11 << 20, 2},
		{"Onion", 7 << 20, 2}, {"Audio player (ffplay)", 4 << 20, 1}, {"MiniTop", 3 << 20, 1}}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
	// X on Running opens it; B goes back
	tk := headless(t, t.TempDir(), ui.X, ui.Down, ui.X, ui.B)
	tk.procs = ps
	tk.run()
}
