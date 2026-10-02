import type { NextConfig } from "next";

const config: NextConfig = {
  agentRules: false,
  output: process.env.BARBERS_DEV === "1" ? undefined : "export",
  ...(process.env.BARBERS_DEV === "1" ? {
    allowedDevOrigins: [new URL(process.env.DEV_ORIGIN || "http://localhost:3000").hostname],
    skipTrailingSlashRedirect: true,
    async rewrites() {
      return [{ source: "/v1/:path*", destination: "http://127.0.0.1:18082/v1/:path*" }, { source: "/business/@:username([a-zA-Z][a-zA-Z0-9_]{2,29})", destination: "/business/" }];
    },
  } : {}),
  trailingSlash: true,
  poweredByHeader: false,
};

export default config;
