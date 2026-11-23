"use client";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useRemote } from "@/hooks/use-remote";
import { titles, text, type ListResult } from "@/lib/types";
import { Empty, ErrorState, Loading } from "@/components/states";
export default function Page() {
  const params = useSearchParams(),
    q = params.get("q") || "";
  return q.length >= 2 ? <Results key={q} query={q} /> : <Empty filtered />;
}
function Results({ query }: { query: string }) {
  const { data, error, loading, refresh } = useRemote<
    Record<string, ListResult>
  >(`/search?q=${encodeURIComponent(query)}`);
  return (
    <>
      <div className="page-heading">
        <div>
          <div className="breadcrumb">مرکز مدیریت / جست‌وجو</div>
          <h1>نتایج جست‌وجو</h1>
          <p>نتایج مجاز برای «{query}»؛ حداکثر پنج رکورد از هر بخش.</p>
        </div>
      </div>
      {loading ? (
        <Loading />
      ) : error ? (
        <ErrorState error={error} retry={refresh} />
      ) : data && Object.values(data).some((x) => x.items.length) ? (
        Object.entries(data).map(([resource, list]) => (
          <section className="detail-panel mb-5" key={resource}>
            <h2>{titles[resource]}</h2>
            {list.items.length ? (
              list.items.map((r) => (
                <Link
                  key={r.id}
                  href={
                    resource === "transactions"
                      ? `/transactions/?q=${encodeURIComponent(r.id)}`
                      : `/${resource}/show/?id=${encodeURIComponent(r.id)}`
                  }
                  className="search-result"
                >
                  <strong>
                    {text(r.name || r.title || r.service_name || r.id)}
                  </strong>
                  <bdi className="technical">{r.id}</bdi>
                </Link>
              ))
            ) : (
              <p className="muted">نتیجه‌ای نیست</p>
            )}
          </section>
        ))
      ) : (
        <Empty filtered />
      )}
    </>
  );
}
