type RpcResponse = {
  id: number;
  ok: boolean;
  data?: unknown;
  error?: string;
};

type Pending = {
  resolve: (value: unknown) => void;
  reject: (error: Error) => void;
  timer: number;
};

interface WebKitMessageHandler {
  postMessage(message: string): void;
}

declare global {
  interface Window {
    webkit?: {
      messageHandlers?: {
        zare?: WebKitMessageHandler;
      };
    };
    __zareResolve?: (message: RpcResponse) => void;
  }
}

const pending = new Map<number, Pending>();
let nextId = 1;
const TIMEOUT_MS = 5000;

if (typeof window !== "undefined") {
  window.__zareResolve = (message) => {
    const entry = pending.get(message.id);
    if (!entry) return;
    window.clearTimeout(entry.timer);
    pending.delete(message.id);
    if (message.ok) {
      entry.resolve(message.data);
    } else {
      entry.reject(new Error(message.error ?? "Zare backend error"));
    }
  };
}

export function bridgeAvailable(): boolean {
  return Boolean(window.webkit?.messageHandlers?.zare);
}

export function call<T>(method: string, params?: unknown): Promise<T> {
  return new Promise<T>((resolve, reject) => {
    const handler = window.webkit?.messageHandlers?.zare;
    if (!handler) {
      reject(
        new Error(
          "Zare backend is not available. Open this window with `zare gui`.",
        ),
      );
      return;
    }

    const id = nextId++;
    const timer = window.setTimeout(() => {
      pending.delete(id);
      reject(new Error(`Zare backend timed out (${method})`));
    }, TIMEOUT_MS);

    pending.set(id, {
      resolve: resolve as (value: unknown) => void,
      reject,
      timer,
    });

    try {
      handler.postMessage(JSON.stringify({ id, method, params }));
    } catch (error) {
      window.clearTimeout(timer);
      pending.delete(id);
      reject(error instanceof Error ? error : new Error(String(error)));
    }
  });
}

/** Send a one-way message (used for closing the popup). */
export function notify(method: string, params?: unknown): void {
  const handler = window.webkit?.messageHandlers?.zare;
  if (!handler) return;
  handler.postMessage(JSON.stringify({ id: 0, method, params }));
}
