import { apiRequest } from "../apiClient";
import type { Notification } from "@/types";

export async function list(filter?: Notification["type"] | "all" | "unread"): Promise<Notification[]> {
  const f = filter ? `?filter=${filter}` : "";
  return apiRequest(`/api/notifications${f}`);
}

export async function markAllRead(): Promise<boolean> {
  await apiRequest("/api/notifications/read-all", {
    method: "POST",
  });
  return true;
}

export async function markRead(id: string): Promise<Notification> {
  return apiRequest(`/api/notifications/${id}/read`, {
    method: "POST",
  });
}

export async function unreadCount(): Promise<number> {
  const res = await apiRequest<{ count: number }>("/api/notifications/unread");
  return res.count;
}

export async function acceptFollowRequest(followerId: string): Promise<void> {
  await apiRequest(`/api/follow-requests/${followerId}/accept`, {
    method: "POST",
  });
}

export async function declineFollowRequest(followerId: string): Promise<void> {
  await apiRequest(`/api/follow-requests/${followerId}/decline`, {
    method: "POST",
  });
}
