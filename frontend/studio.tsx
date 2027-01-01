import {useEffect,useState} from 'react'
import {Mark,pngURL,serverClock,surface,type Theme} from './shared'
import type {Item} from './management'

export type Listing={ServiceID:string,Label:string,Group:string,History:boolean}
import {NetworkAllocation,type Rule} from './pageChecks'
export type Site={Network?:Rule[],Zone?:string,ID:string,Slug:string,Enabled:boolean,Alerts?:boolean,Theme:Theme,Notice:string,Listings?:Listing[]}
export type Grant={Group?:boolean,ID:string,Subject:string,SiteID:string,Role:'viewer'|'editor'|'responder'}
type Save=(kind:string,id:string,value:object,approve?:boolean,upload?:boolean)=>Promise<void>

const presets={
  Fairy:['#000000','#0a0a0a','#ededed','#7aa2ff'],
  Slate:['#10151d','#18212d','#eff5fc','#80d7ec'],
  Paper:['#f5f4ef','#ffffff','#242923','#246553'],
  Night:['#151421','#201e30','#f1edf9','#c9afff']
}
const fonts={system:'System',sans:'Arial',serif:'Georgia',mono:'Monospace',humanist:'Trebuchet MS'}
type AppearanceProps={value:Theme,home?:boolean,publicPage?:boolean,notice?:string,signIn?:boolean}
export function Appearance(props:AppearanceProps){
 const [reset,setReset]=useState(0)
 const [copy,setCopy]=useState({title:props.value.Title,notice:props.notice})
 return <ThemeFields key={String(reset)} {...props} notice={copy.notice} reset={(title,notice)=>{setCopy({title,notice});setReset(n=>n+1)}} value={reset?{Title:copy.title}:props.value}/>
}
function ThemeFields({value,home=false,publicPage=false,notice='',signIn=false,reset}:AppearanceProps & {reset:(title:string,notice:string)=>void}){
 const [position,setPosition]=useState(value.Position||'center')
 const [icons,setIcons]=useState({Logo:value.Logo||'',Favicon:value.Favicon||''})
 const [removed,remove]=useState(false)
 const [colors,setColors]=useState([value.Background||'#000000',value.Panel||'#0a0a0a',value.Ink||'#ededed',value.Accent||'#7aa2ff'])
 const [wall,setWall]=useState(value.WallpaperID||(home||signIn?'lake':'flat'))
 const [panelFade,setPanelFade]=useState(value.Panel?value.PanelTransparency??0:wall==='flat'?0:18)
 const [buttonFade,setButtonFade]=useState(value.Button?value.ButtonTransparency??0:home?100:0)
 const [button,setButton]=useState(value.Button||'#ffffff')
 const [buttonText,setButtonText]=useState(value.ButtonInk||'')
 const ink=buttonText||(buttonFade>=50?colors[2]:'#111111')
 const [font,setFont]=useState(value.Font||'system')
 const [size,setSize]=useState(value.Size||14)
 const [title,setTitle]=useState(value.Title||'')
 const [dim,setDim]=useState(value.WallpaperID?value.Dimming??60:60)
 const [photo,photoURL]=useState('')

 const image=wall==='custom'?(photo||(!removed&&value.Image?'data:image/jpeg;base64,'+value.Image:'')):''
 return <div className="spread">
  <section>
   {publicPage&&<><label>Public status page title<input name="Title" maxLength={80} value={title} onChange={e=>setTitle(e.target.value)} placeholder="Tianshi"/></label>
    <label>Public notice<textarea name="Notice" maxLength={2000} defaultValue={notice} placeholder="Leave blank to remove the notice"/></label></>}
   <h2>Artwork</h2>
   <small>{signIn?'Anyone who reaches the sign-in screen can see these images.':publicPage?'This artwork will be public on this status page.':'These images are only used on this page.'} Logo and favicon accept PNG up to 128 × 128 and 16 KiB.</small>
   {(['Logo','Favicon'] as const).map(name=><div className="artPicker" key={name}>
    {icons[name]&&<img alt={name+' preview'} src={pngURL(icons[name])}/>}
    <input type="hidden" name={name} value={icons[name]}/>
    <label>{icons[name]?'Replace '+name.toLowerCase():name}<input type="file" accept="image/png" onChange={e=>{
     const input=e.currentTarget,file=input.files?.[0]
     if(!file)return
     if(file.type!=='image/png'||file.size>16384){input.value='';alert('Choose a PNG up to 16 KiB.');return}
     const reader=new FileReader()
     reader.onload=()=>{
      if(input.files?.[0]===file)setIcons(prev=>({...prev,[name]:'png:'+String(reader.result).split(',')[1]}))
     }
     reader.readAsDataURL(file)
    }}/></label>
    {icons[name]&&<button type="button" onClick={e=>{
     e.currentTarget.parentElement!.querySelector<HTMLInputElement>('input[type=file]')!.value=''
     setIcons({...icons,[name]:''})
    }}>Remove {name.toLowerCase()}</button>}
   </div>)}
   {signIn?<label>Background<input type="color" name="Background" value={colors[0]} onChange={e=>setColors([e.target.value,...colors.slice(1)])}/></label>:<>
   <h2>Colour palette</h2>
   <div className="presets">{Object.entries(presets).map(([name,p])=><button type="button" key={name} onClick={()=>setColors(p)}><i style={{background:p[3]}}/>{name}</button>)}</div>
   <div className="palette">{['Background','Panel','Ink','Accent'].map((key,i)=>
    <label key={key}>{['Background','Panels','Text','Accent'][i]}<input name={key} type="color" value={colors[i]} onChange={e=>setColors(colors.map((v,j)=>i===j?e.target.value:v))}/></label>)}</div>
   <div className="pair">
     <label>Button fill<input type="color" name="Button" value={button} onChange={e=>setButton(e.target.value)}/></label>
     <label>Button text<input type="color" name="ButtonInk" value={ink} onChange={e=>setButtonText(e.target.value)}/></label>
   </div>
   <label>Panel transparency · {panelFade}%<input type="range" min="0" max="100" name="PanelTransparency" value={panelFade} onChange={e=>setPanelFade(+e.target.value)}/></label>
   <label>Button transparency · {buttonFade}%<input type="range" min="0" max="100" name="ButtonTransparency" value={buttonFade} onChange={e=>setButtonFade(+e.target.value)}/></label>
   <div className="pair"><label>Font<select name="Font" value={font} onChange={e=>setFont(e.target.value)}>
    {Object.entries(fonts).map(([k,v])=><option key={k} value={k}>{v}</option>)}</select></label>
    <label>Text size · {size}px<input name="Size" type="range" min="12" max="20" value={size} onChange={e=>setSize(+e.target.value)}/></label></div>
   </>}
   <label>Wallpaper<select name="WallpaperID" value={wall} onChange={e=>{photoURL('');setWall(e.target.value)}}>
    <option value="flat">Solid colour</option><option value="lake">Moonlit lake</option><option value="custom">Custom JPEG</option></select></label>
   {!removed&&value.Image&&<input type="hidden" name="KeepImage" value="yes"/>}
   {wall==='custom'&&<label>JPEG · up to 384 KiB and 2560 × 1600<input type="file" name="Image" accept="image/jpeg" onChange={e=>{
    const file=e.target.files?.[0]
    photoURL('')
    if(file&&file.type==='image/jpeg'&&file.size<=384*1024){
     const input=e.currentTarget,reader=new FileReader()
     reader.onload=()=>{if(input.files?.[0]===file)photoURL(String(reader.result))}
     reader.readAsDataURL(file)
    }
   }}/></label>}
   {wall!=='flat'&&<>
    <label>Wallpaper position<select name="Position" value={position} onChange={e=>setPosition(e.target.value)}>
     {['center','top','bottom','left','right'].map(p=><option key={p} value={p}>{p[0].toUpperCase()+p.slice(1)}</option>)}
    </select></label>
    <button type="button" onClick={()=>{remove(true);photoURL('');setWall('flat')}}>Remove wallpaper</button>
   <label>Wallpaper dimming · {dim}%<input type="range" name="Dimming" min="0" max="100" value={dim} onChange={e=>setDim(+e.target.value)}/></label></>}
   <button type="button" onClick={e=>reset(title,String(new FormData(e.currentTarget.form!).get('Notice')??''))}>Reset appearance</button>
  </section>
  <section className="sampleWrap"><h2>Preview</h2>
   <div className={'sample '+wall+(signIn?' entrySample':'')} style={{backgroundPosition:position,backgroundColor:colors[0],backgroundImage:image?'url("'+image+'")':undefined,color:colors[2],fontSize:size,fontFamily:font==='system'?'system-ui':fonts[font as keyof typeof fonts]}}>
    <div style={{background:wall==='flat'?'transparent':'rgba(6,13,30,'+dim/100+')'}}>
     {signIn?<footer>{icons.Logo&&<img src={pngURL(icons.Logo)} alt=""/>}<strong>Tianshi</strong><span className="sampleAction">Sign in with Pocket ID</span></footer>:<>
     {icons.Logo&&<img src={pngURL(icons.Logo)} alt=""/>}
     <strong style={{borderLeft:'4px solid '+colors[3],paddingLeft:12}}>{title||'Tianshi'}</strong>
     <div style={{background:surface(colors[1],panelFade)}}><Mark kind={publicPage?'pulse':home?'folder':'server'}/> {publicPage?'Service status':home?'Infrastructure':'All services'}
      <p><span className="sampleAction" style={{background:surface(button,buttonFade),color:ink}}>{publicPage?'All services':home?'Management':'Edit'}</span></p></div></>}
    </div>
   </div>
  </section>
 </div>
}

