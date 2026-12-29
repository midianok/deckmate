import { spawn } from "node:child_process";
import { existsSync } from "node:fs";
import { mkdtemp, rm } from "node:fs/promises";
import { join } from "node:path";
import { setTimeout as delay } from "node:timers/promises";
import { fileURLToPath } from "node:url";

function start(command, args, options) {
  const child = spawn(command, args, options);
  let spawnError;
  child.once("error", (error) => { spawnError = error; });
  const closed = new Promise((resolve) => {
    child.once("close", (code) => resolve({ code, spawnError }));
  });
  return { child, closed };
}

async function dev() {
  const backendDir = join(import.meta.dirname, "../backend");
  if (!existsSync(join(backendDir, "go.mod"))) {
    throw new Error("Missing backend/go.mod. Restore the DeckMate backend before running task dev.");
  }
  const viteEntry = fileURLToPath(new URL("./bin/vite.js", import.meta.resolve("vite/package.json")));
  const runtime = await mkdtemp("/tmp/deckmate-dev.");
  const binary = join(runtime, "deckmate-core");
  const socketPath = join(runtime, "core.sock");
  let build;
  let core;
  let vite;
  let stopping = false;

  function stop(signal) {
    stopping = true;
    process.exitCode = signal === "SIGINT" ? 130 : 143;
    build?.child.kill();
    vite?.child.kill();
  }
  process.on("SIGINT", stop);
  process.on("SIGTERM", stop);

  try {
    build = start("go", ["build", "-o", binary, "./cmd/deckmate-core"], {
      cwd: backendDir,
      stdio: "inherit",
    });
    const built = await build.closed;
    build = undefined;
    if (stopping) return;
    if (built.spawnError) throw built.spawnError;
    if (built.code !== 0) throw new Error("DeckMate Core build failed.");

    core = start(binary, ["-socket", socketPath, "-supervised"], {
      stdio: ["pipe", "inherit", "inherit"],
    });
    for (let attempt = 0; attempt < 50 && !stopping; attempt++) {
      if (existsSync(socketPath) || !core.child.pid || core.child.exitCode !== null) break;
      await delay(100);
    }
    if (stopping) return;
    if (!existsSync(socketPath)) throw new Error("DeckMate Core did not start.");

    vite = start(process.execPath, [viteEntry], {
      cwd: import.meta.dirname,
      env: { ...process.env, DECKMATE_SOCKET: socketPath },
      stdio: "inherit",
    });
    const served = await vite.closed;
    if (stopping) return;
    if (served.spawnError) throw served.spawnError;
    process.exitCode = served.code ?? 1;
  } finally {
    core?.child.stdin?.destroy();
    await core?.closed;
    await rm(runtime, { recursive: true, force: true });
    process.off("SIGINT", stop);
    process.off("SIGTERM", stop);
  }
}

try {
  await dev();
} catch (error) {
  console.error(error.code === "ERR_MODULE_NOT_FOUND"
    ? "Run npm --prefix decky-plugin ci before starting task dev."
    : error.message);
  process.exitCode = 1;
}
