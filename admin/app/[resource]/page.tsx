import { Directory } from "@/components/deferred-pages";
import { resources, type Resource } from "@/lib/types";
export function generateStaticParams() {
  return resources.map((resource) => ({ resource }));
}
export const dynamicParams = false;
export default async function Page({
  params,
}: {
  params: Promise<{ resource: Resource }>;
}) {
  const { resource } = await params;
  return <Directory resource={resource} />;
}
