import { apiRequest } from "../apiClient";
import type { User } from "@/types";

export async function login(email: string, password: string): Promise<{ user: User; token: string }> {
  if (!email) throw new Error("Email required");
  return apiRequest("/api/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export async function register(payload: { firstName: string; lastName: string; email: string; password: string; dateOfBirth: string }): Promise<{ user: User; token: string }> {
  if (!payload.email) throw new Error("Email required");
  return apiRequest("/api/register", {
    method: "POST",
    body: JSON.stringify({
      firstName: payload.firstName,
      lastName: payload.lastName,
      email: payload.email,
      password: payload.password,
      dateOfBirth: payload.dateOfBirth,
    }),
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
