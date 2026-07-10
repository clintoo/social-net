import { apiRequest } from "../apiClient";
import type { EventItem } from "@/types";

export async function list(filter?: "upcoming" | "joined" | "created", groupId?: string): Promise<EventItem[]> {
  const params = new URLSearchParams();
  if (filter) params.append("filter", filter);
  if (groupId) params.append("groupId", groupId);
  const q = params.toString() ? `?${params.toString()}` : "";
  return apiRequest(`/api/events${q}`);
}

export async function createEvent(
  groupId: string,
  payload: { title: string; description: string; startsAt: string; endsAt: string; location: string; online: boolean }
): Promise<EventItem> {
  return apiRequest(`/api/groups/${groupId}/events`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function get(id: string): Promise<EventItem> {
  return apiRequest(`/api/events/${id}`);
}

export async function respondToEvent(id: string, response: "going" | "not_going"): Promise<EventItem> {
  return apiRequest(`/api/events/${id}/respond`, {
    method: "POST",
    body: JSON.stringify({ response }),
  });
}
