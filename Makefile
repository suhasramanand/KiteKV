.PHONY: test bench race fuzz run metrics build cli web-serve

# Optional: KITEKV_CONFIG=config.sample.json (JSON defaults; env vars override file.)
test:
	go test ./...

bench:
	go test -run='^$$' -bench=. -benchmem ./...

race:
	go test -race ./...

fuzz:
	go test -fuzz=FuzzReadArrayOfBulkStrings -fuzztime=30s ./internal/protocol/

build:
	go build -o bin/kitekvd ./cmd/kitekvd

cli:
	go build -o bin/kitekvc ./cmd/kitekvc

run:
	go run ./cmd/kitekvd

metrics:
	KITEKV_METRICS_ADDR=:2112 go run ./cmd/kitekvd

web-serve:
	cd web && python3 -m http.server 8765
