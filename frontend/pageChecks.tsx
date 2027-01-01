import {useEffect,useState} from 'react'
import {serverClock} from './shared'
import type {Item} from './management'
import type {Site} from './studio'

export type Rule={Limit:number,Zone:string,Kind:string,Host:string,Path:string,Network:string,Port:number}
export type PageTarget=Omit<Rule,'Network'|'Limit'>&{Site:string,IP:string,Seconds:number,Listed:boolean,Label:string,Group:string,History:boolean}
type Props={imports:Item[],site:Site,checks:Item[],rules:Rule[],busy:boolean,close:()=>void,save:(kind:string,id:string,value:object,approve:boolean)=>Promise<void>}
const describe=(r:Rule)=>[r.Kind.toUpperCase(),r.Host+r.Path,r.Network,r.Port?'port '+r.Port:''].filter(Boolean).join(' · ')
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

export function PageChecks({imports,site,checks,rules,busy,close,save}:Props){
 const [source,pick]=useState('')
 const [draft,set]=useState<Item>(),[choice,choose]=useState(-1)
 const [listed,list]=useState(false)
 const [readings,read]=useState<Record<string,{State:string,MS:number,Checked:string}[]>>({})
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
   return ()=>{abort.abort();clearTimeout(timer)}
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
 return <div className="scroll editor pageChecks">
 <div className="row"><h2>{site.Theme.Title||site.Slug} · Monitors</h2><button disabled={busy} onClick={close}>Back to pages</button></div>
 {!draft?<section>
  <div className="row"><strong>{checks.length} of {rules[0]?.Limit??0} checks</strong><button className="primary" disabled={busy||!rules.length||checks.length>=rules[0].Limit} onClick={()=>edit({ID:'',Paused:true})}>Add monitor</button></div>
  {!rules.length&&<p>No monitoring network assigned. An administrator can assign one under Services &amp; address.</p>}
  {!!imports.length&&<div className="assignment">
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
  {checks.map(x=>{
    const v=x.PageCheck!,last=readings[x.ID]?.at(-1)
    return <article className="assignment" key={x.ID}><div className="row">
     <strong>{x.Name}</strong><span>{x.Paused?'Paused':problem||!last||Math.abs(now()-Date.parse(last.Checked))>90000?'Unknown':last.State+' · '+last.MS+' ms'}</span>
     </div><p>{v.Kind.toUpperCase()} · {v.Host||v.IP}{v.Path} · {v.Listed?v.Group+' / '+v.Label:'Unlisted'}</p>
     <div className="row"><button disabled={busy} onClick={()=>edit(x)}>Edit</button>
     <button disabled={busy} onClick={()=>edit(x,true)}>Duplicate</button>
     <button disabled={busy} onClick={()=>{if(confirm('Delete '+x.Name+' and remove its listing from this page?'))void save('remove-check',site.ID,{ID:x.ID},true)}}>Delete</button></div>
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
 <fieldset disabled={busy} className="spread"><section>
 <h2>{importing?'Review Kuma import':draft.ID?'Edit monitor':'Add monitor'}</h2>
 <label>Monitor name<input readOnly={importing} name="Name" required maxLength={120} defaultValue={draft.Name}/></label>
 <label>Check and network<select required value={choice<0?'':choice} onChange={e=>choose(Number(e.target.value))}>
 <option value="" disabled>Choose destination</option>{rules.map((x,i)=>suitable(x)&&<option key={i} value={i}>{describe(x)}</option>)}</select></label>
 {r&&<label>Pinned IP address<input key={choice} name="IP" required defaultValue={literal(r)!==r.Network?literal(r):t?.IP??''} readOnly={literal(r)!==r.Network} placeholder={r.Network}/></label>}
 {draft.ID&&!importing&&<small>Changing the destination starts a new history.</small>}
 <label>Check interval<select disabled={importing} name="Interval" defaultValue={draft.Timing?.IntervalSeconds||60}><option value="30">30 seconds</option><option value="60">1 minute</option></select></label>
 <label>Consecutive failures<select disabled={importing} name="Threshold" defaultValue={draft.Timing?.FailureThreshold||2}>{[1,2,3,4,5].map(n=><option key={n}>{n}</option>)}</select></label>
 {r?.Kind!=='ping'&&<label>Timeout in seconds<input name="Seconds" required type="number" min="1" max="5" defaultValue={t?.Seconds||5}/></label>}
 <label><input type="checkbox" name="Paused" disabled={importing} defaultChecked={draft.Paused}/> Pause checks</label>
 </section><section><h2>Visibility</h2>
 {importing&&<>
 <p>{draft.Description} / {draft.Name}</p>
 <p>Moving to {site.Theme.Title} (/{site.Slug}). Only the name, interval and failure threshold carry over. Verify the destination and timeout.</p>
 {!draft.KumaSite&&<label><input required type="checkbox"/> I verified this older import belongs to this page and selected the correct check type.</label>}
 </>}
 <label><input type="checkbox" disabled={importing} checked={listed} onChange={e=>list(e.target.checked)}/> Show on this status page</label>
 {listed&&<><label>Public label<input required name="Label" maxLength={120} defaultValue={t?.Label}/></label>
 <label>Display group<input required name="Group" maxLength={100} defaultValue={t?.Group||'Services'}/></label>
 <label><input type="checkbox" name="History" defaultChecked={t?.History}/> Share 30 days of history</label></>}
 <small>Only the public label and group identify this check on the page. Addresses stay private.</small></section></fieldset>
 <div className="row editorActions"><button type="button" disabled={busy} onClick={()=>set(undefined)}>Cancel</button><button type="submit" disabled={!r||busy}>{importing?'Move paused check':'Save monitor'}</button></div>
 </form>}
 </div>
}
