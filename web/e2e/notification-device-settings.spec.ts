import {expect, test} from '@playwright/test';
import {premiumFixture} from './helpers/premium-fixture';

const installation='12345678-1234-1234-1234-123456789012';
test('customer sees actual device status, disables only own binding, never triggers provider mock or browser permission', async ({page})=>{
  await page.setViewportSize({width:320,height:844});
  await premiumFixture(page);
  await page.addInitScript(id=>{
    localStorage.setItem('barbers-notification-installation',id);
    let prompts=0;
    Object.defineProperty(window,'__testPushPermissionPrompts',{get:()=>prompts,configurable:true});
    Object.defineProperty(Notification,'requestPermission',{value:()=>{prompts++;throw new Error('No permission prompt on settings load')},configurable:true});
  },installation);
  const hits:{realm:string;method:string;body?:unknown}[]=[];
  let registered=true;
  await page.route(/\/v1\/(customer|provider)\/notification-devices$/,route=>{
    const realm=new URL(route.request().url()).pathname.split('/')[2],method=route.request().method();
    hits.push({realm,method,body:method==='DELETE'?route.request().postDataJSON():undefined});
    if(realm!=='customer')return route.abort();
    if(method==='DELETE'){registered=false;return route.fulfill({json:{registered:false}})}
    return route.fulfill({json:{mock_enabled:false,remote_enabled:false,devices:registered?[{installation_id:installation,transport:'fcm',permission:'granted'}]:[]}});
  });
  await page.route(/\/v1\/(provider|customer)\/notifications\?/,route=>route.fulfill({json:{items:[],unread_count:0,next_cursor:''}}));
  await page.goto('/account/');
  await expect(page.getByRole('button',{name:'اعلان‌ها',exact:true})).toBeVisible();
  expect(hits).toHaveLength(0);
  await page.getByRole('button',{name:'اعلان‌ها',exact:true}).click();
  await page.getByRole('button',{name:'افزودن دستگاه'}).click();
  const dialog=page.getByRole('dialog',{name:'اعلان‌ها'});
  await expect(dialog.getByText('این دستگاه ثبت شده است، اما ارسال واقعی در این نسخه فعال نیست.',{exact:false})).toBeVisible();
  await expect(dialog.getByRole('button',{name:'آزمایش اعلان داخل برنامه',exact:true})).toHaveCount(0);
  await dialog.getByRole('button',{name:'غیرفعال کردن این دستگاه'}).click();
  await expect(dialog.getByRole('status').filter({hasText:'اعلان این دستگاه غیرفعال شد'})).toBeVisible();
  expect(hits).toEqual([{realm:'customer',method:'GET',body:undefined},{realm:'customer',method:'DELETE',body:{installation_id:installation}},{realm:'customer',method:'GET',body:undefined}]);
  await page.keyboard.press('Escape');
  await expect(page.getByRole('button',{name:'اعلان‌ها',exact:true})).toBeVisible();
  expect(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth)).toBe(false);
  expect(await page.evaluate(()=>Reflect.get(window,'__testPushPermissionPrompts'))).toBe(0);
});
