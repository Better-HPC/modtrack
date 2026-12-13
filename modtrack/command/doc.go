// Package command provides external command execution and output capture.
//
// Command execution is used to interact with external CLI tools. [Run]
// executes commands and returns their outputs. When a command fails or
// is interrupted, an error is returned nameing the command and the
// failure context error.
package command
