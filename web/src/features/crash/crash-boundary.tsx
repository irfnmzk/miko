import { Component, type ErrorInfo, type ReactNode } from "react";

import { CrashScreen } from "~/features/crash/crash-screen";
import { rememberError } from "~/features/crash/recent-errors-store";

interface CrashBoundaryState {
  error: unknown;
  failed: boolean;
}

export class CrashBoundary extends Component<{ children: ReactNode }, CrashBoundaryState> {
  override state: CrashBoundaryState = { error: null, failed: false };

  static getDerivedStateFromError(error: unknown): CrashBoundaryState {
    return { error, failed: true };
  }

  override componentDidCatch(_error: unknown, info: ErrorInfo) {
    if (info.componentStack) rememberError(`Component stack:${info.componentStack}`);
  }

  override render() {
    if (this.state.failed) return <CrashScreen error={this.state.error} />;
    return this.props.children;
  }
}
