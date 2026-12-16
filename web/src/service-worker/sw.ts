import { chooseFetchStrategy } from "~/service-worker/fetch-strategy";

interface LifecycleEvent extends Event {
  waitUntil(work: Promise<unknown>): void;
}

interface WorkerFetchEvent extends Event {
  request: Request;
  respondWith(response: Promise<Response>): void;
}

interface ServiceWorkerScope {
  location: Location;
  skipWaiting(): Promise<void>;
  clients: { claim(): Promise<void> };
  addEventListener(type: "install" | "activate", listener: (event: LifecycleEvent) => void): void;
  addEventListener(type: "fetch", listener: (event: WorkerFetchEvent) => void): void;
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
