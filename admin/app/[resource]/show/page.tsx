import { Detail } from "@/components/deferred-pages";
import type { Resource } from "@/lib/types";
export function generateStaticParams() {
  return ["businesses", "customers", "bookings", "cases"].map((resource) => ({
    resource,
  }));
}
export const dynamicParams = false;
export default async function Page({
  params,
}: {
  params: Promise<{ resource: Resource }>;
}) {
  const { resource } = await params;
  return <Detail resource={resource} />;
}
