import { apiRequest } from "../apiClient";
import type { Group, Post, User } from "@/types";

export async function list(filter?: "all" | "yours" | "trending" | "new"): Promise<Group[]> {
  const f = filter ? `?filter=${filter}` : "";
  return apiRequest(`/api/groups${f}`);
}

export async function get(id: string): Promise<Group> {
  return apiRequest(`/api/groups/${id}`);
}

export async function join(id: string): Promise<Group> {
  return apiRequest(`/api/groups/${id}/join`, {
    method: "POST",
  });
}

export async function leave(id: string): Promise<Group> {
  return apiRequest(`/api/groups/${id}/leave`, {
    method: "POST",
  });
}

export async function invite(id: string, userId: string): Promise<void> {
  return apiRequest(`/api/groups/${id}/invite`, {
    method: "POST",
    body: JSON.stringify({ userId }),
  });
}

export async function createGroup(name: string, description: string): Promise<Group> {
  return apiRequest("/api/groups", {
    method: "POST",
    body: JSON.stringify({ name, description }),
  });
}

export async function getPosts(id: string): Promise<Post[]> {
  return apiRequest(`/api/groups/${id}/posts`);
}

export async function getMembers(id: string): Promise<(User & { role: string })[]> {
  return apiRequest(`/api/groups/${id}/members`);
}