export function SiteSettings({site,services,rules,sites}:{site:Site,services:Item[],rules:Rule[],sites:Site[]}){
 const [items,setItems]=useState(site.Listings??[])
 const [query,search]=useState('')
 const visible=services.filter(s=>items.some(v=>v.ServiceID===s.ID)||s.Name?.toLowerCase().includes(query.trim().toLowerCase()))
 return <div className="spread siteLayout"><section>
  <h2>Page address</h2>
  {!site.Slug&&<label>Public title<input name="Title" required maxLength={80}/></label>}
  <label>Address under /status/<input name="Slug" required maxLength={48} pattern="[a-z0-9][a-z0-9\-]{0,47}" defaultValue={site.Slug} placeholder="studio"/></label>
  <label><input type="checkbox" name="Enabled" defaultChecked={site.Enabled}/> Publish this page</label>
 <small>Use Appearance &amp; notice to change the title, design and message.</small>
 </section>
 <NetworkAllocation site={site} rules={rules} sites={sites}/>
 <section className="siteShared"><h2>Shared services</h2>
 <small>{services.length?items.length+' selected. Only public names and groups appear on the page.':'No shared services available. Use Page monitors to add a check for this page.'}</small>
 {services.length>5&&<input type="search" aria-label="Find shared services" placeholder="Find shared services" value={query} onChange={e=>search(e.target.value)}/>}
 {!!services.length&&!visible.length&&<p>No matching services.</p>}
 <input type="hidden" name="Listings" value={JSON.stringify(items)}/>
 {visible.map(s=>{
   const x=items.find(v=>v.ServiceID===s.ID)
   const change=(patch:Partial<Listing>)=>setItems(items.map(v=>v.ServiceID===s.ID?{...v,...patch}:v))
   return <div key={s.ID} className="assignment">
    <label><input type="checkbox" checked={!!x} onChange={()=>setItems(x?items.filter(v=>v!==x):[...items,{ServiceID:s.ID,Label:'',Group:'Services',History:false}])}/> {s.Name}</label>
    {x&&<><div className="pair"><label>Public name<input required value={x.Label} onChange={e=>change({Label:e.target.value})}/></label>
    <label>Group<input required value={x.Group} onChange={e=>change({Group:e.target.value})}/></label></div>
    <label><input type="checkbox" checked={x.History} onChange={e=>change({History:e.target.checked})}/> Share 30 days of history</label></>}
   </div>
 })}</section></div>
}

