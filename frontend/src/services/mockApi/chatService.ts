import { apiRequest } from "../apiClient";
import { wsManager } from "../websocket";
import { userCache } from "./userService";
import type { Conversation, Message, User } from "@/types";

type Listener = (msg: Message) => void;

export async function listConversations(): Promise<Conversation[]> {
  return apiRequest("/api/conversations");
}

export async function getConversation(id: string): Promise<Conversation> {
  return apiRequest(`/api/conversations/${id}`);
}

export async function getMessages(conversationId: string): Promise<Message[]> {
  return apiRequest(`/api/conversations/${conversationId}/messages`);
}

export async function sendMessage(conversationId: string, text: string): Promise<Message> {
  return apiRequest(`/api/conversations/${conversationId}/messages`, {
    method: "POST",
    body: JSON.stringify({ text }),
  });
}

export async function startConversation(kind: "dm" | "group", participantIds: string[], title?: string): Promise<Conversation> {
  const participantIDs = participantIds.map((id) => parseInt(id));
  return apiRequest("/api/conversations", {
    method: "POST",
    body: JSON.stringify({ kind, participantIds: participantIDs, title }),
  });
}

// Subscribe to incoming messages via reconnecting WebSocket
export function subscribe(conversationId: string, fn: Listener) {
  return wsManager.subscribe((payload) => {
    if (payload.type === "message" && payload.data.conversationId === conversationId) {
      fn(payload.data);
    }
  });
}

export function getParticipants(c: Conversation): User[] {
  return c.participantIds.map((id) => {
    const idStr = String(id);
    const cached = userCache.get(idStr);
    if (cached) return cached;
    
    // Return a temporary user object to prevent UI crashes if cache is warming
    return {
      id: idStr,
      name: "Fakebook User",
      handle: "user_" + idStr.slice(0, 4),
      avatar: "https://api.dicebear.com/7.x/avataaars/svg?seed=" + idStr,
      isPrivate: false,
      followers: 0,
      following: 0,
      joinedAt: new Date().toISOString(),
    } as User;
  });
}
