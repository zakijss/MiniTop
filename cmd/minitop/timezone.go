package main

// The time zone picked in Settings. It is kept in the app folder's
// timezone file, which clocksync reads at every boot to set Onion's
// offset (daylight saving included); picking one also sets that offset
// now.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // the card has no zoneinfo

	"github.com/zakijss/minideck/atomicfile"
	"github.com/zakijss/minideck/ui"
)

// zones are the time zones Settings steps through; "" leaves Onion's own
// offset alone.
var zones = []string{"", "UTC",
	"Pacific/Honolulu", "America/Anchorage", "America/Los_Angeles", "America/Denver", "America/Chicago",
	"America/New_York", "America/Halifax", "America/Sao_Paulo", "Atlantic/Azores",
	"Europe/London", "Europe/Berlin", "Europe/Athens", "Africa/Cairo", "Europe/Istanbul", "Europe/Moscow",
	"Asia/Dubai", "Asia/Karachi", "Asia/Kolkata", "Asia/Dhaka", "Asia/Bangkok", "Asia/Shanghai",
	"Asia/Tokyo", "Australia/Adelaide", "Australia/Sydney", "Pacific/Auckland",
}

// zoneFile is where the picked zone is kept, for clocksync.
func zoneFile(dir string) string { return filepath.Join(dir, "timezone") }

// loadZone returns the zone named in the timezone file ("" if none).
func loadZone(dir string) string {
	b, _ := os.ReadFile(zoneFile(dir))
	return strings.TrimSpace(string(b))
}

// stepZone returns the zone d steps (1 or -1) from cur in zones. A zone
// typed into the file that isn't listed steps to the list's ends.
func stepZone(cur string, d int) string {
	i := slices.Index(zones, cur)
	if i < 0 && d < 0 {
		i = 0
	}
	n := len(zones)
	return zones[((i+d)%n+n)%n]
}

// zoneItem is the Time zone row of Settings: the zone's city and its
// offset now.
func zoneItem(name string) ui.Item {
	it := ui.Item{Label: "Time zone", Icon: "clock", Detail: "Onion's", Sub: "The offset set in Onion"}
	if name == "" {
		return it
	}
	it.Detail = strings.ReplaceAll(name[strings.LastIndex(name, "/")+1:], "_", " ")
	loc, err := time.LoadLocation(name)
	if err != nil {
		it.Sub = "Unknown zone: clocksync leaves Onion's offset"
		return it
	}
	_, off := time.Now().In(loc).Zone()
	sign := "+"
	if off < 0 {
		sign, off = "-", -off
	}
	it.Sub = fmt.Sprintf("UTC%s%02d:%02d now; daylight saving follows at boot", sign, off/3600, off%3600/60)
	return it
}

// saveZone keeps name for clocksync and sets Onion's offset to the
// zone's now ("" removes the file and leaves Onion's offset as it is).
func saveZone(dir, name string) error {
	if name == "" {
		if err := os.Remove(zoneFile(dir)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return err
	}
	if err := atomicfile.Write(zoneFile(dir), []byte(name+"\n"), 0644); err != nil {
		return err
	}
	_, off := time.Now().In(loc).Zone()
	tz := filepath.Join(sysdir(), "config/.tz")
	for _, f := range []string{tz, tz + "_sync"} { // as clocksync writes them
		if err := atomicfile.Write(f, []byte(onionOffset(off)+"\n"), 0644); err != nil {
			return err
		}
	}
	return nil
}

// onionOffset formats seconds east of UTC the way Onion stores them, the
// POSIX way round ("UTC+05:00" is five hours behind UTC). It matches
// clocksync's.
func onionOffset(sec int) string {
	sign := "-"
	if sec <= 0 {
		sign, sec = "+", -sec
	}
	return fmt.Sprintf("UTC%s%02d:%02d", sign, sec/3600, sec%3600/60)
}
