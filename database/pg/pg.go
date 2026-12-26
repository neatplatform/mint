// Package pg provides shared helpers for working with PostgreSQL through pgx.
package pg

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultPort     = 5432 // Port used when the address omits one
	defaultPageSize = 100  // Page size used when no limit is given
	maxPageSize     = 1000 // Upper bound on the page size
)

var (
	// ErrNotFound is returned when the requested record does not exist.
	ErrNotFound = errors.New("not found")

	// ErrAlreadyExists is returned when creating a record that conflicts with an existing one.
	ErrAlreadyExists = errors.New("already exists")

	// ErrInvalid is returned when the input violates a constraint of the store.
	ErrInvalid = errors.New("invalid input")
)

// PageOptions controls pagination for queries that return a list of records.
type PageOptions struct {
	// After is the ID of the last record on the previous page; the page starts with the record that follows it.
	// The zero UUID starts from the first record.
	After uuid.UUID

	// Size is the maximum number of records on the page.
	Size int
}

// Normalize returns a copy of the options with unset values replaced by defaults
// and out-of-range values clamped to their limits.
func (o PageOptions) Normalize() PageOptions {
	switch {
	case o.Size <= 0:
		o.Size = defaultPageSize
	case o.Size > maxPageSize:
		o.Size = maxPageSize
	}

	return o
}

// Config holds the settings for connecting to the PostgreSQL database.
// Zero values for optional fields fall back to the pgx defaults.
type Config struct {
	Host     string // Database server host name or IP address (Required).
	Port     uint16 // Database server port (Default: 5432).
	User     string // User to connect as (Required).
	Password string // Password of the user.
	Database string // Name of the database to connect to (Required).

	SSLMode     string // libpq sslmode (e.g., disable, require, verify-full). Defaults to prefer.
	SSLRootCert string // Path to the PEM file with the CA certificates used to verify the server certificate.
	SSLCert     string // Path to the PEM file with the client certificate. Must be set together with SSLKey.
	SSLKey      string // Path to the PEM file with the private key of the client certificate. Must be set together with SSLCert.

	ConnectTimeout  time.Duration // Maximum time to wait when establishing a single connection.
	MaxConns        int32         // Maximum number of connections in the pool.
	MinConns        int32         // Minimum number of idle connections the pool keeps open.
	MaxConnLifetime time.Duration // Maximum time a connection is reused before it is closed.
	MaxConnIdleTime time.Duration // Maximum time a connection may sit idle before it is closed.
}

func (c Config) validate() error {
	var errs []error

	if c.Host == "" {
		errs = append(errs, errors.New("Host is required")) //nolint:staticcheck
	}

	if c.User == "" {
		errs = append(errs, errors.New("User is required")) //nolint:staticcheck
	}

	if c.Database == "" {
		errs = append(errs, errors.New("Database is required")) //nolint:staticcheck
	}

	if (c.SSLCert == "") != (c.SSLKey == "") {
		errs = append(errs, errors.New("SSLCert and SSLKey must be set together")) //nolint:staticcheck
	}

	if c.ConnectTimeout < 0 {
		errs = append(errs, errors.New("ConnectTimeout cannot be negative")) //nolint:staticcheck
	}

	if c.MaxConns < 0 {
		errs = append(errs, errors.New("MaxConns cannot be negative")) //nolint:staticcheck
	}

	if c.MinConns < 0 {
		errs = append(errs, errors.New("MinConns cannot be negative")) //nolint:staticcheck
	}

	if c.MaxConns > 0 && c.MinConns > c.MaxConns {
		errs = append(errs, errors.New("MinConns cannot be greater than MaxConns")) //nolint:staticcheck
	}

	if c.MaxConnLifetime < 0 {
		errs = append(errs, errors.New("MaxConnLifetime cannot be negative")) //nolint:staticcheck
	}

	if c.MaxConnIdleTime < 0 {
		errs = append(errs, errors.New("MaxConnIdleTime cannot be negative")) //nolint:staticcheck
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	return nil
}

// PoolConfig validates c and converts it to a pgxpool configuration.
func (c Config) PoolConfig() (*pgxpool.Config, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}

	if c.Port == 0 {
		c.Port = defaultPort
	}

	// Build the connection string with net/url so that reserved characters in any component are escaped.
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, strconv.Itoa(int(c.Port))),
		Path:   "/" + c.Database,
	}

	// Pass the SSL settings as query parameters.
	// Unset ones are omitted so that pgx applies its own defaults.
	q := url.Values{}

	if c.SSLMode != "" {
		q.Set("sslmode", c.SSLMode)
	}

	if c.SSLRootCert != "" {
		q.Set("sslrootcert", c.SSLRootCert)
	}

	if c.SSLCert != "" {
		q.Set("sslcert", c.SSLCert)
	}

	if c.SSLKey != "" {
		q.Set("sslkey", c.SSLKey)
	}

	// Encode escapes reserved characters in the values.
	u.RawQuery = q.Encode()

	config, err := pgxpool.ParseConfig(u.String())
	if err != nil {
		// A pgconn.ParseConfigError carries the connection string, which includes the password.
		// Only its underlying cause is surfaced.
		if e, ok := errors.AsType[*pgconn.ParseConfigError](err); ok && e.Unwrap() != nil {
			err = e.Unwrap()
		}

		return nil, fmt.Errorf("invalid config: %w", err)
	}

	if c.ConnectTimeout > 0 {
		config.ConnConfig.ConnectTimeout = c.ConnectTimeout
	}

	if c.MaxConns > 0 {
		config.MaxConns = c.MaxConns
	}

	if c.MinConns > 0 {
		config.MinConns = c.MinConns
	}

	if c.MaxConnLifetime > 0 {
		config.MaxConnLifetime = c.MaxConnLifetime
	}

	if c.MaxConnIdleTime > 0 {
		config.MaxConnIdleTime = c.MaxConnIdleTime
	}

	return config, nil
}
