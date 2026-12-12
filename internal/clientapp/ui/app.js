'use strict';
const el=id=>document.getElementById(id);
let token=location.hash.slice(1)||sessionStorage.getItem('vpn20-token')||'';
if(token){sessionStorage.setItem('vpn20-token',token);history.replaceState(null,'',location.pathname);}
let state=null,busy=false,dirty=false,stream=null,scanFrame=0,renderedVersion='';
async function api(payload){
 const response=await fetch('/api',{method:payload?'POST':'GET',headers:{Authorization:'Bearer '+token,'Content-Type':'application/json'},body:payload?JSON.stringify(payload):undefined});
 if(response.status===401)throw Error('Mở lại VPN20 Client từ menu ứng dụng bằng quyền quản trị.');
 const next=await response.json();if(!response.ok)throw Error(next.error||'Không thực hiện được.');state=next;render();
}
function render(){
 if(!state)return;
 if(renderedVersion && state.version && state.version!==renderedVersion && !busy && !dirty && el('enroll').hidden){location.reload();return;}
 if(!renderedVersion)renderedVersion=state.version||'';
 el('connection').dataset.state=state.connected?'connected':state.active?'connecting':'idle';
 const update=state.update||{};
 const maintenance=!!update.busy&&['installing','restarting','rolling_back'].includes(update.phase);
 if(!busy)el('auto-update').checked=update.enabled!==false;el('auto-update').disabled=busy;
 el('update-status').textContent=(state.version?'VPN20 '+state.version+' · ':'')+(update.message||'Tự kiểm tra phiên bản mới.');
 el('check-update').disabled=busy||!!update.busy;
 el('install-update').hidden=!update.latest||!!update.busy;el('install-update').disabled=busy;
 const selected=state.servers.find(s=>s.id===state.selected);
 el('servers').replaceChildren();
 for(const server of state.servers){const row=document.createElement('div');row.className='server-row';const button=document.createElement('button');button.className='server';button.setAttribute('aria-pressed',String(server.id===state.selected));const label=document.createElement('span');label.textContent=server.name;button.append(label);if(server.id===state.active){const badge=document.createElement('small');badge.textContent='Đang dùng';button.append(badge);}button.disabled=busy;button.onclick=()=>act({action:'select',id:server.id},true);const remove=document.createElement('button');remove.className='remove';remove.textContent='Xóa';remove.setAttribute('aria-label','Xóa '+server.name);remove.disabled=busy;remove.onclick=()=>{if(confirm('Xóa hồ sơ “'+server.name+'” khỏi thiết bị này?'+(server.id===state.active?' VPN sẽ ngắt và không tự chuyển sang Server khác.':'')+' Máy chủ và các Server khác được giữ nguyên.'))act({action:'remove',id:server.id},true);};row.append(button,remove);el('servers').append(row);}
 if(!state.servers.length)el('servers').textContent='Chưa có server. Thêm bằng QR hoặc gói mời.';
 el('current').textContent=selected?.name||'Chưa có server';
 const activeName=state.servers.find(s=>s.id===state.active)?.name;
 el('status').textContent=state.connected?'Đã kết nối'+(state.active!==state.selected?': '+activeName:'')+' · '+(state.path==='direct'?'Trực tiếp':'Qua relay'):state.active?'Đang kết nối lại: '+activeName:'Chưa kết nối';
 if(!dirty)el('internet').checked=selected?.internet||false;
 if(!busy)el('auto').checked=state.auto;
 const switching=state.active&&state.active!==state.selected;
 el('connect').textContent=busy?'Đang thực hiện…':switching?'Chuyển và kết nối':'Kết nối';
 el('connect').disabled=busy||maintenance||!selected;el('disconnect').hidden=!state.active;el('disconnect').disabled=busy;
 el('internet').disabled=busy||maintenance||!selected;el('auto').disabled=busy||maintenance;el('add').disabled=busy||maintenance;
 el('mode').textContent=switching?'Bấm Kết nối để chuyển server.':el('internet').checked?'Internet và mạng riêng qua server.':'Internet dùng mạng hiện tại.';
 if(state.error)el('feedback').textContent=state.error;
}
async function act(payload,reset=false){if(busy)return false;busy=true;render();el('feedback').textContent='';try{if(reset)dirty=false;await api(payload);el('feedback').textContent=payload.action==='pair'?'Đã thêm server. Chọn Kết nối để sử dụng.':'';return true;}catch(error){el('feedback').textContent=error.message;return false;}finally{busy=false;render();}}
el('internet').onchange=()=>{dirty=true;render();};
el('auto').onchange=()=>act({action:'autostart',auto:el('auto').checked});
el('auto-update').onchange=()=>act({action:'auto-update',autoUpdate:el('auto-update').checked});
el('check-update').onclick=()=>act({action:'update-check'});
el('install-update').onclick=()=>act({action:'update-now'});
el('connect').onclick=()=>act({action:'connect',id:state.selected,internet:el('internet').checked},true);
el('disconnect').onclick=()=>act({action:'disconnect'});
el('add').onclick=()=>{el('enroll').hidden=false;el('name').focus();};
function stopCamera(){cancelAnimationFrame(scanFrame);if(stream)stream.getTracks().forEach(t=>t.stop());stream=null;el('camera').srcObject=null;el('camera').hidden=true;}
el('cancel').onclick=()=>{stopCamera();el('enroll').hidden=true;el('invite').value='';el('file').value='';};
el('file').onchange=async()=>{const file=el('file').files[0];if(!file)return;if(file.size>8192){el('feedback').textContent='Gói mời quá lớn.';return;}el('invite').value=await file.text();};
el('enroll').onsubmit=async event=>{event.preventDefault();stopCamera();if(!el('invite').value.trim()){el('feedback').textContent='Chọn gói mời, quét QR hoặc dán nội dung mã mời.';return;}if(await act({action:'pair',name:el('name').value,invite:el('invite').value},true)){el('invite').value='';el('file').value='';el('enroll').hidden=true;}};
el('scan').onclick=async()=>{
 if(!globalThis.BarcodeDetector){el('feedback').textContent='Trình duyệt chưa hỗ trợ quét QR. Dùng Chrome/Edge hoặc chọn gói mời JSON.';return;}
 try{stopCamera();stream=await navigator.mediaDevices.getUserMedia({video:{facingMode:'environment'}});el('camera').srcObject=stream;el('camera').hidden=false;await el('camera').play();const detector=new BarcodeDetector({formats:['qr_code']});
 const scan=async()=>{if(!stream)return;try{const codes=await detector.detect(el('camera'));if(codes.length){const raw=codes[0].rawValue;if(raw.length>8192)throw Error('QR quá lớn');el('invite').value=raw;stopCamera();el('feedback').textContent='Đã đọc QR. Bấm Thêm server.';return;}}catch{}scanFrame=requestAnimationFrame(scan);};scan();
 }catch{stopCamera();el('feedback').textContent='Không mở được camera. Cho phép camera hoặc dùng gói mời JSON.';}
};
async function refresh(){if(!busy){try{await api();}catch(error){el('feedback').textContent=error.message;}}}
refresh();setInterval(refresh,5000);window.addEventListener('pagehide',stopCamera);
