package application

import (
	"fmt"
	"io"
)

func writeLine(w io.Writer, values ...any) error {
	_, err := fmt.Fprintln(w, values...)
	return err
}
