package headers

import (
	"bytes"
	"fmt"
	"strings"
)

func isToken(str []byte) bool {
	for _, ch := range str {
		found := false
		if ch >= 'A' && ch <= 'Z' ||
			ch >= 'a' && ch <= 'z' ||
			ch >= '0' && ch <= '9' {
			found = true
		}
		switch ch {
		case '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			found = true
		}
		if !found {
			return false
		}
	}
	return true
}

var rn = []byte("\r\n")

func parseHeader(fieldLine []byte) (string, string, error) {
	parts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("malformed field line")
	}
	name := parts[0]
	val := bytes.TrimSpace(parts[1])
	if bytes.HasPrefix(name, []byte(" ")) || bytes.HasSuffix(name, []byte(" ")) {
		return "", "", fmt.Errorf("malformed field name")
	}
	return string(name), string(val), nil

}

type Headers struct {
	headers map[string]string
}

func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}

func (h *Headers) ForEach(cb func(n, v string)) {
	for n, v := range h.headers {
		cb(n, v)
	}
}

func (h *Headers) PrintAll() {
	for key, value := range h.headers {
		fmt.Printf("- %s: %s\n", key, value)
	}
}

func (h *Headers) Get(name string) (string, bool) {
	str, ok := h.headers[strings.ToLower(name)]
	return str, ok
}

func (h *Headers) Replace(name, value string) {
	headerName := strings.ToLower(name)
	h.headers[headerName] = value
}

func (h *Headers) Delete(name string) {
	headerName := strings.ToLower(name)
	delete(h.headers, headerName)
}

func (h *Headers) Set(name, value string) {
	headerName := strings.ToLower(name)
	if v, ok := h.headers[headerName]; ok {
		h.headers[headerName] = fmt.Sprintf("%s,%s", v, value)
	} else {
		h.headers[headerName] = value
	}
}

func (h Headers) Parse(data []byte) (int, bool, error) {
	read := 0
	done := false
	for {
		idx := bytes.Index(data[read:], rn)
		if idx == -1 {
			break
		}
		if idx == 0 {
			read += len(rn)
			done = true
			break
		}
		name, value, err := parseHeader(data[read : read+idx])
		if err != nil {
			return 0, done, err
		}
		if !isToken([]byte(name)) {
			return 0, false, fmt.Errorf("malformed header name")
		}
		h.Set(name, value)
		read += idx + len(rn)

	}
	return read, done, nil
}
