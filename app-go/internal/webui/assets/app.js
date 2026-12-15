'use strict';
// JWT only in memory: never stored in cookies, localStorage or sessionStorage.
const $ = id => document.getElementById(id);
const panel = $('panel');
let session = null, view = 'inbox', busy = false;
const titles = {inbox:'Bandeja de entrada',sent:'Correos enviados',compose:'Redactar correo',users:'Usuarios',audit:'Auditoría'};
function el(tag, text, cls) { const n=document.createElement(tag); if(text!==undefined)n.textContent=String(text); if(cls)n.className=cls; return n; }
function button(text, action, cls='secondary') { const b=el('button',text,cls); b.type='button'; b.addEventListener('click',()=>run(action)); return b; }
function notice(text='',error=false,target='notice') { const n=$(target); n.textContent=text; n.classList.toggle('error',error); }
function fail(text) { throw new Error(text); }
function date(v) { const d=new Date(v); return Number.isNaN(d.getTime())?'—':d.toLocaleString('es-EC'); }
function reset(message='',error=false) { session=null; view='inbox'; panel.replaceChildren(); $('mailView').hidden=true; $('loginView').hidden=false; $('loginForm').reset(); $('profileName').textContent=''; $('profileRole').textContent=''; $('adminNav').hidden=true; notice(); notice(message,error,'loginNotice'); $('username').focus(); }
async function api(path, method='GET', body) {
 const headers={'Accept':'application/json'}; if(body!==undefined)headers['Content-Type']='application/json'; if(session)headers.Authorization='Bearer '+session.token;
 const ctrl=new AbortController(); const timer=setTimeout(()=>ctrl.abort(),5000);
 let res,data; try { res=await fetch(path,{method,headers,body:body===undefined?undefined:JSON.stringify(body),cache:'no-store',credentials:'same-origin',redirect:'error',signal:ctrl.signal}); data=await res.json(); } catch(e) { fail('No se pudo obtener respuesta del servidor. Comprueba la conexión y vuelve a intentar.'); } finally { clearTimeout(timer); }
 if(!res.ok){ if(res.status===401 && session && path!=='/api/login'){ reset('ERROR: sesión inválida o vencida. Inicia sesión de nuevo.',true); fail('Sesión inválida o vencida.'); } fail((data.error||'No se pudo completar la operación')+' (HTTP '+res.status+').'); }
 return data;
}
async function run(fn) { if(busy)return; busy=true; const buttons=()=>[...document.querySelectorAll('button')]; buttons().forEach(b=>b.disabled=true); try { await fn(); } catch(e){ if(session) notice('ERROR: '+e.message,true); else if(!$('loginNotice').textContent) notice('ERROR: '+e.message,true,'loginNotice'); } finally { busy=false; buttons().forEach(b=>b.disabled=false); } }
$('loginForm').addEventListener('submit',e=>{e.preventDefault();run(async()=>{notice('',false,'loginNotice');const username=$('username').value.trim().toLowerCase(),password=$('password').value; $('password').value=''; const result=await api('/api/login','POST',{username,password}); if(!result.token)fail('Respuesta de autenticación inválida.'); session=result; $('loginForm').reset(); $('loginView').hidden=true; $('mailView').hidden=false; $('profileName').textContent=result.username; $('profileRole').textContent=result.role==='admin'?'Administrador':'Empleado'; $('avatar').textContent=result.username.charAt(0).toUpperCase(); $('adminNav').hidden=result.role!=='admin'; await show('inbox');});});
$('logout').addEventListener('click',()=>run(async()=>{try{await api('/api/logout','POST');reset('Sesión cerrada correctamente.');}catch(e){reset('Sesión local cerrada. No se pudo confirmar la revocación en el servidor.',true);}}));
document.querySelectorAll('[data-view]').forEach(b=>b.addEventListener('click',()=>run(()=>show(b.dataset.view))));
$('refresh').addEventListener('click',()=>run(()=>show(view)));
async function show(next, message='') { if(!session)return; if(['users','audit'].includes(next)&&session.role!=='admin')fail('No tienes permiso para realizar esta operación.'); view=next; $('viewTitle').textContent=titles[next]; $('refresh').hidden=next==='compose'; document.querySelectorAll('[data-view]').forEach(b=>{b.classList.toggle('active',b.dataset.view===next); if(b.dataset.view===next)b.setAttribute('aria-current','page');else b.removeAttribute('aria-current');}); panel.replaceChildren(); notice(message); if(next==='compose'){compose();return;} if(next==='users'){await users();return;} if(next==='audit'){await audit();return;} const list=await api('/api/'+next); if(!list||!list.length){panel.append(el('p','Sin mensajes','empty'));return;} panel.append(el('p',list.length+' mensaje(s)','muted small')); for(const m of list){ const row=el('article',undefined,'message'+(next==='inbox'&&!m.read?' unread':''));const info=el('div',undefined,'message-info');info.append(el('div',m.subject,'msg-title'),el('div',(next==='inbox'?'De: '+m.sender:'Para: '+m.receiver)+' · '+date(m.timestamp),'meta'),el('div',m.read?'Leído':'No leído','meta'));const actions=el('div',undefined,'actions');actions.append(button('Leer',()=>read(m.id)),deleteButton('Eliminar',m.id));row.append(info,actions);panel.append(row); } }
async function read(id){const m=await api('/api/messages/'+encodeURIComponent(id)); panel.replaceChildren(); $('viewTitle').textContent='Leer correo'; notice(); const h=el('h2',m.subject); const meta=el('p','De: '+m.sender+' · Para: '+m.receiver+' · '+date(m.timestamp),'meta');const body=el('div',m.body,'body-text');panel.append(button('← Volver',()=>show(view)),h,meta,el('p',m.read?'Leído':'No leído','small muted'),body,deleteButton('Eliminar correo',id));}

