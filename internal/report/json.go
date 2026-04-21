package report

import (
	"encoding/json"
	"io"
	"os"
)

func WriteJSON(w io.Writer, r Report) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(r)
}

func WriteJSONFile(path string, r Report) (err error) {
	// #nosec G304 -- the report path is an explicit user-selected export destination.
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()
	return WriteJSON(file, r)
}
