import { callable, definePlugin } from "@decky/api";
import { ButtonItem, PanelSection, PanelSectionRow } from "@decky/ui";
import { VersionPanel, type CheckButtonProps, type CoreVersion } from "./VersionPanel";

const getVersion = callable<[], CoreVersion>("get_version");

function CheckButton({ busy, onClick }: CheckButtonProps) {
  return (
    <ButtonItem layout="below" disabled={busy} onClick={onClick}>
      Check core version
    </ButtonItem>
  );
}

export default definePlugin(() => ({
  name: "DeckMate",
  titleView: <>DeckMate</>,
  icon: <span aria-hidden="true">DM</span>,
  content: (
    <PanelSection>
      <PanelSectionRow>
        <VersionPanel getVersion={getVersion} CheckButton={CheckButton} />
      </PanelSectionRow>
    </PanelSection>
  ),
}));