function confirmDelete() {
 const dialog = $('deleteDialog');

 return new Promise(resolve => {
  dialog.returnValue = 'cancel';

  dialog.addEventListener('close', () => {
   resolve(dialog.returnValue === 'delete');
  }, { once: true });

  dialog.showModal();
 });
}

function deleteButton(text, id) {
 const b = el('button', text, 'danger');
 b.type = 'button';

 b.addEventListener('click', async () => {
  if (busy || !session || $('deleteDialog').open) return;

  const confirmed = await confirmDelete();

  if (b.isConnected) b.focus();

  if (confirmed && session) {
   await run(() => remove(id));
  }
 });

 return b;
}

async function remove(id) {
 await api('/api/messages/' + encodeURIComponent(id), 'DELETE');
 await show(view, 'Correo eliminado de tu buzón.');
 $('viewTitle').focus();
}

function field(form,id,label,opts={}){const l=el('label',label);l.htmlFor=id;const f=el(opts.textarea?'textarea':'input');f.id=id;f.required=true;Object.entries(opts).forEach(([k,v])=>{if(k!=='textarea')f[k]=v;});form.append(l,f);return f;}
function submit(form,text,action){const b=el('button',text,'primary');b.type='submit';const wrap=el('div',undefined,'form-actions');wrap.append(b);form.append(wrap);form.addEventListener('submit',e=>{e.preventDefault();run(action);});}
function compose(){
 const form=el('form');
 // Use our Spanish, accessible notices instead of the browser's native tooltips.
 // Keep required attributes for semantics; server validation remains unchanged.
 form.noValidate=true;
 const receiver=field(form,'receiver','Destinatario',{maxLength:32,placeholder:'Nombre de usuario'});
 const subject=field(form,'subject','Asunto',{maxLength:150});
 const body=field(form,'body','Mensaje',{textarea:true,maxLength:10000});
 for(const input of [receiver,subject,body]){
  input.addEventListener('input',()=>{
   if(input.getAttribute('aria-invalid')==='true'){
    input.removeAttribute('aria-invalid');
    input.removeAttribute('aria-describedby');
    notice();
   }
  });
 }
 function invalid(input,message){
  input.setAttribute('aria-invalid','true');
  input.setAttribute('aria-describedby','notice');
  input.focus();
  fail(message);
 }
 submit(form,'Enviar correo',async()=>{
  notice();
  for(const input of [receiver,subject,body]){
   input.removeAttribute('aria-invalid');
   input.removeAttribute('aria-describedby');
  }
  const r=receiver.value.trim().toLowerCase(),s=subject.value.trim(),b=body.value.trim();
  if(!r)invalid(receiver,'Ingresa un destinatario.');
  if(!/^[a-z0-9_.-]{1,32}$/.test(r))invalid(receiver,'Nombre de destinatario inválido. Usa letras, números, puntos, guiones o guiones bajos.');
  if(!s)invalid(subject,'El asunto es obligatorio. Completa el campo para continuar.');
  if(!b)invalid(body,'El mensaje no puede estar vacío. Escribe el contenido para continuar.');
  if(s.length>150)invalid(subject,'El asunto debe tener como máximo 150 caracteres.');
  if(b.length>10000)invalid(body,'El mensaje debe tener como máximo 10000 caracteres.');
  const check=await api('/api/recipients/'+encodeURIComponent(r)+'/exists');
  if(!check.exists)fail('El destinatario no existe. Revisa el usuario.');
  await api('/api/messages','POST',{receiver:r,subject:s,body:b});
  await show('sent','Correo enviado correctamente.');
 });
 form.querySelector('.form-actions').append(button('Cancelar',()=>show('inbox')));
 panel.append(form);
}
function table(headers,rows){const wrap=el('div',undefined,'table-scroll'),t=el('table'),head=el('thead'),tr=el('tr');headers.forEach(h=>{const th=el('th',h);th.scope='col';tr.append(th);});head.append(tr);const tb=el('tbody');rows.forEach(row=>{const r=el('tr');row.forEach(v => {
 const td = el('td');

 if (v instanceof Node) {
  td.append(v);
 } else {
  td.textContent = v ?? '—';
 }

 r.append(td);
});tb.append(r);});t.append(head,tb);wrap.append(t);return wrap;}
async function users(){const list=await api('/api/admin/users');panel.append(el('h2','Registrar empleado'));const f=el('form');const u=field(f,'newUser','Nuevo usuario',{maxLength:32,autocomplete:'off'}),p=field(f,'newPass','Contraseña',{type:'password',minLength:12,maxLength:128,autocomplete:'new-password'}),c=field(f,'confirmPass','Confirmar contraseña',{type:'password',minLength:12,maxLength:128,autocomplete:'new-password'});submit(f,'Registrar usuario',async()=>{notice();const username=u.value.trim().toLowerCase(),password=p.value;if(password!==c.value)fail('Las contraseñas no coinciden.');if(!/^[a-z0-9_.-]{1,32}$/.test(username))fail('Nombre de usuario inválido.');p.value='';c.value='';await api('/api/admin/users','POST',{username,password});await show('users','Empleado registrado correctamente.');});panel.append(f,el('h2','Usuarios registrados'),table(
    ['Usuario', 'Rol', 'Acciones'],
    (list || []).map(x => [
     x.username,
     x.role === 'admin' ? 'Administrador' : 'Empleado',
     x.username === session.username
         ? 'Cuenta actual'
         : deleteUserButton(x.username)
    ])
));}
async function audit(){const report=await api('/api/admin/activity'),m=report.metrics||{};const metrics=el('div',undefined,'metrics');for(const [k,v] of [['Operaciones',m.total],['Exitosas',m.successful],['Fallidas',m.failed],['Promedio (ms)',m.average_ms],['P95 (ms)',m.p95_ms]]){const item=el('div',undefined,'metric');item.append(el('span',k,'small'),el('strong',v??0));metrics.append(item);}panel.append(metrics,el('h2','Registro de actividad'),table(['Fecha','Usuario','Origen','Acción','Resultado','HTTP','ms'],(report.events||[]).slice().reverse().map(x=>[date(x.date),x.username,x.origin,x.action,x.result,x.status_code,x.duration_ms])));}
// Do not allow restoring a private screen from browser history after logout.
window.addEventListener('pagehide',()=>{session=null;panel.replaceChildren();$('mailView').hidden=true;$('loginView').hidden=false;$('loginForm').reset();});
window.addEventListener('pageshow',e=>{if(e.persisted)reset();});


function deleteUserButton(username) {
 const b = el('button', 'Eliminar', 'danger');
 b.type = 'button';

 b.setAttribute('aria-label', 'Eliminar usuario ' + username);

 b.addEventListener('click', async () => {
  const dialog = $('deleteUserDialog');

  if (busy || !session || session.role !== 'admin' || dialog.open) {
   return;
  }

  $('deleteUserDescription').textContent =
      '¿Deseas eliminar la cuenta de ' + username + '?';

  const confirmed = await new Promise(resolve => {
   dialog.returnValue = 'cancel';

   dialog.addEventListener('close', () => {
    resolve(dialog.returnValue === 'delete');
   }, { once: true });

   dialog.showModal();
  });

  if (b.isConnected) b.focus();

  if (confirmed && session && session.role === 'admin') {
   await run(async () => {
    await api(
        '/api/admin/users/' + encodeURIComponent(username),
        'DELETE'
    );

    await show('users', 'Usuario eliminado correctamente.');
    $('viewTitle').focus();
   });
  }
 });

 return b;
}