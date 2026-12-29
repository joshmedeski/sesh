package nativehost

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func frame(t *testing.T, body string) []byte {
	t.Helper()
	return append(binary.NativeEndian.AppendUint32(nil, uint32(len(body))), body...)
}

func serve(t *testing.T, input []byte, handlers map[string]Handler) []Response {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, Serve(bytes.NewReader(input), &out, handlers))
	var responses []Response
	for out.Len() > 0 {
		body, err := readMessage(&out)
		require.NoError(t, err)
		var res Response
		require.NoError(t, json.Unmarshal(body, &res))
		responses = append(responses, res)
	}
	return responses
}

func TestServeMatchesTheExtensionProtocol(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "extension", "protocol", "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			content, err := os.ReadFile(path)
			require.NoError(t, err)
			var fixture struct {
				Request  json.RawMessage `json:"request"`
				Response json.RawMessage `json:"response"`
			}
			require.NoError(t, json.Unmarshal(content, &fixture))

			var want Response
			require.NoError(t, json.Unmarshal(fixture.Response, &want))
			var got Request
			handler := func(req Request) (Response, error) {
				got = req
				if !want.OK {
					return Response{}, errors.New(want.Error)
				}
				return Response{Message: want.Message, Worktree: want.Worktree}, nil
			}

			var out bytes.Buffer
			input := frame(t, string(fixture.Request))
			require.NoError(t, Serve(bytes.NewReader(input), &out, map[string]Handler{
				"worktree.connect": handler,
				"worktree.status":  handler,
			}))

			request, err := json.Marshal(got)
			require.NoError(t, err)
			assert.JSONEq(t, string(fixture.Request), string(request))
			response, err := readMessage(&out)
			require.NoError(t, err)
			assert.JSONEq(t, string(fixture.Response), string(response))
		})
	}
}

func TestServeAnswersEveryRequestUntilEOF(t *testing.T) {
	handlers := map[string]Handler{"echo": func(req Request) (Response, error) { return Response{Message: req.URL}, nil }}
	input := append(frame(t, `{"id":"1","cmd":"echo","url":"a"}`), frame(t, `{"id":"2","cmd":"echo","url":"b"}`)...)
	assert.Equal(t, []Response{
		{ID: "1", OK: true, Message: "a"},
		{ID: "2", OK: true, Message: "b"},
	}, serve(t, input, handlers))
}

func TestServeRepliesToBadRequests(t *testing.T) {
	responses := serve(t, append(frame(t, `{`), frame(t, `{"id":"2","cmd":"nope"}`)...), nil)
	require.Len(t, responses, 2)
	assert.Contains(t, responses[0].Error, "invalid request")
	assert.Equal(t, Response{ID: "2", Error: `unknown command "nope"`}, responses[1])
}

func TestServeRejectsBrokenFrames(t *testing.T) {
	for name, input := range map[string][]byte{
		"short header": {1, 0},
		"no body":      binary.NativeEndian.AppendUint32(nil, 10),
		"short body":   append(binary.NativeEndian.AppendUint32(nil, 10), "abc"...),
		"too large":    binary.NativeEndian.AppendUint32(nil, maxMessageSize+1),
	} {
		t.Run(name, func(t *testing.T) {
			assert.Error(t, Serve(bytes.NewReader(input), &bytes.Buffer{}, nil))
		})
	}
}
