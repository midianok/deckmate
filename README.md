# DeckMate

DeckMate is a local-first, open-source Steam Deck companion for Decky Loader. The Phase 0 demo displays the version returned by the Go core when you press **Check core version**.

## Run locally

Use Go 1.26+, Node.js 22.12+ from the 22 line or Node.js 24+, and Bash. The frontend package pins pnpm 9.15.9. No Steam installation is required for the browser harness.

```sh
pnpm --dir decky-plugin install --frozen-lockfile
bash scripts/dev.sh
```

If pnpm is unavailable, run `npx --yes pnpm@9.15.9 --dir decky-plugin install --frozen-lockfile` for the first command.

Open [http://127.0.0.1:5173](http://127.0.0.1:5173) and press **Check core version**. The expected result is `Hello from deckmate-core v0.1.0!`. Press Ctrl+C in the terminal to stop both local processes. Vite reloads frontend changes during development. Restart the dev script after Go changes.

## Check and build

With [Task](https://taskfile.dev/), Python 3.9+, and the local prerequisites above:

```sh
task lint
task test
task package
```

`task dev` is equivalent to running the dev script. `task build:backend` creates the Linux amd64 binary in `build/linux-amd64/`. `task build:frontend` builds the Decky bundle and a browser asset build. The browser demo calls the API through the development server. `task package` creates `build/deckmate-plugin.zip` for manual Decky validation.

The archive layout and installation checks are described in [platform validation](docs/platform/validation.md). Automated deployment, remote logs, debugging, and rollback tasks are deferred until the first hardware validation. See [the architecture decision](docs/adr/0001-architecture.md) and [the IPC contract](contracts/core-v1.md).

DeckMate uses the [BSD 3-Clause License](LICENSE).
