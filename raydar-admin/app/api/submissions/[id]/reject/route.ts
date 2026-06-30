import { proxyToBackend } from "@/lib/backend";

export async function POST(request: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return proxyToBackend(`/admin/submissions/${id}/reject`, {
    method: "POST",
    body: await request.text(),
  });
}
