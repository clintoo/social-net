import type { Message, Notification } from "@/types";

type WsCallback = (payload: any) => void;

class WebSocketManager {
  private socket: WebSocket | null = null;
  private listeners = new Set<WsCallback>();
  private reconnectTimeout: any = null;

  connect() {
    if (this.socket && (this.socket.readyState === WebSocket.OPEN || this.socket.readyState === WebSocket.CONNECTING)) {
      return;
    }

    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    const host = window.location.host;
    const wsUrl = `${proto}//${host}/api/ws`;

    this.socket = new WebSocket(wsUrl);

    this.socket.onmessage = (event) => {
      try {
        const payload = JSON.parse(event.data);
        this.listeners.forEach((fn) => fn(payload));
      } catch (err) {
        console.error("WS Parse error", err);
      }
    };

    this.socket.onclose = () => {
      this.socket = null;
      // Reconnect after 3s
      clearTimeout(this.reconnectTimeout);
      this.reconnectTimeout = setTimeout(() => this.connect(), 3000);
    };

    this.socket.onerror = () => {
      this.socket?.close();
    };
  }

  disconnect() {
    clearTimeout(this.reconnectTimeout);
    if (this.socket) {
      this.socket.onclose = null;
      this.socket.close();
      this.socket = null;
    }
  }

  subscribe(fn: WsCallback) {
    this.listeners.add(fn);
    this.connect(); // ensure connected
    return () => {
      this.listeners.delete(fn);
      if (this.listeners.size === 0) {
        this.disconnect();
      }
    };
  }
}

export const wsManager = new WebSocketManager();
