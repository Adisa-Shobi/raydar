import { proxyToBackend } from "@/lib/backend";

export const runtime = "edge";

export async function GET(_req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return proxyToBackend(`/admin/templates/${id}/stats`);
}
