const $=i=>document.getElementById(i),T=new URLSearchParams(location.search).get('t'),H={'X-Token':T,'Content-Type':'application/json'}
let st={items:[]},sel=new Set
const gb=n=>{let i=0;while(n>=1024&&i<4){n/=1024;i++}return n.toLocaleString('es',{maximumFractionDigits:i>2?1:0})+' '+['B','KB','MB','GB','TB'][i]}
const el=(t,p={},...c)=>{const e=Object.assign(document.createElement(t),p);e.append(...c);return e}
new EventSource('/api/alive?t='+T)
function msg(t,bad){$('msg').textContent=t;$('msg').className=bad?'bad':''}
function sum(){const n=(st.items||[]).filter(i=>sel.has(i.id)).reduce((a,i)=>a+i.size,0)
 $('sum').textContent=st.busy=='scan'?'Analizando…':st.busy=='clean'?'Limpiando…':st.busy=='update'?'Actualizando…':gb(n)+' para liberar'
 $('go').textContent=n?'Limpiar '+gb(n):'Limpiar';$('go').disabled=!!st.busy||!n;$('re').disabled=$('days').disabled=$('upd').disabled=!!st.busy}
function draw(){const L=$('list');L.replaceChildren()
 for(const c of st.cats||[]){const its=(st.items||[]).filter(i=>i.cat==c);if(!its.length)continue
  const free=its.filter(i=>!i.blocked&&!i.manual),all=el('input',{type:'checkbox',disabled:!free.length||!!st.busy})
  const sync=()=>{const k=free.filter(i=>sel.has(i.id)).length;all.checked=k>0&&k==free.length;all.indeterminate=k>0&&k<free.length;sum()}
  const S=el('section',{},el('label',{},all,el('span',{textContent:c}),el('b',{textContent:gb(its.reduce((a,i)=>a+i.size,0))})))
  const boxes=[]
  for(const i of its){const b=el('input',{type:'checkbox',checked:sel.has(i.id),disabled:!!i.blocked||!!st.busy})
   b.onchange=()=>{b.checked?sel.add(i.id):sel.delete(i.id);sync()};if(!i.blocked&&!i.manual)boxes.push([b,i.id])
   const t=el('span',{textContent:i.name},el('small',{textContent:i.path}))
   const n=[i.idleDays>=0?(i.idleDays?`Proyecto sin tocar hace ${i.idleDays} días`:'Proyecto usado hoy'):'',i.note].filter(Boolean).join(' · ')
   if(n)t.append(el('small',{textContent:n}));if(i.blocked)t.append(el('small',{className:'blk',textContent:i.blocked}))
   S.append(el('label',{},b,t,el('b',{textContent:gb(i.size)})))}
  all.onchange=()=>{for(const[b,id]of boxes){b.checked=all.checked;all.checked?sel.add(id):sel.delete(id)}sync()}
  L.append(S);sync()}
 sum()}
async function poll(was){try{const r=await fetch('/api/state',{headers:H});if(!r.ok)throw 0;st=await r.json()}catch{return msg('La aplicación se cerró. Volvé a abrirla.',1)}
 $('disk').textContent=`Libre en el disco: ${gb(st.free)} de ${gb(st.total)}`;$('days').value=st.days
 if(st.busy){msg(st.progress||'…');$('msg').className='run';sum();return setTimeout(poll,400,st.busy)}
 if(was=='scan'){sel=new Set((st.items||[]).filter(i=>i.selected).map(i=>i.id));msg(st.items?.length?'':'No se encontró nada para limpiar.')}
 if(was=='update'){if(st.updated)return msg('Actualizado. La aplicación se está reiniciando…');const r=(st.results||[])[0];msg(r?.error||'',1)}
 if(was=='clean'){sel.clear();const R=st.results||[],e=R.filter(r=>r.error)
  msg(`Se liberaron ${gb(R.reduce((a,r)=>a+r.freed,0))}.`+e.map(r=>`\n${r.name}: ${r.error}`).join(''),e.length)}
 draw()}
async function post(u,b){const r=await fetch(u,{method:'POST',headers:H,body:JSON.stringify(b)});if(!r.ok)return msg(await r.text(),1)
 st.busy=u.split('/').pop();draw();poll(st.busy)}
const scan=()=>{st.items=[];sel.clear();post('/api/scan',{days:+$('days').value})}
$('re').onclick=scan;$('days').onchange=scan;$('go').onclick=()=>{$('go').disabled=true;post('/api/clean',{ids:[...sel]})}
async function checkVersion(){$('dst').textContent='Buscando…';$('nv').hidden=true
 let d;try{const r=await fetch('/api/version',{headers:H});if(!r.ok)throw 0;d=await r.json()}catch{$('dst').textContent='No se pudo consultar. Probá de nuevo más tarde.';return}
 const n=d.nueva;$('cur').textContent=d.dev?'de desarrollo':d.version
 $('dst').textContent=d.error?d.error+'. Probá de nuevo más tarde.':n?'':'Ya tenés la última versión.'
 $('nv').hidden=!n;if(n){$('nvn').textContent=n.version;$('nvd').textContent=n.date;$('nvt').replaceChildren(...n.notes.map(t=>el('small',{textContent:t})))}
 $('nl').hidden=d.dev;$('nt').checked=d.notices
 const nw=n&&!d.dev;$('upd').className=nw?'new':'';$('upd').textContent=nw?'Actualizar a la '+n.version:'Buscar actualizaciones'}
const update=()=>{$('dlg').close();post('/api/update',{})}
$('upd').onclick=()=>{$('dlg').showModal();checkVersion()};$('ins').onclick=update
$('nt').onchange=async e=>{const r=await fetch('/api/notices',{method:'POST',headers:H,body:JSON.stringify({on:e.target.checked})});if(!r.ok){e.target.checked=!e.target.checked;$('dst').textContent=await r.text()}}
scan();checkVersion()
