# Portfly

Portfly is a keyboard-first terminal tool for checking TCP connectivity on a single authorized host.

Extract the ZIP and open its `portfly` folder in an interactive terminal. Linux x86-64: `./bin/portfly` (use `chmod +x bin/portfly` if necessary). Windows x86-64 PowerShell: `.\bin\portfly.exe`. The packaged Linux binary passed independent QA. Native Windows testing of the packaged build was reported by the project owner. If you downloaded only source, build the executable using the commands below.

1. Enter one IP or hostname you are authorized to check. Tab to Mode and press Space or an arrow to choose:
   - **Standard:** `22,80,443,3389,8080,8443`.
   - **Custom:** Enter an explicit comma-separated list (e.g. `10443,18080`). No ranges or empty entries.
   - **Both:** The preset followed by your custom ports, with duplicates removed.
2. Press Enter. If a hostname has multiple addresses, select one. The confirmation shows the selected IP and exact port list.
3. Press `c` with the full selection visible to connect. If the preview does not fit, resize or go back and shorten the list. There is one sequential TCP attempt per distinct port, with no retry, fallback, or application payload.
4. Scroll results with j/k. Esc cancels and retains completed outcomes; an unchecked port has no completed result, even if an interrupted attempt had already started. A timeout or refusal is not proof of blocking. `n` starts over; Ctrl+C quits. Nothing is saved. Set `NO_COLOR=1` for plain styling and `PORTFLY_ASCII=1` for ASCII labels.

## Review materials

`captures/` contains actual Linux terminal captures from an owned loopback run. `TEST-RESULTS.md` lists executed checks. Third-party license notices are in `third-party/`; Portfly itself is distributed under the [MIT License](LICENSE).

## Build and test

With Go 1.26.12, pinned dependencies, and Bash:

```sh
go mod verify
go test -race -count=1 ./...
go vet ./...
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/portfly .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/portfly.exe .
python3 tests/live_smoke.py
```

The Go tests use owned IPv4/IPv6 loopback sockets and simulated DNS/dial outcomes. The Linux smoke test needs Bash, tmux, and Python 3; it tests two owned loopback ports. No public or client endpoints were contacted.
