import type { PartnerStatusUpdatedMessage } from "../types";

const WS_BASE: string =
  (import.meta.env.VITE_WS_BASE_URL as string | undefined) ??
  "ws://localhost:8080";

export type PartnerMessageHandler = (msg: PartnerStatusUpdatedMessage) => void;

export function connectPartnerSocket(
  userId: string,
  onMessage: PartnerMessageHandler
): WebSocket {
  const url = `${WS_BASE}/ws?user_id=${encodeURIComponent(userId)}`;
  const ws = new WebSocket(url);
  ws.onmessage = (event) => {
    try {
      const data = JSON.parse(event.data);
      if (data && data.type === "partner_status_updated") {
        onMessage(data as PartnerStatusUpdatedMessage);
      }
    } catch (err) {
      console.warn("ws parse failed", err);
    }
  };
  ws.onerror = (err) => console.warn("ws error", err);
  return ws;
}
