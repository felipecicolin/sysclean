package application

import "io"

func Main(args []string, in io.Reader, out io.Writer, errOut io.Writer) int {
	if err := NewRootCommand(defaultDeps(), in, out, errOut).ExecuteWithArgs(args); err != nil {
		_ = writeLine(errOut, err)
		return 1
	}
	return 0
}
