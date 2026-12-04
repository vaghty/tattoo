"use client";
import { useRef, useState } from "react";
import { StepUp } from "@/components/management";
import { useSession } from "@/components/providers";
import { ErrorState, Loading } from "@/components/states";
import { Button } from "@/components/ui/button";
import { Input, Textarea } from "@/components/ui/input";
import { useRemote } from "@/hooks/use-remote";
import { api, ApiError, command, commandKey } from "@/lib/api";

type Rule = { id: string; phrase: string; enabled: boolean; version: number };
type Moderation = { id: string; state: "active" | "withdrawn" | "admin_hidden"; version: number };
type Mutation = { path: string; version: number; body: Record<string, unknown> };

function useAction() {
  const request = useRef<(Mutation & { key: string }) | null>(null);
  const guard = useRef(false);
  const [busy, setBusy] = useState(false);
  const [unknown, setUnknown] = useState(false);
  const [error, setError] = useState<unknown>(null);
  async function send(input: Mutation) {
    if (guard.current) return false;
    guard.current = true; setBusy(true); setError(null);
    const attempt = request.current ?? { ...input, key: commandKey() };
    request.current = attempt;
    try {
      await command(attempt.path, attempt.body, attempt.key, attempt.version);
      request.current = null; setUnknown(false);
      return true;
    } catch (error) {
      const unclear = !(error instanceof ApiError) || error.statusCode === 0 || error.statusCode >= 500;
      if (!unclear) request.current = null;
      setError(error); setUnknown(unclear);
      return false;
    } finally { guard.current = false; setBusy(false); }
  }
  return { send, busy, unknown, error };
}

export default function Page() {
  const session = useSession();
  if (!session.permissions.includes("reviews.manage"))
    return <ErrorState error={new ApiError("مجوز مدیریت نظرها را ندارید.", 403)}/>;
  return <div dir="rtl">
    <div className="page-heading"><div><div className="breadcrumb">راهبری / نظرها</div>
      <h1>مدیریت نظرها</h1>
      <p>واژه‌های مسدود سراسری و حذف کامل نظرهای متقلبانه یا آسیب‌زا. هر تغییر با دلیل ثبت می‌شود.</p>
    </div></div>
    <StepUp/>
    <Blocklist/>
    <ReviewModeration/>
  </div>;
}

function Blocklist() {
  const { data, loading, error: loadError, refresh } = useRemote<{ items: Rule[] }>("/reviews/blocklist");
  const [phrase, setPhrase] = useState("");
  const [reason, setReason] = useState("");
  const [notice, setNotice] = useState("");
  const [selected, setSelected] = useState<Rule | null>(null);
  const [filter, setFilter] = useState("");
  const action = useAction();
  const locked = action.busy || action.unknown;
  async function save() {
    const body = { reason:reason.trim(), enabled:selected ? !selected.enabled : true,
      ...(selected ? { id:selected.id } : { phrase:phrase.trim() }) };
    if (await action.send({ path:"/reviews/blocklist", body, version:selected?.version ?? 1 })) {
      setNotice(selected?.enabled ? "قانون غیرفعال شد." : "قانون فعال شد.");
      setSelected(null); setPhrase(""); setReason(""); refresh();
    }
  }
  const visible = data?.items.filter(rule => rule.phrase.includes(filter.trim()));
  return <section className="detail-panel mt-6" aria-labelledby="blocklist-title">
    <h2 id="blocklist-title">واژه‌ها و عبارت‌های مسدود</h2>
    <p className="muted">خط‌مشی فقط هنگام ثبت یا ویرایش متن اعمال می‌شود. هیچ نظر قدیمی خودکار پاک نمی‌شود.</p>
    {loading ? <Loading/> : loadError ? <ErrorState error={loadError} retry={refresh}/> : null}
    {data ? <>
      <form className="form-stack mt-3" onSubmit={event => {event.preventDefault(); void save();}}>
        <fieldset className="form-stack" disabled={locked}>
          {selected ? <p>{selected.enabled ? "غیرفعال‌کردن" : "فعال‌کردن"}: <bdi>{selected.phrase}</bdi></p>
            : <label>واژه یا عبارت<Input value={phrase} maxLength={80} required onChange={event => setPhrase(event.target.value)}/></label>}
          <label>دلیل تغییر<Textarea rows={2} minLength={8} maxLength={500} required value={reason} onChange={event => setReason(event.target.value)}/></label>
        </fieldset>
        <div className="wrap">
          <Button type="submit" disabled={locked || reason.trim().length<8 || (!selected&&phrase.trim().length<2)}>
            {selected ? "تأیید تغییر قانون" : "ثبت واژهٔ مسدود"}
          </Button>
          {selected ? <Button type="button" variant="outline" disabled={locked} onClick={() => {setSelected(null);setReason("");}}>انصراف</Button> : null}
        </div>
      </form>
      {notice ? <p role="status">{notice}</p> : null}
      {action.error ? <ErrorState error={action.error} retry={action.unknown ? () => void save() : action.error instanceof ApiError && action.error.statusCode===409 ? refresh : undefined}/> : null}
      <label className="form-stack mt-6">جست‌وجوی واژه<Input type="search" value={filter} onChange={event => setFilter(event.target.value)}/></label>
      <ul className="form-stack mt-3">{visible?.map(rule => <li className="flex flex-wrap gap-3 items-center justify-between" key={rule.id}>
        <span><bdi>{rule.phrase}</bdi> · {rule.enabled ? "فعال" : "غیرفعال"}</span>
        <Button type="button" variant="outline" disabled={locked} onClick={() => { setSelected(rule); setReason(""); setNotice(""); }}>
          {rule.enabled ? "غیرفعال‌کردن" : "فعال‌کردن"} <bdi>{rule.phrase}</bdi>
        </Button>
      </li>)}</ul>
      {!visible?.length ? <p className="muted">واژه‌ای پیدا نشد.</p> : null}
    </> : null}
  </section>;
}

