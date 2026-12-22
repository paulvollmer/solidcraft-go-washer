.PHONY: build-internal-gen
build-internal-gen:
	@ cd internal/gen && go build

.PHONY: gen
gen: build-internal-gen
	@ ./internal/gen/gen

.PHONY: test
test:
	@ go test -count=1 ./...

.PHONY: clear
clear:
	@ rm -f internal/gen/gen
	@ find din125 iso7090 iso7093 -name '*.go' -delete
