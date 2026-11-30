package main

import (
	"io"
	"log"
	"os"
)

func setupLogging(verbose bool) {
	log.SetFlags(0)
	log.SetPrefix(name + ": ")
	log.SetOutput(io.Discard)
	if verbose {
		log.SetOutput(os.Stderr)
	}
}
