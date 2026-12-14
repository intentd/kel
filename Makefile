# KEL is a library: two modules, the root and cel/ (which replaces the root
# with ../). Every target covers both, as CI does.
#
# KEL isn't in the parent go.work, so the go tool runs without it.
export GOWORK := off

.PHONY: test vet fmt generate vuln check

test:
	go test ./...
	go -C cel test ./...

vet:
	go vet ./...
	go -C cel vet ./...

fmt:
	gofmt -w .

# kel_generated.go: the registry, from the doc comments (hack/generate).
generate:
	go generate ./...

# Known vulnerabilities, as Inrun, jig, tools and once check them: each
# module, one pinned govulncheck.
vuln:
	go run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./...
	go -C cel run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./...

# What CI's test job checks: formatting, vet, tests, and a registry that
# matches the doc comments. The registry is compared with the file as it is,
# committed or not, and put back either way.
check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: files above need formatting"; exit 1; }
	$(MAKE) vet test
	@cp kel_generated.go kel_generated.go.check
	@$(MAKE) --no-print-directory generate >/dev/null
	@if cmp -s kel_generated.go kel_generated.go.check; then \
		mv kel_generated.go.check kel_generated.go; \
	else \
		mv kel_generated.go.check kel_generated.go; \
		echo "kel_generated.go is out of date: run make generate"; exit 1; \
	fi
