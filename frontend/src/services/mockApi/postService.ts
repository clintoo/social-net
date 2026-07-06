import { apiRequest } from "../apiClient";
import type { Comment, Post, User } from "@/types";

export async function feed(sort: "latest" | "top" = "latest"): Promise<Post[]> {
  return apiRequest(`/api/posts/feed?sort=${sort}`);
}

export async function userPosts(userId: string): Promise<Post[]> {
  return apiRequest(`/api/posts/user/${userId}`);
}

export async function getPost(id: string): Promise<Post> {
  return apiRequest(`/api/posts/${id}`);
}

export async function createPost(input: { text: string; image?: string; privacy?: Post["privacy"]; groupId?: string; allowedFollowers?: string[] }): Promise<Post> {
  return apiRequest("/api/posts", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function toggleLike(id: string): Promise<Post> {
  return apiRequest(`/api/posts/${id}/like`, {
    method: "POST",
  });
}

export async function toggleSave(id: string): Promise<Post> {
  return apiRequest(`/api/posts/${id}/save`, {
    method: "POST",
  });
}

export async function postComments(postId: string): Promise<Comment[]> {
  return apiRequest(`/api/posts/${postId}/comments`);
}

export async function addComment(postId: string, text: string, parentId?: string, image?: string): Promise<Comment> {
  return apiRequest(`/api/posts/${postId}/comments`, {
    method: "POST",
    body: JSON.stringify({ text, parentId, image }),
  });
}

export async function getAuthor(id: string): Promise<User> {
  return apiRequest(`/api/posts/author/${id}`);
}

export async function getSavedPosts(): Promise<Post[]> {
  return apiRequest("/api/posts/saved");
}

export async function toggleCommentLike(commentId: string): Promise<{ ok: boolean }> {
  return apiRequest(`/api/comments/${commentId}/like`, {
    method: "POST",
  });
}
