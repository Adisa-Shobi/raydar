import { proxyToBackend } from "@/lib/backend";

export async function POST(request: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return proxyToBackend(`/admin/submissions/${id}/approve`, {
    method: "POST",
    body: await request.text(),
  });
}
