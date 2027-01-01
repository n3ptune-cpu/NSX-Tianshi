import {useEffect,useState} from 'react'
import {Mark,serverClock} from './shared'
import type {Item} from './management'
import type {Site} from './studio'

export type Rule={Limit:number,Zone:string,Kind:string,Host:string,Path:string,Network:string,Port:number}
export type PageTarget=Omit<Rule,'Network'|'Limit'>&{Site:string,IP:string,Seconds:number,Listed:boolean,Label:string,Group:string,History:boolean}
type Props={pages:Site[],switchPage:(site:Site)=>void,imports:Item[],site:Site,checks:Item[],rules:Rule[],busy:boolean,close:()=>void,save:(kind:string,id:string,value:object,approve:boolean)=>Promise<void>}
const describe=(r:Rule)=>[r.Kind.toUpperCase(),r.Host+r.Path,r.Network,r.Port?'port '+r.Port:''].filter(Boolean).join(' · ')
type Reading={State:string,MS:number,Checked:string}
const states=['up','degraded','down','unknown','paused']
function stateOf(check:Item,last:Reading|undefined,now:number,problem:boolean){
 if(check.Paused)return 'paused'
 if(!last||problem||!(Math.abs(now-Date.parse(last.Checked))<90000))return 'unknown'
 return states.includes(last.State)?last.State:'unknown'
}
function targetName(t:PageTarget){
 const address=t.IP.includes(':')?'['+t.IP+']':t.IP
 if(t.Kind==='dns')return t.Host+' via '+address
 if(t.Kind==='tcp')return address+':'+t.Port
 if(t.Kind==='ping')return t.IP
 const port=t.Port===(t.Kind==='https'?443:80)?'':':'+t.Port
 return t.Host+port+t.Path
}
const literal=(r?:Rule)=>r?.Network.replace(r.Network.includes(':')?/\/128$/:/\/32$/, '')??''
const prefix=(s:string)=>s.includes('/')?s:s+(s.includes(':')?'/128':'/32')

export function NetworkAllocation({site,rules,sites}:{site:Site,rules:Rule[],sites:Site[]}){
 const [zone,select]=useState(site.Zone||'')
 const pool=rules.filter(r=>r.Zone===zone)
 const capacity=pool[0]?.Limit??0
 const used=sites.filter(p=>p.ID!==site.ID&&p.Zone===zone)
   .reduce((n,p)=>n+(p.Network?.[0]?.Limit??capacity),0)
 const available=capacity-used
 const [limit,resize]=useState(String(site.Network?.[0]?.Limit??capacity))
 const [rows,update]=useState<Rule[]>(site.Network?.length?site.Network:pool)
 const zones=[...new Set([...rules.map(r=>r.Zone),...(zone?[zone]:[])])]
 return <div className="networkAllocation">
  <h2>Monitoring access</h2>
  <label>Monitoring network<select name="Zone" value={zone} onChange={e=>{
   select(e.target.value);update([]);resize('1')
  }}><option value="">None</option>{zones.map(z=><option key={z}>{z}</option>)}</select></label>
  <input type="hidden" name="Network" value={JSON.stringify(rows.map(r=>({...r,Limit:Number(limit),Network:prefix(r.Network.trim())})))}/>
  {zone&&<>
   <small>{available} of {capacity} checks available. Paused checks count toward this limit.</small>
   <label>Checks reserved for this page<input type="number" name="Limit" required min={1} max={available} value={limit} onChange={e=>resize(e.target.value)}/></label>
   {rows.map((r,i)=><div className="assignment" key={i}>
    <strong>{r.Kind.toUpperCase()} {r.Host}{r.Path} {r.Port?'· '+r.Port:''}</strong>
    <label>IP address or subnet<input required value={r.Network} onChange={e=>update(rows.map((x,j)=>i===j?{...x,Network:e.target.value}:x))}/></label>
    <button type="button" onClick={()=>update(rows.filter((_,j)=>i!==j))}>Remove range</button>
   </div>)}
   <label>Add allowed destination<select value="" required={!rows.length} onChange={e=>{
    const r=pool[Number(e.target.value)]
    if(r)update([...rows,{...r,Network:literal(r)}])
   }}>
    <option value="">Choose a destination</option>
    {pool.map((r,i)=><option key={i} value={i}>{describe(r)}</option>)}
   </select></label>
   <small>Editors can create checks inside these ranges. Use a single IP to restrict a destination to one machine.</small>
  </>}
 </div>
}

