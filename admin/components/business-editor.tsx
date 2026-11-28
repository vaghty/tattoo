"use client";
import { commandKey } from "@/lib/api";
import Link from "next/link";
import { useRef, useState } from "react";
import { api } from "@/lib/api";
import { object, type Entity } from "@/lib/types";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import { ErrorState } from "./states";
import { useSession } from "./providers";
import { StepUp, ProGrant } from "./management";
import { GrantHistory } from "./grant-history";

const fields = {name: "نام کسب‌وکار", bio: "معرفی کوتاه", address: "نشانی", neighborhood: "محله"};
type Field = keyof typeof fields;
export function BusinessEditor({record, onSaved}: {record: Entity; onSaved: () => void}) {
  const session = useSession();
  const [snapshot,setSnapshot] = useState(record);
  const [field,setField] = useState<Field>("name");
  const [value,setValue] = useState(String(record.name ?? ""));
  const [reason,setReason] = useState("");
  const [busy,setBusy] = useState(false);
  const [request,setRequest] = useState("");
  const [error,setError] = useState<unknown>();
  const retry = useRef<{body: string; key: string} | null>(null);
  function current(selected: Field) {
    return String((selected === "name" ? snapshot.name : object(snapshot.profile)[selected]) ?? "");
  }
  async function save() {
    if (busy) return;
    setBusy(true);
    setError(undefined);
    setRequest("");
    const body = JSON.stringify({field,value,version:snapshot.version,reason:reason.trim()});
    if (retry.current?.body !== body) retry.current = {body,key:commandKey()};
    try {
      const response = await api<{id:string;version:number;request_id:string}>(`/businesses/${encodeURIComponent(record.id)}/profile`, {
        method:"PATCH", headers:{"Idempotency-Key":retry.current.key}, body,
      });
      if (response.id !== record.id || response.version !== Number(snapshot.version)+1 || !response.request_id)
        throw new Error("نتیجهٔ ذخیره قابل تأیید نیست.");
      setSnapshot({...snapshot, version:response.version, ...(field==="name"?{name:value}:{profile:{...object(snapshot.profile),[field]:value}})});
      setRequest(response.request_id);
      setReason("");
      retry.current=null;
      onSaved();
    } catch (cause) {setError(cause)} finally {setBusy(false)}
  }
  return <section className="detail-panel">
    <StepUp />
    <h2>اصلاح پروفایل</h2>
    {session.profile_corrections_enabled ? <form className="form-stack" onSubmit={e=>{e.preventDefault();void save()}}>
      <fieldset disabled={busy} className="form-stack">
        <label>فیلد قابل ویرایش<select value={field} onChange={e=>{const next=e.target.value as Field;setField(next);setValue(current(next));setRequest("")}}>
          {Object.entries(fields).map(([key,label])=><option value={key} key={key}>{label}</option>)}
        </select></label>
        <label>{fields[field]}<Input value={value} maxLength={field==="address"?300:field==="bio"?240:100} onChange={e=>setValue(e.target.value)}/></label>
        <label>دلیل اصلاح<Input value={reason} minLength={8} maxLength={500} required onChange={e=>setReason(e.target.value)}/></label>
        {current(field)!==value && <p>مقدار قبلی: {current(field)||"خالی"} · مقدار جدید: {value||"خالی"}</p>}
        <Button disabled={busy || reason.trim().length<8 || current(field)===value || !snapshot.version}>تأیید و ثبت اصلاح</Button>
      </fieldset>
    </form> : <p>اصلاح پروفایل در این محیط فعال نیست.</p>}
    {error ? <ErrorState error={error} /> : null}
    {request && <p role="status">اصلاح ثبت شد. <Link href={`/audit/?q=${encodeURIComponent(request)}`}>مشاهدهٔ سابقه</Link></p>}
    {session.permissions.includes("subscription.read") && <GrantHistory id={record.id} />}
    {session.permissions.includes("businesses.manage") && <ProGrant business={{id:record.id,document:{name:String(snapshot.name ?? "")}}} />}
  </section>;
}
