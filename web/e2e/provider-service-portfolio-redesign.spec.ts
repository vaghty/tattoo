import { expect, test } from '@playwright/test';
import type { MediaFeed, MediaItem, ServicePortfolioEdit } from '../lib/api/contract';
import { premiumFixture, workspace } from './helpers/premium-fixture';

const item = (id: string, caption: string, serviceIDs?: string[]): MediaItem => ({
  id, media_id:'asset-'+id, kind:'post', caption, archived:false, version:1,
  created_at:'2026-11-02T10:00:00Z', expires_at:null, ...(serviceIDs?{service_ids:serviceIDs}:{}),
});
const first=item('one','مدل اول',['hair']);
const second=item('two','مدل دوم');
const [hair,beard]=workspace.document.services;
const feed: MediaFeed={avatar_media_id:'',version:1,items:[first,second]};

test('post can be linked to two services without uploading again',async({page})=>{
  await premiumFixture(page);
  await page.setViewportSize({width:320,height:844});
  let write: unknown=null;
  let uploads=0;
  let selected=first;
  await page.route('**/v1/provider/content',route=>route.fulfill({json:{...feed,items:[selected,second]}}));
  await page.route('**/v1/provider/media',route=>{uploads++;return route.fulfill({status:500})});
  await page.route('**/v1/provider/content/one',route=>{
    expect(route.request().method()).toBe('PATCH');
    expect(route.request().headers()['if-match']).toBe('"1"');
    write=route.request().postDataJSON();
    selected={...selected,version:2,service_ids:['hair','beard']};
    return route.fulfill({json:{id:'one',version:2,deleted:false}});
  });
  await page.goto('/provider/profile/');
  await page.getByRole('button',{name:'ویرایش نمونه‌کار مدل اول'}).click();
  const post=page.getByRole('dialog');
  const services=post.getByRole('group',{name:'خدمات مرتبط'});
  await expect(services.getByRole('checkbox',{name:hair.name})).toBeChecked();
  await services.getByRole('checkbox',{name:beard.name}).check();
  await post.getByRole('button',{name:'ذخیره',exact:true}).click();
  await expect(post).toHaveCount(0);
  expect(write).toEqual({caption:'مدل اول',archived:false,service_ids:['hair','beard']});
  expect(uploads).toBe(0);
  await page.getByRole('button',{name:'ویرایش نمونه‌کار مدل اول'}).click();
  await expect(post.getByRole('checkbox',{name:beard.name})).toBeChecked();
});

test('service editor saves independent order and cover, and starts a preselected new post',async({page})=>{
  await premiumFixture(page);
  await page.setViewportSize({width:390,height:844});
  let gallery={service_id:'hair',version:4,post_ids:['one'],cover_post_id:'one'};
  const writes: { key:string; version:string; body:ServicePortfolioEdit }[]=[];
  await page.route('**/v1/provider/content',route=>route.fulfill({json:feed}));
  await page.route('**/v1/provider/service-portfolios/hair',route=>{
    const rq=route.request();
    if(rq.method()==='GET') return route.fulfill({json:gallery});
    expect(rq.method()).toBe('PATCH');
    const body=rq.postDataJSON() as ServicePortfolioEdit;
    writes.push({key:rq.headers()['idempotency-key'],version:rq.headers()['if-match'],body});
    gallery={...gallery,...body,cover_post_id:body.cover_post_id??'',version:5};
    return route.fulfill({json:gallery});
  });
  await page.goto('/provider/services/');
  await page.getByRole('button',{name:'ویرایش '+hair.name}).click();
  await page.getByRole('button',{name:'نمونه‌کارهای این خدمت'}).click();
  const dialog=page.getByRole('dialog');
  const selected=dialog.getByRole('checkbox',{name:'مدل دوم'});
  await selected.check();
  await dialog.getByRole('button',{name:'بالاتر بردن مدل دوم'}).click();
  await dialog.getByLabel('کاور خدمت').selectOption('two');
  await dialog.getByRole('button',{name:'ذخیرهٔ نمونه‌کارهای خدمت'}).click();
  await expect(dialog.getByRole('status').filter({hasText:'نمونه‌کارهای خدمت ذخیره شدند.'})).toBeVisible();
  expect(writes).toEqual([{key:expect.any(String),version:'"4"',body:{post_ids:['two','one'],cover_post_id:'two'}}]);
  expect(await page.evaluate(()=>document.documentElement.scrollWidth <= innerWidth+1)).toBe(true);
  await dialog.getByRole('link',{name:'ساخت نمونه‌کار تازه'}).click();
  await expect(page.getByRole('dialog').getByRole('heading',{name:'نمونه‌کار تازه'})).toBeVisible();
  await expect(page.getByRole('dialog').getByRole('checkbox',{name:hair.name})).toBeChecked();
});
