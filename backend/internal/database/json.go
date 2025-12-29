package database

import (
	"encoding/json"
)

func jsonifyMap(m map[string]string) (string, error) {
	if m == nil {
		return "{}", nil
	}
	data, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func unjsonifyMap(s string) (map[string]string, error) {
	if s == "" || s == "null" {
		return make(map[string]string), nil
	}
	var m map[string]string
	err := json.Unmarshal([]byte(s), &m)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return make(map[string]string), nil
	}
	return m, nil
}

