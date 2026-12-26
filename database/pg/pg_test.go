package pg

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
)

func TestPageOptions_Normalize(t *testing.T) {
	after := uuid.MustParse("0192f5a4-7b3c-7d2e-9f10-1a2b3c4d5e6f")

	tests := []struct {
		name     string
		o        PageOptions
		expected PageOptions
	}{
		{
			name:     "ZeroValue",
			o:        PageOptions{},
			expected: PageOptions{Size: defaultPageSize},
		},
		{
			name:     "NegativeSize",
			o:        PageOptions{Size: -1},
			expected: PageOptions{Size: defaultPageSize},
		},
		{
			name:     "MinSize",
			o:        PageOptions{Size: 1},
			expected: PageOptions{Size: 1},
		},
		{
			name:     "SizeWithinRange",
			o:        PageOptions{Size: 50},
			expected: PageOptions{Size: 50},
		},
		{
			name:     "MaxSize",
			o:        PageOptions{Size: maxPageSize},
			expected: PageOptions{Size: maxPageSize},
		},
		{
			name:     "SizeAboveMax",
			o:        PageOptions{Size: maxPageSize + 1},
			expected: PageOptions{Size: maxPageSize},
		},
		{
			name:     "AfterPreserved",
			o:        PageOptions{After: after},
			expected: PageOptions{After: after, Size: defaultPageSize},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := tc.o

			assert.Equal(t, tc.expected, tc.o.Normalize())
			assert.Equal(t, original, tc.o, "receiver must not be modified")
		})
	}
}

func TestConfig_PoolConfig(t *testing.T) {
	tests := []struct {
		name             string
		c                Config
		expectedError    string
		expectedHost     string
		expectedPort     uint16
		expectedUser     string
		expectedPassword string
		expectedDatabase string
		expectedTLS      bool
		expectedTimeout  time.Duration
		expectedMaxConns int32
		expectedMinConns int32
		expectedLifetime time.Duration
		expectedIdleTime time.Duration
	}{
		{
			name:          "MissingRequiredFields",
			c:             Config{},
			expectedError: "invalid config: Host is required\nUser is required\nDatabase is required",
		},
		{
			name: "NegativeValues",
			c: Config{
				Host:            "localhost",
				User:            "postgres",
				Database:        "files",
				ConnectTimeout:  -1,
				MaxConns:        -1,
				MinConns:        -1,
				MaxConnLifetime: -1,
				MaxConnIdleTime: -1,
			},
			expectedError: "invalid config: ConnectTimeout cannot be negative\nMaxConns cannot be negative\nMinConns cannot be negative\nMaxConnLifetime cannot be negative\nMaxConnIdleTime cannot be negative",
		},
		{
			name: "MinConnsGreaterThanMaxConns",
			c: Config{
				Host:     "localhost",
				User:     "postgres",
				Database: "files",
				MaxConns: 2,
				MinConns: 4,
			},
			expectedError: "invalid config: MinConns cannot be greater than MaxConns",
		},
		{
			name: "SSLCertWithoutSSLKey",
			c: Config{
				Host:     "localhost",
				User:     "postgres",
				Database: "files",
				SSLCert:  "client.crt",
			},
			expectedError: "invalid config: SSLCert and SSLKey must be set together",
		},
		{
			name: "SSLKeyWithoutSSLCert",
			c: Config{
				Host:     "localhost",
				User:     "postgres",
				Database: "files",
				SSLKey:   "client.key",
			},
			expectedError: "invalid config: SSLCert and SSLKey must be set together",
		},
		{
			name: "InvalidSSLMode",
			c: Config{
				Host:     "localhost",
				User:     "postgres",
				Password: "s3cr3t-pa55",
				Database: "files",
				SSLMode:  "sometimes",
			},
			expectedError: "invalid config: sslmode is invalid",
		},
		{
			name: "WithRequiredFields",
			c: Config{
				Host:     "localhost",
				User:     "postgres",
				Database: "files",
				SSLMode:  "disable",
			},
			expectedHost:     "localhost",
			expectedPort:     5432,
			expectedUser:     "postgres",
			expectedDatabase: "files",
			expectedTLS:      false,
			expectedTimeout:  0,
			expectedMaxConns: 0, // Checked against the pgx default below.
		},
		{
			name: "WithOptionalFields",
			c: Config{
				Host:            "db.example.com",
				Port:            6543,
				User:            "app user",
				Password:        "p@ss:w/rd?#%",
				Database:        "file db",
				SSLMode:         "require",
				ConnectTimeout:  3 * time.Second,
				MaxConns:        20,
				MinConns:        2,
				MaxConnLifetime: 30 * time.Minute,
				MaxConnIdleTime: 5 * time.Minute,
			},
			expectedHost:     "db.example.com",
			expectedPort:     6543,
			expectedUser:     "app user",
			expectedPassword: "p@ss:w/rd?#%",
			expectedDatabase: "file db",
			expectedTLS:      true,
			expectedTimeout:  3 * time.Second,
			expectedMaxConns: 20,
			expectedMinConns: 2,
			expectedLifetime: 30 * time.Minute,
			expectedIdleTime: 5 * time.Minute,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			config, err := tc.c.PoolConfig()

			if tc.expectedError != "" {
				assert.Nil(t, config)
				assert.EqualError(t, err, tc.expectedError)

				if tc.c.Password != "" {
					assert.NotContains(t, err.Error(), tc.c.Password)
				}

				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tc.expectedHost, config.ConnConfig.Host)
			assert.Equal(t, tc.expectedPort, config.ConnConfig.Port)
			assert.Equal(t, tc.expectedUser, config.ConnConfig.User)
			assert.Equal(t, tc.expectedPassword, config.ConnConfig.Password)
			assert.Equal(t, tc.expectedDatabase, config.ConnConfig.Database)
			assert.Equal(t, tc.expectedTLS, config.ConnConfig.TLSConfig != nil)
			assert.Equal(t, tc.expectedTimeout, config.ConnConfig.ConnectTimeout)

			if tc.expectedMaxConns == 0 {
				assert.Positive(t, config.MaxConns, "pgx default MaxConns")
			} else {
				assert.Equal(t, tc.expectedMaxConns, config.MaxConns)
				assert.Equal(t, tc.expectedMinConns, config.MinConns)
				assert.Equal(t, tc.expectedLifetime, config.MaxConnLifetime)
				assert.Equal(t, tc.expectedIdleTime, config.MaxConnIdleTime)
			}
		})
	}
}

