package main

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
