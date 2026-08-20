package main

// options is the parsed command line.
type options struct {
	// check reports status without writing anything.
	check bool
	// revert removes the binding instead of adding it.
	revert bool
	// force proceeds even while Terminal.app is running.
	force bool
	// profile names the target profile; empty means the current default.
	profile string
}
