import { cookies } from "next/headers";

const API_URL = process.env.NEXT_PUBLIC_API_URL;
const BACKEND_TIMEOUT_MS = 10_000;
if (!API_URL) throw new Error("NEXT_PUBLIC_API_URL is not set");

/**
 * Forward a request to the backend API with the admin token from the HttpOnly cookie.
 * Returns the backend response (status + body) verbatim.
 */
export async function proxyToBackend(path: string, options: RequestInit = {}): Promise<Response> {
  const cookieStore = await cookies();
  const token = cookieStore.get("ray_admin_token")?.value;

  if (!token) {
    return Response.json(
      { error: { code: "UNAUTHORIZED", message: "Not authenticated" } },
      { status: 401 }
    );
  }

  const merged = new Headers(options.headers);
  merged.set("Content-Type", "application/json");
  merged.set("Authorization", `Bearer ${token}`);

  const res = await fetch(`${API_URL}${path}`, {
    ...options,
    headers: merged,
    signal: AbortSignal.timeout(BACKEND_TIMEOUT_MS),
  });

  // 204 No Content — return empty body
  if (res.status === 204) {
    return new Response(null, { status: 204 });
  }

  const text = await res.text();
  return new Response(text, {
    status: res.status,
    headers: { "Content-Type": res.headers.get("Content-Type") ?? "application/json" },
  });
}
