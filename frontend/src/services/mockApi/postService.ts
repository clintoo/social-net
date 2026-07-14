import { apiRequest } from "../apiClient";
import type { Comment, Post, User } from "@/types";

type ApiPost = Omit<Post, "privacy"> & { privacy: Post["privacy"] | "almost_private" };

function normalizePrivacy(posts: ApiPost[]): Post[] {
  return posts.map((p) => ({
    ...p,
    privacy: p.privacy === "almost_private" ? "followers" : p.privacy,
  }));
}

function normalizeSinglePost(post: ApiPost): Post {
  return {
    ...post,
    privacy: post.privacy === "almost_private" ? "followers" : post.privacy,
  };
}

export async function feed(sort: "latest" | "top" = "latest"): Promise<Post[]> {
  const posts: ApiPost[] = await apiRequest(`/api/posts?sort=${sort}`);
  return normalizePrivacy(posts);
}

export async function userPosts(userId: string): Promise<Post[]> {
  const posts: ApiPost[] = await apiRequest(`/api/users/${userId}/posts`);
  return normalizePrivacy(posts);
}

export async function getPost(id: string): Promise<Post> {
  const post: ApiPost = await apiRequest(`/api/posts/${id}`);
  return normalizeSinglePost(post);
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
  return apiRequest(`/api/users/${id}`);
}

export async function getSavedPosts(): Promise<Post[]> {
  const posts: ApiPost[] = await apiRequest("/api/saved");
  return normalizePrivacy(posts);
}

export async function toggleCommentLike(commentId: string): Promise<{ ok: boolean }> {
  return apiRequest(`/api/comments/${commentId}/like`, {
    method: "POST",
  });
}
