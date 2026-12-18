import {test,expect} from '@playwright/test';
import {premiumFixture,workspace} from './helpers/premium-fixture';
test('studio editor keeps the reference locked and hides the catalogue',async({page})=>{
 await page.setViewportSize({width:360,height:800});
 await premiumFixture(page);
 const studio={...workspace,business_type:'tattoo',published:false,document:{...workspace.document,name:'استودیو آبی',bio:'',services:[]}};
 await page.route('**/v1/provider/workspace*',route=>route.fulfill({json:studio}));
 await page.goto('/provider/setup/');
 await expect(page.getByRole('heading',{name:'پرسش‌های طراحی'})).toBeVisible({timeout:5000});
 await expect(page.getByText('خدمات',{exact:true})).toHaveCount(0);
 await expect(page.getByText(/تصویر طرح یا نمونه/)).toBeVisible();
 await expect(page.getByRole('button',{name:'انتشار'})).toBeDisabled();
 await page.getByLabel('پرسش‌ها را تأیید می‌کنم').check();
 await expect(page.getByRole('button',{name:'انتشار'})).toBeEnabled();
 if(process.env.STUDIO_SCREENSHOT)await page.screenshot({path:process.env.STUDIO_SCREENSHOT,fullPage:true});
});
