# DeckMate

DeckMate is a local-first, open-source Steam Deck companion for Decky Loader. The Phase 0 demo displays the version returned by the Go core when you press **Check core version**.

## Run locally

Use Go 1.26+, [Task](https://taskfile.dev/), and Node.js 22.12+ from the 22 line or Node.js 24+. Run the commands from the repository root. No Steam installation is required for the browser harness.

```sh
npm --prefix decky-plugin ci
task dev
```

Open [http://127.0.0.1:5173](http://127.0.0.1:5173) and press **Check core version**. The expected result is `Hello from deckmate-core v0.1.0!`. Press Ctrl+C in the terminal to stop both local processes. Vite reloads frontend changes during development. Rerun `task dev` after Go changes.

`task dev` builds the host binaries in `build/local/`. The `deckmate-dev` launcher starts the core and Vite and streams their output to the terminal.

## Check and build

Run the checks and build from the repository root. The bridge integration test in `task test` uses Python 3.9+ to run Decky's Python entry point.

```sh
task lint
task test
task package
```

`task build:backend` creates the Linux amd64 binary in `build/linux-amd64/`. `task build:frontend` uses npm scripts to build the Decky bundle and browser assets. The browser demo calls the API through the development server. `task package` creates `build/deckmate-plugin.zip` for manual Decky validation.

The packager places [the Python bridge](decky-main/main.py) at `deckmate-plugin/main.py` inside the ZIP. See [platform validation](docs/platform/validation.md) for installation checks. Automated deployment, remote logs, debugging, and rollback tasks are deferred until the first hardware validation. See [the architecture decision](docs/adr/0001-architecture.md) and [the IPC contract](contracts/core-v1.md).

DeckMate uses the [BSD 3-Clause License](LICENSE).
