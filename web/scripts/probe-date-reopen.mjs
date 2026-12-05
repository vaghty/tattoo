import { readFileSync, writeFileSync } from 'node:fs';
const path = 'e2e/mobile-forms.spec.ts';
let spec = readFileSync(path, 'utf8');
const prep = " const f=await fixture(page);await page.goto('/provider/calendar/?date='+date);";
if (!spec.includes(prep)) throw Error('Could not wire date probe before page load');
const start = ` await page.addInitScript(() => {
  const append = Element.prototype.append;
  Element.prototype.append = function (...nodes: (Node | string)[]) {
   const node = nodes[0];
   if (this === document.head && nodes.length === 1 && node instanceof HTMLScriptElement &&
       node.getAttribute('src') === '/offline-runtime.js') {
    Object.defineProperty(window, '__dateProbeReleasePwa', {
     configurable: true, value: () => append.call(document.head, node),
    });
    return;
   }
   append.apply(this, nodes);
  };
 });`;
spec = spec.replace(prep, start + '\n' + prep);
const beforeClose = " await page.getByRole('heading',{name:'تقویم نوبت‌ها'}).click();";
if (spec.split(beforeClose).length !== 2) throw Error('Ambiguous second-open point');
const scoped = process.argv[2] === 'negative' ? `
 const component = page.waitForRequest(req => new URL(req.url()).pathname === '/_next/static/chunks/date-picker-reload-probe.js');
 await page.evaluate(() => {
  const script = document.createElement('script');
  script.src = '/_next/static/chunks/date-picker-reload-probe.js';
  document.head.append(script);
 });
 await component;` : '';
const release = ` await page.waitForFunction(() => '__dateProbeReleasePwa' in window);
 const background = page.waitForRequest(req => new URL(req.url()).pathname === '/offline-runtime.js');
 await page.evaluate(() => (window as Window & { __dateProbeReleasePwa?: () => void }).__dateProbeReleasePwa?.());
 await background;`;
spec = spec.replace(beforeClose, release + scoped + '\n' + beforeClose);
writeFileSync(path, spec);
