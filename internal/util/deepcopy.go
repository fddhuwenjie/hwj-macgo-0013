package util

import "encoding/json"

func DeepCopy[T any](src T) (T, error) {
	data, err := json.Marshal(src)
	if err != nil {
		var zero T
		return zero, err
	}
	var dst T
	if err := json.Unmarshal(data, &dst); err != nil {
		return dst, err
	}
	return dst, nil
}
