export interface NoticeDisplay {
  title: string;
  options: {
    body: string;
    tag: string;
    icon: string;
    badge: string;
    data: { url: string };
  };
}

interface Notice {
  title: string;
  body: string;
  url: string;
  tag: string;
}

const fallbackNotice: Notice = {
  title: "miko",
  body: "Something needs a look.",
  url: "/",
  tag: "miko",
};

function textOf(payload: object, name: string): string | null {
  const value: unknown = Reflect.get(payload, name);
  return typeof value === "string" ? value : null;
}

function readNotice(payload: unknown): Notice | null {
  if (typeof payload !== "object" || payload === null) return null;
  const title = textOf(payload, "title");
  const body = textOf(payload, "body");
  const url = textOf(payload, "url");
  const tag = textOf(payload, "tag");
  if (title === null || body === null || url === null || tag === null) return null;
  return { title, body, url, tag };
}

export function noticeDisplay(payload: unknown): NoticeDisplay {
  const notice = readNotice(payload) ?? fallbackNotice;
  return {
    title: notice.title,
    options: {
      body: notice.body,
      tag: notice.tag,
      icon: "/icon-192.png",
      badge: "/icon-192.png",
      data: { url: openPath(notice.url) },
    },
  };
}

export function openPath(url: unknown): string {
  if (
    typeof url !== "string" ||
    !url.startsWith("/") ||
    url.startsWith("//") ||
    url.includes("\\")
  ) {
    return "/";
  }
  return url;
}

export function openPathMessage(path: string): { type: string; path: string } {
  return { type: "miko:open-path", path };
}
