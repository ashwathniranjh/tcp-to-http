package response

import (
	"io"
	"strconv"

	"github.com/ashwathniranjh/tcp-to-http/internal/headers"
)

type Writer struct {
	writer io.Writer
}

type StatusCode int

const (
	StatusOk         StatusCode = 200
	StatusBadRequest StatusCode = 400
	StatusNotFound   StatusCode = 404
	StatusIntServErr StatusCode = 500
)

var statusLine = map[StatusCode]string{
	StatusOk:         "OK",
	StatusBadRequest: "Bad Request",
	StatusNotFound:   "Not Found",
	StatusIntServErr: "Internal Server Error",
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{writer: writer}
}

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	_, err := w.Write([]byte("HTTP/1.1 " + strconv.Itoa(int(statusCode)) + " "))
	if err != nil {
		return err
	}
	if val, ok := statusLine[statusCode]; ok {
		_, err := w.Write([]byte(val))
		if err != nil {
			return err
		}
	}
	_, err = w.Write([]byte("\r\n"))
	if err != nil {
		return err
	}
	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	defHeaders := headers.NewHeaders()
	defHeaders.Set("Content-Length", strconv.Itoa(contentLen))
	defHeaders.Set("Connection", "close")
	defHeaders.Set("Content-Type", "text/plain")
	return *defHeaders
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	headers.ForEach(func(n, v string) {
		headerLine := n + ": " + v + "\r\n"
		w.Write([]byte(headerLine))
	})
	return nil
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	_, err := w.writer.Write([]byte("HTTP/1.1 " + strconv.Itoa(int(statusCode)) + " "))
	if err != nil {
		return err
	}
	if val, ok := statusLine[statusCode]; ok {
		_, err := w.writer.Write([]byte(val))
		if err != nil {
			return err
		}
	}
	_, err = w.writer.Write([]byte("\r\n"))
	if err != nil {
		return err
	}
	return nil
}
func (w *Writer) WriteHeaders(headers headers.Headers) error {
	headers.ForEach(func(n, v string) {
		headerLine := n + ": " + v + "\r\n"
		w.writer.Write([]byte(headerLine))
	})
	w.writer.Write([]byte("\r\n"))
	return nil
}
func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.writer.Write(p)
	return n, err
}
