import { proxyToBackend } from "@/lib/backend";

export async function GET(request: Request) {
  const { searchParams } = new URL(request.url);
  const query = searchParams.toString();
  return proxyToBackend(`/admin/submissions${query ? `?${query}` : ""}`);
}
