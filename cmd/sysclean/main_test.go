package main

import (
	"os"
	"testing"
)

func TestMain(t *testing.T) {
	oldExit := exit
	oldArgs := os.Args
	defer func() {
		exit = oldExit
		os.Args = oldArgs
	}()
	code := -1
	exit = func(value int) { code = value }
	os.Args = []string{"sysclean", "--help"}
	main()
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
}
