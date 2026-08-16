# Docker verification

The image retains the full Go toolchain for seat layout, temporary holds, confirmed claims, expiration cleanup, pricing, waitlists, audit events, and snapshots.

```bash
./build_benzhi_docker.sh ygw-go-07-01:amd64 linux/amd64
./build_benzhi_docker.sh ygw-go-07-01:arm64 linux/arm64
docker run --rm -it ygw-go-07-01:amd64
go test ./...
go build ./...
go vet ./...
go run ./cmd/seat-demo
```
