package provider

import (
	"context"
	"errors"
	"os/exec"
	"strings"
)

var errUnsupportedCommand = errors.New("unsupported command")

type Executor interface {
	Output(context.Context, string, ...string) ([]byte, error)
	LookPath(string) (string, error)
}

type CommandExecutor struct{}

func (CommandExecutor) Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	if !strings.EqualFold(name, "wsl.exe") {
		return nil, errUnsupportedCommand
	}
	// #nosec G204 -- CommandExecutor is intentionally allowlisted to wsl.exe above.
	return commandOutput(ctx, "wsl.exe", args...)
}

func (CommandExecutor) LookPath(name string) (string, error) {
	return exec.LookPath(name)
}

var newCommandExecutor = defaultCommandExecutor

func defaultCommandExecutor() Executor {
	return CommandExecutor{}
}

var commandOutput = defaultCommandOutput

func defaultCommandOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	// #nosec G204 -- this helper is reached only after the public executor allowlist check.
	return exec.CommandContext(ctx, name, args...).Output()
}
