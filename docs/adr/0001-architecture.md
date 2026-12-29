# ADR 0001 · Local core and Decky bridge

**Status** · Accepted for Phase 0

DeckMate uses a Go modular monolith, a small Python lifecycle bridge and a React frontend. The browser harness shares the version panel with Decky and substitutes the browser API and button for their Decky counterparts.

The core serves HTTP on a Unix domain socket. The launcher creates a private directory and the core sets the socket mode to `0600`. The bridge starts the core once per plugin load. Closing the core's stdin pipe requests shutdown and also covers termination of the parent process. The Go development launcher, built and started by `task dev`, uses the same pipe to stop the core when the browser server exits. Vite listens on IPv4 loopback and forwards the one read-only version request.

The Go service has no third-party runtime dependencies. The Linux amd64 build disables CGO. SQLite is the planned local store once DeckMate has data to persist. The Python bridge owns process startup and exposes a single typed version call through Decky.
