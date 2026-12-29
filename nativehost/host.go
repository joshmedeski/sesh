package nativehost

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Handler runs one command and returns the message to show for it.
type Handler func(Request) (string, error)

// Serve answers requests from in until the browser closes it.
func Serve(in io.Reader, out io.Writer, handlers map[string]Handler) error {
	for {
		body, err := readMessage(in)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading from the browser: %w", err)
		}
		if err := writeMessage(out, respond(body, handlers)); err != nil {
			return fmt.Errorf("writing to the browser: %w", err)
		}
	}
}

func respond(body []byte, handlers map[string]Handler) Response {
	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		return Response{Error: fmt.Sprintf("invalid request: %v", err)}
	}
	handle, ok := handlers[req.Cmd]
	if !ok {
		return Response{ID: req.ID, Error: fmt.Sprintf("unknown command %q", req.Cmd)}
	}
	message, err := handle(req)
	if err != nil {
		return Response{ID: req.ID, Error: err.Error()}
	}
	return Response{ID: req.ID, OK: true, Message: message}
}
