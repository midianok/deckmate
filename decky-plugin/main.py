import asyncio
import http.client
import json
import socket
import subprocess
import tempfile
from pathlib import Path

import decky


class UnixHTTPConnection(http.client.HTTPConnection):
    def __init__(self, path):
        super().__init__("localhost", timeout=2)
        self.path = path

    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.settimeout(self.timeout)
        self.sock.connect(self.path)


def read_version(socket_path):
    connection = UnixHTTPConnection(socket_path)
    try:
        connection.request("GET", "/version")
        with connection.getresponse() as response:
            if response.status != 200:
                raise RuntimeError("DeckMate Core returned an error")
            return json.load(response)
    finally:
        connection.close()


class Plugin:
    def __init__(self):
        self.runtime = None
        self.core = None

    async def _main(self):
        if self.core is not None:
            return
        binary = Path(decky.DECKY_PLUGIN_DIR) / "bin" / "deckmate-core"
        self.runtime = tempfile.TemporaryDirectory(prefix="deckmate-", dir="/tmp")
        self.socket_path = str(Path(self.runtime.name) / "core.sock")
        try:
            self.core = subprocess.Popen(
                [binary, "-socket", self.socket_path, "-supervised"],
                stdin=subprocess.PIPE,
            )
        except OSError:
            self.runtime.cleanup()
            self.runtime = None
            decky.logger.exception("Unable to start DeckMate Core")

    async def get_version(self):
        if self.core is None or self.core.poll() is not None:
            raise RuntimeError("DeckMate Core is unavailable")
        try:
            return await asyncio.to_thread(read_version, self.socket_path)
        except (OSError, http.client.HTTPException, ValueError):
            raise RuntimeError("DeckMate Core is unavailable") from None

    async def _unload(self):
        if self.core is None:
            return
        await asyncio.to_thread(self._stop_core, self.core)
        self.core = None
        self.runtime.cleanup()
        self.runtime = None

    @staticmethod
    def _stop_core(core):
        core.stdin.close()
        try:
            core.wait(timeout=3)
        except subprocess.TimeoutExpired:
            core.kill()
            core.wait()
