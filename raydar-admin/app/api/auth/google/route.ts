import { cookies } from "next/headers";

export const runtime = "edge";

const API_URL = process.env.NEXT_PUBLIC_API_URL;

export async function POST(request: Request) {
  const body = await request.json();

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

  const { token, expires_at } = await res.json();
  const maxAge = expires_at - Math.floor(Date.now() / 1000);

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
