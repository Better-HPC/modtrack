package main

import (
	"context"
	"os"

	"github.com/Better-HPC/modtrack/logging"
)

// failure wraps an error raised by a must helper.
//
// Wrapping errors allows the cleanup function distinguish between
// panics raised by a must / check call vs unrelated errors.
type failure struct {
	err error
}

// must returns val if err is nil, otherwise it panics with a failure error.
func must[T any](val T, err error) T {
	check(err)
	return val
}

// check does nothing if err is nil, otherwise it panics with a failure error.
func check(err error) {
	if err != nil {
		panic(failure{err})
	}
}

// cleanup releases signal handlers and terminates the process.
//
// This method is expected to be deferred at the start of the application.
// It is responsible for cleaning up any application tasks and displaying
// properly formatted error messages to the user.
func cleanup(stop context.CancelFunc) {
	stop()

	code := 0
	if rec := recover(); rec != nil {
		fail, ok := rec.(failure)
		if !ok {
			panic(rec)
		}

		logging.DisplayFailure(fail.err)
		code = 1
	}

	os.Exit(code)
}
