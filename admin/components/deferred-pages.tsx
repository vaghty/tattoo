"use client";
import dynamic from "next/dynamic";
import { Loading } from "./states";
export const Overview = dynamic(
  () => import("./overview").then((m) => m.Overview),
  { loading: () => <Loading label="در حال باز کردن صفحه…" /> },
);
export const Directory = dynamic(
  () => import("./directory").then((m) => m.Directory),
  { loading: () => <Loading label="در حال باز کردن صفحه…" /> },
);
export const Detail = dynamic(() => import("./detail").then((m) => m.Detail), {
  loading: () => <Loading label="در حال باز کردن صفحه…" />,
});
