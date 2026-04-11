import { cookies } from "next/headers";

const API_URL = process.env.NEXT_PUBLIC_API_URL;

export async function POST(request: Request) {
  let body: { id_token?: unknown };
  try {
    body = await request.json();
  } catch {
    return Response.json(
      { error: { code: "BAD_REQUEST", message: "Invalid JSON" } },
      { status: 400 }
    );
  }

  if (!body.id_token || typeof body.id_token !== "string") {
    return Response.json(
      { error: { code: "BAD_REQUEST", message: "id_token is required" } },
      { status: 400 }
    );
  }

  const res = await fetch(`${API_URL}/admin/auth/google`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ id_token: body.id_token }),
  });

  if (!res.ok) {
    const text = await res.text();
    return new Response(text, {
      status: res.status,
      headers: { "Content-Type": "application/json" },
    });
  }

  const data = await res.json();
  const { token, expires_at } = data;

  if (typeof token !== "string" || typeof expires_at !== "number") {
    return Response.json(
      { error: { code: "UPSTREAM_ERROR", message: "Invalid auth response" } },
      { status: 502 }
    );
  }

  const maxAge = expires_at - Math.floor(Date.now() / 1000);
  if (maxAge <= 0) {
    return Response.json(
      { error: { code: "UPSTREAM_ERROR", message: "Token already expired" } },
      { status: 502 }
    );
  }

  const cookieStore = await cookies();
  cookieStore.set("ray_admin_token", token, {
    httpOnly: true,
    secure: process.env.NODE_ENV === "production",
    sameSite: "strict",
    maxAge,
    path: "/",
  });

  return Response.json({ ok: true });
}
