import type {
  Character,
  Pair,
  PartnerStatusResponse,
  PetStatus,
  User,
} from "../types";

const API_BASE: string =
  (import.meta.env.VITE_API_BASE_URL as string | undefined) ??
  "http://localhost:8080";

async function http<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers ?? {}),
    },
  });
  if (!res.ok) {
    let detail = "";
    try {
      const data = await res.json();
      detail = data?.error ?? JSON.stringify(data);
    } catch {
      detail = res.statusText;
    }
    throw new Error(detail || `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export function createUser(nickname: string, character: Character): Promise<User> {
  return http<User>("/api/users", {
    method: "POST",
    body: JSON.stringify({ nickname, character }),
  });
}

export function createPair(userId: string): Promise<Pair> {
  return http<Pair>("/api/pairs/create", {
    method: "POST",
    body: JSON.stringify({ user_id: userId }),
  });
}

export function joinPair(userId: string, code: string): Promise<Pair> {
  return http<Pair>("/api/pairs/join", {
    method: "POST",
    body: JSON.stringify({ user_id: userId, code }),
  });
}

export function setStatus(userId: string, status: PetStatus): Promise<void> {
  return http<void>("/api/status", {
    method: "POST",
    body: JSON.stringify({ user_id: userId, status }),
  });
}

export function getPartnerStatus(userId: string): Promise<PartnerStatusResponse> {
  return http<PartnerStatusResponse>(
    `/api/partner/status?user_id=${encodeURIComponent(userId)}`
  );
}
