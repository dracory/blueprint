package model

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// toFloat64 converts the loose numeric JSON forms accepted by v1.
func toFloat64(v any) (float64, error) {
	switch t := v.(type) {
	case float64:
		return t, nil
	case int:
		return float64(t), nil
	case int64:
		return float64(t), nil
	case json.Number:
		return t.Float64()
	case string:
		return strconv.ParseFloat(strings.TrimSpace(t), 64)
	default:
		return 0, errors.New("unsupported number type")
	}
}

// toInt64 converts the loose integer JSON forms accepted by v1.
func toInt64(v any) (int64, error) {
	switch t := v.(type) {
	case float64:
		return int64(t), nil
	case int:
		return int64(t), nil
	case int64:
		return t, nil
	case json.Number:
		return t.Int64()
	case string:
		return strconv.ParseInt(strings.TrimSpace(t), 10, 64)
	default:
		return 0, errors.New("unsupported number type")
	}
}
