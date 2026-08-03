package shelfwatch

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func detailMessage(body any, fallback string) string {
	switch v := body.(type) {
	case map[string]any:
		if detail, ok := v["detail"]; ok {
			switch d := detail.(type) {
			case string:
				if d != "" {
					return d
				}
			case []any:
				parts := make([]string, 0, len(d))
				for _, item := range d {
					if m, ok := item.(map[string]any); ok {
						if msg, ok := m["msg"].(string); ok && msg != "" {
							parts = append(parts, msg)
							continue
						}
						if msg, ok := m["message"].(string); ok && msg != "" {
							parts = append(parts, msg)
							continue
						}
					}
					parts = append(parts, fmt.Sprint(item))
				}
				if len(parts) > 0 {
					return strings.Join(parts, "; ")
				}
			}
		}
		if message, ok := v["message"].(string); ok && message != "" {
			return message
		}
	case string:
		if v != "" {
			return v
		}
	}
	return fallback
}

func raiseForStatus(resp *http.Response, bodyBytes []byte) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	var body any
	if len(bodyBytes) > 0 {
		if err := json.Unmarshal(bodyBytes, &body); err != nil {
			body = string(bodyBytes)
		}
	}

	fallback := resp.Status
	if fallback == "" {
		fallback = "Request failed"
	}
	message := detailMessage(body, fallback)
	return newError(resp.StatusCode, message, body)
}

func dropNone(params map[string]any) url.Values {
	out := url.Values{}
	for key, value := range params {
		if value == nil {
			continue
		}
		switch v := value.(type) {
		case bool:
			out.Set(key, strconv.FormatBool(v))
		case string:
			out.Set(key, v)
		case int:
			out.Set(key, strconv.Itoa(v))
		case int64:
			out.Set(key, strconv.FormatInt(v, 10))
		case float64:
			out.Set(key, strconv.FormatFloat(v, 'f', -1, 64))
		default:
			out.Set(key, fmt.Sprint(v))
		}
	}
	return out
}

// JoinCSV accepts a string or string slice and serializes as comma-separated.
// Other types are stringified. nil returns "".
func JoinCSV(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case []string:
		return strings.Join(v, ",")
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = fmt.Sprint(item)
		}
		return strings.Join(parts, ",")
	default:
		return fmt.Sprint(v)
	}
}

// FormatDate formats a calendar date or datetime for query params.
// Accepts string, time.Time, or anything fmt.Sprint can render.
func FormatDate(value any) string {
	switch v := value.(type) {
	case time.Time:
		return v.Format(time.RFC3339)
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

// FormatDay formats a calendar day as YYYY-MM-DD for report endpoints.
func FormatDay(value any) string {
	switch v := value.(type) {
	case time.Time:
		return v.Format("2006-01-02")
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

func readJSONObject(resp *http.Response) (map[string]any, error) {
	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if err := raiseForStatus(resp, bodyBytes); err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNoContent || len(bodyBytes) == 0 {
		return map[string]any{}, nil
	}
	var payload any
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		return nil, err
	}
	if obj, ok := payload.(map[string]any); ok {
		return obj, nil
	}
	return map[string]any{"data": payload}, nil
}
