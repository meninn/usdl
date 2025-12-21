package chatapp

import "encoding/json"

type status struct {
	Status string `json:"status"`
}

func (s status) Encode() ([]byte, string, error) {
	data, err := json.Marshal(s)
	return data, "application/json", err
}
