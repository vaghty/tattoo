"use client";
import { Refine } from "@refinedev/core";
import routerProvider from "@refinedev/nextjs-router";
import {
  accessControlProvider,
  authProvider,
  dataProvider,
} from "@/lib/providers";
import { sessionGeneration } from "@/lib/api";
import { resources, titles } from "@/lib/types";
export default function StaffWorkspace({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <Refine
      key={sessionGeneration()}
      routerProvider={routerProvider}
      authProvider={authProvider}
      accessControlProvider={accessControlProvider}
      dataProvider={dataProvider}
      resources={resources.map((name) => ({
        name,
        list: `/${name}/`,
        show: `/${name}/show/`,
        meta: { label: titles[name], canDelete: false },
      }))}
      options={{
        disableTelemetry: true,
        syncWithLocation: false,
        reactQuery: {
          clientConfig: {
            defaultOptions: {
              queries: {
                retry: false,
                staleTime: 0,
                gcTime: 0,
                refetchOnWindowFocus: false,
              },
              mutations: { retry: false },
            },
          },
        },
      }}
    >
      {children}
    </Refine>
  );
}
