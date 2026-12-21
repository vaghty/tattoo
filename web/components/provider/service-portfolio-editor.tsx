"use client";
import { useEffect, useRef, useState } from 'react';
import { ArrowDown, ArrowUp, ImageOff, Play } from 'lucide-react';
import type { MediaFeed, MediaItem, ServicePortfolio, ShopService } from '@/lib/api/contract';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { ProviderContext } from './shell';
import { useCommand } from './use-command';
import './service-portfolio.css';

type Guard = 'ready' | 'dirty' | 'blocked';
type API = ProviderContext['api'];
const limit = 12;

function Thumbnail({item}:{item:MediaItem}) {
  const [unavailable,setUnavailable]=useState(false);
  return item.mime==='video/mp4' ? <Play aria-hidden="true" size={18}/> : unavailable ? <ImageOff aria-hidden="true" size={18}/> :
    <img alt="" src={'/v1/provider/media/'+encodeURIComponent(item.media_id)} loading="lazy" decoding="async" onError={()=>setUnavailable(true)}/>;
}

export function ServicePortfolioEditor({api,service,onGuardChange}:{api:API;service:ShopService;onGuardChange:(value:Guard)=>void}) {
  const path='/v1/provider/service-portfolios/'+encodeURIComponent(service.id);
  const [saved,setSaved]=useState<ServicePortfolio|null>(null);
  const [items,setItems]=useState<MediaItem[]>([]);
  const [ids,setIDs]=useState<string[]>([]);
  const [cover,setCover]=useState('');
  const [error,setError]=useState<Error|null>(null);
  const [reading,setReading]=useState(true);
  const [revision,setRevision]=useState(0);
  const [notice,setNotice]=useState('');
  const command=useCommand(api);
  const heading=useRef<HTMLHeadingElement>(null);
  const dirty=Boolean(saved && (ids.join(' ')!==saved.post_ids.join(' ') || cover!==(saved.cover_post_id??'')));
  useEffect(()=>{heading.current?.focus()},[]);
  useEffect(()=>{
    onGuardChange(command.busy||command.unknown?'blocked':dirty?'dirty':'ready');
  },[command.busy,command.unknown,dirty,onGuardChange]);
  useEffect(()=>()=>onGuardChange('ready'),[onGuardChange]);
  useEffect(()=>{
    const controller=new AbortController();
    setReading(true);setError(null);
    const options={signal:controller.signal,fresh:true};
    void Promise.all([api.call<ServicePortfolio>(path,options),api.call<MediaFeed>('/v1/provider/content',options)])
      .then(([gallery,feed])=>{
        if(controller.signal.aborted)return;
        setSaved(gallery);setItems(feed.items.filter(item=>item.kind==='post'));
        setIDs(gallery.post_ids);setCover(gallery.cover_post_id??'');
      })
      .catch(cause=>{if(!controller.signal.aborted&&cause instanceof Error)setError(cause)})
      .finally(()=>{if(!controller.signal.aborted)setReading(false)});
    return ()=>controller.abort();
  },[api,path,revision]);
  function toggle(id:string,checked:boolean) {
    setNotice('');
    setIDs(old=>checked?[...old,id]:old.filter(value=>value!==id));
    if(!checked&&cover===id)setCover('');
  }
  function move(index:number,step:number) {
    setNotice('');
    setIDs(old=>{
      const after=[...old];const next=index+step;
      if(next<0||next>=after.length)return old;
      [after[index],after[next]]=[after[next],after[index]];
      return after;
    });
  }
  async function save() {
    if(!saved?.version||(!dirty&&!command.unknown))return;
    if(command.unknown ? await command.retry() : await command.run(path,{method:'PATCH',version:saved.version,body:{post_ids:ids,...(cover?{cover_post_id:cover}:{})}})){
      setNotice('نمونه‌کارهای خدمت ذخیره شدند.');
      setRevision(value=>value+1);
    }
  }
  const locked=reading||command.busy||command.unknown;
  const byID=new Map(items.map(item=>[item.id,item]));
  const label=(item:MediaItem,index:number)=>item.caption || ('نمونه‌کار '+(index+1).toLocaleString('fa-IR'));
  const coverable=ids.map(id=>byID.get(id)).filter(item=>item&&!item.archived&&item.mime!=='video/mp4');
  return <section className="service-portfolio-editor" aria-labelledby="gallery-editor-heading">
    <h3 id="gallery-editor-heading" tabIndex={-1} ref={heading}>نمونه‌کارهای این خدمت</h3>
    <p>تا ۱۲ پست از صفحهٔ خودت انتخاب کن. پست‌ها همچنان در ویترین اصلی هم هستند.</p>
    <RequestState error={error??command.error} pending={reading} retry={command.unknown?()=>void save():undefined}/>
    {notice&&<p role="status">{notice}</p>}
    {error&&!reading&&<Button type="button" variant="outline" onClick={()=>setRevision(value=>value+1)}>خواندن دوبارهٔ نمونه‌کارها</Button>}
    {!error&&saved&&<form onSubmit={event=>{event.preventDefault();void save()}}>
      <fieldset disabled={locked}>
        <legend>انتخاب از پست‌ها</legend>
        {items.length ? <div className="service-portfolio-picks">{items.map((item,index)=>
          (ids.includes(item.id)||!item.archived)&&<label key={item.id}>
            <input type="checkbox" checked={ids.includes(item.id)} disabled={!ids.includes(item.id)&&ids.length>=limit}
              onChange={event=>toggle(item.id,event.target.checked)}/>
            <span className="service-portfolio-thumbnail"><Thumbnail item={item}/></span>
            <span>{label(item,index)}{item.archived?' (بایگانی)':''}</span>
          </label>
        )}</div>:<p>هنوز پستی برای انتخاب نداری.</p>}
        {ids.length>0&&<>
          <h4>ترتیب نمایش و کاور</h4>
          <ol className="service-portfolio-order">{ids.map((id,index)=>{
            const item=byID.get(id);
            if(!item)return null;
            return <li key={id}><span>{label(item,items.indexOf(item))}</span>
              <Button type="button" variant="outline" size="icon" disabled={index===0} aria-label={'بالاتر بردن '+label(item,items.indexOf(item))} onClick={()=>move(index,-1)}><ArrowUp size={16}/></Button>
              <Button type="button" variant="outline" size="icon" disabled={index===ids.length-1} aria-label={'پایین‌تر بردن '+label(item,items.indexOf(item))} onClick={()=>move(index,1)}><ArrowDown size={16}/></Button>
            </li>;
          })}</ol>
          <label>کاور خدمت<select value={cover} onChange={event=>{setCover(event.target.value);setNotice('')}}>
            <option value="">اولین عکس قابل نمایش</option>
            {cover&&!coverable.some(item=>item?.id===cover)&&<option value={cover}>کاور بایگانی؛ فعلاً اولین عکس</option>}
            {coverable.map(item=>item&&<option key={item.id} value={item.id}>{label(item,items.indexOf(item))}</option>)}
          </select></label>
        </>}
      </fieldset>
      <div className="action-row">
        {command.unknown ? <Button type="submit" disabled={command.busy}>بررسی نتیجهٔ همان درخواست</Button>
          :<Button type="submit" disabled={locked||!dirty}>ذخیرهٔ نمونه‌کارهای خدمت</Button>}
        {!dirty&&!locked&&<Button asChild variant="outline"><a href={'/provider/profile/?portfolio_service='+encodeURIComponent(service.id)}>ساخت نمونه‌کار تازه</a></Button>}
      </div>
      {command.error&&!command.unknown&&<Button type="button" variant="ghost" onClick={()=>{
        if(dirty&&!window.confirm('تغییرات ذخیره‌نشده کنار گذاشته شوند؟'))return;
        command.clear();setRevision(value=>value+1);
      }}>خواندن نسخهٔ تازه</Button>}
    </form>}
  </section>;
}
