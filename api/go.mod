module github.com/anto-snowin/scorsese/api

go 1.23

require (
	github.com/jackc/pgx/v5 v5.7.1
	github.com/redis/go-redis/v9 v9.7.0
)

// NOTE: run `go mod tidy` once the Go toolchain is installed to populate
// go.sum with verified checksums. Versions above are pinned starting points.