export function PageChecks({pages,switchPage,imports,site,checks,rules,busy,close,save}:Props){
 const [source,pick]=useState('')
 const [query,search]=useState(''),[status,filter]=useState('all')
 const [draft,set]=useState<Item>(),[choice,choose]=useState(-1)
 const [listed,list]=useState(false)
 const [readings,read]=useState<Record<string,Reading[]>>({})
 const [,tick]=useState(0)
 const [now,clock]=useState<()=>number>(()=>Date.now)
 const [problem,fail]=useState(false)
 useEffect(()=>{
   const abort=new AbortController()
   let timer=0
   async function load(){
     try{
       const r=await fetch('/api/manage/config?view=page-checks&site='+encodeURIComponent(site.ID),{signal:abort.signal,cache:'no-store',redirect:'error'})
       if(!r.ok)throw Error()
       clock(()=>serverClock(r));read(await r.json());fail(false)
     }catch{fail(true)}
     if(!abort.signal.aborted)timer=window.setTimeout(load,30000)
   }
   load()
   const refresh=setInterval(()=>tick(x=>x+1),5000)
   return ()=>{abort.abort();clearTimeout(timer);clearInterval(refresh)}
 },[site.ID])
 function edit(item:Item,copy=false){
   const t=item.PageCheck
   const i=t?rules.findIndex(r=>r.Kind===t.Kind&&r.Host===t.Host&&r.Path===t.Path&&r.Port===t.Port&&literal(r)===t.IP):0
   choose(i>=0?i:t?rules.findIndex(r=>r.Kind===t.Kind&&r.Host===t.Host&&r.Path===t.Path&&r.Port===t.Port):-1)
   set(copy?{...item,ID:'',Name:item.Name+' copy',Paused:true}:item)
   list(!copy&&!!t?.Listed)
 }
 const r=rules[choice],t=draft?.PageCheck
 const importing=!!draft?.ID&&!t
 const suitable=(rule:Rule)=>!importing||!draft?.KumaKind||(
  draft.KumaKind==='http'?['http','https'].includes(rule.Kind):draft.KumaKind==='port'?rule.Kind==='tcp':rule.Kind===draft.KumaKind)
 const limit=rules[0]?.Limit??0
 const full=checks.length>=limit
 const at=now()
 const rows=checks.map(x=>{
   const v=x.PageCheck!,samples=readings[x.ID]??[],last=samples.at(-1)
   return {x,v,samples,last,state:stateOf(x,last,at,problem)}
 })
 const visible=rows.filter(({x,v,state})=>(status==='all'||state===status)&&
  [x.Name,v.Kind,v.Host,v.Path,v.IP,v.Label,v.Group].join(' ').toLowerCase().includes(query.trim().toLowerCase()))
 return <div className="scroll editor pageChecks">
 <div className="row pageCheckHeading">
 {pages.length>1?<label>Status page
 <select disabled={busy||!!draft} value={site.ID} onChange={e=>{
   const next=pages.find(s=>s.ID===e.target.value)
   if(next)switchPage(next)
 }}>
 {pages.map(s=><option key={s.ID} value={s.ID}>{s.Theme.Title||'Status'} · /{s.Slug}</option>)}
 </select></label>:<h2>{site.Theme.Title||site.Slug} · Monitors</h2>}
 <button disabled={busy} onClick={()=>{if(!draft||confirm('Discard this monitor draft and return to pages?'))close()}}>Back to pages</button></div>
 {!draft?<section>
  <div className="checkTools">
   {!!checks.length&&<><div className="checkSearch"><Mark kind="search"/><input type="search" aria-label="Search page monitors" placeholder="Search monitors" value={query} onChange={e=>search(e.target.value)}/></div>
   <select aria-label="Filter by health" value={status} onChange={e=>filter(e.target.value)}>
    <option value="all">All states ({checks.length})</option>
    {states.map(k=><option key={k} value={k}>{k[0].toUpperCase()+k.slice(1)} ({rows.filter(row=>row.state===k).length})</option>)}
   </select></>}
   <small>{checks.length} of {limit} checks</small>
   <button className="primary" disabled={busy||full} onClick={()=>edit({ID:'',Paused:true})}><Mark kind="add"/>Add monitor</button>
  </div>
  {!rules.length&&<p>No monitoring network assigned. An administrator can assign one under Services &amp; address.</p>}
  {rules.length>0&&full&&<small>Page limit reached. Paused checks count toward this limit.</small>}
  {!!imports.length&&<div className="assignment importTools">
   <label>Paused Kuma imports<select value={source} onChange={e=>pick(e.target.value)}>
    <option value="">Choose an imported check</option>
    {imports.map(x=><option key={x.ID} value={x.ID}>{x.Description} / {x.Name} (#{x.ID.slice(11)})</option>)}
   </select></label>
   <button disabled={busy||!source||!rules.length||checks.length>=rules[0].Limit} onClick={()=>{
    const item=imports.find(x=>x.ID===source)
    if(item){set(item);list(false);choose(-1)}
   }}>Review import</button>
  </div>}
  {problem&&<p role="alert">Readings unavailable. Refresh your session to try again.</p>}
  {!checks.length&&!!rules.length&&!imports.length&&<p>New monitors start paused and unlisted.</p>}
  {!!checks.length&&!visible.length&&<div className="row assignment"><p>No matching monitors.</p><button onClick={()=>{search('');filter('all')}}>Clear filters</button></div>}
  {visible.map(({x,v,samples,last,state})=>{
    return <article className="checkLine" key={x.ID}>
     <div className="checkIdentity"><strong>{x.Name}</strong><small>{v.Kind.toUpperCase()} · {targetName(v)}</small></div>
     <div className="checkHealth"><span className={'healthText '+state}>{state[0].toUpperCase()+state.slice(1)}{state==='up'&&last&&' · '+last.MS+' ms'}</span>
     {!x.Paused&&!!samples.length&&!problem&&<span className="miniTrend" role="img" aria-label={'Recent checks, oldest first: '+samples.slice(-16).map(s=>s.State).join(', ')}>
      {samples.slice(-16).map(s=><i key={s.Checked} className={s.State} title={new Date(s.Checked).toLocaleString()+' · '+s.State+' · '+s.MS+' ms'}/>)}
     </span>}</div>
     <small className="checkListing"><Mark kind={v.Listed?'eye':'lock'}/>{v.Listed?v.Group+' / '+v.Label:'Unlisted'}</small>
     <div className="checkActions"><button disabled={busy} onClick={()=>edit(x)}><Mark kind="edit"/>Edit</button>
     <button disabled={busy||full} onClick={()=>edit(x,true)}>Duplicate</button></div>
    </article>
  })}
 </section>:<form onSubmit={e=>{
    e.preventDefault()
    if(!r||busy)return
    const f=new FormData(e.currentTarget),str=(k:string)=>String(f.get(k)??'').trim()
    const Target:PageTarget={Site:site.ID,Zone:r.Zone,Kind:r.Kind,Host:r.Host,Path:r.Path,Port:r.Port,IP:str('IP'),Seconds:r.Kind==='ping'?5:Number(str('Seconds')),Listed:listed,Label:str('Label'),Group:str('Group'),History:listed&&f.has('History')}
    if(importing){
      if(!suitable(r)||!confirm(['Move this check to '+site.Theme.Title+' (/'+site.Slug+')?',draft.Name,describe(r),Target.IP,'Page editors will see the name and destination. The check will stay paused and unlisted.'].join('\n')))return
      void save('adopt-kuma',site.ID,{ID:draft.ID,ConfirmSite:site.ID,Target},true)
      return
    }
    if(listed&&!confirm('Display '+Target.Group+' / '+Target.Label+' on '+site.Theme.Title+(Target.History?' with history?':'?')))return
    void save('page-check',site.ID,{ID:draft.ID,Name:str('Name'),Target,Timing:{IntervalSeconds:Number(str('Interval')),FailureThreshold:Number(str('Threshold'))},Paused:f.has('Paused')},true)
 }}>
 <fieldset disabled={busy} className="spread checkForm"><section>
 <h2>{importing?'Review Kuma import':draft.ID?'Edit monitor':'Add monitor'}</h2>
 <label>Monitor name<input readOnly={importing} name="Name" required maxLength={120} defaultValue={draft.Name}/></label>
 <label>Check and network<select required value={choice<0?'':choice} onChange={e=>choose(Number(e.target.value))}>
 <option value="" disabled>Choose destination</option>{rules.map((x,i)=>suitable(x)&&<option key={i} value={i}>{describe(x)}</option>)}</select></label>
 {r&&<label>Pinned IP address<input key={choice} name="IP" required defaultValue={literal(r)!==r.Network?literal(r):t?.IP??''} readOnly={literal(r)!==r.Network} placeholder={r.Network}/></label>}
 {draft.ID&&!importing&&<small>Changing the destination starts a new history.</small>}
 {importing&&<div className="importReview">
 <strong>Move to {site.Theme.Title} (/{site.Slug})</strong>
 <p>Source group · {draft.Description}</p>
 <small>Editors will see the name and destination. The check stays paused and unlisted.</small>
 {!draft.KumaSite&&<label><input required type="checkbox"/> I verified this older import belongs to this page and selected the correct check type.</label>}
 </div>}
 </section><section>
 <h2>Schedule</h2>
 <div className="checkSchedule">
 <label>Check interval<select disabled={importing} name="Interval" defaultValue={draft.Timing?.IntervalSeconds??(draft.ID||t?0:60)}>{(!!draft.ID||!!t)&&<option value="0">Default (30 seconds)</option>}<option value="30">30 seconds</option><option value="60">1 minute</option></select></label>
 <label>Consecutive failures<select disabled={importing} name="Threshold" defaultValue={draft.Timing?.FailureThreshold??(draft.ID||t?0:2)}>{(!!draft.ID||!!t)&&<option value="0">Worker default</option>}{[1,2,3,4,5].map(n=><option key={n}>{n}</option>)}</select></label>
 </div>
 {r?.Kind!=='ping'&&<label>Timeout in seconds<input name="Seconds" required type="number" min="1" max="5" defaultValue={t?.Seconds||5}/></label>}
 {importing&&<small className="importNote">Interval and failure threshold carry over. Verify the new timeout before enabling checks.</small>}
 <label className="checkToggle"><input type="checkbox" name="Paused" disabled={importing} defaultChecked={draft.Paused}/> Pause checks</label>
 <h2>Visibility</h2>
 <label className="checkToggle"><input type="checkbox" disabled={importing} checked={listed} onChange={e=>list(e.target.checked)}/> Show on this status page</label>
 {listed&&<><label>Public label<input required name="Label" maxLength={120} defaultValue={t?.Label}/></label>
 <label>Display group<input required name="Group" maxLength={100} defaultValue={t?.Group||'Services'}/></label>
 <label><input type="checkbox" name="History" defaultChecked={t?.History}/> Share 30 days of history</label></>}
 <small>Only the public label and group identify this check on the page. Addresses stay private.</small></section></fieldset>
 <div className="row editorActions">
 {!!draft.ID&&!importing&&<button type="button" className="deleteCheck" disabled={busy} onClick={()=>{if(confirm('Delete '+draft.Name+' and remove its listing from this page?'))void save('remove-check',site.ID,{ID:draft.ID},true)}}>Delete</button>}
 <button type="button" disabled={busy} onClick={()=>set(undefined)}>Cancel</button><button type="submit" disabled={!r||busy}>{importing?'Move paused check':'Save monitor'}</button></div>
 </form>}
 </div>
}
