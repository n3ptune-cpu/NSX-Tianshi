import {useEffect,useState,type FormEvent} from 'react'
import {mount,useTheme} from './shared'
type Item={ID:string,Name?:string,Title?:string,Description?:string,URL?:string,HomeGroup?:string,StatusGroup?:string,
 ShowHome?:boolean,Published?:boolean,PublicLabel?:string,Hidden?:boolean,Kind?:string,Message?:string,
 Start?:string,End?:string|null,ServiceID?:string,Background?:string,Accent?:string,Dimming?:number,WallpaperID?:string,
 Compact?:boolean,Weather?:boolean,Proxmox?:boolean,City?:string}
type Config={HomeGroups:Item[],StatusGroups:Item[],Services:Item[],Events:Item[],Home:Item,Management:Item,Status:Item,Widgets:Item}
const endpoint='/api/manage/config'
const titles=['All services','Home groups','Status groups','Incidents & maintenance','Appearance','Widgets']
const kinds=['service','home-group','status-group','event','theme','widgets']
function utc(value?:string|null){return value?new Date(value).toISOString().slice(0,16):''}
function Management(){
 const [cfg,configure]=useState<Config>(),[rev,version]=useState(0),[csrf,token]=useState('')
 const [page,go]=useState(0),[offset,skip]=useState(0),[q,search]=useState(''),[group,filter]=useState('')
 const [draft,edit]=useState<Item>(),[message,notify]=useState(''),[busy,lock]=useState(false)
 function accept(body:{Revision:number,Config:Config}){
   if(!Number.isSafeInteger(body.Revision)||!body.Config)throw Error()
   version(body.Revision);configure(body.Config)
 }
 useEffect(()=>{
   const abort=new AbortController()
   fetch(endpoint,{cache:'no-store',redirect:'error',signal:abort.signal}).then(async res=>{
     const key=res.headers.get('X-CSRF-Token')
     if(!res.ok||!key)throw Error()
     token(key);accept(await res.json())
   }).catch(()=>notify('Session or service unavailable.'))
   return ()=>abort.abort()
 },[])
 useTheme(cfg?.Management,'#18182b','#e2bcff')
 if(!cfg)return <main><h1>Management</h1>{message?<><p>{message}</p><a className="button" href="/auth/login">Sign in with Pocket ID</a></>:'Checking session…'}</main>
 const homes=cfg.HomeGroups??[],statuses=cfg.StatusGroups??[],services=cfg.Services??[]
 const pages=[services,homes,statuses,cfg.Events??[],(['Home','Status','Management'] as const).map(ID=>({...cfg[ID],ID,Name:ID})),[{...cfg.Widgets,ID:'Home',Name:'Home widgets'}]]
 const rows=pages[page].filter(x=>(!group||x.HomeGroup===group)&&[x.Name,x.Title,x.PublicLabel].join(' ').toLowerCase().includes(q.trim().toLowerCase()))
 const start=Math.min(offset,Math.max(0,Math.floor((rows.length-1)/10)*10))
 function jump(n:number,g=''){go(n);skip(0);search('');filter(g);edit(undefined);notify('')}
 async function save(e:FormEvent<HTMLFormElement>){
   e.preventDefault()
   if(!draft||busy)return
   const f=new FormData(e.currentTarget),str=(k:string)=>String(f.get(k)??'').trim()
   const ID=draft.ID
   let Value:object
   if(page===0)Value={ID,Name:str('Name'),Description:str('Description'),URL:str('URL'),HomeGroup:str('HomeGroup'),ShowHome:f.has('ShowHome'),
     Published:f.has('Published'),PublicLabel:str('PublicLabel'),StatusGroup:str('StatusGroup')}
   else if(page<3)Value={ID,Name:str('Name'),Hidden:f.has('Hidden')}
   else if(page===3)Value={ID,Kind:str('Kind'),Title:str('Title'),Message:str('Message'),ServiceID:str('ServiceID'),
     Start:str('Start')+':00Z',End:str('End')?str('End')+':00Z':null}
   else if(page===4)Value={WallpaperID:str('WallpaperID'),Background:str('Background'),Accent:str('Accent'),Dimming:Number(str('Dimming'))}
   else Value={Weather:f.has('Weather'),Proxmox:f.has('Proxmox'),City:str('City'),Compact:f.has('Compact')}
   lock(true);notify('')
   try{
     const res=await fetch(endpoint,{method:'POST',redirect:'error',headers:{'Content-Type':'application/json','X-CSRF-Token':csrf},
       body:JSON.stringify({Revision:rev,Kind:kinds[page],ID,Value})})
     if(res.status===409){notify('Another editor saved changes. Copy your draft and reload before editing.');return}
     if(res.status===401||res.status===403){configure(undefined);notify('Please sign in again.');return}
     if(res.status===422||res.status===400){notify('Check the fields and group assignments. Published services need a public name and group.');return}
     if(!res.ok)throw Error()
     accept(await res.json());edit(undefined);search('');notify('Saved')
   }catch{notify('Could not confirm the save. Reload to verify.')}finally{lock(false)}
 }
 const input=(key:keyof Item,label:string,required=true)=><label>{label}<input name={key} required={required} defaultValue={String(draft?.[key]??'')}/></label>
 const check=(key:keyof Item,label:string)=><label><input type="checkbox" name={key} defaultChecked={!!draft?.[key]}/> {label}</label>
 const opts=(items:Item[])=>items.map(x=><option key={x.ID} value={x.ID}>{x.Name}</option>)
 return <main className="workspace"><aside aria-label="Workspace">
 {titles.map((title,i)=><button key={title} aria-pressed={i===page&&!group} disabled={busy||!!draft} onClick={()=>jump(i)}>{title}</button>)}
 <h2>Home</h2>{homes.map(h=><button key={h.ID} disabled={busy||!!draft} aria-pressed={group===h.ID} onClick={()=>jump(0,h.ID)}>{h.Name}</button>)}
 </aside><section className="work"><div className="row"><h1>{homes.find(g=>g.ID===group)?.Name??titles[page]}</h1>
 <button disabled={busy} onClick={async()=>{
        lock(true)
        try{
          const res=await fetch('/auth/logout',{method:'POST',credentials:'same-origin',cache:'no-store'})
          if(!res.ok)throw Error()
          location.replace('/')
        }catch{notify('Sign-out could not be confirmed. Please retry.');lock(false)}
      }}>Sign out</button></div>
 {message&&<div role="status">{message}</div>}
 {draft?<form key={draft.ID} className="scroll editor" onSubmit={save}>
 <fieldset disabled={busy}><legend>{draft.Name||draft.Title||titles[page]}</legend>
 {page<3&&input('Name','Name')}
 {page===0&&<>
 {input('URL','Service URL')}{input('Description','Description',false)}
 <label>Home group<select name="HomeGroup" required defaultValue={draft.HomeGroup||group}>{opts(homes)}</select></label>
 {check('ShowHome','Show on Home')}
 <h2>Public visibility</h2>
 {input('PublicLabel','Public name',false)}
 <label>Status group<select name="StatusGroup" defaultValue={draft.StatusGroup??''}><option value="">No group</option>{opts(statuses)}</select></label>
 {check('Published','Publish on the status page')}
 </>}
 {(page===1||page===2)&&check('Hidden','Hide this group')}
 {page===3&&<>
 <label>Type<select name="Kind" defaultValue={draft.Kind}><option value="incident">Incident</option><option value="maintenance">Maintenance</option></select></label>
 {input('Title','Public title')}
 <label>Public message<textarea name="Message" required defaultValue={draft.Message}/></label>
 <label>Affected service<select name="ServiceID" defaultValue={draft.ServiceID}><option value="">All services</option>
 {services.filter(s=>s.Published).map(s=><option key={s.ID} value={s.ID}>{s.PublicLabel}</option>)}</select></label>
 <label>Start · UTC<input name="Start" type="datetime-local" required defaultValue={utc(draft.Start)}/></label>
 <label>End · UTC (required for maintenance)<input name="End" type="datetime-local" defaultValue={utc(draft.End)}/></label>
 </>}
 {page===4&&<>
 <label>Wallpaper<select name="WallpaperID" defaultValue={draft.WallpaperID||(draft.ID==='Home'?'lake':'flat')}><option value="flat">Solid colour</option><option value="lake">Moonlit lake</option></select></label>
 <label>Background<input type="color" name="Background" defaultValue={draft.Background||'#162441'}/></label>
 <label>Accent<input type="color" name="Accent" defaultValue={draft.Accent||'#ead1ff'}/></label>
 <label>Wallpaper dimming (%)<input type="number" min="0" max="100" required name="Dimming" defaultValue={draft.WallpaperID?draft.Dimming:60}/></label>
 </>}
 {page===5&&<>{check('Compact','Compact rows')}{check('Weather','Weather')}{input('City','City',false)}{check('Proxmox','Proxmox cluster')}</>}
 <div className="row"><button type="button" onClick={()=>{edit(undefined);notify('')}}>Cancel</button><button>Save changes</button></div>
 </fieldset></form>:<>
 <div className="row"><input type="search" aria-label="Search services" placeholder="Search…" value={q} onChange={e=>{search(e.target.value);skip(0)}}/>
 {page<4&&(page===0&&!homes.length?<button onClick={()=>jump(1)}>Create a home group first</button>:
 <button onClick={()=>{notify('');edit({ID:crypto.randomUUID()})}}>Add {['service','home group','status group','event'][page]}</button>)}</div>
 <div className="scroll" key={start}>{rows.slice(start,start+10).map(x=>
 <article key={x.ID}><div><strong>{x.Name||x.Title}</strong><small>{page===0?(homes.find(h=>h.ID===x.HomeGroup)?.Name??'')+(x.Published?' · Public':' · Private'):
 page===3?utc(x.Start).replace('T',' ')+' UTC'+(x.End?' — '+utc(x.End).replace('T',' ')+' UTC':' · Ongoing'):x.Hidden?'Hidden':''}</small></div>
 <button onClick={()=>{edit(x);notify('')}}>Edit</button></article>)}</div>
 <div className="row"><small>{rows.length?start+1:0}–{Math.min(start+10,rows.length)} of {rows.length}</small>
 <button disabled={!start} onClick={()=>skip(start-10)}>Previous</button>
 <button disabled={start+10>=rows.length} onClick={()=>skip(start+10)}>Next</button></div></>}
 </section></main>
}
mount(<Management/>)
