import { cookies } from "next/headers";
import { redirect } from "next/navigation";

export default async function SubmissionsLayout({ children }: { children: React.ReactNode }) {
  const cookieStore = await cookies();
  const token = cookieStore.get("ray_admin_token");
  if (!token) redirect("/login");
  return <>{children}</>;
}
