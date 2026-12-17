package main

import "fmt"

func commandExit(cfg *config, args ...string) error {
	fmt.Fprintln(cfg.out, "Closing the Pokedex... Goodbye!")
	// Returning a sentinel instead of calling os.Exit keeps deferred
	// cleanup (terminal restore, cache flush) running in the caller.
	return errExit
}
