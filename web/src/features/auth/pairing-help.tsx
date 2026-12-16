import { CommandBox } from "~/features/setup/command-box";

export function PairingHelp({ desktopSetup }: { desktopSetup: boolean }) {
  return (
    <>
      <p className="text-sm text-muted-foreground">
        {desktopSetup
          ? "Run miko on this computer, or connect this app to a miko server you run elsewhere. To connect, get a pairing link by running this on the server:"
          : "This device isn't signed in. Get a pairing link from a device that is (Settings → Devices), or run this on the server:"}
      </p>
      <CommandBox command="miko pair" label="Copy pair command" />
    </>
  );
}
