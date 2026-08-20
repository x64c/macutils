package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

func main() {
	var opts options
	flag.BoolVar(&opts.check, "check", false, "report status and exit; 0 = bound, 1 = not bound")
	flag.BoolVar(&opts.revert, "revert", false, "remove the Shift+Enter binding")
	flag.BoolVar(&opts.force, "force", false, "proceed even if Terminal.app is running")
	flag.StringVar(&opts.profile, "profile", "", "Terminal profile name (default: the default profile)")
	flag.BoolVar(&verbose, "verbose", false, "trace every step and external command on stderr")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: %s [flags]\n\n"+
			"Binds Shift+Enter to ESC CR (meta-Return) in a macOS Terminal.app profile,\n"+
			"so prompts whose input editor understands meta-Return accept multiline\n"+
			"input. Programs that ignore meta-Return are unaffected.\n\n"+
			"Idempotent: re-run after a macOS update, a theme switch, or any time\n"+
			"Shift+Enter stops working. A run with nothing to change writes nothing.\n\nflags:\n", progName)
		flag.PrintDefaults()
	}
	flag.Parse()

	if err := execute(opts); err != nil {
		var ec exitCode
		if errors.As(err, &ec) {
			if ec.msg != "" {
				fmt.Fprintln(os.Stderr, ec.msg)
			}
			os.Exit(ec.code)
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
}
