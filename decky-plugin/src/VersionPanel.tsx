import { useState, type ComponentType } from "react";

export type CoreVersion = { service: string; version: string };
export type CheckButtonProps = { busy: boolean; onClick: () => void };

type CheckState =
  | { status: "idle" | "loading" | "error" }
  | { status: "ready"; version: CoreVersion };

export function VersionPanel({
  getVersion,
  CheckButton,
}: {
  getVersion: () => Promise<CoreVersion>;
  CheckButton: ComponentType<CheckButtonProps>;
}) {
  const [check, setCheck] = useState<CheckState>({ status: "idle" });

  async function checkVersion() {
    setCheck({ status: "loading" });
    try {
      setCheck({ status: "ready", version: await getVersion() });
    } catch {
      setCheck({ status: "error" });
    }
  }

  return (
    <>
      <CheckButton busy={check.status === "loading"} onClick={checkVersion} />
      <p role="status">
        {check.status === "ready" && `Hello from ${check.version.service} v${check.version.version}!`}
        {check.status === "loading" && "Checking the service…"}
        {check.status === "error" && "DeckMate Core is unavailable. Try again."}
      </p>
    </>
  );
}
