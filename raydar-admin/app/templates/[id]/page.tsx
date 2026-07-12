"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useState } from "react";
import { RulesPanel } from "@/components/templates/RulesPanel";
import { StatsPanel } from "@/components/templates/StatsPanel";
import { TestPanel } from "@/components/templates/TestPanel";
import { Shell } from "@/components/ui/Shell";
import type { Template } from "@/types";

async function fetchTemplate(id: string): Promise<Template> {
  const res = await fetch(`/api/templates/${id}`);
  if (!res.ok) throw new Error("Not found");
  return res.json();
}

type Tab = "test" | "rules" | "stats";

export default function TemplateDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const router = useRouter();
  const queryClient = useQueryClient();
  const [tab, setTab] = useState<Tab>("test");

  const {
    data: template,
    isLoading,
    error,
  } = useQuery({
    queryKey: ["template", id],
    queryFn: () => fetchTemplate(id),
  });

  const deleteMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`/api/templates/${id}`, { method: "DELETE" });
      if (!res.ok) {
        const body = await res.json();
        throw new Error(body?.error?.message ?? "Delete failed");
      }
    },
    onSuccess: () => router.push("/templates"),
  });

  const publishMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`/api/templates/${id}/publish`, { method: "POST" });
      if (!res.ok) {
        const body = await res.json();
        throw new Error(body?.error?.message ?? "Publish failed");
      }
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["template", id] });
      queryClient.invalidateQueries({ queryKey: ["templates"] });
    },
  });

  function handleDelete() {
    if (!template) return;
    if (!confirm(`Delete all versions of "${template.provider_name}"? This cannot be undone.`))
      return;
    deleteMutation.mutate();
  }

  if (isLoading)
    return (
      <Shell>
        <div className="space-y-4">
          <div className="h-8 w-48 bg-surface-high rounded-xl animate-pulse" />
          <div className="h-4 w-32 bg-surface-high rounded-lg animate-pulse" />
        </div>
      </Shell>
    );

  if (error || !template)
    return (
      <Shell>
        <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
          Template not found.{" "}
          <Link href="/templates" className="underline">
            Back to templates
          </Link>
        </div>
      </Shell>
    );

  return (
    <Shell>
      {/* Header */}
      <div className="mb-10 animate-enter stagger-1">
        <div className="flex items-start justify-between">
          <div>
            <Link
              href="/templates"
              className="text-xs text-on-surface-variant hover:text-on-surface transition-colors"
            >
              ← Templates
            </Link>
            <h1 className="text-3xl font-semibold text-primary mt-3">{template.provider_name}</h1>
            <p className="text-sm text-on-surface-variant mt-1">{template.bank_email}</p>
            <div className="flex items-center gap-2 mt-3">
              {template.regions.map((r) => (
                <span
                  key={r}
                  className="text-xs bg-surface-high text-on-surface-variant px-2 py-0.5 rounded-md tabular"
                >
                  {r}
                </span>
              ))}
              <span className="text-xs text-outline tabular">v{template.version}</span>
              {template.is_published ? (
                <span className="text-xs font-medium bg-success-container text-on-success-container px-2 py-0.5 rounded-md">
                  Published
                </span>
              ) : (
                <span className="text-xs font-medium bg-warning-container text-on-warning-container px-2 py-0.5 rounded-md">
                  Draft
                </span>
              )}
            </div>
          </div>

          <div className="flex items-center gap-5 mt-1">
            {!template.is_published && (
              <button
                type="button"
                onClick={() => publishMutation.mutate()}
                disabled={publishMutation.isPending}
                className="text-xs font-medium bg-primary text-on-primary px-3 py-1.5 rounded-lg hover:bg-primary/90 disabled:opacity-50 transition-colors"
              >
                {publishMutation.isPending ? "Publishing…" : "Publish"}
              </button>
            )}
            <Link
              href={`/templates/${id}/edit`}
              className="text-xs text-on-surface-variant hover:text-on-surface transition-colors"
            >
              Edit
            </Link>
            <button
              type="button"
              onClick={handleDelete}
              disabled={deleteMutation.isPending}
              className="text-xs text-on-surface-variant hover:text-error disabled:opacity-40 transition-colors"
            >
              {deleteMutation.isPending ? "Deleting…" : "Delete"}
            </button>
          </div>
        </div>

        {publishMutation.error && (
          <div className="mt-4 text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
            {publishMutation.error.message}
          </div>
        )}
        {deleteMutation.error && (
          <div className="mt-4 text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
            {deleteMutation.error.message}
          </div>
        )}
      </div>

      {/* Tabs */}
      <div className="flex gap-8 border-b border-outline-variant/20 mb-10 animate-enter stagger-2">
        {(["test", "rules", "stats"] as Tab[]).map((t) => (
          <button
            key={t}
            type="button"
            onClick={() => setTab(t)}
            className={`pb-4 text-sm capitalize border-b-2 -mb-px transition-colors ${
              tab === t
                ? "border-primary text-primary font-medium"
                : "border-transparent text-on-surface-variant hover:text-on-surface"
            }`}
          >
            {t}
          </button>
        ))}
      </div>

      <div className="animate-enter stagger-3">
        {tab === "test" && <TestPanel template={template} />}
        {tab === "rules" && <RulesPanel rules={template.rules} />}
        {tab === "stats" && <StatsPanel templateId={id} />}
      </div>
    </Shell>
  );
}
