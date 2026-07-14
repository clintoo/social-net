// lib/image.ts

const API = "http://localhost:8080";

export function imageUrl(path?: string) {
  if (!path) return undefined;

  if (path.startsWith("http")) {
    return path;
  }

  if (path.startsWith("/api/uploads/")) {
    return path;
  }

  return `${API}/api/uploads/${path.replace(/^uploads\//, "")}`;
}