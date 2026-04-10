import { proxyToBackend } from "@/lib/backend";

export const runtime = "edge";

export async function GET(request: Request) {
  const { searchParams } = new URL(request.url);
  const query = searchParams.toString();
  return proxyToBackend(`/admin/templates/${query ? `?${query}` : ""}`);
}

export async function POST(request: Request) {
  return proxyToBackend("/admin/templates/", {
    method: "POST",
    body: await request.text(),
  });
}