func TestConfig_PoolConfig_WithSSL(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ssl-files")
	assert.NoError(t, os.Mkdir(dir, 0700))

	certFile, keyFile := writeCertificate(t, dir)
	missingFile := filepath.Join(dir, "missing.pem")

	tests := []struct {
		name          string
		rootCert      string
		cert          string
		key           string
		expectedError string
	}{
		{
			name:     "RootCertOnly",
			rootCert: certFile,
		},
		{
			name: "ClientCertOnly",
			cert: certFile,
			key:  keyFile,
		},
		{
			name:     "AllFiles",
			rootCert: certFile,
			cert:     certFile,
			key:      keyFile,
		},
		{
			name:          "MissingRootCertFile",
			rootCert:      missingFile,
			expectedError: "invalid config: unable to read CA file",
		},
		{
			name:          "MissingCertFile",
			cert:          missingFile,
			key:           keyFile,
			expectedError: "invalid config: unable to read cert",
		},
		{
			name:          "MissingKeyFile",
			cert:          certFile,
			key:           missingFile,
			expectedError: "invalid config: unable to read sslkey",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := Config{
				Host:        "localhost",
				User:        "postgres",
				Database:    "test",
				SSLMode:     "verify-full",
				SSLRootCert: tc.rootCert,
				SSLCert:     tc.cert,
				SSLKey:      tc.key,
			}

			config, err := c.PoolConfig()

			if tc.expectedError != "" {
				assert.Nil(t, config)
				assert.ErrorContains(t, err, tc.expectedError)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, config)
				assert.NotNil(t, config.ConnConfig)
				assert.NotNil(t, config.ConnConfig.TLSConfig)
			}
		})
	}
}

// -------------------------------------------------- Test Helpers --------------------------------------------------

// writeCertificate writes a self-signed certificate and its private key to dir as PEM files and returns their paths.
func writeCertificate(t *testing.T, dir string) (string, string) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	assert.NoError(t, err)

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}

	certBytes, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	assert.NoError(t, err)

	keyBytes, err := x509.MarshalPKCS8PrivateKey(key)
	assert.NoError(t, err)

	certFile := filepath.Join(dir, "client.crt")
	keyFile := filepath.Join(dir, "client.key")

	assert.NoError(t, os.WriteFile(
		certFile,
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certBytes}),
		0600,
	))

	assert.NoError(t, os.WriteFile(
		keyFile,
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyBytes}),
		0600,
	))

	return certFile, keyFile
}
