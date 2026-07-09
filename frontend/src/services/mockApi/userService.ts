import { apiRequest } from "../apiClient";
import type { FollowState, User } from "@/types";

export const userCache = new Map<string, User>();

export async function getUser(id: string, force = false): Promise<User> {
  if (!force && userCache.has(id)) {
    return userCache.get(id)!;
  }
  const u = await apiRequest<User>(`/api/users/${id}`);
  userCache.set(u.id, u);
  return u;
}

export async function listUsers(query?: string): Promise<User[]> {
  const q = query ? `?q=${encodeURIComponent(query)}` : "";
  const users = await apiRequest<User[]>(`/api/search${q}`);
  for (const u of users) {
    userCache.set(u.id, u);
  }
  return users;
}

// Prefetch all users to warm up cache
if (typeof window !== "undefined") {
  listUsers().catch((err) => console.error("Failed to prefetch users", err));
}

export async function suggested(limit = 5): Promise<User[]> {
  const users = await apiRequest<User[]>(`/api/users/0/suggested?limit=${limit}`);
  for (const u of users) {
    userCache.set(u.id, u);
  }
  return users;
}

export async function getFollowState(id: string): Promise<FollowState> {
  const res = await apiRequest<{ state: FollowState }>(`/api/users/${id}/follow-state`);
  console.log(res)
  return res.state;
}

export async function follow(id: string): Promise<FollowState> {
  const res = await apiRequest<{ state: FollowState }>(`/api/users/${id}/follow`, {
    method: "POST",
  });
  return res.state;
}

export async function unfollow(id: string): Promise<FollowState> {
  const res = await apiRequest<{ state: FollowState }>(`/api/users/${id}/follow`, {
    method: "DELETE",
  });
  return res.state;
}

export async function cancelRequest(id: string): Promise<FollowState> {
  const res = await apiRequest<{ state: FollowState }>(`/api/users/${id}/follow`, {
    method: "DELETE",
  });
  return res.state;
}

export async function listFollowers(id: string): Promise<User[]> {
  const users = await apiRequest<User[]>(`/api/users/${id}/followers`);
  for (const u of users) {
    userCache.set(u.id, u);
  }
  return users;
}

export async function listFollowing(id: string): Promise<User[]> {
  const users = await apiRequest<User[]>(`/api/users/${id}/following`);
  for (const u of users) {
    userCache.set(u.id, u);
  }
  return users;
}

export async function updateProfile(formData: FormData) {
  for (const [key, value] of formData.entries()) {
    console.log(key, value);
  }

  const res = await fetch("http://localhost:8080/api/users/me", {
    method: "PATCH",
    body: formData,
    credentials: "include",
  });

  console.log(await res.clone().text());

  if (!res.ok) {
    throw new Error("Failed to update profile");
  }

  const updated = await res.json();

  // Clear the stale cache entry so the next getUser() fetches fresh data
  if (updated.id != null) {
    userCache.delete(String(updated.id));
  }

  return updated;
}


export async function toggleProfilePrivacy(isPrivate: boolean): Promise<{ ok: boolean }> {
  return apiRequest("/api/users/me/privacy", {
    method: "PATCH",
    body: JSON.stringify({ isPrivate }),
  });
}
