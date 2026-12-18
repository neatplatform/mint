package health

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSetLogger(t *testing.T) {
	orig := logger
	defer func() {
		logger = orig
	}()

	t.Run("Nil", func(t *testing.T) {
		SetLogger(nil)

		assert.Equal(t, orig, logger)
	})

	t.Run("OK", func(t *testing.T) {
		l := new(voidLogger)
		SetLogger(l)

		assert.Equal(t, l, logger)
	})
}

func TestRegisterChecker(t *testing.T) {
	c1 := new(SpyChecker)
	c2 := new(SpyChecker)
	RegisterChecker(c1, c2)

	assert.Equal(t, []Checker{c1, c2}, checkers)
}

func TestSetTimeout(t *testing.T) {
	defer func() {
		timeout = defaultTimeout
	}()

	tests := []struct {
		name            string
		d               time.Duration
		expectedTimeout time.Duration
	}{
		{"Negative", -2 * time.Second, minTimeout},
		{"Zero", 0, minTimeout},
		{"BelowMin", 500 * time.Millisecond, minTimeout},
		{"OK", time.Second, time.Second},
		{"AboveDefault", 10 * time.Second, 10 * time.Second},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			SetTimeout(tc.d)

			assert.Equal(t, tc.expectedTimeout, timeout)
		})
	}
}

func TestHandlerFunc(t *testing.T) {
	tests := []struct {
		name               string
		checkers           []Checker
		expectedStatusCode int
	}{
		{
			name: "Successful",
			checkers: []Checker{
				&SpyChecker{
					CheckHealthCalls: []CheckHealthCall{
						{OutError: nil},
					},
				},
				&SpyChecker{
					CheckHealthCalls: []CheckHealthCall{
						{OutError: nil},
					},
				},
			},
			expectedStatusCode: 200,
		},
		{
			name: "Unsuccessful",
			checkers: []Checker{
				&SpyChecker{
					CheckHealthCalls: []CheckHealthCall{
						{OutError: nil},
					},
				},
				&SpyChecker{
					CheckHealthCalls: []CheckHealthCall{
						{OutError: errors.New("failed to check")},
					},
				},
			},
			expectedStatusCode: 503,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logger = new(voidLogger)
			checkers = tc.checkers
			timeout = time.Second

			req := httptest.NewRequest("GET", "/", nil)
			rec := httptest.NewRecorder()
			handler := HandlerFunc()
			handler(rec, req)

			assert.Equal(t, tc.expectedStatusCode, rec.Result().StatusCode)
		})
	}
}

// -------------------------------------------------- Test Doubles --------------------------------------------------

type (
	SpyChecker struct {
		StringOutString string

		CheckHealthIndex int
		CheckHealthCalls []CheckHealthCall
	}

	CheckHealthCall struct {
		InCtx    context.Context
		OutError error
	}
)

func (s *SpyChecker) String() string {
	return s.StringOutString
}

func (s *SpyChecker) CheckHealth(ctx context.Context) error {
	if s.CheckHealthIndex >= len(s.CheckHealthCalls) {
		panic("CheckHealth called more times than expected")
	}

	i := s.CheckHealthIndex
	s.CheckHealthIndex++

	s.CheckHealthCalls[i].InCtx = ctx

	return s.CheckHealthCalls[i].OutError
}
