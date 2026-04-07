import type { MetadataRoute } from "next";

export const dynamic = "force-static";

export default function sitemap(): MetadataRoute.Sitemap {
  const base = "https://raydarhq.com";
  return [
    { url: base,                lastModified: new Date("2026-04-06"), changeFrequency: "monthly", priority: 1 },
    { url: `${base}/privacy`,   lastModified: new Date("2026-04-06"), changeFrequency: "yearly",  priority: 0.5 },
    { url: `${base}/terms`,     lastModified: new Date("2026-04-06"), changeFrequency: "yearly",  priority: 0.5 },
  ];
}
