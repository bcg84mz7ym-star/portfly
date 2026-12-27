# Observed-outcomes review: verification

- Linux x86-64, Go 1.24.4: `go mod verify`, `go test -race -count=1 ./...`, and `go vet ./...` passed.
- `python3 tests/live_smoke.py` passed in Bash/tmux with plain ASCII styling. `PORTFLY_CAPTURE_DIR=captures python3 tests/live_smoke.py` passed with default styling and supplied the terminal captures. Both runs exercised repeated Enter, hidden confirmation, two owned loopback ports (one zero-payload connection each), resize/reset, and terminal restoration.
- Only owned loopback sockets and simulated DNS/dial outcomes were used. No public or client targets were contacted.
- Linux amd64 executable built and run. Windows amd64 executable and tests cross-compiled; native Windows runtime was not tested.
- The former `e` shortcut does not change confirmation; the results display observed outcomes only. Port selection, connectivity, cancellation, and the full-visible-confirmation check are retained. Independent QA and publication approval are separate.
