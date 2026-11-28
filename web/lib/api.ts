// Typed client for the Scorsese API. Only the PUBLIC base URL is used here;
// no secrets ever reach the browser. Session auth rides on an HttpOnly cookie
// set by the backend, so requests include credentials.

const BASE =
  process.env.NEXT_PUBLIC_API_BASE_URL?.replace(/\/$/, "") ??
  "http://localhost:8080";

export type ApiError = { code: string; message: string };

export class ApiRequestError extends Error {
  code: string;
  status: number;
  constructor(status: number, err: ApiError) {
    super(err.message);
    this.code = err.code;
    this.status = status;
  }
}

async function request<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const res = await fetch(`${BASE}/api/v1${path}`, {
    ...options,
    credentials: "include",
    headers: { "Content-Type": "application/json", ...(options.headers ?? {}) },
  });

  const text = await res.text();
  const body = text ? JSON.parse(text) : null;

  if (!res.ok) {
    const err: ApiError = body?.error ?? {
      code: "unknown",
      message: "Something went wrong.",
    };
    throw new ApiRequestError(res.status, err);
  }
  return body as T;
}

export type User = { id: string; email: string };
export type Me = { id: string; email: string; roles: string[] };

export const api = {
  register: (email: string, password: string) =>
    request<User>("/auth/register", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),
  login: (email: string, password: string) =>
    request<User>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),
  logout: () => request<{ status: string }>("/auth/logout", { method: "POST" }),
  me: () => request<Me>("/me"),
};
