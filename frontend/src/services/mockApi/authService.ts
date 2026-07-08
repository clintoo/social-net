import { apiRequest } from "../apiClient";
import type { User } from "@/types";

export async function login(email: string, password: string): Promise<{ user: User; token: string }> {
  if (!email) throw new Error("Email required");
  return apiRequest("/api/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export async function register(payload: {
  firstName: string;
  lastName: string;
  email: string;
  password: string;
  dateOfBirth: string;
  nickname?: string;
  aboutMe?: string;
  avatar?: File | null;
}): Promise<{ user: User; token: string }> {

  const formData = new FormData();

  formData.append("firstName", payload.firstName);
  formData.append("lastName", payload.lastName);
  formData.append("email", payload.email);
  formData.append("password", payload.password);
  formData.append("dateOfBirth", payload.dateOfBirth);

  if (payload.nickname)
    formData.append("nickname", payload.nickname);

  if (payload.aboutMe)
    formData.append("aboutMe", payload.aboutMe);

  if (payload.avatar)
    formData.append("avatar", payload.avatar);

  return apiRequest("/api/register", {
    method: "POST",
    body: formData,
  });
}

export async function forgotPassword(email: string): Promise<{ ok: boolean }> {
  // Mock forgot password since there's no spec requirement, or call a stub endpoint
  return { ok: true };
}

export async function me(): Promise<User> {
  return apiRequest("/api/me", {
    method: "GET",
  });
}

export async function logout(): Promise<void> {
  return apiRequest("/api/logout", {
    method: "POST",
  });
}
