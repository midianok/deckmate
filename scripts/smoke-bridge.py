import asyncio
import importlib.util
import logging
import shutil
import sys
import tempfile
from pathlib import Path
from types import SimpleNamespace


async def check(binary):
    with tempfile.TemporaryDirectory() as plugin_dir:
        path = Path(plugin_dir) / "bin"
        path.mkdir()
        shutil.copy2(binary, path / "deckmate-core")
        sys.modules["decky"] = SimpleNamespace(
            DECKY_PLUGIN_DIR=plugin_dir, logger=logging.getLogger("decky-mock")
        )
        entry = Path(__file__).resolve().parents[1] / "decky-plugin" / "main.py"
        spec = importlib.util.spec_from_file_location("deckmate", entry)
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        plugin = module.Plugin()

        for _ in range(2):
            await plugin._main()
            core = plugin.core
            assert core is not None
            try:
                await plugin._main()
                assert plugin.core is core, "duplicate core process"
                for attempt in range(50):
                    try:
                        version = await plugin.get_version()
                        break
                    except RuntimeError:
                        if attempt == 49:
                            raise
                        await asyncio.sleep(0.1)
                assert version["service"] == "deckmate-core" and version["version"]
                assert Path(plugin.socket_path).stat().st_mode & 0o777 == 0o600
            finally:
                await plugin._unload()
            assert core.returncode == 0, "core failed to shut down gracefully"
            assert not Path(plugin.socket_path).parent.exists(), "socket directory survived unload"

        print(f"Bridge lifecycle OK: {version['service']} {version['version']}")


if __name__ == "__main__":
    asyncio.run(check(Path(sys.argv[1])))
