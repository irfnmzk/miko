import { chooseFetchStrategy } from "~/service-worker/fetch-strategy";
import {
  noticeDisplay,
  openPath,
  openPathMessage,
  type NoticeDisplay,
} from "~/service-worker/push-notice";

interface LifecycleEvent extends Event {
  waitUntil(work: Promise<unknown>): void;
}

interface WorkerFetchEvent extends Event {
  request: Request;
  respondWith(response: Promise<Response>): void;
}

interface WorkerPushEvent extends LifecycleEvent {
  data: { json(): unknown } | null;
}

interface WorkerNotificationEvent extends LifecycleEvent {
  notification: { data: unknown; close(): void };
}

interface WindowClient {
  url: string;
  focused: boolean;
  visibilityState: DocumentVisibilityState;
  focus(): Promise<WindowClient>;
  postMessage(message: unknown, transfer: Transferable[]): void;
}

interface WorkerClients {
  claim(): Promise<void>;
  matchAll(options: { type: "window"; includeUncontrolled: boolean }): Promise<WindowClient[]>;
  openWindow(url: string): Promise<WindowClient | null>;
}

interface ServiceWorkerScope {
  location: Location;
  skipWaiting(): Promise<void>;
  clients: WorkerClients;
  registration: {
    showNotification(title: string, options: NoticeDisplay["options"]): Promise<void>;
  };
  addEventListener(type: "install" | "activate", listener: (event: LifecycleEvent) => void): void;
  addEventListener(type: "fetch", listener: (event: WorkerFetchEvent) => void): void;
  addEventListener(type: "push", listener: (event: WorkerPushEvent) => void): void;
  addEventListener(
    type: "notificationclick",
    listener: (event: WorkerNotificationEvent) => void,
  ): void;
}

function isServiceWorkerScope(scope: unknown): scope is ServiceWorkerScope {
  return typeof scope === "object" && scope !== null && "skipWaiting" in scope;
}

function serviceWorkerScope(): ServiceWorkerScope {
  const scope: unknown = self;
  if (!isServiceWorkerScope(scope)) throw new Error("sw.js runs only as a service worker.");
  return scope;
}

const worker = serviceWorkerScope();
const assetsCache = "miko-assets";
const pageCache = "miko-page";
const pageKey = "/";

async function cacheFirst(request: Request): Promise<Response> {
  const cache = await caches.open(assetsCache);
  const cached = await cache.match(request);
  if (cached) return cached;
  const response = await fetch(request);
  if (response.ok) await cache.put(request, response.clone());
  return response;
}

async function networkFirstPage(request: Request): Promise<Response> {
  const cache = await caches.open(pageCache);
  try {
    const response = await fetch(request);
    if (response.ok) await cache.put(pageKey, response.clone());
    return response;
  } catch (error) {
    const cached = await cache.match(pageKey);
    if (cached) return cached;
    throw error;
  }
}

worker.addEventListener("install", (event) => {
  event.waitUntil(worker.skipWaiting());
});

worker.addEventListener("activate", (event) => {
  event.waitUntil(worker.clients.claim());
});

worker.addEventListener("fetch", (event) => {
  const request = event.request;
  const strategy = chooseFetchStrategy({
    method: request.method,
    mode: request.mode,
    url: new URL(request.url),
    origin: worker.location.origin,
  });
  if (strategy === "cache-first") event.respondWith(cacheFirst(request));
  if (strategy === "network-first-page") event.respondWith(networkFirstPage(request));
});

function readPushData(event: WorkerPushEvent): unknown {
  try {
    return event.data?.json() ?? null;
  } catch {
    return null;
  }
}

function bestWindow(windows: WindowClient[]): WindowClient | undefined {
  return (
    windows.find((open) => open.focused) ??
    windows.find((open) => open.visibilityState === "visible") ??
    windows[0]
  );
}

async function openChat(path: string): Promise<void> {
  const windows = await worker.clients.matchAll({ type: "window", includeUncontrolled: true });
  const open = bestWindow(windows);
  if (!open) {
    await worker.clients.openWindow(path);
    return;
  }
  try {
    const focused = await open.focus();
    focused.postMessage(openPathMessage(path), []);
  } catch {
    await worker.clients.openWindow(path);
  }
}

worker.addEventListener("push", (event) => {
  const display = noticeDisplay(readPushData(event));
  event.waitUntil(worker.registration.showNotification(display.title, display.options));
});

worker.addEventListener("notificationclick", (event) => {
  event.notification.close();
  const data = event.notification.data;
  const url = typeof data === "object" && data !== null && "url" in data ? data.url : "/";
  event.waitUntil(openChat(openPath(url)));
});
