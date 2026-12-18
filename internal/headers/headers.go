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
	// Example-Field: Foo, Bar
	// Above is the representation of an HTTP Field name (header)
	// The snippet below splits the string on the ':' character and returns
	// the 2 strings
	parts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("malformed field line")
	}

	name := parts[0]
	value := bytes.TrimSpace(parts[1])

	// Checks if the field name (header field), has at least one trailing space and if so,
	// rejects it
	if bytes.HasSuffix(name, []byte(" ")) {
		return "", "", fmt.Errorf("malformed field name")
	}

	return string(name), string(value), nil
}

// A wrapper value for the get method of a map which we are implementing on our custom type
// It works just like getting a value from a hashmap by returning the indicated value
// and a boolean value indicating whether the method exists or not
func (h *Headers) Get(name string) (string, bool) {
	val, ok := h.headers[strings.ToLower(name)]
	return val, ok
}

// This function still confuses me... It takes another function (callback) which takes 2 parameters
// of type string...
// Then what it executes an iteration over the key, value pairs in the hashmap and calls the callback
// function on them. Yep! I understand it now
func (h *Headers) ForEach(cb func(n, v string)) {
	for n, v := range h.headers {
		cb(n, v)
	}
}

// A void function that inserts a value into the Headers struct (essentially a map)
// If it encounters a set of a key which already exists, it just appends the value to
// the value pointed to by the string (leaving a comma and a space to denote the boundaries between them)
func (h *Headers) Set(key, value string) {
	key = strings.ToLower(key)

	if val, ok := h.headers[key]; ok {
		h.headers[key] = fmt.Sprintf("%s, %s", val, value)
		return
	}
	h.headers[key] = value
}

// The main public method of the Headers struct that parses data per CRLF
// It returns the number of bytes read, whether the parsing was done(boolean) and an error if something
// went wrong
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
