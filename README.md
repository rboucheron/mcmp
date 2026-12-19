# LocalDev Manager

## Start the application

Requirements: Go, Wails CLI, Bun, and the macOS development toolchain.

```sh
bun install --cwd frontend
wails dev
```

Build the macOS application:

```sh
bun install --cwd frontend
wails build -platform darwin/arm64
```
