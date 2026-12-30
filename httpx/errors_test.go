package httpx

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
)

// failingWriter is an http.ResponseWriter whose Write always fails.
type failingWriter struct {
	*httptest.ResponseRecorder
}

func (w failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("connection closed by client")
}

func TestError(t *testing.T) {
	tests := []struct {
		name               string
		err                error
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:               "GenericError",
			err:                errors.New("invalid credentials"),
			expectedStatusCode: 500,
			expectedBody:       "Internal Server Error\n",
		},
		{
			name:               "ServerError",
			err:                &ServerError{errors.New("invalid credentials"), 401},
			expectedStatusCode: 401,
			expectedBody:       "invalid credentials\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Error(rec, tc.err)

			res := rec.Result()
			b, err := io.ReadAll(res.Body)
			assert.NoError(t, err)

			body := string(b)
			assert.Equal(t, tc.expectedStatusCode, res.StatusCode)
			assert.Equal(t, tc.expectedBody, body)
		})
	}
}

func TestErrorJSON(t *testing.T) {
	tests := []struct {
		name               string
		err                error
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:               "NilError",
			err:                nil,
			expectedStatusCode: 500,
			expectedBody:       `{"message":"Internal Server Error"}`,
		},
		{
			name:               "WithError",
			err:                errors.New("connection reset by peer"),
			expectedStatusCode: 500,
			expectedBody:       `{"message":"Internal Server Error"}`,
		},
		{
			name:               "WithServerError",
			err:                NewServerError(errors.New(`name "foo" is taken`), 409),
			expectedStatusCode: 409,
			expectedBody:       `{"message":"name \"foo\" is taken"}`,
		},
		{
			name:               "WithWrappedServerError",
			err:                fmt.Errorf("cannot query db-1: %w", NewServerError(errors.New("product not found"), 404)),
			expectedStatusCode: 404,
			expectedBody:       `{"message":"product not found"}`,
		},
		{
			name:               "WithZeroStatusCode",
			err:                NewServerError(errors.New("connection reset by peer"), 0),
			expectedStatusCode: 500,
			expectedBody:       `{"message":"Internal Server Error"}`,
		},
		{
			name:               "WithNonErrorStatusCode",
			err:                NewServerError(errors.New("connection reset by peer"), 200),
			expectedStatusCode: 500,
			expectedBody:       `{"message":"Internal Server Error"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			// Headers set for a successful response
			rec.Header().Set("Content-Type", "image/png")
			rec.Header().Set("Content-Length", "1024")
			rec.Header().Set("Content-Encoding", "gzip")
			rec.Header().Set("ETag", `"abcd"`)
			rec.Header().Set("Last-Modified", "Mon, 21 Dec 2026 11:08:45 GMT")
			rec.Header().Set("Cache-Control", "max-age=3600")
			rec.Header().Set("X-Request-ID", "1234")

			err := ErrorJSON(rec, tc.err)

			assert.NoError(t, err)
			assert.Equal(t, tc.expectedStatusCode, rec.Code)
			assert.Equal(t, tc.expectedBody, rec.Body.String())
			assert.Equal(t, http.Header{
				"Content-Type":   {"application/json"},
				"Content-Length": {strconv.Itoa(len(tc.expectedBody))},
				"X-Request-Id":   {"1234"},
			}, rec.Result().Header)
		})
	}

	t.Run("WriteFails", func(t *testing.T) {
		w := failingWriter{httptest.NewRecorder()}

		err := ErrorJSON(w, NewServerError(errors.New("product not found"), 404))

		assert.EqualError(t, err, "cannot write error response: connection closed by client")
		assert.Equal(t, 404, w.Code)
	})
}

func TestServerError(t *testing.T) {
	tests := []struct {
		name               string
		err                error
		statusCode         int
		expectedError      string
		expectedStatusCode int
	}{
		{
			name:               "OK",
			err:                errors.New("invalid credentials"),
			statusCode:         403,
			expectedError:      "invalid credentials",
			expectedStatusCode: 403,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := NewServerError(tc.err, tc.statusCode)

			assert.Equal(t, tc.err, err.Unwrap())
			assert.Equal(t, tc.expectedError, err.Error())
			assert.Equal(t, tc.expectedStatusCode, err.StatusCode())
		})
	}
}

func TestClientError(t *testing.T) {
	req, err := http.NewRequest("GET", "/item", nil)
	assert.NoError(t, err)

	tests := []struct {
		name               string
		resp               *http.Response
		expectedError      string
		expectedStatusCode int
	}{
		{
			name: "NilBody",
			resp: &http.Response{
				StatusCode: 500,
				Body:       nil,
				Request:    req,
			},
			expectedError:      "GET /item: [500]",
			expectedStatusCode: 500,
		},
		{
			name: "EmptyBody",
			resp: &http.Response{
				StatusCode: 500,
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    req,
			},
			expectedError:      "GET /item: [500]",
			expectedStatusCode: 500,
		},
		{
			name: "OK_JSONBody_Error",
			resp: &http.Response{
				StatusCode: 500,
				Body:       io.NopCloser(strings.NewReader(`{"error":"internal server error"}`)),
				Request:    req,
			},
			expectedError:      "GET /item: [500] internal server error",
			expectedStatusCode: 500,
		},
		{
			name: "OK_JSONBody_Message",
			resp: &http.Response{
				StatusCode: 500,
				Body:       io.NopCloser(strings.NewReader(`{"message":"internal server error"}`)),
				Request:    req,
			},
			expectedError:      "GET /item: [500] internal server error",
			expectedStatusCode: 500,
		},
		{
			name: "TextBody",
			resp: &http.Response{
				StatusCode: 500,
				Body:       io.NopCloser(strings.NewReader("internal server error")),
				Request:    req,
			},
			expectedError:      "GET /item: [500] internal server error",
			expectedStatusCode: 500,
		},
		{
			name: "TextBody_TrailingNewline",
			resp: &http.Response{
				StatusCode: 500,
				Body:       io.NopCloser(strings.NewReader("internal server error\n")),
				Request:    req,
			},
			expectedError:      "GET /item: [500] internal server error",
			expectedStatusCode: 500,
		},
		{
			name: "NilRequest",
			resp: &http.Response{
				StatusCode: 500,
				Body:       io.NopCloser(strings.NewReader("internal server error")),
			},
			expectedError:      "[500] internal server error",
			expectedStatusCode: 500,
		},
		{
			name: "NilRequest_NilBody",
			resp: &http.Response{
				StatusCode: 500,
				Body:       nil,
			},
			expectedError:      "[500]",
			expectedStatusCode: 500,
		},
		{
			name: "OversizedBody",
			resp: &http.Response{
				StatusCode: 500,
				Body:       io.NopCloser(strings.NewReader(strings.Repeat("a", maxErrorBodySize+1))),
				Request:    req,
			},
			expectedError:      "GET /item: [500] " + strings.Repeat("a", maxErrorBodySize),
			expectedStatusCode: 500,
		},
		{
			name: "PartialBody",
			resp: &http.Response{
				StatusCode: 500,
				Body:       io.NopCloser(io.MultiReader(strings.NewReader("internal"), iotest.ErrReader(io.ErrUnexpectedEOF))),
				Request:    req,
			},
			expectedError:      "GET /item: [500] internal",
			expectedStatusCode: 500,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := NewClientError(tc.resp)

			assert.Equal(t, tc.expectedError, err.Error())
			assert.Equal(t, tc.expectedStatusCode, err.StatusCode())
		})
	}
}
