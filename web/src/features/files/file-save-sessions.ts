import { FileSaveCoordinator } from "~/features/files/file-save-coordinator";

export interface FileSaveTarget {
  readonly sessionId: string;
  readonly path: string;
}

export type FilePendingListener = (path: string, pending: boolean) => void;

export interface FileSaveSessionDeps {
  readonly debounceMs: number;
  readonly persist: (target: FileSaveTarget, contents: string) => Promise<boolean>;
  readonly confirm: (target: FileSaveTarget, contents: string) => boolean;
  readonly readUnsaved: (target: FileSaveTarget) => string | null;
}

interface FileSaveSession {
  readonly coordinator: FileSaveCoordinator;
  readonly listeners: Map<FilePendingListener, number>;
  leases: number;
  flushingOnRelease: boolean;
}

function fileSaveKey({ sessionId, path }: FileSaveTarget): string {
  return `${sessionId}\u0000${path}`;
}

export function createFileSaveSessions(deps: FileSaveSessionDeps) {
  const sessions = new Map<string, FileSaveSession>();

  const recover = (target: FileSaveTarget, coordinator: FileSaveCoordinator) => {
    const unsaved = deps.readUnsaved(target);
    if (unsaved !== null) coordinator.change(unsaved);
  };

  const create = (key: string, target: FileSaveTarget): FileSaveSession => {
    const listeners = new Map<FilePendingListener, number>();
    const coordinator = new FileSaveCoordinator({
      debounceMs: deps.debounceMs,
      onPendingChange: (pending) => {
        for (const listener of listeners.keys()) listener(target.path, pending);
      },
      persist: (contents) => deps.persist(target, contents),
      onConfirmed: (contents) => deps.confirm(target, contents),
      onSettled: () => {
        if (!session.flushingOnRelease) return;
        session.flushingOnRelease = false;
        if (session.leases === 0) {
          if (sessions.get(key) === session) sessions.delete(key);
        } else if (coordinator.unconfirmedContents !== null) {
          recover(target, coordinator);
        }
      },
    });
    const session: FileSaveSession = {
      coordinator,
      listeners,
      leases: 0,
      flushingOnRelease: false,
    };
    return session;
  };

  const acquire = (target: FileSaveTarget, onPendingChange: FilePendingListener): (() => void) => {
    const key = fileSaveKey(target);
    const existing = sessions.get(key);
    const session = existing ?? create(key, target);
    sessions.set(key, session);
    session.leases += 1;
    session.listeners.set(onPendingChange, (session.listeners.get(onPendingChange) ?? 0) + 1);
    if (!existing) recover(target, session.coordinator);
    else if (session.coordinator.unconfirmedContents !== null) onPendingChange(target.path, true);

    let released = false;
    return () => {
      if (released) return;
      released = true;
      session.leases -= 1;
      if (session.leases > 0) {
        const count = (session.listeners.get(onPendingChange) ?? 1) - 1;
        if (count > 0) session.listeners.set(onPendingChange, count);
        else session.listeners.delete(onPendingChange);
        return;
      }
      session.flushingOnRelease = true;
      session.coordinator.flush();
    };
  };

  const heldSession = (target: FileSaveTarget) => {
    const session = sessions.get(fileSaveKey(target));
    return session !== undefined && session.leases > 0 ? session : undefined;
  };

  return {
    acquire,
    change(target: FileSaveTarget, contents: string): void {
      heldSession(target)?.coordinator.change(contents);
    },
    flush(target: FileSaveTarget): void {
      heldSession(target)?.coordinator.flush();
    },
    discard(target: FileSaveTarget): void {
      heldSession(target)?.coordinator.discard();
    },
  };
}
