import { useEffect, useState } from "react";

import {
  describeError,
  getPushKey,
  removePushSubscription,
  savePushSubscription,
  sendTestPush,
} from "~/api/client";
import { type PushSupport, pushSupport } from "~/features/notifications/push-support";
import {
  currentSubscription,
  subscribeThisDevice,
  toSaved,
} from "~/features/notifications/push-subscription";
import { readPushFacts } from "~/features/notifications/read-push-facts";

async function saveSubscription(subscription: PushSubscription): Promise<void> {
  const saved = toSaved(subscription);
  if (!saved) throw new Error("This browser gave an incomplete push subscription.");
  await savePushSubscription(saved);
}

async function readSubscribed(support: PushSupport): Promise<boolean> {
  if (support !== "ready") return false;
  const subscription = await currentSubscription();
  if (!subscription) return false;
  await saveSubscription(subscription);
  return true;
}

export function usePushNotifications() {
  const [support, setSupport] = useState<PushSupport>(() => pushSupport(readPushFacts()));
  const [subscribed, setSubscribed] = useState<boolean | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    let current = true;
    readSubscribed(support)
      .then((found) => {
        if (current) setSubscribed(found);
      })
      .catch((failure: unknown) => {
        if (current)
          setError(describeError(failure, "Could not read this device's notifications."));
      });
    return () => {
      current = false;
    };
  }, [support]);

  async function run(work: () => Promise<void>, failed: string) {
    setBusy(true);
    setError("");
    setMessage("");
    try {
      await work();
    } catch (failure) {
      setError(describeError(failure, failed));
    }
    setBusy(false);
  }

  async function turnOn() {
    await run(async () => {
      const permission = await Notification.requestPermission();
      if (permission !== "granted") {
        setSupport(pushSupport(readPushFacts()));
        return;
      }
      const key = await getPushKey();
      await saveSubscription(await subscribeThisDevice(key.publicKey));
      setSubscribed(true);
    }, "Could not turn on notifications.");
  }

  async function turnOff() {
    await run(async () => {
      const subscription = await currentSubscription();
      if (subscription) {
        await removePushSubscription(subscription.endpoint);
        await subscription.unsubscribe();
      }
      setSubscribed(false);
    }, "Could not turn off notifications.");
  }

  async function sendTest() {
    await run(async () => {
      await sendTestPush();
      setMessage("Sent. It should show up in a few seconds.");
    }, "Could not send a test notification.");
  }

  return { support, subscribed, busy, error, message, turnOn, turnOff, sendTest };
}
