# Contributing to Skyspear

## Run it and check it

```
make run                # play it in this terminal; ARGS="-seed 7" passes flags
make check              # formatting, vet and the tests
make check RACE=-race   # the same with the race detector (needs cgo)
make racequeue          # every test with the race detector, one per CPU at a time, as main runs them
make racecheck          # the race detector on the code that runs goroutines only, as a pull request runs it
make mancheck           # the manual page, where mandoc is installed
```

A pull request runs `make check TESTFLAGS=-short`, which makes fewer worlds where a test checks each on its own, and `make racecheck`. Every push to `main` runs `make racequeue`, shared out between two machines. CI runs on Linux only: the release workflow tries each release on a Mac before it publishes it.

`make assets` draws the pictures and makes the sounds again. A test fails if the ones in the repo are not what it makes, so run it after changing `cmd/genassets` and commit what it writes.

## Issues

All the work to come is in the issues, one issue per thing. Each says:

- **What:** what the game does today, and what is missing or wrong.
- **Why:** why it matters.
- **Scope:** a box for each thing that must be true when it is done.
- **Out of scope:** what it does not cover, naming the issue that does.

The two templates, for something to add and something wrong, start from that.

Labels:

- what kind it is: `enhancement`, `bug` or `documentation`;
- one `area:`;
- `deferred` while no milestone has it;
- then `ready` when its scope is clear, or `ruling` when it waits on a design call.

## Pull requests

- One main thing per pull request, on a branch from `main`.
- The body says `Closes #n` for the issue it finishes. Commit messages carry no such words.
- CI's `check` must pass, and the branch must be up to date with `main`.
- Pull requests are merged by rebase, so `main` stays one straight line.
- What a player would notice is tried in a real terminal before it is merged.
