import { chromium } from 'playwright';
import assert from 'node:assert/strict';
const browser = await chromium.launch();
try {
 const page = await browser.newPage();
 const errors=[];
 page.on('pageerror',e=>errors.push(String(e)));
 page.on('console',m=>{if(m.type()==='error')errors.push(m.text())});
 await page.goto('http://127.0.0.1:8097/search');
 await page.waitForFunction(()=>window.htmx?.version==='2.0.8');
 await page.getByRole('textbox',{name:'Search'}).fill('thinkpad');
 const response=page.waitForResponse(r=>r.url().includes('/search?q=thinkpad')&&r.request().headers()['hx-request']==='true');
 await page.getByRole('button',{name:'Search'}).click();
 assert.equal((await response).status(),200);
 await page.locator('#results').getByText('ThinkPad T14 (synthetic)').waitFor();
 assert.equal(await page.locator('#results article').count(),1);
 assert.equal(await page.locator('main form').count(),1);
 assert.deepEqual(errors,[]);
 const fallback=await browser.newPage({javaScriptEnabled:false});
 await fallback.goto('http://127.0.0.1:8097/search');
 await fallback.getByRole('textbox',{name:'Search'}).fill('DDR5');
 await fallback.getByRole('button',{name:'Search'}).click();
 await fallback.getByText('DDR5 32 GB (synthetic)').waitFor();
 assert.equal(await fallback.locator('#results article').count(),1);
 console.log('PASS: HTMX search, fragment replacement, console errors, no-JS fallback');
} finally {await browser.close()}
