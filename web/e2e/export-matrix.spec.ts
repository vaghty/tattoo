import {test,expect} from '@playwright/test';
import budgets from '../perf-budgets.json';
import {premiumFixture} from './helpers/premium-fixture';

const sizes = [[320,568],[360,800],[375,667],[390,844],[393,852],[412,915],
 [430,932],[640,820],[641,820],[760,820],[761,820],[768,1024],[1024,768],[1440,900],[1920,1080]] as const;

// Reflow probe. This does not certify fresh navigation or authorization at every size.
for (const path of Object.keys(budgets.routes)) {
 test('export shell reflow '+path, async ({page})=>{
  test.skip(process.env.PLAYWRIGHT_EXPORT!=='1','Requires static export interception');
  await page.setViewportSize({width:320,height:568});
  await premiumFixture(page);
  await page.route('**/*',route=>{
   const url=new URL(route.request().url());
   return url.origin===new URL(test.info().project.use.baseURL!).origin ? route.fallback() : route.abort();
  });
  const response=await page.goto(path);
  expect(response?.ok()).toBe(true);
  await expect(page.locator('body')).toContainText(/\S/);
  await page.evaluate(()=>document.fonts.ready);
  for (const [width,height] of sizes){
   await page.setViewportSize({width,height});
   await page.evaluate(()=>new Promise<void>(done=>requestAnimationFrame(()=>requestAnimationFrame(()=>done()))));
   const metrics=await page.evaluate(()=>({url:location.pathname,overflow:document.documentElement.scrollWidth-innerWidth}));
   expect.soft(metrics.overflow, path+' at '+width+' rendered '+metrics.url).toBeLessThanOrEqual(1);
  }
 });
}
