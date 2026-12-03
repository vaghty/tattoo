import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';
import jsQR from 'jsqr';
import { bookingQR, printableBookingCard } from '../lib/share-kit';

async function fixture(page:Page, tenant:boolean, published=true) {
  test.skip(process.env.PLAYWRIGHT_EXPORT!=='1','Static export with intercepted APIs only.');
  const writes:string[]=[];
  const origin=new URL(test.info().project.use.baseURL ?? 'http://127.0.0.1:3000').origin;
  await page.route('**/*',async route=>{
    const req=route.request(),url=new URL(req.url()),path=url.pathname;
    if(path.startsWith('/v1/')) {
      if(req.method()!=='GET')writes.push(path);
      if(path==='/v1/provider/profile')return route.fulfill({json:{id:'provider-share',realm:'provider',name:'آراد',phone:'+989120000000',version:1,csrf_token:'fixture',memberships:[]}});
      if(path==='/v1/provider/workspace')return route.fulfill({json:{id:'business-share',username:'arad-studio',version:1,published,public_url:tenant&&published?'https://arad-studio.vaghty.com/':undefined,document:{name:'آرایشگاه آراد',owner_name:'آراد',neighborhood:'تهران',address:'نشانی نمونه',services:[],week:[],exceptions:[]}}});
      if(path==='/v1/provider/content')return route.fulfill({json:{avatar_media_id:'',version:1,items:[]}});
      if(path==='/v1/provider/notifications')return route.fulfill({json:{items:[],unread_count:0,next_cursor:''}});
      return route.abort();
    }
    if(url.origin!==origin)return route.abort();
    const file=resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out','.'+decodeURIComponent(path)+(path.endsWith('/')?'index.html':''));
    if(!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out')+'/'))return route.abort();
    try {
      let body=await readFile(file);
      if(tenant&&extname(file)==='.html')body=Buffer.from(body.toString().replace('</head>','<script id="vaghty-site" type="application/json">{"apex_origin":"https://vaghty.com","request_origin":"https://vaghty.com","tenant_base_domain":"vaghty.com","tenant":false}</script></head>'));
      await route.fulfill({body,contentType:({'.html':'text/html','.js':'text/javascript','.css':'text/css','.svg':'image/svg+xml','.woff2':'font/woff2','.txt':'text/x-component'} as Record<string,string>)[extname(file)]||'application/octet-stream'});
    }catch{await route.fulfill({status:404,body:''})}
  });
  return {writes,origin};
}

for(const tenant of [false,true])test(`current ${tenant?'subdomain':'apex'} link decodes from the share QR`,async({page},info)=>{
  const {writes,origin}=await fixture(page,tenant);
  await page.setViewportSize({width:390,height:844});
  await page.goto('/provider/profile/');
  await page.getByRole('button',{name:'لینک رزرو و ابزار معرفی صفحه'}).click();
  const expected=tenant?'https://arad-studio.vaghty.com/':origin+'/business/@arad-studio';
  await expect(page.getByRole('textbox',{name:'آدرس صفحهٔ رزرو'})).toHaveValue(expected);
  await expect(page.getByRole('link',{name:'دیدن صفحه مثل مشتری'})).toHaveAttribute('href',expected);
  await page.getByText('ابزار رایگان معرفی صفحه',{exact:true}).click();
  await page.getByRole('button',{name:'ساخت کد QR'}).click();
  const qr=page.getByRole('img',{name:'کد QR صفحهٔ رزرو'});await expect(qr).toBeVisible();
  const pixels=await qr.evaluate(async element=>{
    const img=element as HTMLImageElement;await img.decode();
    const canvas=document.createElement('canvas');canvas.width=432;canvas.height=432;
    const ctx=canvas.getContext('2d')!;ctx.drawImage(img,0,0,432,432);
    return Array.from(ctx.getImageData(0,0,432,432).data);
  });
  expect(jsQR(new Uint8ClampedArray(pixels),432,432)?.data).toBe(expected);
  const downloadPromise=page.waitForEvent('download');
  await page.getByRole('button',{name:'دریافت کارت قابل چاپ'}).click();
  const download=await downloadPromise,card=await readFile((await download.path())!,'utf8');
  expect(download.suggestedFilename()).toBe('arad-studio-booking-card.svg');expect(card).toContain(expected);
  await page.evaluate(()=>Object.defineProperty(navigator,'clipboard',{configurable:true,value:{writeText:()=>Promise.reject(new Error('denied'))}}));
  await page.getByRole('button',{name:'کپی لینک رزرو'}).click();
  await expect(page.locator('.share-kit').getByRole('alert')).toContainText('متن را از کادر انتخاب و کپی کن');
  await page.getByRole('textbox',{name:'آدرس صفحهٔ رزرو'}).focus();
  expect(await page.getByRole('textbox',{name:'آدرس صفحهٔ رزرو'}).evaluate(el=>(el as HTMLInputElement).selectionEnd)).toBe(expected.length);
  expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);expect(writes).toEqual([]);
  await page.screenshot({path:info.outputPath('share-kit.png'),fullPage:true});
});

test('unpublished pages do not offer a customer-ready share kit',async({page})=>{
  await fixture(page,false,false);await page.goto('/provider/profile/');
  await expect(page.locator('main')).toContainText('پیش‌نویس صفحه');
  await expect(page.getByRole('button',{name:'لینک رزرو و ابزار معرفی صفحه'})).toHaveCount(0);
});

test('printable card escapes public text and QR rejects unsafe URLs',async({page})=>{
  const qr=await bookingQR('https://arad.vaghty.com/');
  const card=printableBookingCard('<script>alert(1)</script> & "barber"','https://arad.vaghty.com/?x=1&y=2',qr);
  expect(card).not.toContain('<script>');expect(card).toContain('&lt;script&gt;');expect(card).toContain('&amp;y=2');
  await page.setContent(printableBookingCard('W'.repeat(100),'https://'+'a'.repeat(30)+'.vaghty.com/',qr));
  const bounds=await page.locator('svg>g>text').evaluateAll(nodes=>nodes.map(node=>{const box=(node as SVGTextElement).getBBox();return {left:box.x,right:box.x+box.width,top:box.y,bottom:box.y+box.height}}));
  for(const box of bounds){expect(box.left).toBeGreaterThanOrEqual(32);expect(box.right).toBeLessThanOrEqual(688)}
  for(let i=0;i<5;i++)expect(bounds[i].bottom).toBeLessThan(bounds[i+1].top);
  await expect(bookingQR('javascript:alert(1)')).rejects.toThrow();
  await expect(bookingQR('https://secret:pass@arad.vaghty.com/')).rejects.toThrow();
});
