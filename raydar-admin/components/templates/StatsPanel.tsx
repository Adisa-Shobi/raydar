import { useQuery } from "@tanstack/react-query";
import type { TemplateStats } from "@/types";

async function fetchStats(id: string): Promise<TemplateStats> {
  const res = await fetch(`/api/templates/${id}/stats`);
  if (!res.ok) throw new Error("Failed to load stats");
  return res.json();
}

export function StatsPanel({ templateId }: { templateId: string }) {
  const { data, isLoading, error } = useQuery({
    queryKey: ["template-stats", templateId],
    queryFn: () => fetchStats(templateId),
  });

  if (isLoading)
    return (
      <div className="grid grid-cols-3 gap-4">
        {[1, 2, 3].map((i) => (
          <div key={i} className="bg-surface-lowest rounded-2xl h-24 animate-pulse" />
        ))}
      </div>
    );

  if (error)
    return (
      <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
        Failed to load stats.
      </div>
    );
  if (!data) return null;

  return (
    <div className="space-y-8">
      <div className="grid grid-cols-3 gap-4">
        <StatCard label="Total parsed" value={data.total_parsed.toLocaleString()} />
        <StatCard label="Correction rate" value={`${(data.correction_rate * 100).toFixed(1)}%`} />
        <StatCard label="Rejection rate" value={`${(data.rejection_rate * 100).toFixed(1)}%`} />
        <StatCard label="Failures (7d)" value={data.failures_7d.toLocaleString()} />
        <StatCard label="Failures (30d)" value={data.failures_30d.toLocaleString()} />
      </div>

      {data.recent_failures.length > 0 && (
        <div className="bg-surface-lowest rounded-2xl overflow-hidden">
          <div className="px-6 py-4 border-b border-outline-variant/10">
            <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant">
              Recent Failures
            </p>
          </div>
          <div className="divide-y divide-outline-variant/10">
            {data.recent_failures.map((f) => (
              <div key={f.id} className="px-6 py-4">
                <div className="flex items-center gap-3 mb-2">
                  <span className="text-xs font-mono bg-error-container text-on-error-container px-2 py-0.5 rounded-md">
                    {f.error_type}
                  </span>
                  <span className="text-xs text-on-surface-variant">
                    {new Date(f.created_at).toLocaleString("en-GB")}
                  </span>
                </div>
                <p className="text-sm text-on-surface leading-relaxed">{f.error_message}</p>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function StatCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="bg-surface-lowest rounded-2xl px-6 py-6">
      <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant mb-3">
        {label}
      </p>
      <p className="text-2xl font-semibold text-primary tabular">{value}</p>
    </div>
  );
}
