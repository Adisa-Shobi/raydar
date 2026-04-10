import type { MetadataRoute } from "next";
import { siteUrl } from "@/lib/siteConfig";

export const dynamic = "force-static";

export default function sitemap(): MetadataRoute.Sitemap {
  const now = new Date();
  return [
    { url: siteUrl,                  lastModified: now, changeFrequency: "monthly", priority: 1 },
    { url: `${siteUrl}/privacy/`,    lastModified: now, changeFrequency: "yearly",  priority: 0.5 },
    { url: `${siteUrl}/terms/`,      lastModified: now, changeFrequency: "yearly",  priority: 0.5 },
  ];
}