type Reading={State:string,MS:number,Checked:string}
function CheckTiming({service, save, busy}:{service:Item, save:Save, busy:boolean}){
 const interval=service.Timing?.IntervalSeconds??0
 const failures=service.Timing?.FailureThreshold??0
 const [seconds,setSeconds]=useState(interval)
 const [count,setCount]=useState(failures)
 return <form className="checkTiming" onSubmit={e=>{
   e.preventDefault()
   void save('timing',service.ID,{IntervalSeconds:seconds,FailureThreshold:count})
 }}>
  <label>Check interval
   <select value={seconds} onChange={e=>setSeconds(Number(e.target.value))} disabled={busy}>
    <option value={0}>Default (30 seconds)</option>
    <option value={30}>30 seconds</option>
    <option value={60}>1 minute</option>
   </select>
  </label>
  <label>Mark down after
   <select value={count} onChange={e=>setCount(Number(e.target.value))} disabled={busy}>
    <option value={0}>Worker default</option>
    {[1,2,3,4,5].map(n=><option key={n} value={n}>{n} consecutive {n===1?'failure':'failures'}</option>)}
   </select>
  </label>
  <button type="submit" className="primary" disabled={busy||(seconds===interval&&count===failures)}>Save timing</button>
  <small>Failures count at the selected interval. One successful check restores service.</small>
 </form>
}

