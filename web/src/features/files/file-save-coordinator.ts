export interface FileSaveCoordinatorOptions {
  readonly debounceMs: number;
  readonly persist: (contents: string) => Promise<boolean>;
  readonly onPendingChange: (pending: boolean) => void;
  readonly onConfirmed: (contents: string) => boolean;
  readonly onSettled?: () => void;
}

export class FileSaveCoordinator {
  private timer: ReturnType<typeof setTimeout> | null = null;
  private latestContents = "";
  private latestRevision = 0;
  private confirmedRevision = 0;
  private lastChangeAt = 0;
  private saving = false;
  private flushing = false;
  private retryFailedWrite = false;

  constructor(private readonly options: FileSaveCoordinatorOptions) {}

  change(contents: string): void {
    this.latestContents = contents;
    this.latestRevision += 1;
    this.lastChangeAt = Date.now();
    this.options.onPendingChange(true);
    this.schedule(this.options.debounceMs);
  }

  get unconfirmedContents(): string | null {
    return this.latestRevision === this.confirmedRevision ? null : this.latestContents;
  }

  flush(): void {
    this.clearTimer();
    this.flushing = true;
    this.retryFailedWrite = this.saving;
    void this.persistLatest();
  }

  discard(): void {
    this.clearTimer();
    this.confirmedRevision = this.latestRevision;
    this.options.onPendingChange(false);
  }

  private schedule(delay: number): void {
    this.clearTimer();
    this.timer = setTimeout(() => {
      this.timer = null;
      void this.persistLatest();
    }, delay);
  }

  private clearTimer(): void {
    if (this.timer === null) return;
    clearTimeout(this.timer);
    this.timer = null;
  }

  private async persistLatest(): Promise<void> {
    if (this.saving) return;
    if (this.latestRevision === this.confirmedRevision) {
      this.settle();
      return;
    }

    this.saving = true;
    const contents = this.latestContents;
    const revision = this.latestRevision;
    const succeeded = await this.options.persist(contents);
    let confirmed = false;
    if (succeeded) {
      this.confirmedRevision = Math.max(this.confirmedRevision, revision);
      confirmed = this.options.onConfirmed(contents);
    }

    this.saving = false;
    const wroteLatest = revision === this.latestRevision;
    const retry = this.retryFailedWrite && !succeeded && wroteLatest;
    if (wroteLatest) this.retryFailedWrite = false;
    if (wroteLatest && !retry) {
      if (confirmed) this.options.onPendingChange(false);
      this.settle();
      return;
    }

    const remainingDebounce = Math.max(
      0,
      this.options.debounceMs - (Date.now() - this.lastChangeAt),
    );
    if (this.flushing) void this.persistLatest();
    else this.schedule(remainingDebounce);
  }

  private settle(): void {
    this.flushing = false;
    this.retryFailedWrite = false;
    this.options.onSettled?.();
  }
}
