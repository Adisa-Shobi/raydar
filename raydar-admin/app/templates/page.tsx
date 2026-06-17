"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Nav } from "@/components/Nav";
import type { Template, TemplateListResponse } from "@/types";

async function fetchTemplates(cursor: string): Promise<TemplateListResponse> {
  const query = cursor ? `?cursor=${cursor}&limit=20` : "?limit=20";
  const res = await fetch(`/api/templates${query}`);
  if (!res.ok) throw new Error("Failed to load templates");
  return res.json();
}

const STAGGER = [
  "stagger-1",
  "stagger-2",
  "stagger-3",
  "stagger-4",
  "stagger-5",
  "stagger-6",
  "stagger-7",
  "stagger-8",
];

export default function TemplatesPage() {
  const queryClient = useQueryClient();
  const router = useRouter();
  const [cursor, setCursor] = useState("");
  const [history, setHistory] = useState<string[]>([]);

  const { data, isLoading, error } = useQuery({
    queryKey: ["templates", cursor],
    queryFn: () => fetchTemplates(cursor),
  });

  const deleteMutation = useMutation({
    mutationFn: async (id: string) => {
      const res = await fetch(`/api/templates/${id}`, { method: "DELETE" });
      if (!res.ok) {
        const body = await res.json();
        throw new Error(body?.error?.message ?? "Delete failed");
      }
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["templates"] }),
  });

  function handleDelete(e: React.MouseEvent, t: Template) {
    e.preventDefault();
    if (!confirm(`Delete all versions of "${t.provider_name}"? This cannot be undone.`)) return;
    deleteMutation.mutate(t.id);
  }

  function handleEdit(e: React.MouseEvent, id: string) {
    e.preventDefault();
    router.push(`/templates/${id}/edit`);
  }

  function handleNext() {
    if (!data?.pagination.cursor) return;
    setHistory((h) => [...h, cursor]);
    setCursor(data.pagination.cursor);
  }

  function handlePrev() {
    const prev = history[history.length - 1] ?? "";
    setHistory((h) => h.slice(0, -1));
    setCursor(prev);
  }

  return (
    <div className="min-h-screen bg-surface">
      <Nav />

      <main className="max-w-4xl mx-auto px-8 py-12">
        {/* Header */}
        <div className="flex items-end justify-between mb-10">
          <div>
            <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant mb-1.5">
              Parsing Templates
            </p>
            <h1 className="text-3xl font-semibold text-primary">
              {data
                ? `${data.templates.length} template${data.templates.length !== 1 ? "s" : ""}`
                : "Templates"}
            </h1>
          </div>
          <Link
            href="/templates/new"
            className="text-sm font-medium bg-primary text-on-primary px-5 py-2.5 rounded-xl hover:bg-primary/90 active:scale-97"
          >
            New template
          </Link>
        </div>

        {deleteMutation.error && (
          <div className="mb-6 text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
            {deleteMutation.error.message}
          </div>
        )}

        {isLoading && (
          <div className="space-y-3">
            {[1, 2, 3].map((i) => (
              <div key={i} className="bg-surface-lowest rounded-2xl h-20 animate-pulse" />
            ))}
          </div>
        )}

        {error && (
          <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
            Failed to load templates.
          </div>
        )}

        {data && data.templates.length === 0 && (
          <div className="text-center py-24 space-y-4">
            <p className="text-2xl font-semibold text-primary">No templates yet</p>
            <p className="text-sm text-on-surface-variant">
              Create a parsing template to start extracting transactions from emails.
            </p>
            <Link
              href="/templates/new"
              className="inline-block mt-2 text-sm font-medium text-accent hover:underline"
            >
              Create the first one →
            </Link>
          </div>
        )}

        {data && data.templates.length > 0 && (
          <>
            <div className="space-y-2">
              {data.templates.map((t, i) => (
                <Link
                  key={t.id}
                  href={`/templates/${t.id}`}
                  className={`group flex items-center justify-between bg-surface-lowest rounded-2xl px-6 py-5 hover:bg-surface-low transition-colors animate-enter ${STAGGER[Math.min(i, STAGGER.length - 1)]}`}
                >
                  {/* Left: identity */}
                  <div className="flex items-center gap-5 min-w-0">
                    <div className="w-10 h-10 rounded-xl bg-primary/10 flex items-center justify-center shrink-0">
                      <span className="text-sm font-semibold text-primary">
                        {t.provider_name.charAt(0).toUpperCase()}
                      </span>
                    </div>
                    <div className="min-w-0">
                      <p className="font-semibold text-primary truncate">{t.provider_name}</p>
                      <p className="text-xs text-on-surface-variant mt-0.5 truncate">
                        {t.bank_email}
                      </p>
                    </div>
                  </div>

                  {/* Right: meta + actions */}
                  <div className="flex items-center gap-6 shrink-0 ml-4">
                    <div className="hidden sm:flex gap-1.5">
                      {t.regions.map((r) => (
                        <span
                          key={r}
                          className="text-xs bg-surface-high text-on-surface-variant px-2 py-0.5 rounded-md tabular"
                        >
                          {r}
                        </span>
                      ))}
                    </div>
                    {!t.is_published && (
                      <span className="text-xs font-medium bg-warning-container text-on-warning-container px-2 py-0.5 rounded-md">
                        Draft
                      </span>
                    )}
                    <span className="text-xs text-outline tabular">v{t.version}</span>
                    <span className="text-xs text-on-surface-variant tabular hidden md:block">
                      {formatDate(t.created_at)}
                    </span>

                    {/* Hover-reveal actions */}
                    <div className="flex gap-3 opacity-0 group-hover:opacity-100 transition-opacity duration-150">
                      <button
                        type="button"
                        onClick={(e) => handleEdit(e, t.id)}
                        className="text-xs text-on-surface-variant hover:text-on-surface"
                      >
                        Edit
                      </button>
                      <button
                        type="button"
                        onClick={(e) => handleDelete(e, t)}
                        disabled={deleteMutation.isPending}
                        className="text-xs text-on-surface-variant hover:text-error disabled:opacity-40"
                      >
                        Delete
                      </button>
                    </div>
                  </div>
                </Link>
              ))}
            </div>

            {(history.length > 0 || data.pagination.has_more) && (
              <div className="flex items-center gap-4 mt-8">
                <button
                  type="button"
                  onClick={handlePrev}
                  disabled={history.length === 0}
                  className="text-xs text-on-surface-variant hover:text-on-surface disabled:opacity-30"
                >
                  ← Previous
                </button>
                <button
                  type="button"
                  onClick={handleNext}
                  disabled={!data.pagination.has_more}
                  className="text-xs text-on-surface-variant hover:text-on-surface disabled:opacity-30"
                >
                  Next →
                </button>
              </div>
            )}
          </>
        )}
      </main>
    </div>
  );
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}
