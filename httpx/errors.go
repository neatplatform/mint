package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const (
	defaultStatusCode = http.StatusInternalServerError

	// maxErrorBodySize is the maximum number of bytes read from an error response body.
	maxErrorBodySize = 64 << 10 // 64 KiB
)

// Error responds to an HTTP request with an error.
// If the error is or wraps a [ServerError], it uses the status code from the error;
// otherwise, it defaults to 500 Internal Server Error.
func Error(w http.ResponseWriter, err error) {
	code := defaultStatusCode
	message := http.StatusText(defaultStatusCode)

	if e, ok := errors.AsType[*ServerError](err); ok {
		if e.StatusCode() >= 400 && e.StatusCode() <= 599 {
			code = e.StatusCode()
			message = e.Error()
		}
	}

	http.Error(w, message, code)
}

// ErrorJSON responds to an HTTP request with an error encoded as a JSON object with a message field.
//
// If the error is or wraps a [ServerError], the response uses its status code and message.
// The message is sent to the client, so it must not contain any sensitive information.
// Any text added by errors wrapping the [ServerError] is not sent.
//
// Any other error results in a generic 500 Internal Server Error,
// so internal details are never exposed to the client.
//
// Similar to [http.Error], it removes the headers describing a successful response,
// and it must not be called after the response has been started.
// The returned error is not nil if writing the response body fails.
func ErrorJSON(w http.ResponseWriter, err error) error {
	code := defaultStatusCode
	message := http.StatusText(defaultStatusCode)

	var e *ServerError
	if errors.As(err, &e) && e.StatusCode() >= 400 && e.StatusCode() <= 599 {
		code = e.StatusCode()
		message = e.Error()
	}

	v := struct {
		Message string `json:"message"`
	}{
		Message: message,
	}

	body, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("cannot encode error response: %w", err)
	}

	h := w.Header()
	h.Del("Content-Encoding")
	h.Del("Etag")
	h.Del("Last-Modified")
	h.Del("Cache-Control")
	h.Set("Content-Type", "application/json")
	h.Set("Content-Length", strconv.Itoa(len(body)))

	w.WriteHeader(code)

	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("cannot write error response: %w", err)
	}

	return nil
}

// ServerError is an error returned while handling an HTTP request,
// paired with the status code to respond with.
// It wraps the underlying error, so it works with [errors.Is] and [errors.As].
//
// When passed to [Error] or [ErrorJSON] with a 4xx or 5xx status code,
// its message is sent to the client, so it must not contain any sensitive information.
type ServerError struct {
	error
	statusCode int
}

// NewServerError creates a new [ServerError] that wraps err with the given HTTP status code.
// The status code should be in the 4xx or 5xx range.
func NewServerError(err error, statusCode int) *ServerError {
	return &ServerError{err, statusCode}
}

// Error returns the message of the wrapped error.
func (e *ServerError) Error() string {
	return e.error.Error()
}

// Unwrap returns the wrapped error, so that [errors.Is] and [errors.As] can inspect it.
func (e *ServerError) Unwrap() error {
	return e.error
}

// StatusCode returns the HTTP status code to respond with, as given to [NewServerError].
func (e *ServerError) StatusCode() int {
	return e.statusCode
}

// ClientError is an error created from an unsuccessful HTTP response received by a client.
// It carries the status code of the response and a message describing the failed request.
type ClientError struct {
	message    string
	statusCode int
}

// NewClientError creates a new [ClientError] from an unsuccessful HTTP response.
//
// The message is taken from the error or message field of a JSON body, or else from the raw body.
// At most 64 KiB of the body is read. The body is always closed and must not be used afterwards.
func NewClientError(resp *http.Response) *ClientError {
	message := fmt.Sprintf("[%d]", resp.StatusCode)
	if resp.Request != nil && resp.Request.URL != nil {
		message = fmt.Sprintf("%s %s: %s", resp.Request.Method, resp.Request.URL.Path, message)
	}

	if detail := readErrorBody(resp.Body); detail != "" {
		message += " " + detail
	}

	return &ClientError{
		message:    message,
		statusCode: resp.StatusCode,
	}
}

// readErrorBody reads and closes the body of an error response and returns the error message in it.
// It returns an empty string if there is no message.
func readErrorBody(body io.ReadCloser) string {
	if body == nil {
		return ""
	}

	defer func() {
		_ = body.Close()
	}()

	// Best effort: a partially read body is still useful in an error message.
	b, _ := io.ReadAll(io.LimitReader(body, maxErrorBodySize))

	var fields struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}

	// The body may not be JSON, in which case the raw body is used.
	_ = json.Unmarshal(b, &fields)

	for _, s := range []string{fields.Error, fields.Message, string(b)} {
		if s = strings.TrimSpace(s); s != "" {
			return s
		}
	}

	return ""
}

// Error returns a message with the request method and URL path, if known,
// the response status code, and any error detail found in the response body.
func (e *ClientError) Error() string {
	return e.message
}

// StatusCode returns the status code of the HTTP response, as received from the server.
func (e *ClientError) StatusCode() int {
	return e.statusCode
}
