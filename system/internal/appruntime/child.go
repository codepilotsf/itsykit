// Package appruntime implements the child side of one-shot bundled app execution.
package appruntime

import (
	"encoding/json"
	"io"

	contactapp "itsy/apps/contact"
	"itsy/internal/appapi"
)

// RunContact reads one JSON BinaryRequest from stdin, runs the Contact handler,
// and writes the JSON response to stdout. It opens no ports and reads no
// provider environment values.
func RunContact(stdin io.Reader, stdout io.Writer) error {
	req, err := appapi.ReadBinaryRequest(stdin)
	if err != nil {
		return err
	}
	resp := contactapp.Handle(req)
	return json.NewEncoder(stdout).Encode(resp)
}
