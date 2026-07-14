import { apiRequest } from "../apiClient";
import type { Comment, Conversation, Group, Post, User } from "@/types";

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
    body: JSON.stringify({ invitee_id: parseInt(userId) }),
  });
}

export async function createGroup(name: string, description: string): Promise<Group> {
  return apiRequest("/api/groups", {
    method: "POST",
    body: JSON.stringify({ title: name, description }),
  });
}

export async function getPosts(id: string): Promise<Post[]> {
  return apiRequest(`/api/groups/${id}/posts`);
}

export async function createPost(
  groupId: string,
  input: { text: string; image?: string }
): Promise<{ id: string }> {
  return apiRequest(`/api/groups/${groupId}/posts`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function toggleLike(groupId: string, postId: string): Promise<{ ok: boolean }> {
  return apiRequest(`/api/groups/${groupId}/posts/${postId}/like`, {
    method: "POST",
  });
}

export async function getComments(groupId: string, postId: string): Promise<Comment[]> {
  return apiRequest(`/api/groups/${groupId}/posts/${postId}/comments`);
}

export async function addComment(
  groupId: string,
  postId: string,
  content: string,
  image?: string
): Promise<{ id: string }> {
  return apiRequest(`/api/groups/${groupId}/posts/${postId}/comments`, {
    method: "POST",
    body: JSON.stringify({ content, image }),
  });
}

export async function getOrCreateConversation(id: string): Promise<Conversation> {
  return apiRequest(`/api/groups/${id}/conversation`);
}

export async function getMembers(id: string): Promise<(User & { role: string })[]> {
  return apiRequest(`/api/groups/${id}/members`);
}

export async function acceptInvitation(groupId: string, invitationId: string): Promise<void> {
  await apiRequest(`/api/groups/${groupId}/invitations/${invitationId}/accept`, {
    method: "POST",
  });
}

export async function declineInvitation(groupId: string, invitationId: string): Promise<void> {
  await apiRequest(`/api/groups/${groupId}/invitations/${invitationId}/decline`, {
    method: "POST",
  });
}

export async function acceptJoinRequest(groupId: string, requestId: string): Promise<void> {
  await apiRequest(`/api/groups/${groupId}/join-requests/${requestId}/accept`, {
    method: "POST",
  });
}

export async function declineJoinRequest(groupId: string, requestId: string): Promise<void> {
  await apiRequest(`/api/groups/${groupId}/join-requests/${requestId}/decline`, {
    method: "POST",
  });
}
