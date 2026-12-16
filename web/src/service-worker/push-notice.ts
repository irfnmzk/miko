import { isPushNotice } from "~/api/guards";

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

const fallbackNotice = { title: "miko", body: "Something needs a look.", url: "/", tag: "miko" };

export function noticeDisplay(payload: unknown): NoticeDisplay {
  const notice = isPushNotice(payload) ? payload : fallbackNotice;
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
  if (typeof url !== "string" || !url.startsWith("/") || url.startsWith("//")) return "/";
  return url;
}
