import { proxyToBackend } from "@/lib/backend";

export const runtime = "edge";

export async function GET() {
  return proxyToBackend("/admin/templates/regions");
}
