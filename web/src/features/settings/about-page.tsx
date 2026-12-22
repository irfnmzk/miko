import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { UpdateRow } from "~/features/settings/update-row";
import { useAbout } from "~/features/settings/use-about";
import { useDeviceStore } from "~/state/device-store";

function AboutRow({ label, value }: { label: string; value: string }) {
  return (
    <li className="flex items-center justify-between gap-4 px-4 py-3 text-sm">
      <span className="text-foreground">{label}</span>
      <span className="font-mono text-xs text-muted-foreground">{value}</span>
    </li>
  );
}

export function AboutPage() {
  const about = useAbout();
  const update = useDeviceStore((state) => state.device?.update ?? null);
  return (
    <SettingsSection title="About">
      <SettingsGroup label="About miko">
        <AboutRow label="Version" value={about?.version ?? "…"} />
        {about?.revision ? <AboutRow label="Commit" value={about.revision.slice(0, 12)} /> : null}
        {update ? <UpdateRow update={update} /> : null}
      </SettingsGroup>
    </SettingsSection>
  );
}
