package json

import (
	"encoding/json"
	"fmt"

	"github.com/joshmedeski/sesh/v2/model"
)

type Json interface {
	EncodeSessions(sessions []model.SeshSession) string
}

type RealJson struct{}

func NewJson() Json {
	return &RealJson{}
}

func (j *RealJson) EncodeSessions(sessions []model.SeshSession) string {
	out := make([]model.SeshSession, len(sessions))
	for i, s := range sessions {
		s.Src = model.LegacySource(s.Src)
		out[i] = s
	}
	jsonSessions, err := json.Marshal(out)
	if err != nil {
		fmt.Printf(
			"Couldn't list sessions as json: %s\n",
			err,
		)
	}
	return string(jsonSessions)
}