function ReviewModeration() {
  const [id, setID] = useState("");
  const [data, setData] = useState<Moderation | null>(null);
  const [reason, setReason] = useState("");
  const [error, setError] = useState<unknown>(null);
  const [loading, setLoading] = useState(false);
  const [notice, setNotice] = useState("");
  const action = useAction();
  const locked = action.busy || action.unknown;
  async function lookup() {
    setLoading(true); setError(null); setData(null);
    try { setData(await api<Moderation>("/reviews/" + encodeURIComponent(id.trim()))); }
    catch (error) { setError(error); }
    finally { setLoading(false); }
  }
  async function hide() {
    if (!data) return;
    if (await action.send({ path:"/reviews/" + encodeURIComponent(data.id) + "/hide", body:{reason:reason.trim()}, version:data.version })) {
      await lookup();setReason("");setNotice("نظر و امتیاز از صفحهٔ عمومی برداشته شدند.");
    }
  }
  return <section className="detail-panel mt-6" aria-labelledby="moderation-title">
    <h2 id="moderation-title">حذف کامل یک نظر</h2>
    <p className="muted">برای مورد بررسی‌شده، شناسهٔ نظر را از گزارش پشتیبانی بگیر. هویت و متن خصوصی در این بخش نمایش داده نمی‌شود.</p>
    <form className="form-stack mt-3" onSubmit={event => {event.preventDefault();setNotice("");void lookup();}}>
      <label>شناسهٔ نظر<Input dir="ltr" maxLength={48} value={id} onChange={event => {setID(event.target.value);setData(null);}} disabled={locked || loading}/></label>
      <Button type="submit" variant="outline" disabled={!id.trim() || loading || locked}>بررسی شناسه</Button>
    </form>
    {error ? <ErrorState error={error} retry={() => void lookup()}/> : null}
    {data ? <p role="status">وضعیت: {data.state === "active" ? "منتشرشده" : data.state === "withdrawn" ? "حذف‌شده توسط نویسنده" : "پنهان‌شده توسط مدیریت"}</p> : null}
    {data?.state === "active" ? <form className="form-stack mt-3" onSubmit={event => {event.preventDefault();void hide();}}>
      <label>دلیل حذف کامل<Textarea rows={2} required minLength={8} maxLength={500} value={reason} disabled={locked} onChange={event => setReason(event.target.value)}/></label>
      <Button type="submit" variant="destructive" disabled={locked || reason.trim().length<8}>حذف کامل نظر و امتیاز</Button>
    </form> : null}
    {action.error ? <ErrorState error={action.error} retry={action.unknown ? () => void hide() : action.error instanceof ApiError && action.error.statusCode===409 ? () => void lookup() : undefined}/> : null}
    {notice ? <p role="status">{notice}</p> : null}
  </section>;
}
