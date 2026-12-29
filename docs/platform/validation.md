# Platform validation

## Upstream references

- [Official Decky template at `b75c4e9`](https://github.com/SteamDeckHomebrew/decky-plugin-template/tree/b75c4e98065dd05e8edf29b38c5b8766bdf1687d) supplies the manifest format, Rollup preset and frontend examples.
- [Decky Loader source at `ab065b7`](https://github.com/SteamDeckHomebrew/decky-loader/blob/ab065b7c5da7dd52135a9ec718e60e9df022941b/backend/decky_loader/plugin/sandboxed_plugin.py) supplies the verified source references for `api_version: 1`, `DECKY_PLUGIN_DIR`, `_main`, `_unload`, and the default host user. The plugin uses `callable<[], CoreVersion>("get_version")` and requests no privileged flags.

## Workstation checks

Run `task lint`, `task test`, and `task package`. The Go integration test uses Python to load the Decky bridge with a local stub. It verifies the real Go process, `get_version()`, shutdown, and socket cleanup over two load cycles. Run the browser demo from the [README](../../README.md) to check the shared version panel with the local core.

The Phase 0 smoke checks ran on macOS ARM64 with Go 1.27.5, Python 3.14 and Node.js 25.9. Chrome at 1280×800 displayed the version after keyboard activation, showed an unavailable status on a simulated HTTP error, and recovered on retry. The bridge completed both load cycles. The Linux amd64 executable was verified as a statically linked ELF and the local ZIP passed its integrity check.

## Steam Deck · pending

Record the SteamOS version, Steam client build, Decky version, plugin build, and desktop user before testing. Use Decky's supported manual install procedure for the version under test. Package locally with `task package` and retain the prior build if replacing one.

| Check | Expected result | Observed |
| --- | --- | --- |
| Install and open the Quick Access panel | DeckMate appears and its version button is reachable with the controller | Pending |
| Press **Check core version** | The panel shows the Go version, and the core runs under the desktop user | Pending |
| Unload and reload the plugin | The previous core and socket disappear, then one new core answers | Pending |
| Restart Decky and exercise sleep/resume | The plugin responds after recovery and leaves no orphan core | Pending |
| Replace and restore a build | Both builds load when installed and report their versions | Pending |
