# agent-sandbox-go

Permanent dev sandbox for the [hire-an-ai-dev](https://github.com/tbalaz) agent-loop (Tier 2 productization milestone).

**Purpose:** the only GitHub repo the CT410 agent-loop is permitted to mutate. Used to exercise the GitHub adapter end-to-end (issue → PR open → human review). No deploy step.

**Status:** active, dev-only. Do not use this repo for anything other than agent-loop demos.

## Build

```
go build ./...
```

## Test

```
go test -v -race ./...
```

## Run

```
go run ./cmd/sandbox
go run ./cmd/sandbox Tomislav
```

## Usage

```
$ go run ./cmd/sandbox
hello, world

$ go run ./cmd/sandbox Tomislav
hello, Tomislav
```

## Agent loop labels

Issues with the label `agent:ready` are picked up by the agent. State machine:

- `agent:ready` → `agent:working` → `agent:done` (PR opened, human reviews)
- Failure paths: `agent:failed-trust-check`, `agent:merge-conflict`, `agent:blocked`, `agent:budget-exhausted`, `agent:needs-human`

## License

MIT.
