[![Go Doc][godoc-image]][godoc-url]

# pg

`pg` provides shared helpers for working with **PostgreSQL** through [pgx](https://github.com/jackc/pgx).
It includes *shared errors*, and *pagination options*, *connection pool configuration*, etc.

## Quick Start

```go
package main

import (
  "context"
  "log"
  "time"

  "github.com/jackc/pgx/v5/pgxpool"
  "github.com/neatplatform/mint/database/pg"
)

func main() {
  ctx := context.Background()

  c := pg.Config{
    Host:           "localhost",
    User:           "postgres",
    Password:       "secret",
    Database:       "app",
    SSLMode:        "disable",
    ConnectTimeout: 5 * time.Second,
  }

  pc, err := c.PoolConfig()
  if err != nil {
    log.Fatal(err)
  }

  pool, err := pgxpool.NewWithConfig(ctx, pc)
  if err != nil {
    log.Fatal(err)
  }
  defer pool.Close()

  var version string
  if err := pool.QueryRow(ctx, "SELECT version()").Scan(&version); err != nil {
    log.Fatal(err)
  }

  log.Printf("Connected to %s", version)
}
```


[godoc-url]: https://pkg.go.dev/github.com/neatplatform/mint/database/pg
[godoc-image]: https://pkg.go.dev/badge/github.com/neatplatform/mint/database/pg