export function Monitors({services,imports,pages,save,busy,add,initial}:{imports:Item[],pages:()=>void,initial:string,services:Item[],save:Save,busy:boolean,add:()=>void}){
 const [data,setData]=useState<Record<string,Reading[]>>({})
 const [queued,setQueued]=useState<string|null>(null)
 const [exhausted,setExhausted]=useState<string|null>('0')
 const [problem,fail]=useState(false),[query,filter]=useState(''),[id,pick]=useState(initial)
 const [state,select]=useState('all')
 const [time,setTime]=useState<()=>number>(()=>Date.now)
 const [,tick]=useState(0)
 const now=time()
 useEffect(()=>{
   const abort=new AbortController()
   let timer=0
   async function load(){
     try{
       const r=await fetch('/api/manage/config?view=monitors',{signal:abort.signal,cache:'no-store',redirect:'error'})
       if(!r.ok)throw Error()
       const readTime=serverClock(r)
       setData(await r.json());setQueued(r.headers.get("X-Tianshi-Queued"));setExhausted(r.headers.get("X-Tianshi-Exhausted"));setTime(()=>readTime);fail(false)
     }catch{setData({});fail(true)}
     if(!abort.signal.aborted)timer=window.setTimeout(load,30000)
   }
   load()
   const clock=setInterval(()=>tick(n=>n+1),5000)
   return ()=>{abort.abort();clearInterval(clock);clearTimeout(timer)}
 },[])
 const samples=(s:Item)=>Object.hasOwn(data,s.ID)?data[s.ID]:[]
 function health(s:Item){
   if(s.Paused)return 'paused'
   const latest=samples(s).at(-1)
   const age=latest?now-Date.parse(latest.Checked):Infinity
   return latest&&age>= -1000&&age<90000?latest.State:'unknown'
 }
 const states=['all','up','degraded','down','unknown','paused']
 const rows=services.filter(s=>(state==='all'||state===health(s))&&s.Name?.toLowerCase().includes(query.toLowerCase()))
 const chosen=rows.find(s=>s.ID===id)??rows[0]
 const history=chosen?samples(chosen):[],latest=history.at(-1)
 return <div className="scroll monitors"><section>
  <div className="monitorFilters">{states.map(k=><button key={k} className={k} aria-pressed={state===k} onClick={()=>select(k)}>{k}<b>{k==='all'?services.length:services.filter(s=>health(s)===k).length}</b></button>)}</div>
  <div className="row"><input type="search" aria-label="Find monitor" placeholder="Find monitor" value={query} onChange={e=>filter(e.target.value)}/>
  </div>
  {rows.map(s=><button key={s.ID} disabled={busy} aria-pressed={s===chosen} onClick={()=>pick(s.ID)}><span className="monitorName"><strong>{s.Name}</strong>{!s.Paused&&samples(s).length>0&&<span className="miniTrend" aria-hidden="true">{samples(s).slice(-16).map(x=><i key={x.Checked} className={x.State}/>)}</span>}</span><span className={health(s)}>{health(s)}</span></button>)}
  {!!imports.length&&<details className="pendingChecks">
   <summary>Paused Kuma imports ({imports.length})</summary>
   <small>Choose the destination under Status pages → Page monitors. Verify older imports before moving them.</small>
   <button onClick={pages} disabled={busy}>Open status pages</button>
   {Array.from(new Set(imports.map(x=>x.HomeGroup))).map(group=>{
     const members=imports.filter(x=>x.HomeGroup===group)
     return <div key={group}><strong>{members[0].Description}</strong>
       {members.map(x=><div key={x.ID}>{x.Name} <small>#{x.ID.slice(11)}</small></div>)}</div>
   })}
  </details>}
  <button onClick={add} disabled={busy}><Mark kind="add"/>Add service to monitor</button>
 </section><section>
  {!problem&&queued!==null&&<div className="row"><small>Notification queue</small><small>{queued} pending · {exhausted} exhausted</small></div>}
  {!problem&&exhausted!=='0'&&<p role="alert">{exhausted===null?'Notification queue unavailable. Check database permissions.':exhausted+' notification deliveries exhausted all retries. Review the notifier and outbox.'}</p>}
  {problem&&<p role="alert">Readings unavailable. Check the monitoring service and database permissions.</p>}
  {chosen?<><div className="row"><h2>{chosen.Name}</h2><button disabled={busy} onClick={()=>save('monitor',chosen.ID,{Paused:!chosen.Paused})}>{chosen.Paused?'Resume':'Pause'} checks</button></div>
   <p>Registry ID <code>{chosen.ID}</code></p>
   <small>Only operator-approved targets can run. Changes apply after the next control refresh and scheduled check.</small>
   <CheckTiming key={JSON.stringify([chosen.ID,chosen.Timing])} service={chosen} save={save} busy={busy}/>
   <div className="readout"><strong className={health(chosen)}>{health(chosen)}</strong>{latest&&<span>Last check · {new Date(latest.Checked).toLocaleString()} · {latest.MS} ms</span>}</div>
   {history.length?<><h2>Recent checks</h2>
    <div className="beats">{history.map(x=><i key={x.Checked} className={x.State} title={new Date(x.Checked).toLocaleString()+' · '+x.State+' · '+x.MS+' ms'}/>)}</div>
    {history.slice().reverse().map(x=><div className="row reading" key={x.Checked}><time>{new Date(x.Checked).toLocaleString()}</time><span className={x.State}>{x.State}</span><span>{x.MS} ms</span></div>)}</>:<p>No measurements yet.</p>}
  </>:<p>No matching services.</p>}
 </section></div>
}
