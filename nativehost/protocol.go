// Package nativehost connects sesh to its browser extension over the native
// messaging protocol: length-prefixed JSON on stdin and stdout.
package nativehost

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"

	"github.com/joshmedeski/sesh/v2/model"
)

const maxMessageSize = 1 << 20

type Request struct {
	ID  string `json:"id"`
	Cmd string `json:"cmd"`
	URL string `json:"url,omitempty"`
}

type Response struct {
	ID       string                `json:"id,omitempty"`
	OK       bool                  `json:"ok"`
	Message  string                `json:"message,omitempty"`
	Worktree *model.WorktreeStatus `json:"worktree,omitempty"`
	Error    string                `json:"error,omitempty"`
}

func readMessage(r io.Reader) ([]byte, error) {
	var size uint32
	if err := binary.Read(r, binary.NativeEndian, &size); err != nil {
		return nil, err
	}
	if size > maxMessageSize {
		return nil, fmt.Errorf("message of %d bytes is over the %d byte limit", size, maxMessageSize)
	}
	body := make([]byte, size)
	if n, err := io.ReadFull(r, body); err != nil {
		return nil, fmt.Errorf("message cut short at %d of %d bytes", n, size)
	}
	return body, nil
}

func writeMessage(w io.Writer, message any) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	framed := binary.NativeEndian.AppendUint32(nil, uint32(len(body)))
	_, err = w.Write(append(framed, body...))
	return err
}
