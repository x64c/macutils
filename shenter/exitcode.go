package main

// exitCode carries a specific process exit status out of the command layer.
// When msg is non-empty it is printed to stderr before exiting; an empty msg
// exits quietly, for cases where the status has already been reported.
type exitCode struct {
	code int
	msg  string
}

func (e exitCode) Error() string { return e.msg }
