import type { NextConfig } from "next";
const config: NextConfig = {
  agentRules: false,
  output: process.env.ADMIN_DEV === "1" ? undefined : "export",
  trailingSlash: true,
  poweredByHeader: false,
  ...(process.env.ADMIN_DEV === "1"
    ? {
        async rewrites() {
          return [
            {
              source: "/v1/admin/:path*",
              destination: `${process.env.ADMIN_API_ORIGIN || "http://127.0.0.1:18082"}/v1/admin/:path*`,
            },
          ];
        },
      }
    : {}),
};
export default config;
