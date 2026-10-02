"use client";

import { useState } from "react";
import { LazyMotion, domAnimation, m, useReducedMotion } from "motion/react";
import { ArrowLeft, CalendarDays, Check, ChevronLeft, Clock3, Grid3X3, Heart, MapPin, MessageCircle, Plus, Scissors, Send, Share2, UserRound } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { availableSlots, clock, fa, quote, services, toman } from "@/lib/demo";
import { cn } from "@/lib/utils";

type View = "posts" | "services" | "calendar" | "messages";
const pictures = ["/images/cut-fade.svg", "/images/cut-classic.svg", "/images/shop.svg"];
const titles = ["فید و استایل", "کلاسیک، همیشه جذاب", "یک گوشه از آرایشگاه"];

export function ProductDemo() {
  const [view, setView] = useState<View>("posts");
  const [selected, setSelected] = useState(["hair"]);
  const [day, setDay] = useState(0);
  const [slot, setSlot] = useState<number | null>(null);
  const [checkout, setCheckout] = useState(false);
  const [completed, setCompleted] = useState(false);
  const [story, setStory] = useState<number | null>(null);
  const [draft, setDraft] = useState("");
  const [messages, setMessages] = useState<string[]>([]);
  const [copied, setCopied] = useState(false);
  const reducedMotion = useReducedMotion();
  const summary = quote(services.filter(service => selected.includes(service.id)));
  const slots = availableSlots(summary.minutes, day);
  const toggle = (id: string) => { setSelected(current => current.includes(id) ? current.filter(value => value !== id) : [...current, id]); setSlot(null); };
  function changeView(next: View) { setView(next); setCompleted(false); }

  return <LazyMotion features={domAnimation}>
    <div className="profile-stage" id="demo">
      <div className="demo-label"><span className="live-dot" /> پیش‌نمایش تعاملی · اطلاعات نمونه</div>
      <div className="profile-window">
        <div className="profile-top"><span className="flex items-center gap-2"><Scissors size={18}/> <b dir="ltr">arad.barber</b></span><Button size="icon" variant="ghost" aria-label="اشتراک لینک نمونه" onClick={async () => { try { await navigator.clipboard.writeText(`${window.location.origin}/#demo`); setCopied(true); } catch { setCopied(false); } }}><Share2 size={17}/></Button></div>
        {copied && <p className="copy-notice" role="status">لینک نمونه کپی شد.</p>}
        <div className="profile-info">
          <button className="avatar-ring" onClick={() => setStory(0)} aria-label="دیدن استوری نمونه آراد"><img src={pictures[0]} width={74} height={74} alt="تصویرسازی آرایشگر نمونه" /></button>
          <div><h2>آراد استودیو</h2><p>مو و ریش، به سبک خودت.</p><span><MapPin size={12}/> تهران، یوسف‌آباد <span className="sample-tag">نمونه</span></span></div>
        </div>
        <div className="profile-actions"><Button size="sm" onClick={() => changeView("services")}><CalendarDays/> انتخاب خدمات و نوبت</Button><Button variant="outline" size="sm" onClick={() => changeView("messages")}><MessageCircle/> پیام</Button></div>
        <div className="stories">{["نمونه‌کار", "حال‌وهوای ما", "خدمات"].map((title,index) => <button key={title} onClick={() => index === 2 ? changeView("services") : setStory(index === 0 ? 1 : 2)}><span className={cn("story-circle", index === 2 && "story-service")}>{index === 2 ? <Scissors size={21}/> : <img src={pictures[index === 0 ? 1 : 2]} width={50} height={50} alt=""/>}</span><span>{title}</span></button>)}</div>
        <div className="profile-tabs" role="tablist" aria-label="بخش‌های پروفایل نمونه">{([{ key:"posts", label:"نمونه‌کار", icon:Grid3X3 },{ key:"services", label:"خدمات", icon:Scissors },{ key:"calendar", label:"نوبت‌ها", icon:CalendarDays }] as const).map(tab => <button key={tab.key} role="tab" id={`tab-${tab.key}`} aria-controls={`panel-${tab.key}`} aria-selected={view===tab.key} onClick={() => changeView(tab.key)}><tab.icon size={15}/>{tab.label}</button>)}</div>
        <m.div key={view} initial={{ opacity: 0, y: reducedMotion ? 0 : 5 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: .18 }} className="profile-content" id={`panel-${view}`} role={view === "messages" ? undefined : "tabpanel"} aria-labelledby={view === "messages" ? undefined : `tab-${view}`}>
          {view === "posts" && <><div className="post-grid">{[...pictures, pictures[1], pictures[2], pictures[0]].map((src,index) => <button key={index} aria-label={`دیدن نمونه‌کار ${fa(index+1)}`} onClick={() => setStory(index%3)}><img src={src} width={150} height={180} alt={titles[index%3]}/>{index===0 && <span><Heart size={13}/></span>}</button>)}</div><p className="demo-hint">روی «خدمات» بزن و رزرو نمونه را امتحان کن.</p></>}
          {view === "services" && <div className="service-list"><p className="panel-caption">خدمات دلخواهت را انتخاب کن</p>{services.map(service => <button className={cn("service-row", selected.includes(service.id) && "selected")} aria-pressed={selected.includes(service.id)} onClick={() => toggle(service.id)} key={service.id}><span className="service-check">{selected.includes(service.id) ? <Check size={14}/> : <Plus size={14}/>}</span><span className="grow text-start"><b>{service.name}</b><small>{fa(service.minutes)} دقیقه · بیعانه {fa(service.depositPercent)}٪</small></span><span className="service-price">{toman(service.priceRial)}<small>تومان</small></span></button>)}<div className="selection-summary" aria-live="polite"><span>{fa(summary.minutes)} دقیقه</span><b>{toman(summary.total)} تومان</b></div><Button className="w-full" disabled={!selected.length} onClick={() => changeView("calendar")}>انتخاب زمان <ArrowLeft/></Button></div>}
          {view === "calendar" && <div className="calendar-panel"><p className="panel-caption">زمان کافی برای {fa(summary.minutes)} دقیقه خدمات</p><div className="day-options">{["شنبه، روز نمونه اول", "یکشنبه، روز نمونه دوم"].map((title,index) => <button aria-pressed={day===index} className={cn(day===index && "active")} key={title} onClick={() => {setDay(index);setSlot(null);}}>{title.split("،")[0]}</button>)}</div><div className="time-options">{slots.map(start => <button aria-pressed={slot===start} className={cn(slot===start && "active")} onClick={() => setSlot(start)} key={start}>{clock(start)}</button>)}</div>{!selected.length && <p className="text-xs text-muted-foreground">اول یک خدمت انتخاب کن.</p>}<Button className="w-full" disabled={slot===null} onClick={() => setCheckout(true)}>دیدن جزئیات رزرو <ChevronLeft/></Button><p className="demo-hint">زمان‌های نمونه؛ نوبتی در تقویم واقعی ثبت نمی‌شود.</p></div>}
          {view === "messages" && <div className="messages-panel"><p className="panel-caption">گفت‌وگوی نمایشی با آراد</p><div className="chat-bubble">سلام! مدل مدنظرت رو بفرست تا پیش از نوبت هماهنگ کنیم.</div><div className="local-messages" aria-live="polite">{messages.map((message,index) => <div className="chat-bubble outgoing" key={index}>{message}</div>)}</div><form onSubmit={event => {event.preventDefault();if(draft.trim()){setMessages(current => [...current,draft.trim()]);setDraft("");}}} className="chat-form"><input aria-label="پیام نمایشی" placeholder="یک پیام نمونه بنویس…" maxLength={300} value={draft} onChange={event=>setDraft(event.target.value)}/><Button size="icon" aria-label="افزودن پیام به نمونه" disabled={!draft.trim()}><Send/></Button></form><p className="demo-hint">پیام فقط در این پیش‌نمایش دیده می‌شود و ارسال نمی‌شود.</p></div>}
        </m.div>
        <div className="profile-bottom">{([{key:"posts",icon:UserRound,label:"پروفایل"},{key:"services",icon:Scissors,label:"خدمات"},{key:"calendar",icon:CalendarDays,label:"تقویم"},{key:"messages",icon:MessageCircle,label:"پیام‌ها"}] as const).map(item=><button key={item.key} onClick={()=>changeView(item.key)} aria-label={item.label} aria-pressed={view===item.key} className={cn(view===item.key&&"active")}><item.icon size={19}/></button>)}</div>
      </div>
      <div className="floating-note"><span className="note-icon"><Check size={19}/></span><div><b>از دیدن نمونه‌کار تا گرفتن نوبت</b><span>همه‌چیز، در صفحه‌ی خودت.</span></div></div>
    </div>
    <Dialog open={story!==null} onOpenChange={open=>{if(!open)setStory(null);}}><DialogContent className="max-w-sm"><DialogTitle className="mb-1 pe-8 text-xl font-bold">{story===null?"":titles[story]}</DialogTitle><DialogDescription className="mb-5 text-sm text-muted-foreground">تصویرسازی نمونه؛ متعلق به کسب‌وکار واقعی نیست.</DialogDescription>{story!==null&&<img className="max-h-[55vh] w-full rounded-2xl object-cover" src={pictures[story]} width={300} height={360} alt={titles[story]}/>}<Button className="mt-4 w-full" onClick={()=>{setStory(null);changeView("services");}}>دیدن خدمات این صفحه</Button></DialogContent></Dialog>
    <Dialog open={checkout} onOpenChange={open=>{setCheckout(open);if(!open)setCompleted(false);}}><DialogContent><DialogTitle className="pe-8 text-2xl font-bold">{completed?"این، مسیر یک نوبت بود.":"قبل از رزرو، همه‌چیز روشنه."}</DialogTitle><DialogDescription className="mt-2 text-sm text-muted-foreground">رزرو آزمایشی است؛ پرداخت یا نوبت واقعی ثبت نمی‌شود.</DialogDescription>{completed?<div className="py-8 text-center"><Check className="mx-auto mb-4 text-primary" size={40}/><p>مشتری خدمت و زمان را انتخاب می‌کند؛ آرایشگر دقیقاً می‌داند چه کاری، چه ساعتی و برای چه مدتی در تقویمش قرار می‌گیرد.</p><Button className="mt-6" onClick={()=>setCheckout(false)}>برگشت به نمونه</Button></div>:<><div className="booking-detail"><span>آراد استودیو · {day===0?"شنبه":"یکشنبه"}</span><b>{slot===null?"":clock(slot)} تا {slot===null?"":clock(slot+summary.minutes)}</b></div><dl className="quote-list"><div><dt>جمع خدمات</dt><dd>{toman(summary.total)} تومان</dd></div><div><dt>بیعانه‌ی خدمات انتخابی</dt><dd>{toman(summary.deposit)} تومان</dd></div><div><dt>ضمانت نوبت (۳٪ مبلغ خدمات)</dt><dd>{toman(summary.fee)} تومان</dd></div><div><dt>باقی‌مانده‌ی خدمات</dt><dd>{toman(summary.total-summary.deposit)} تومان</dd></div><div className="quote-total"><dt>پرداخت هنگام رزرو</dt><dd>{toman(summary.payable)} تومان</dd></div></dl><p className="text-xs leading-7 text-muted-foreground">بیعانه بخشی از قیمت خدمات است، نه هزینه‌ی اضافه. شرایط لغو باید پیش از پرداخت واقعی به مشتری نشان داده شود.</p><Button className="mt-5 w-full" onClick={()=>setCompleted(true)}>پایان تجربه‌ی آزمایشی <Check/></Button></>}</DialogContent></Dialog>
  </LazyMotion>;
}
