import { createRoot } from "react-dom/client";
import { VersionPanel, type CheckButtonProps, type CoreVersion } from "./VersionPanel";
import "./browser.css";

async function getVersion(): Promise<CoreVersion> {
  const response = await fetch("/api/version", { signal: AbortSignal.timeout(3000) });
  if (!response.ok) throw new Error("Core is unavailable");
  return response.json();
}

function CheckButton({ busy, onClick }: CheckButtonProps) {
  return <button disabled={busy} onClick={onClick}>Check core version</button>;
}

const root = document.getElementById("root");
if (!root) throw new Error("DeckMate root element is missing");
createRoot(root).render(
  <main>
    <h1>DeckMate</h1>
    <VersionPanel getVersion={getVersion} CheckButton={CheckButton} />
  </main>,
);
