import { ArrowLeftIcon } from "lucide-react";
import type { FormEvent } from "react";

import { MikoLogo } from "~/components/icons/miko-logo";
import { Button } from "~/components/ui/button";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Spinner } from "~/components/ui/spinner";
import { CommandBox } from "~/features/setup/command-box";

export function AddWorkspaceScreen({
  link,
  setLink,
  signingIn,
  problem,
  submit,
  back,
}: {
  link: string;
  setLink: (link: string) => void;
  signingIn: boolean;
  problem: string;
  submit: (event: FormEvent) => void;
  back: () => void;
}) {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-col gap-8 px-4 py-16 sm:px-6">
      <header className="flex flex-col gap-2">
        <MikoLogo className="mb-2 size-10" />
        <h1 className="text-title">Connect to a workspace</h1>
        <p className="text-sm text-muted-foreground">
          Paste a pairing link from the workspace. Its owner can send you an invite, or run this on
          its server:
        </p>
        <CommandBox command="miko pair" label="Copy pair command" />
      </header>
      <form className="flex flex-col gap-3" onSubmit={submit}>
        <label className="flex min-w-0 flex-col gap-1.5">
          <span className="text-label text-muted-foreground">Pairing link</span>
          <InputGroup>
            <InputGroupInput
              autoFocus
              value={link}
              placeholder="https://…/pair#code=…"
              spellCheck={false}
              autoCapitalize="off"
              autoComplete="off"
              onChange={(event) => setLink(event.currentTarget.value)}
            />
          </InputGroup>
        </label>
        <div className="flex gap-2">
          <Button type="button" variant="outline" disabled={signingIn} onClick={back}>
            <ArrowLeftIcon />
            Back
          </Button>
          <Button type="submit" disabled={signingIn || link.trim() === ""}>
            {signingIn ? <Spinner /> : null}
            Connect
          </Button>
        </div>
        {problem ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {problem}
          </p>
        ) : null}
      </form>
    </main>
  );
}
