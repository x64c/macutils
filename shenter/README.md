# shenter (Shift Enter)

Makes <kbd>Shift</kbd>+<kbd>Enter</kbd> send `ESC CR` (meta-Return) in macOS Terminal.app,
instead of the bare `CR` it otherwise sends for both <kbd>Enter</kbd> and
<kbd>Shift</kbd>+<kbd>Enter</kbd>.

That only makes the two keys distinguishable on the wire; whether it becomes a line break is
up to the program receiving it. Prompts with an input editor that understands meta-Return
(e.g. a Claude Code session) insert a newline and let you keep typing.

## Install

```
go install github.com/x64c/macutils/shenter@latest
```

Go 1.27+, stdlib only.

## Usage

```
shenter            apply to the current default profile
shenter -check     report status; exit 0 = bound, 1 = not
shenter -revert    remove the binding
shenter -profile NAME
shenter -force     proceed even while Terminal.app is running
shenter -verbose   trace every step and external command on stderr
```

Idempotent: a run with nothing to change writes nothing. Re-run after a macOS update or a
theme switch. Tracing goes to stderr, so `2>/dev/null` leaves just the normal report.

Verify with `cat -v` in a freshly launched Terminal window: <kbd>Shift</kbd>+<kbd>Enter</kbd>
should print `^[`.

## Troubleshooting

**Status reads OK but the key does nothing.** Terminal reads a profile's bindings only when
it loads the profile, so an instance running since before the write holds an older copy.
Closing all windows is not enough — quit fully (`Cmd+Q` or `killall Terminal`) and relaunch.

`-verbose` warns about exactly this. It compares Terminal's start time against a
`last-applied` marker rather than the plist's mtime (Terminal writes that file itself), and
the marker records which profile was written, so a write to one profile never flags another.

## Caveats

- **Per-profile.** Switching themes loses the binding; re-run with no arguments, since the
  target profile is resolved at run time. `useOptionAsMetaKey` is per-profile too, so a theme
  switch can take the Option+Enter fallback with it.
- **Quit Terminal before applying.** It can write profiles back on quit, undoing a change
  made underneath it. The tool refuses to write while Terminal runs unless given `-force`.
- **Terminal-wide.** Every program in that profile's windows receives ESC CR for Shift+Enter.
- Backups of the preference domain go to `~/.local/state/shenter/` before each change.

## Internals

Terminal.app's Settings GUI cannot bind Return — its mappable key list
(`Contents/Resources/keys.loctable`) has arrows, F1–F20, Home/End/PgUp/PgDn, Forward Delete,
Backspace and the keypad, but not Return. Terminal also does not implement the CSI u
key-reporting protocol, so it cannot tell the two keys apart on its own.

The fix is an undocumented `keyMapBoundKeys` entry. Terminal builds its keymap lookup string
with the format `%@%@%@%@%04X` (visible in the Terminal binary): modifier prefixes, then the
character code as four hex digits taken from `charactersIgnoringModifiers`.

| Prefix | Modifier |
| --- | --- |
| `^` | Control |
| `~` | Option |
| `$` | Shift |
| `#` | Numeric keypad |

So `$000D` is Shift+Return, bound to `0x1b 0x0d` — byte-identical to what Option+Enter
already produces via `useOptionAsMetaKey`.

### `plutil`

- All plist handling is delegated to `plutil`; this program never parses one.
- Profiles hold `<data>` blobs, so the domain cannot round-trip through JSON.
  `keyMapBoundKeys` is all strings, so that subtree can.
- The value's raw `0x1B` is illegal in XML 1.0; JSON escapes it.
- Writes go through `defaults import`, not in-place edits — `cfprefsd` caches the domain.
