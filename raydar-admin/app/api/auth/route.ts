import { cookies } from "next/headers";

export const runtime = "edge";

export async function DELETE() {
  const cookieStore = await cookies();
  cookieStore.set("ray_admin_token", "", {
    httpOnly: true,
    secure: process.env.NODE_ENV === "production",
    sameSite: "strict",
    maxAge: 0,
    path: "/",
  });
  return new Response(null, { status: 204 });
}
