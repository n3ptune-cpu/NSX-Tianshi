import {useEffect,useRef,useState,type FormEvent} from 'react'
import {Mark,mount,useTheme} from './shared'
import {IconPicker,ServiceIcon} from './icons'
type Item={Icon?:string,ShareHistory?:boolean,Image?:string,ID:string,Name?:string,Title?:string,Description?:string,URL?:string,HomeGroup?:string,StatusGroup?:string,
 ShowHome?:boolean,Published?:boolean,PublicLabel?:string,Hidden?:boolean,Kind?:string,Message?:string,
 Start?:string,End?:string|null,ServiceID?:string,Background?:string,Accent?:string,Dimming?:number,WallpaperID?:string,
 Compact?:boolean,Weather?:boolean,Proxmox?:boolean,City?:string}
type Config={HomeGroups:Item[],StatusGroups:Item[],Services:Item[],Events:Item[],Home:Item,Management:Item,Status:Item,Widgets:Item}
const endpoint='/api/manage/config'
const titles=['All services','Home groups','Status groups','Incidents & maintenance','Appearance','Widgets']
const kinds=['service','home-group','status-group','event','theme','widgets']
function utc(value?:string|null){return value?new Date(value).toISOString().slice(0,16):''}
const paths=[
 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
 'M3 10l9-7 9 7v11h-7v-7h-4v7H3z',
 'M2 12h5l3-9 4 18 3-9h5',
 'M12 3L2 21h20L12 3zm0 6v5m0 3v.2',
 'M3 5h18v14H3zM3 10h18M9 10v9',
 'M4 6h7m4 0h5M4 18h2m4 0h10M4 12h11m4 0h1M11 4v4h4V4zM6 16v4h4v-4zM15 10v4h4v-4z',
 'M3 4h18v16H3zM10 4v16m6-11-3 3 3 3',
 'M3 6h18M3 12h18M3 18h18',
 'M5 5l14 14M5 19L19 5'
]
function SymbolIcon({id}:{id:number}){
 return <svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round" strokeLinecap="round"><path d={paths[id]}/></svg>
}
function Management(){
 const [rail,collapse]=useState(false),[scope,setScope]=useState<'HomeGroup'|'StatusGroup'>('HomeGroup')
 const drawer=useRef<HTMLDialogElement>(null)
 useEffect(()=>{
   const media=matchMedia('(min-width:761px)')
   const close=()=>drawer.current?.close()
   media.addEventListener('change',close)
   return ()=>media.removeEventListener('change',close)
 },[])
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
 useTheme(cfg?.Management,'#000000','#7aa2ff')
 if(!cfg)return <main><h1>Management</h1>{message?<><p>{message}</p><a className="button" href="/auth/login">Sign in with Pocket ID</a></>:'Checking session…'}</main>
 const homes=cfg.HomeGroups??[],statuses=cfg.StatusGroups??[],services=cfg.Services??[]
 const pages=[services,homes,statuses,cfg.Events??[],(['Home','Status','Management'] as const).map(ID=>({...cfg[ID],ID,Name:ID})),[{...cfg.Widgets,ID:'Home',Name:'Home widgets'}]]
 const rows=pages[page].filter(x=>(!group||x[scope]===group)&&[x.Name,x.Title,x.PublicLabel].join(' ').toLowerCase().includes(q.trim().toLowerCase()))
 const start=Math.min(offset,Math.max(0,Math.floor((rows.length-1)/10)*10))
 function jump(n:number,g='',key:typeof scope='HomeGroup'){drawer.current?.close();setScope(key);go(n);skip(0);search('');filter(g);edit(undefined);notify('')}
 async function save(e:FormEvent<HTMLFormElement>){
   e.preventDefault()
   if(!draft||busy)return
   const f=new FormData(e.currentTarget),str=(k:string)=>String(f.get(k)??'').trim()
   const ID=draft.ID
   let Value:object
   if(page===0)Value={ID,Icon:str('Icon'),Name:str('Name'),Description:str('Description'),URL:str('URL'),HomeGroup:str('HomeGroup'),ShowHome:f.has('ShowHome'),
     Published:f.has('Published'),ShareHistory:f.has('Published')&&f.has('ShareHistory'),PublicLabel:str('PublicLabel'),StatusGroup:str('StatusGroup')}
   else if(page<3)Value={ID,Name:str('Name'),Hidden:f.has('Hidden')}
   else if(page===3)Value={ID,Kind:str('Kind'),Title:str('Title'),Message:str('Message'),ServiceID:str('ServiceID'),
     Start:str('Start')+':00Z',End:str('End')?str('End')+':00Z':null}
   else if(page===4)Value={Title:ID==='Status'?str('Title'):'',WallpaperID:str('WallpaperID'),Background:str('Background'),Accent:str('Accent'),Dimming:Number(str('Dimming'))}
   else Value={Weather:f.has('Weather'),Proxmox:f.has('Proxmox'),City:str('City'),Compact:f.has('Compact')}
   let image=''
   const upload=f.get('Image')
   if(upload instanceof File&&upload.size&&str('WallpaperID')!=='custom'){
     notify('Select Custom JPEG to apply the selected file.');return
   }
   if(page===4 && str('WallpaperID')==='custom'){
     const file=f.get('Image')
     if(file instanceof File&&file.size){
       if(file.type!=='image/jpeg'||file.size>384*1024){notify('Use a JPEG up to 384 KiB.');return}
       try{
         const bytes=new Uint8Array(await file.arrayBuffer())
         let binary=''
         for(const byte of bytes)binary+=String.fromCharCode(byte)
         image=btoa(binary)
       }catch{notify('Unable to read the selected image.');return}
       Value={...Value,Image:image}
     }else if(!draft.Image){notify('Select a JPEG first.');return}
   }
   const publicChange=(page===0&&f.has('Published'))||page===2||page===3||
     (page===4&&ID==='Status'&&(str('WallpaperID')==='custom'||str('Title')!==(draft.Title||'')))
   if(publicChange){
     const details=page===0?[str('PublicLabel'),statuses.find(g=>g.ID===str('StatusGroup'))?.Name,
       f.has('ShareHistory')?'30 days of history and response times':'Current status only']:
       page===2?[str('Name'),f.has('Hidden')?'Hidden':'Visible']:page===3?[str('Title'),str('Message'),str('Start'),str('End')]:
       [str('Title')||'Tianshi',str('WallpaperID'),upload instanceof File&&upload.size?upload.name:'']
     if(!confirm(['Approve for public display?',...details].join('\n')))return
   }
   await submit(kinds[page],ID,Value,publicChange,!!image)
 }
 async function submit(Kind:string,ID:string,Value:object,Approved=false,image=false){
   if(busy)return
   lock(true);notify('')
   try{
     const res=await fetch(endpoint,{method:'POST',redirect:'error',headers:{'Content-Type':'application/json','X-CSRF-Token':csrf,...(image?{'X-Tianshi-Image':'jpeg'}:{})},
       body:JSON.stringify({Revision:rev,Kind,ID,Value,Approved})})
     if(res.status===409){notify('Another editor saved changes. Copy your draft and reload before editing.');return}
     if(res.status===401||res.status===403){configure(undefined);notify('Please sign in again.');return}
     if(res.status===422||res.status===400){notify('Check the fields and group assignments. Published services need a public name and group.');return}
     if(!res.ok)throw Error()
     accept(await res.json());edit(undefined);search('');notify('Saved')
   }catch{notify('Could not confirm the save. Reload to verify.')}finally{lock(false)}
 }
 function actions(x:Item){
   const status=page===2,list=status?statuses:homes,index=list.findIndex(v=>v.ID===x.ID)
   const member=(s:Item)=>(status?s.StatusGroup:s.HomeGroup)===x.ID
   const members=services.filter(member)
   function apply(Action:string,Service=''){
     if(Action==='delete'&&!confirm('Delete empty group '+x.Name+'?'))return
     const approval=status&&Action==='move'
     if(approval&&!confirm('Approve this status group assignment? Published services may become visible.'))return
     void submit(status?'status-action':'home-action',x.ID,{Action,Service},approval)
   }
   return <div className="groupTools">
     <button disabled={busy||index===0||!!q} onClick={()=>apply('up')}>Move up</button>
     <button disabled={busy||index===list.length-1||!!q} onClick={()=>apply('down')}>Move down</button>
     <button disabled={busy||!!members.length||list.length===1} onClick={()=>apply('delete')}>Delete empty group</button>
     <details><summary>Members ({members.length})</summary>
     {members.map(s=><small key={s.ID}>{s.Name}</small>)}
     {services.filter(s=>!member(s)).map(s=><div key={s.ID} className="row">{s.Name}
       <button disabled={busy} onClick={()=>apply('move',s.ID)}>Move here</button></div>)}
     </details>
   </div>
 }
 const input=(key:keyof Item,label:string,required=true)=><label>{label}<input name={key} required={required} defaultValue={String(draft?.[key]??'')}/></label>
 const check=(key:keyof Item,label:string)=><label><input type="checkbox" name={key} defaultChecked={!!draft?.[key]}/> {label}</label>
 const opts=(items:Item[])=>items.map(x=><option key={x.ID} value={x.ID}>{x.Name}</option>)
 const counts={HomeGroup:new Map<string,number>(),StatusGroup:new Map<string,number>()}
 for(const s of services)for(const key of ['HomeGroup','StatusGroup'] as const){
   const id=s[key]
   if(id)counts[key].set(id,(counts[key].get(id)??0)+1)
 }
 function navigation(mobile:boolean){
   const mini=!mobile&&rail
   const toggle=mobile?'Close navigation':mini?'Expand sidebar':'Collapse sidebar'
   return <>
    <div className="sideHead"><strong className="wordmark"><span>Tianshi</span></strong>
      <button title={toggle} aria-label={toggle} onClick={()=>mobile?drawer.current?.close():collapse(!rail)}><SymbolIcon id={mobile?8:6}/></button>
    </div>
    <nav aria-label="Management sections">
    {titles.map((title,i)=>{
      const section=['Directory','','Status page','','Workspace',''][i]
      const key=i===2?'StatusGroup':'HomeGroup'
      return <div key={title}>
       {section&&<h2>{section}</h2>}
       <button aria-label={title} title={title} aria-current={page===i&&!group?'page':undefined} disabled={busy||!!draft} onClick={()=>jump(i)}>
        <SymbolIcon id={i}/><span>{title}</span>{i<4&&<small>{pages[i].length}</small>}
       </button>
       {!mini&&(i===1||i===2)&&(i===1?homes:statuses).map(g=>
        <button className="sub" title={g.Name} aria-label={g.Name} key={g.ID} disabled={busy||!!draft}
          aria-current={group===g.ID&&scope===key?'page':undefined} onClick={()=>jump(0,g.ID,key)}>
          <span>{g.Name}</span><small>{counts[key].get(g.ID)??0}</small>
        </button>)}
      </div>
    })}
    </nav>
   </>
 }
 const heading=(scope==='HomeGroup'?homes:statuses).find(g=>g.ID===group)?.Name??titles[page]
 return <main className={rail?'workspace rail':'workspace'}>
 <aside className="sidebar">{navigation(false)}</aside>
 <dialog ref={drawer} aria-label="Navigation">{navigation(true)}</dialog>
 <section className="work"><div className="topbar">
 <button className="menu" aria-label="Open navigation" onClick={()=>drawer.current?.showModal()}><SymbolIcon id={7}/></button>
 <h1>{heading}</h1>
 <button disabled={busy} onClick={async()=>{
        lock(true)
        try{
          const res=await fetch('/auth/logout',{method:'POST',credentials:'same-origin',cache:'no-store'})
          if(!res.ok)throw Error()
          location.replace('/')
        }catch{notify('Sign-out could not be confirmed. Please retry.');lock(false)}
      }}><Mark kind="exit"/>Sign out</button></div>
 {message&&<div role="status">{message}</div>}
 {draft?<form key={draft.ID} className="scroll editor" onSubmit={save}>
 <fieldset disabled={busy}><legend>{draft.Name||draft.Title||titles[page]}</legend>
 {page<3&&input('Name','Name')}
 {page===0&&<>
 {input('URL','Service URL')}{input('Description','Description',false)}
 <label>Home group<select name="HomeGroup" required defaultValue={draft.HomeGroup||(scope==='HomeGroup'?group:'')}>{opts(homes)}</select></label>
 {check('ShowHome','Show on Home')}
 <IconPicker initial={draft.Icon} name={draft.Name}/>
 <h2>Public visibility</h2>
 {input('PublicLabel','Public name',false)}
 <label>Status group<select name="StatusGroup" defaultValue={draft.StatusGroup??(scope==='StatusGroup'?group:'')}><option value="">No group</option>{opts(statuses)}</select></label>
 {check('Published','Publish on the status page')}
 {check('ShareHistory','Include the last 30 days of check history and average latency on the public page')}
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
 {draft.ID==='Status'&&<label>Public status page title<input name="Title" maxLength={80} defaultValue={draft.Title||''} placeholder="Tianshi"/><small>Appears on the public page and browser tab. Leave blank for Tianshi.</small></label>}
 <label>Wallpaper<select name="WallpaperID" defaultValue={draft.WallpaperID||(draft.ID==='Home'?'lake':'flat')}><option value="flat">Solid colour</option><option value="lake">Moonlit lake</option><option value="custom">Custom JPEG</option></select></label>
 <label>Custom JPEG · up to 384 KiB and 2560 × 1600<input type="file" name="Image" accept="image/jpeg"/></label>
 <small>Select Custom JPEG above to use the file. Saving a built-in background removes the custom image.</small>
 <label>Background<input type="color" name="Background" defaultValue={draft.Background||'#000000'}/></label>
 <label>Accent<input type="color" name="Accent" defaultValue={draft.Accent||'#7aa2ff'}/></label>
 <label>Wallpaper dimming (%)<input type="number" min="0" max="100" required name="Dimming" defaultValue={draft.WallpaperID?draft.Dimming:60}/></label>
 </>}
 {page===5&&<>{check('Compact','Compact rows')}{check('Weather','Weather')}{input('City','City',false)}{check('Proxmox','Proxmox cluster')}</>}
 <div className="row"><button type="button" onClick={()=>{edit(undefined);notify('')}}>Cancel</button><button>Save changes</button></div>
 </fieldset></form>:<>
 <div className="row tools"><div className="searchbox"><Mark kind="search"/><input type="search" aria-label="Search services" placeholder="Search…" value={q} onChange={e=>{search(e.target.value);skip(0)}}/>
 </div>
 {page<4&&(page===0&&!homes.length?<button onClick={()=>jump(1)}>Create a home group first</button>:
 <button disabled={busy} onClick={()=>{notify('');edit({ID:crypto.randomUUID()})}}><Mark kind="add"/>Add {['service','home group','status group','event'][page]}</button>)}</div>
 <div className="scroll inventory" key={start}>{!rows.length&&<p className="empty">{q?"No matches. Try another search.":"No entries yet."}</p>}{rows.slice(start,start+10).map(x=>
 <article key={x.ID}>{page===0&&<ServiceIcon name={x.Name} icon={x.Icon}/>}<div className="identity"><strong>{x.Name||x.Title}</strong><small>{page===0?(homes.find(h=>h.ID===x.HomeGroup)?.Name??''):
 page===3?utc(x.Start).replace('T',' ')+' UTC'+(x.End?' — '+utc(x.End).replace('T',' ')+' UTC':' · Ongoing'):x.Hidden?'Hidden':''}</small></div>
 {page===0&&<span className={x.Published?'visibility shared':'visibility' }><Mark kind={x.Published?'eye':'lock'}/>{x.Published?'Public':'Private'}</span>}
 <button disabled={busy} onClick={()=>{edit(x);notify('')}}><Mark kind="edit"/>Edit</button>
 {(page===1||page===2)&&actions(x)}</article>)}</div>
 <div className="row"><small>{rows.length?start+1:0}–{Math.min(start+10,rows.length)} of {rows.length}</small>
 <button disabled={!start} onClick={()=>skip(start-10)}>Previous</button>
 <button disabled={start+10>=rows.length} onClick={()=>skip(start+10)}>Next</button></div></>}
 </section></main>
}
mount(<Management/>)
