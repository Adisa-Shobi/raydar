"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { use } from "react";
import { Nav } from "@/components/Nav";
import { TemplateForm } from "@/components/TemplateForm";
import type { Template } from "@/types";

async function fetchTemplate(id: string): Promise<Template> {
  const res = await fetch(`/api/templates/${id}`);
  if (!res.ok) throw new Error("Not found");
  return res.json();
}

export default function EditTemplatePage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);

  const {
    data: template,
    isLoading,
    error,
  } = useQuery({
    queryKey: ["template", id],
    queryFn: () => fetchTemplate(id),
  });

  return (
    <div className="min-h-screen bg-surface">
      <Nav />

      <div className="border-b border-outline-variant/20 bg-surface-lowest">
        <div className="max-w-5xl mx-auto px-8 py-4 flex items-center gap-2 text-sm">
          <Link
            href="/templates"
            className="text-on-surface-variant hover:text-on-surface transition-colors"
          >
            Templates
          </Link>
          <span className="text-outline-variant">/</span>
          <Link
            href={`/templates/${id}`}
            className="text-on-surface-variant hover:text-on-surface transition-colors"
          >
            {template?.provider_name ?? id}
          </Link>
          <span className="text-outline-variant">/</span>
          <span className="font-medium text-primary">Edit</span>
        </div>
      </div>

      <main className="max-w-5xl mx-auto px-8 py-10">
        <h1 className="text-xl font-semibold text-primary mb-8">
          {template ? `Edit ${template.provider_name}` : "Edit template"}
        </h1>

        {isLoading && <p className="text-sm text-on-surface-variant">Loading…</p>}
        {error && (
          <div className="text-sm text-on-error-container bg-error-container rounded-lg px-4 py-3">
            Failed to load template.
          </div>
        )}
        {template && <TemplateForm mode="edit" initial={template} />}
      </main>
    </div>
  );
}
