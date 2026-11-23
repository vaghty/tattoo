"use client";
import { useState } from "react";
import { useRemote } from "@/hooks/use-remote";
import { date } from "@/lib/format";
import { Button } from "./ui/button";
import { Loading, ErrorState } from "./states";

type Grant = {
  id: string;
  state: string;
  source_kind: string;
  effective: boolean;
  starts_at: string | null;
  ends_at: string | null;
};

const sources: Record<string, string> = {
  paid: "خرید", campaign_bonus: "هدیهٔ کمپین", transition: "انتقال طرح", manual: "اعطای دستی",
};

export function GrantHistory({ id }: { id: string }) {
  const [pages, setPages] = useState([""]);
  const cursor = pages[pages.length - 1];
  const { data, error, loading, refresh } = useRemote<{items: Grant[]; next_cursor: string}>(
    `/businesses/${encodeURIComponent(id)}/subscriptions?cursor=${encodeURIComponent(cursor)}`
  );
  if (loading) return <Loading />;
  if (!data || error) return <ErrorState error={error} retry={refresh} />;
  return <section className="detail-panel"><h2>سوابق دسترسی اشتراک</h2>
    {data.items.length ? <ul>{data.items.map(g => <li key={g.id}>
      <strong>{sources[g.source_kind] ?? "منبع نامشخص"}</strong>
      <p>{date(g.starts_at)} تا {date(g.ends_at)}</p>
      <p>{g.effective ? "اکنون مؤثر" : g.state === "revoked" ? "لغوشده" : g.state === "pending_policy" ? "در انتظار سیاست" : "اکنون غیرفعال"}</p>
    </li>)}</ul> : <p>سابقه‌ای ثبت نشده است.</p>}
    <Button variant="outline" onClick={refresh}>تازه‌سازی سابقه</Button>
    {pages.length > 1 && <Button onClick={() => setPages(pages.slice(0,-1))}>قبلی</Button>}
    {data.next_cursor && <Button onClick={() => setPages([...pages,data.next_cursor])}>بعدی</Button>}
  </section>;
}
