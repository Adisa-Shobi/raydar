import Link from "next/link";
import { Nav } from "@/components/Nav";
import { TemplateForm } from "@/components/TemplateForm";

export default function NewTemplatePage() {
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
          <span className="font-medium text-primary">New template</span>
        </div>
      </div>

      <main className="max-w-5xl mx-auto px-8 py-10">
        <h1 className="text-xl font-semibold text-primary mb-8">New template</h1>
        <TemplateForm mode="create" />
      </main>
    </div>
  );
}
