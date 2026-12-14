package headers

import (
	"bytes"
	"fmt"
	"strings"
)

type Headers struct {
	headers map[string]string
}

func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}

var CRG_RET_LIN_FEED = []byte("\r\n")

func isToken(str []byte) bool {
	for _, ch := range str {
		if ch >= 'A' && ch <= 'Z' || ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' {
			continue
		}
		switch ch {
		case '#', '$', '%', '&', '\'', '*', '+', '.', '^', '_', '`', '|', '~', '@':
			return false
		}
	}
	return true
}

func parseHeader(fieldLine []byte) (string, string, error) {
	parts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("malformed field line")
	}

	name := parts[0]
	value := bytes.TrimSpace(parts[1])

	if bytes.HasSuffix(name, []byte(" ")) {
		return "", "", fmt.Errorf("malformed field name")
	}

	return string(name), string(value), nil
}

func (h *Headers) Get(name string) (string, bool) {
	val, ok := h.headers[strings.ToLower(name)]
	return val, ok
}

func (h *Headers) ForEach(cb func(n, v string)) {
	for n, v := range h.headers {
		cb(n, v)
	}
}

func (h *Headers) Set(key, value string) {
	key = strings.ToLower(key)

	if val, ok := h.headers[key]; ok {
		h.headers[key] = fmt.Sprintf("%s, %s", val, value)
		return
	}
	h.headers[key] = value
}

func (h *Headers) Parse(data []byte) (int, bool, error) {
	read := 0
	done := false
	for {
		idx := bytes.Index(data[read:], CRG_RET_LIN_FEED)
		if idx == -1 {
			break
		}

		if idx == 0 {
			done = true
			read += len(CRG_RET_LIN_FEED)
			break
		}

		name, value, err := parseHeader(data[read : idx+read])
		if err != nil {
			return 0, false, err
		}

		if !isToken([]byte(name)) {
			return 0, false, fmt.Errorf("malformed header name")
		}

		read += idx + len(CRG_RET_LIN_FEED)
		h.Set(name, value)

	}
	return read, done, nil
}
