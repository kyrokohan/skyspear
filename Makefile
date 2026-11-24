.PHONY: run vet check racecheck racequeue mancheck page media assets bench

# The race detector is off unless asked for, with `make check RACE=-race`: with it the
# game's tests take minutes, more than the release's build job, which runs `make check`,
# allows. CI asks for it on Linux. It needs cgo. A package gets 20 minutes, not go test's
# 10, before it is taken for hung.
RACE ?=

# RUN and SKIP narrow the tests to those whose names match, or do not: CI shares the
# slow run of the race detector out between two machines with them. Empty, all run.
RUN ?=
SKIP ?=

run:
	go run . $(ARGS)

# -short, as a pull request runs it, makes fewer worlds in the tests that check each on its own.
TESTFLAGS ?=

vet:
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed:"; gofmt -l .; exit 1)
	go vet ./...

check: vet
	go test -timeout 20m $(RACE) $(TESTFLAGS) -run '$(RUN)' -skip '$(SKIP)' ./...

# The race detector finds a race only where goroutines run: the sound's mixer, and the tests
# that run a whole game through glonk's engine, which reads its input on a goroutine, and which
# have Headless in their names. A pull request runs the other tests without it and these with
# it; main runs every test with it, through racequeue. Code that starts goroutines joins this
# list, and a test that runs the engine says Headless in its name.
racecheck:
	go test -race $(TESTFLAGS) ./internal/sound
	go test -race $(TESTFLAGS) -run Headless ./internal/game

# The tests under the race detector, each in a process of its own and as many at once as there
# are CPUs, which go test alone runs one after another: what CI runs on main, a half on each of
# two machines by SHARD=1/2 and SHARD=2/2. scripts/racetest.sh says how.
SHARD ?=
racequeue:
	RUN='$(RUN)' SKIP='$(SKIP)' SHARD='$(SHARD)' sh scripts/racetest.sh

# Fails on any warning or error from mandoc. Where mandoc is missing it says so and passes:
# it is not part of check, which the release workflow runs before it installs mandoc. CI
# installs it, so there the page is always checked.
mancheck:
	@if command -v mandoc >/dev/null; then mandoc -T lint -W warning man/skyspear.6; \
	else echo "mandoc is not installed: the manual page was not checked"; fi

# The version the page build says it is: a release sets the tag.
VERSION ?= dev

# The game for a web page, built as the studio's release workflow builds it: gzipped,
# beside the wasm_exec.js of the Go that built it, which the page needs to start it.
# Fails over 20 MB gzipped, the studio's limit. The page itself, with glonk.js and
# xterm.js, is the site's.
page:
	mkdir -p dist
	GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o dist/skyspear.wasm .
	gzip -n -9 -f dist/skyspear.wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/
	@size=$$(wc -c <dist/skyspear.wasm.gz | tr -d ' '); echo "skyspear.wasm.gz is $$size bytes"; \
		test $$size -le 20000000 || { echo "over 20 MB gzipped"; exit 1; }

# The recording the game's page on the site shows: a GIF of a few seconds and a still PNG,
# made by playing the game with no terminal. The same bytes every run.
MEDIA ?= dist/media
media:
	go run ./cmd/media -out $(MEDIA)

# Makes the pictures and the sounds again. The output is the same bytes every run.
assets:
	go run ./cmd/genassets

bench:
	go test -run '^$$' -bench . -benchmem ./internal/render ./internal/game
