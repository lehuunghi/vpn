// Run with NODE_PATH pointing to an installed Playwright package.
const http = require('node:http');
const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert/strict');
const { chromium } = require('playwright');
const source = path.resolve(__dirname, '../../internal/clientapp/ui');
const state = { version:'1.8.0', update:{enabled:true,phase:'current',message:'Bạn đang dùng bản mới nhất.',busy:false}, servers: [{ id:'home', name:'Nhà riêng', internet:false }, { id:'office', name:'Văn phòng', internet:true }], selected:'home', active:'', connected:false, path:'disconnected', auto:true };
const server = http.createServer((req,res) => {
  if(req.url==='/api') {
    if(req.headers.authorization!=='Bearer test-token') { res.writeHead(401);res.end('{}');return; }
    let body='';req.on('data',b=>body+=b);req.on('end',()=>{
      if(body) {
        const r=JSON.parse(body);
        if(r.action==='select')state.selected=r.id;
        if(r.action==='connect'){state.selected=r.id;state.active=r.id;state.connected=true;state.path='relay';state.servers.find(s=>s.id===r.id).internet=r.internet;}
        if(r.action==='disconnect'){state.active='';state.connected=false;state.path='disconnected';}
        if(r.action==='autostart')state.auto=r.auto;
        if(r.action==='auto-update')state.update.enabled=r.autoUpdate;
        if(r.action==='update-check'){state.update.latest='1.8.1';state.update.message='Có bản mới 1.8.1.';}
        if(r.action==='update-now'){state.update.busy=true;state.update.phase='downloading';}
        if(r.action==='pair'){const id='new-'+state.servers.length;state.servers.push({id,name:r.name,internet:false});state.selected=id;}
        if(r.action==='remove'){state.servers=state.servers.filter(s=>s.id!==r.id);if(state.active===r.id){state.active='';state.connected=false;state.path='disconnected';}if(state.selected===r.id)state.selected=state.active||state.servers[0]?.id||'';}
      }
      res.setHeader('Content-Type','application/json');res.end(JSON.stringify(state));
    });return;
  }
  const filename={'/':'index.html','/app.js':'app.js','/app.css':'app.css'}[req.url];
  if(!filename){res.writeHead(404);res.end();return;}
  res.setHeader('Content-Type',filename.endsWith('.css')?'text/css':filename.endsWith('.js')?'text/javascript':'text/html');res.end(fs.readFileSync(path.join(source,filename)));
});
(async()=>{
 await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
 const browser=await chromium.launch({headless:true});
 try{
  const page=await browser.newPage({viewport:{width:1000,height:800}});const errors=[];page.on('pageerror',e=>errors.push(e.message));
  await page.goto(`http://127.0.0.1:${server.address().port}/#test-token`);
  await page.getByRole('button',{name:'Nhà riêng',exact:true}).waitFor();assert.equal(new URL(page.url()).hash,'');
  await page.locator('#auto-update').uncheck();await page.waitForFunction(()=>!document.querySelector('#auto-update').disabled);assert.equal(state.update.enabled,false);
  await page.locator('#check-update').click();await page.locator('#install-update').waitFor({state:'visible'});assert.equal(state.update.latest,'1.8.1');
  await page.locator('#install-update').click();await page.waitForFunction(()=>document.querySelector('#install-update').hidden);assert.equal(state.update.phase,'downloading');
  state.update={enabled:true,busy:false,phase:'current',message:'Bạn đang dùng bản mới nhất.'};
  await page.getByRole('button',{name:'Kết nối',exact:true}).click();await page.getByText('Đã kết nối · Qua relay',{exact:true}).waitFor();
  await page.getByRole('button',{name:'Văn phòng',exact:true}).click();await page.getByRole('button',{name:'Chuyển và kết nối',exact:true}).waitFor();
  assert.equal(state.active,'home');assert.equal(await page.locator('#internet').isChecked(),true);
  await page.getByRole('button',{name:'Chuyển và kết nối',exact:true}).click();await page.waitForFunction(()=>document.getElementById('current').textContent==='Văn phòng'&&document.getElementById('connect').textContent==='Kết nối');assert.equal(state.active,'office');
  await page.getByRole('button',{name:'+ Thêm server',exact:true}).click();await page.locator('#name').fill('Linux thử nghiệm');await page.locator('#invite').fill('{"version":1,"platform":"client"}');await page.getByRole('button',{name:'Thêm server',exact:true}).click();await page.getByRole('button',{name:'Linux thử nghiệm',exact:true}).waitFor();
  assert.equal(state.servers.length,3);assert.equal(state.active,'office');assert.equal(state.servers[2].internet,false);
  const out=process.env.VPN20_UI_SCREENSHOT;if(out)await page.screenshot({path:out,fullPage:true});
  for(const width of [650,390,320]){await page.setViewportSize({width,height:900});assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),'layout overflow at '+width);}
  await page.getByRole('button',{name:'Ngắt kết nối',exact:true}).click();await page.getByText('Chưa kết nối',{exact:true}).waitFor();assert.equal(state.active,'');assert.deepEqual(errors,[]);
  await page.getByRole('button',{name:'Văn phòng',exact:true}).click();await page.getByRole('button',{name:'Kết nối',exact:true}).click();await page.getByText('Đã kết nối · Qua relay',{exact:true}).waitFor();
  page.once('dialog',d=>d.dismiss());await page.getByRole('button',{name:'Xóa Linux thử nghiệm',exact:true}).click();assert.equal(state.servers.length,3);
  page.once('dialog',d=>d.accept());await page.getByRole('button',{name:'Xóa Linux thử nghiệm',exact:true}).click();await page.getByRole('button',{name:'Linux thử nghiệm',exact:true}).waitFor({state:'detached'});assert.equal(state.active,'office');
  page.once('dialog',d=>d.accept());await page.getByRole('button',{name:'Xóa Văn phòng',exact:true}).click();await page.getByText('Chưa kết nối',{exact:true}).waitFor();assert.equal(state.active,'');assert.equal(state.selected,'home');
  page.once('dialog',d=>d.accept());await page.getByRole('button',{name:'Xóa Nhà riêng',exact:true}).click();await page.getByText('Chưa có server',{exact:true}).waitFor();assert.equal(state.servers.length,0);assert.equal(await page.getByRole('button',{name:'Kết nối',exact:true}).isDisabled(),true);assert.deepEqual(errors,[]);
  console.log('PASS: selection, switching, Internet options, enrollment, token cleanup, disconnect, responsive layout, confirmed deletion of inactive/active/last server');
 }finally{await browser.close();server.close();}
})().catch(e=>{console.error(e);server.close();process.exitCode=1;});
