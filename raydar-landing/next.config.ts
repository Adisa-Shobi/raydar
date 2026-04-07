import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "export",
  trailingSlash: true,   // Cloudflare Pages serves index.html from /privacy/ correctly
};

export default nextConfig;
