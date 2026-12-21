# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Usage data, off unless you turn it on: asked once on first run, with a row in Settings to change it. When on, it sends a random install ID, the app's name and version, the device model and Onion version, and which screens you open and for how long. The data passes through Cloudflare; the server keeps the country and not your address. The README's Privacy section says the same.
- An About screen (Settings) with the release, device, Onion version and free memory.
- Settings > Time zone: pick from common zones; Onion's offset is set at once and clocksync follows daylight saving at each boot.
- Running: X shows memory by app, each app's programs added up, largest first.

### Changed

- Delete and clean-up questions measure the files again first, and say so when a file is already gone.

### Fixed

- Only real key and secret files are protected from delete: monkey.png, keyboard.cfg or Lock and Key.gba can now be deleted, while names like ssh_host_rsa_key and minideck.key.bak stay protected. The check ignores letter case, as the card does.
- Turning a start-up script on or off keeps the newer copy when both a .sh and a .sh.off exist.

## [1.4.1] - 2026-12-16

### Fixed

- An HTTPS error caused by the device's clock being behind now says so, with the date the device thinks it is and how to set the clock (MiniDeck 1.3.3).

## [1.4.0] - 2026-11-28

### Added

- The clocksync row on Startup says how its last run went: "Last run: Clock set", "Not set: only 1 server(s) answered", or "Setting the clock now" while it runs. **X** (Set clock) updates it too.

### Changed

- The memory line above Running shows whole megabytes and leaves out the total ("59 MB free · 5 MB swap"), so the order fits beside it.
- The line above Startup is shorter ("At boot: Main menu (Tweaks › System)") and fits the screen.
- clocksync's boot script describes itself first, so its row on Startup reads "Sets the clock over HTTPS at boot." instead of where it was installed.
- The progress line of Duplicates fits the screen.
- Requires MiniDeck 1.3.2, with Mozilla's root certificates as of 23 November 2026 for clocksync.

### Fixed

- Empty folders (Clean up) no longer deletes a folder that had files copied into it, over FTP or Samba say, after the card was measured. That folder and its files stay; the others are deleted.
- Running keeps the selected program selected when the list gets shorter. Before, the selection could jump to the last row.

## [1.3.1] - 2026-11-19

### Fixed

- The memory line above Running fits the screen with the swap shown: "58.9 of 100.9 MB free · 4.8 MB swap".

## [1.3.0] - 2026-11-19

### Added

- Running shows the swap in use beside the free memory, when there is a swap file.
- After turning a startup script on or off, the line above the list says it applies from the next boot, and that what it started keeps running until then.
- MiniFin's video player has its own name in Running.

### Fixed

- **A** on Running no longer forces (SIGKILL) MiniFin's video player or ffplay: they are asked to quit and given five seconds, and if one is still there MiniTop says so. Forcing a video player can freeze the screen until a restart.
- Ending a program checks that its PID still belongs to it before each signal, so a program that quit while the question was on screen can't take another one down with it. A program that quit but wasn't yet collected by its parent counts as ended instead of being forced.

## [1.2.1] - 2026-11-12

### Changed

- Reaches the WireGuard and NetBird networks MiniScale 1.2 can join, through its proxy (MiniDeck 1.1.0).

## [1.2.0] - 2026-11-12

### Added

- **START** on Running changes the order (CPU, memory, name) without opening Settings; the subtitle says which.
- **X** on Startup sets the clock now, the way `clocksync` does at boot, and says why if it couldn't.
- **START** on Storage measures the card again, also after a failed measurement. The line above the list says when it was measured.
- **L2**/**R2** jump to the top or bottom of every list.

### Changed

- The Running and Startup footers leave out **SELECT** Look to make room; **SELECT** still opens Appearance, which is also in Settings.
- Built with Go 1.27.4, with updated dependencies.

## [1.1.2] - 2026-11-08

### Changed

- Error notices say to try again, and a failed save says to check free space.
- Clean-up questions say Delete, like their button.
- Grey and red small text is easier to read (MiniDeck 1.0.3).

## [1.1.1] - 2026-11-03

### Fixed

- clocksync reads at most 64 KB of a server's reply. The reply is read before the server's certificate is checked, so a stranger on the network could send endless headers and use up the memory.

## [1.1.0] - 2026-11-02

### Added

- Storage page (**R1** from Startup): free space, folder sizes largest first, and deleting a file or folder after asking. It refuses Onion's files, the card's top level, whole app folders, MiniKey and key or `.enc` files.
- Clean up (**X** on Storage): MiniMart downloads, MiniTape songs, game list caches, logs, macOS leftovers and empty folders, each listed in full before anything is deleted.
- Storage opens at once with the last measurement (kept in `storage.json`, labelled with its age) and measures again in the background. Clean up waits for the new measurement, so it never deletes from an old list.
- Duplicates (**Y** on Storage): games under `Roms` that are byte for byte the same (same size, same first and last 64 KB, then the same SHA-1), the ones wasting most space first. X deletes one copy after asking; the last copy can't be deleted, and neither can a disc that a `.cue`, `.m3u`, `.gdi` or `.ccd` in its folder names. Ports, ScummVM games, box art and `.bin` disc tracks aren't looked at. Onion's game list for that system is refreshed.

### Changed

- **L1**/**R1** now cycle through Running, Startup and Storage.
- Requires MiniDeck 1.0.1.

## [1.0.0] - 2026-11-02

### Added

- The first release: running programs, startup scripts, `clocksync`, and settings to sort the programs by CPU, memory or name and to hide Onion's own.

[Unreleased]: https://github.com/zakijss/MiniTop/compare/v1.4.1...HEAD
[1.4.1]: https://github.com/zakijss/MiniTop/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/zakijss/MiniTop/compare/v1.3.1...v1.4.0
[1.3.1]: https://github.com/zakijss/MiniTop/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/zakijss/MiniTop/compare/v1.2.1...v1.3.0
[1.2.1]: https://github.com/zakijss/MiniTop/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/zakijss/MiniTop/compare/v1.1.2...v1.2.0
[1.1.2]: https://github.com/zakijss/MiniTop/compare/v1.1.1...v1.1.2
[1.1.1]: https://github.com/zakijss/MiniTop/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/zakijss/MiniTop/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/zakijss/MiniTop/releases/tag/v1.0.0
