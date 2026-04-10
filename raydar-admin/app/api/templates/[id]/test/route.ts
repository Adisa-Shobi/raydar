import { proxyToBackend } from "@/lib/backend";

export const runtime = "edge";

export async function POST(request: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return proxyToBackend(`/admin/templates/${id}/test`, {
    method: "POST",
    body: await request.text(),
  });
}
