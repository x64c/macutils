package main

const (
	// progName is used in messages and in the backup directory name.
	progName = "shenter"

	// domain is the preference domain owning Terminal.app's settings.
	domain = "com.apple.Terminal"

	// profilesDict holds one dict per profile (what the GUI calls a theme).
	profilesDict = "Window Settings"

	// boundKeysDict maps Terminal keymap lookup strings to the bytes to send.
	boundKeysDict = "keyMapBoundKeys"

	// metaPref makes Option a meta key, so Option+Enter sends ESC CR. It is the
	// supported, GUI-exposed fallback for the same goal, and is per-profile too.
	metaPref = "useOptionAsMetaKey"

	// boundKey is Terminal's lookup string for Shift+Return: the "$" modifier
	// prefix (Shift) followed by the character code 0x0D as four hex digits.
	boundKey = "$000D"
)

// shiftEnterValue is the byte sequence Shift+Return will send: ESC CR.
//
// Built from raw byte values on purpose. Written as a literal escape sequence it
// tends to get mangled into real control bytes by editors and tooling along the
// way, and a raw 0x1B is not even legal in XML 1.0 -- Apple's own
// keyMappings.plist embeds one and is technically malformed XML as a result.
var shiftEnterValue = string([]byte{0x1b, 0x0d})
