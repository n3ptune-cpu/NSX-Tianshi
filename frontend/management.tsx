import {useEffect,useRef,useState,type FormEvent} from 'react'
import {Mark,mount,useTheme,type Theme} from './shared'
import {IconPicker,ServiceIcon} from './icons'
import {Appearance,SiteSettings,Monitors,type Site,type Grant} from './studio'
import {PageChecks,type PageTarget,type Rule} from './pageChecks'
export type Item=Theme & {KumaSite?:string,KumaKind?:string,PageMode?:boolean,PageCheck?:PageTarget,Timing?:{IntervalSeconds:number,FailureThreshold:number},Paused?:boolean,Notice?:string,Site?:Site,Grant?:Grant,Panel?:string,Font?:string,Size?:number,Ink?:string,Icon?:string,ShareHistory?:boolean,Image?:string,ID:string,Name?:string,Title?:string,Description?:string,URL?:string,HomeGroup?:string,StatusGroup?:string,
 HomeStats?:boolean,HomeUptime?:boolean,ClusterStats?:boolean,ShowHome?:boolean,Published?:boolean,PublicLabel?:string,Hidden?:boolean,Kind?:string,Message?:string,
 SiteID?:string,Start?:string,End?:string|null,ServiceID?:string,Background?:string,Accent?:string,Dimming?:number,WallpaperID?:string,
 Columns?:number,Clock?:boolean,Hour12?:boolean,SameTab?:boolean,Alphabetical?:boolean,HideIcons?:boolean,Compact?:boolean,Weather?:boolean,Proxmox?:boolean,City?:string}
type AdminAccess={Name:string,Subject:string,Direct:boolean,Groups:string[]|null}
type Config={DefaultAlerts?:boolean,Sites?:Site[],Grants?:Grant[],DefaultNotice?:string,HomeGroups:Item[],StatusGroups:Item[],Services:Item[],Events:Item[],Home:Item,Management:Item,SignIn?:Item,Status:Item,Widgets:Item}
const endpoint='/api/manage/config'
const titles=['All services','Home groups','Status groups','Incidents & maintenance','Appearance','Widgets','Status pages','Monitors','Permissions']
const kinds=['service','home-group','status-group','event','theme','widgets','site','monitor','grant']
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
function AccessScreen({waiting=false,detail=''}:{waiting?:boolean,detail?:string}){
 return <main className="entryScreen">
  <section className="entryBar" aria-labelledby="entryTitle">
   <div className="entryBrand"><span className="entryLogo"><Mark kind="pulse"/></span><h1 id="entryTitle">{waiting?'Waiting for access':'Tianshi'}</h1></div>
   <div className="entryMessage" role="status">
    <p>{waiting?'You are signed in with Pocket ID, but no Tianshi page access has been assigned yet. Ask an administrator to grant a role.':detail||'Sign in with your Pocket ID account to manage services and status pages.'}</p>
    {!waiting&&<small>Management access is restricted to approved accounts.</small>}
   </div>
   {waiting?<form className="entrySignout" method="post" action="/auth/logout"><button className="entryAction" type="submit">Sign out</button></form>:<a className="entryAction" href="/auth/login">Sign in with Pocket ID</a>}
  </section>
 </main>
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
 const [groupsEnabled,enableGroups]=useState(false)
 const [imports,setImports]=useState<string[]>([])
 const [rules,setRules]=useState<Rule[]>([])
 const [access,setAccess]=useState<AdminAccess>()
 const [admin,setAdmin]=useState(false),[roles,setRoles]=useState<Record<string,string>>({}),[waiting,setWaiting]=useState(false)
 const [cfg,configure]=useState<Config>(),[rev,version]=useState(0),[csrf,token]=useState('')
 const [page,go]=useState(0),[offset,skip]=useState(0),[q,search]=useState(''),[group,filter]=useState('')
 const [limit,resize]=useState(10),[audience,show]=useState('all'),[monitor,inspect]=useState('')
 const [draft,edit]=useState<Item>(),[message,notify]=useState(''),[busy,lock]=useState(false)
 const actor=useRef(''),[expired,reauth]=useState(false)
 async function resume(){
   lock(true)
   try{
     const res=await fetch(endpoint,{cache:'no-store',redirect:'error'})
     const key=res.headers.get('X-CSRF-Token')
     if(!res.ok||!key||!actor.current||actor.current!==res.headers.get('X-Tianshi-Actor'))throw Error()
     const body=await res.json()
     if(!body.Config||(body.Admin===true)!==admin||JSON.stringify(body.Roles??{})!==JSON.stringify(roles))throw Error()
     setAccess(body.Access);token(key);reauth(false)
     notify(body.Revision===rev?'Session restored. Review your draft before saving.':'Another editor saved changes. Copy your draft and reload before editing.')
   }catch{notify('Sign in with the original account and permissions, then try again.')}finally{lock(false)}
 }
 function accept(body:{KumaImports?:string[],PageRules?:Rule[],Access?:AdminAccess,Revision:number,Config:Config,GroupsEnabled?:boolean,Admin:boolean,Roles?:Record<string,string>}){
   if(!Number.isSafeInteger(body.Revision)||!body.Config)throw Error()
   setImports(body.Admin?body.KumaImports??[]:[]);setRules(body.PageRules??[]);setAccess(body.Access);enableGroups(body.GroupsEnabled===true);setAdmin(body.Admin===true);setRoles(body.Roles??{})
   if(body.Admin!==true&&page!==3)go(6)
   version(body.Revision);configure(body.Config)
 }
 useEffect(()=>{
   const abort=new AbortController()
   fetch(endpoint,{cache:'no-store',redirect:'error',signal:abort.signal}).then(async res=>{
     if(res.status===401){notify('Sign in with Pocket ID to continue.');return}
     if(res.status===403){setWaiting(true);return}
     const key=res.headers.get('X-CSRF-Token')
     if(!res.ok||!key)throw Error()
     actor.current=res.headers.get('X-Tianshi-Actor')??'';token(key);accept(await res.json())
   }).catch(()=>notify('Tianshi Management is unavailable right now.'))
   return ()=>abort.abort()
 },[])
 const [branding,setBranding]=useState<Theme>()
 useEffect(()=>{
   if(cfg||(!message&&!waiting))return
   const abort=new AbortController()
   fetch('/auth/branding',{cache:'no-store',redirect:'error',signal:abort.signal})
    .then(r=>r.ok?r.json():undefined).then(setBranding).catch(()=>{})
   return ()=>abort.abort()
 },[cfg,message,waiting])
 useTheme(cfg?cfg.Management:branding,'#000000','#7aa2ff',!cfg)
 if(!cfg)return <AccessScreen waiting={waiting} detail={message}/>
 if(!admin&&Object.keys(roles).length===0)return <AccessScreen waiting/>
 const allGroups=cfg.HomeGroups??[],statuses=cfg.StatusGroups??[]
 const inventory=(cfg.Services??[]).filter(s=>!s.PageCheck)
 const pending=new Set(imports)
 const services=inventory.filter(s=>!pending.has(s.ID))
 const pausedImports=inventory.filter(s=>pending.has(s.ID)).map(s=>({...s,Description:allGroups.find(g=>g.ID===s.HomeGroup)?.Name}))
 // Legacy imports reference hidden groups until conversion. Keep mixed groups accessible.
 const homes=allGroups.filter(g=>!g.Hidden||!/^kuma-group-[1-9][0-9]*$/.test(g.ID)||services.some(s=>s.HomeGroup===g.ID))
 const sites:Site[]=[...(admin||roles.default?[{ID:'default',Slug:'',Enabled:true,Alerts:cfg.DefaultAlerts,Theme:cfg.Status??{},Notice:cfg.DefaultNotice||''}]:[]),...(cfg.Sites??[])]
 function publicPages(item:Item){
   return sites.filter(site=>site.ID==='default'
     ? item.Published&&statuses.some(g=>g.ID===item.StatusGroup&&!g.Hidden)
     : site.Enabled&&site.Listings?.some(l=>l.ServiceID===item.ID))
     .map(site=>site.Slug?'/status/'+site.Slug+'/':'Default')
 }
 function visibility(item:Item){
   const pages=publicPages(item)
   return <span className={pages.length?'visibility shared':'visibility'} title={pages.join(', ')}>
     <Mark kind={pages.length?'eye':'lock'}/>{pages.length?pages.length===1?pages[0]:pages.length+' pages':'Private'}
   </span>
 }
 const eventSites=sites.filter(site=>admin||roles[site.ID]==='responder')
 const pageName=(id?:string)=>{const site=sites.find(s=>s.ID===(id||'default'));return site?.Slug?'/status/'+site.Slug+'/':'Default'}
 const eventSite=eventSites.find(s=>s.ID===(draft?.SiteID||'default'))??eventSites[0]
 const siteRows:Item[]=sites.map(site=>({ID:site.ID,Name:site.Theme.Title||'Status',Site:site}))
 const appearances:Item[]=[
   ...(['Home','Management','SignIn'] as const).map(ID=>({...cfg[ID],ID,Name:ID==='SignIn'?'Sign-in screen':ID})),
   ...sites.map(site=>({...site.Theme,Site:site,ID:site.ID,Name:site.ID==='default'?'Default status page':site.Theme.Title||site.Slug,Notice:site.Notice}))
 ]
 const pages:Item[][]=[services,homes,statuses,cfg.Events??[],appearances,[{...cfg.Widgets,ID:'Home',Name:'Home widgets'}],siteRows,[],(cfg.Grants??[]).map(g=>({ID:g.ID,Name:g.Subject,Grant:g}))]
 function design(site:Site){
   go(4);edit({...site.Theme,ID:site.ID,Name:site.Theme.Title||'Status',Site:site,Notice:site.Notice});notify('')
 }
 function cancel(){if(!admin&&page!==3)go(6);edit(undefined);notify('')}
 const rows=pages[page].filter(x=>(page!==0||audience==='all'||(audience==='home'?x.ShowHome:audience==='paused'?x.Paused:audience==='public'?publicPages(x).length>0:!publicPages(x).length))&&(!group||x[scope]===group)&&[x.Name,x.Title,x.PublicLabel,page===3?pageName(x.SiteID):'',...(page===0?publicPages(x):[])].join(' ').toLowerCase().includes(q.trim().toLowerCase()))
 const start=Math.min(offset,Math.max(0,Math.floor((rows.length-1)/limit)*limit))
 function jump(n:number,g='',key:typeof scope='HomeGroup'){drawer.current?.close();setScope(key);show("all");inspect("");go(n);skip(0);search('');filter(g);edit(undefined);notify('')}
 async function save(e:FormEvent<HTMLFormElement>){
   e.preventDefault()
   if(!draft||busy)return
   const f=new FormData(e.currentTarget),str=(k:string)=>String(f.get(k)??'').trim()
   const ID=draft.ID
   const style:Theme={Logo:str('Logo'),Favicon:str('Favicon'),Position:str('Position'),Title:draft.Site||ID==='Status'?str('Title'):'',Font:str('Font'),Size:Number(str('Size')),Panel:str('Panel'),Ink:str('Ink'),WallpaperID:str('WallpaperID'),Background:str('Background'),Accent:str('Accent'),Dimming:Number(str('Dimming')),
     PanelTransparency:Number(str('PanelTransparency')),ButtonTransparency:Number(str('ButtonTransparency')),Button:str('Button'),ButtonInk:str('ButtonInk')}
   let Value:object
   if(page===0)Value={ID,Icon:str('Icon'),Name:str('Name'),Description:str('Description'),URL:str('URL'),HomeGroup:str('HomeGroup'),ShowHome:f.has('ShowHome'),ClusterStats:f.has('ClusterStats'),
    HomeStats:f.has('HomeStats'),HomeUptime:f.has('HomeUptime'),
     Published:f.has('Published'),ShareHistory:f.has('Published')&&f.has('ShareHistory'),PublicLabel:str('PublicLabel'),StatusGroup:str('StatusGroup')}
   else if(page<3)Value={ID,Name:str('Name'),Hidden:f.has('Hidden')}
   else if(page===3)Value={ID,SiteID:eventSite?.ID,Kind:str('Kind'),Title:str('Title'),Message:str('Message'),ServiceID:str('ServiceID'),
     Start:str('Start')+':00Z',End:str('End')?str('End')+':00Z':null}
   else if(page===4)Value=style
   else if(page===6)Value={ID,Zone:str('Zone'),Network:JSON.parse(str('Network')),Slug:str('Slug'),Enabled:f.has('Enabled'),Listings:JSON.parse(str('Listings')),Theme:{Title:str('Title')}}
   else if(page===8)Value={ID,Group:str('Principal')==='group',Subject:str('Subject'),SiteID:str('SiteID'),Role:str('Role')}
   else Value={Weather:f.has('Weather'),Proxmox:f.has('Proxmox'),City:str('City'),Compact:f.has('Compact'),Clock:f.has('Clock'),Hour12:f.has('Hour12'),SameTab:f.has('SameTab'),Alphabetical:f.has('Alphabetical'),HideIcons:f.has('HideIcons'),Columns:Number(str('Columns'))}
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
     }else if(!f.has('KeepImage')){notify('Select a JPEG first.');return}
   }
   const artwork=!!(image||style.Logo||style.Favicon)
   if(page===4&&JSON.stringify(Value).length>535*1024){notify('Choose a smaller JPEG or save the wallpaper before adding icons.');return}
   const signIn=page===4&&!draft.Site&&ID==='SignIn'
   const publicChange=signIn||page===6||!!draft.Site||(page===0&&f.has('Published'))||page===2||page===3
   if(publicChange){
     const details=page===6?[str('Slug'),str('Zone')?'Network access: '+str('Zone')+' · '+str('Limit')+' checks':'Monitoring off',...JSON.parse(str('Network')).map((r:Rule)=>[r.Kind,r.Host+r.Path,r.Network,r.Port||''].join(' ')),f.has('Enabled')?'Published':'Disabled',...JSON.parse(str('Listings')).map((x:{Label:string,Group:string,History:boolean})=>x.Group+' / '+x.Label+(x.History?' + history':''))]:page===0?[str('PublicLabel'),statuses.find(g=>g.ID===str('StatusGroup'))?.Name,
       f.has('ShareHistory')?'30 days of history and response times':'Current status only']:
       page===2?[str('Name'),f.has('Hidden')?'Hidden':'Visible']:page===3?[pageName(eventSite?.ID),str('ServiceID')?'Service-specific':'Entire page',str('Title'),str('Message'),str('Start'),str('End')]:
       [draft.Name,style.Logo?'Custom logo':'Default logo',style.Favicon?'Custom favicon':'Default favicon',str('Title')||'Tianshi',str('Notice'),str('WallpaperID'),upload instanceof File&&upload.size?upload.name:'']
     if(!confirm([page===6?'Save page settings? Network access stays private.':signIn?'Allow anyone visiting the sign-in screen to see this artwork?':'Approve for public display?',...details].join('\n')))return
   }
   if(page===4&&draft.Site){
     await submit('presentation',ID,{Theme:Value,Notice:str('Notice')},true,artwork)
   }else await submit(kinds[page],ID,Value,publicChange,artwork)
 }
 async function submit(Kind:string,ID:string,Value:object,Approved=false,image=false){
   if(busy)return
   lock(true);notify('')
   try{
     const res=await fetch(endpoint,{method:'POST',redirect:'error',headers:{'Content-Type':'application/json','X-CSRF-Token':csrf,...(image?{'X-Tianshi-Image':'jpeg'}:{})},
       body:JSON.stringify({Revision:rev,Kind,ID,Value,Approved})})
     if(res.status===409){notify('Another editor saved changes. Copy your draft and reload before editing.');return}
     if(res.status===401||res.status===403){if(draft)reauth(true);else configure(undefined);notify('Please sign in again. Your changes were not saved.');return}
     if(res.status===422||res.status===400){notify(page===3?'Check event details. New events are limited to 100 per page and 500 overall.':draft?.PageMode?'Check the network, IP address, name and page limits.':page===6?'Check the page address, services and network allocation. Existing checks must fit the selected ranges and limit.':page===8?'Check the group or user and existing page assignments.':'Check the required fields, image size and group assignments.');return}
     if(!res.ok)throw Error()
     const result=await res.json()
     accept(result)
     if(Kind==='presentation'&&!admin)go(6)
     if(!draft?.PageMode)edit(undefined)
     search('');notify('Saved')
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
    {(admin?[0,1,7,6,2,3,4,5,8]:eventSites.length?[6,3]:[6]).map(i=>{
      const title=titles[i]
      const section=['Directory','','','','Workspace','','Publishing','Monitoring','Access'][i]
      const key=i===2?'StatusGroup':'HomeGroup'
      return <div key={title}>
       {section&&<h2>{section}</h2>}
       <button aria-label={title} title={title} aria-current={page===i&&!group?'page':undefined} disabled={busy||!!draft} onClick={()=>jump(i)}>
        {i>=6?<Mark kind={i===6?'folder':i===7?'pulse':'lock'}/>:<SymbolIcon id={i}/>}<span>{title}</span>{i<4&&<small>{pages[i].length}</small>}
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
 return <>
 {expired&&<main className="entryScreen"><section className="entryBar">
 <div className="entryMessage"><p role="status">{message}</p><small>Keep this tab open. Sign in in another tab, then return here.</small>
 <button disabled={busy} onClick={resume}>Resume editing</button>
 <button onClick={()=>location.reload()}>Discard draft</button></div>
 <a className="entryAction" target="_blank" rel="noopener noreferrer" href="/auth/login">Sign in with Pocket ID</a>
 </section></main>}
 <main hidden={expired} style={expired?{display:'none'}:undefined} className={rail?'workspace rail':'workspace'}>
 <aside className="sidebar">{navigation(false)}</aside>
 <dialog ref={drawer} aria-label="Navigation">{navigation(true)}</dialog>
 <section className="work"><div className="topbar">
 <button className="menu" aria-label="Open navigation" onClick={()=>drawer.current?.showModal()}><SymbolIcon id={7}/></button>
 <h1>{draft?(page===0?(draft.Name?'Edit service':'Add service'):page===4?'Appearance · '+draft.Name:heading):heading}{!draft&&page!==7&&page!==8&&<small className="resultCount">{rows.length}</small>}</h1>
 {admin&&<a href="/home">Home</a>}
 <button disabled={busy} onClick={async()=>{
        lock(true)
        try{
          const res=await fetch('/auth/logout',{method:'POST',credentials:'same-origin',cache:'no-store'})
          if(!res.ok)throw Error()
          location.replace('/')
        }catch{notify('Sign-out could not be confirmed. Please retry.');lock(false)}
      }}><Mark kind="exit"/>Sign out</button></div>
 {message&&<div role="status">{message}</div>}
 {draft?.PageMode&&draft.Site?<PageChecks key={rev+':'+draft.ID}
 pages={sites.filter(s=>s.ID!=='default'&&(admin||roles[s.ID]==='editor'))}
 switchPage={site=>{notify('');edit({ID:site.ID,Name:site.Theme.Title||site.Slug,Site:site,PageMode:true})}} imports={admin&&/^kuma-page-[1-9][0-9]*$/.test(draft.ID)?pausedImports.filter(s=>!s.KumaSite||s.KumaSite===draft.ID):[]} site={draft.Site} rules={draft.Site.Network?.length?draft.Site.Network:rules.filter(r=>r.Zone===draft.Site?.Zone)} checks={(cfg.Services??[]).filter(s=>s.PageCheck?.Site===draft.ID)} busy={busy} save={submit} close={cancel}/>:page===7?<Monitors imports={pausedImports} pages={()=>jump(6)} initial={monitor} services={services} save={submit} busy={busy} add={()=>{jump(0);if(homes.length)edit({ID:crypto.randomUUID()})}}/>:draft?<form key={draft.ID} className="scroll editor" onSubmit={save}>
 <fieldset disabled={busy}>
 {page===0&&<div className="spread serviceForm">
 <section><h2>Service details</h2>
 {input('Name','Name')}{input('URL','Service URL')}{input('Description','Description',false)}
 <label>Home group<select name="HomeGroup" required defaultValue={draft.HomeGroup||(scope==='HomeGroup'?group:'')}>{opts(homes)}</select></label>
 {check('ShowHome','Show on Home')}
 {check('HomeUptime','Include in Tianshi Home uptime and outage alerts')}
 {check('HomeStats','Show API statistics on Home')}
 <small>Connect a provider in the private core settings using service ID <code>{draft.ID}</code></small>
 {check('ClusterStats','Move cluster totals from the toolbar to this card')}
 <small>For a single Proxmox host, use API statistics with a node configured in core.</small>
 <h2>Default status page</h2>
 {input('PublicLabel','Public name',false)}
 <label>Status group<select name="StatusGroup" defaultValue={draft.StatusGroup??(scope==='StatusGroup'?group:'')}><option value="">No group</option>{opts(statuses)}</select></label>
 {check('Published','Publish on the default status page')}
 {check('ShareHistory','Include 30 days of history and response times')}
 </section>
 <section><IconPicker initial={draft.Icon} name={draft.Name}/>
 <h2>Other status pages</h2>
 {sites.filter(site=>site.Listings?.some(l=>l.ServiceID===draft.ID)).map(site=><div key={site.ID} className="siteLine">/status/{site.Slug}/ <small>{site.Enabled?'Published':'Draft'}</small></div>)}
 {(draft.Published||sites.some(s=>s.Listings?.some(l=>l.ServiceID===draft.ID)))&&<button type="button" className="removeListings" onClick={()=>{if(confirm('Remove this service from all status pages, including drafts? This discards page labels and unsaved edits. Monitoring and Home are unchanged.'))void submit('unpublish',draft.ID,{},true)}}>Unpublish everywhere</button>}
 <small>Manage other sites in Status pages. Editing the service URL does not change the approved monitoring target.</small></section></div>}
 {(page===1||page===2)&&input('Name','Name')}
 {(page===1||page===2)&&check('Hidden','Hide this group')}
 {page===3&&<>
 <label>Status page<select value={eventSite?.ID} disabled={!!draft.Kind} onChange={e=>edit({...draft,SiteID:e.target.value,ServiceID:''})}>
 {eventSites.map(s=><option key={s.ID} value={s.ID}>{pageName(s.ID)} · {s.Theme.Title||'Status'}{s.Enabled?'':' (draft)'}</option>)}</select></label>
 <label>Type<select name="Kind" defaultValue={draft.Kind}><option value="incident">Incident</option><option value="maintenance">Maintenance</option></select></label>
 {input('Title','Public title')}
 <label>Public message<textarea name="Message" required defaultValue={draft.Message}/></label>
 {admin?<label>Affected service<select key={eventSite?.ID} name="ServiceID" defaultValue={draft.ServiceID}><option value="">All services</option>
 {eventSite?.ID!=='default'?<>
 {eventSite?.Listings?.map(l=><option key={l.ServiceID} value={l.ServiceID}>{l.Label}</option>)}
 {draft.ServiceID&&!eventSite?.Listings?.some(l=>l.ServiceID===draft.ServiceID)&&<option value={draft.ServiceID}>Unlisted service</option>}</>:services.filter(s=>s.Published||s.ID===draft.ServiceID).map(s=><option key={s.ID} value={s.ID}>{s.Published?s.PublicLabel:(s.Name+' (unpublished)')}</option>)}</select></label>:<small>Applies to the entire selected page.</small>}
 <label>Start · UTC<input name="Start" type="datetime-local" required defaultValue={utc(draft.Start)}/></label>
 <label>End · UTC (required for maintenance)<input name="End" type="datetime-local" defaultValue={utc(draft.End)}/></label>
 </>}
 {page===4&&<Appearance signIn={!draft.Site&&draft.ID==='SignIn'} value={draft} home={draft.ID==='Home'&&!draft.Site} publicPage={!!draft.Site} notice={draft.Notice}/>}
 {page===6&&<SiteSettings rules={rules} sites={sites} site={draft.Site?{...draft.Site,Listings:draft.Site.Listings?.filter(l=>services.some(s=>s.ID===l.ServiceID))}:{ID:draft.ID,Theme:{},Slug:'',Notice:'',Enabled:false}} services={services}/>}
 {page===8&&<section><h2>Assign page access</h2>
 <label>Assign to<select name="Principal" defaultValue={(draft.Grant?draft.Grant.Group:groupsEnabled)?'group':'user'}>
 <option value="group" disabled={!groupsEnabled&&!draft.Grant?.Group}>Pocket ID group</option><option value="user">Individual user</option></select></label>
 <label>Group name or user ID<input name="Subject" required maxLength={512} defaultValue={draft.Grant?.Subject}/></label>
 <small>{groupsEnabled?'Use the exact group name from Pocket ID or the user’s sub for an individual grant. Conflicting roles deny access to that page.':'Group access is disabled. Configure Access.AdminGroups or Access.UseGroups on the server and sign in again.'}</small>
 <label>Page<select name="SiteID" required defaultValue={draft.Grant?.SiteID||''}><option value="">Choose page</option>{sites.map(v=><option key={v.ID} value={v.ID}>{v.Theme.Title||'Status'} /{v.Slug}</option>)}</select></label>
 <label>Role<select name="Role" defaultValue={draft.Grant?.Role||'viewer'}><option value="viewer">Viewer</option><option value="editor">Editor</option><option value="responder">Responder</option></select></label>
 <small>Viewers can inspect the assigned page settings. Editors can manage page checks in assigned networks, notices and design. Responders can post and update page-wide incidents and maintenance. Administrators control membership, publishing and permissions.</small></section>}
 {page===5&&<div className="spread preferences"><section><h2>Home layout</h2>
 <label>Group columns<select name="Columns" defaultValue={draft.Columns??0}>{[0,1,2,3,4,5,6].map(n=><option key={n} value={n}>{n||'Automatic'}</option>)}</select></label>
 {check('Compact','Compact rows')}{check('HideIcons','Hide service icons')}{check('Alphabetical','Sort services A–Z')}{check('SameTab','Open services in this tab')}
 </section><section><h2>Top bar</h2>{check('Clock','Local date and time')}{check('Hour12','Use a 12-hour clock')}{check('Weather','Weather')}{input('City','City',false)}
 <small>Weather refreshes automatically every five minutes.</small>
 {check('Proxmox','Proxmox cluster')}<small>Combined CPU, RAM and root disk usage from the configured cluster.</small></section></div>}
 </fieldset><div className="row editorActions"><button type="button" disabled={busy} onClick={cancel}>Cancel</button><button disabled={busy}>Save changes</button></div></form>:<>
 <div className="row tools"><div className="searchbox"><Mark kind="search"/><input type="search" aria-label={page===0?"Search services":"Search "+titles[page]} placeholder={page===0?'Search services or pages…':'Search '+titles[page].toLowerCase()+'…'} value={q} onChange={e=>{search(e.target.value);skip(0)}}/>
 </div>
 {page===0&&<select className="audience" aria-label="Filter services" value={audience} onChange={e=>{show(e.target.value);skip(0)}}>
 <option value="all">All services</option><option value="home">On Home</option><option value="public">Public</option><option value="private">Private</option><option value="paused">Paused</option></select>}
 {admin&&(page===6||page===8)&&<button disabled={busy} onClick={()=>{notify('');edit({ID:crypto.randomUUID()})}}><Mark kind="add"/>{page===6?'Add status page':'Assign access'}</button>}
 {page<4&&(page===0&&!homes.length?<button onClick={()=>jump(1)}>Create a home group first</button>:
 <button disabled={busy} onClick={()=>{notify('');edit({ID:crypto.randomUUID()})}}><Mark kind="add"/>Add {['service','home group','status group','event'][page]}</button>)}</div>
 <div className="scroll inventory" key={page+':'+start+':'+audience+':'+group}>{admin&&page===8&&<>
 {access&&<section className="selfAccess" aria-label="Your access">
 <h2>Your access</h2>
 <div><strong><bdi>{access.Name||access.Subject}</bdi> · You</strong><span>Administrator</span></div>
 <p>Full access to all pages and settings</p>
 {access.Groups?.map(name=><small key={name}>Pocket ID group · <bdi>{name}</bdi></small>)}
 {access.Direct&&<small>Individual administrator assignment</small>}
 <small>Managed on the server</small>
 {access.Name&&<details><summary>Pocket ID account ID</summary><code>{access.Subject}</code></details>}
 </section>}
 <h2 className="grantHeading">Page assignments ({rows.length})</h2>
 </>}
 {!rows.length&&<p className="empty">{q?"No matches. Try another search.":page===8?"No page assignments yet. Use Assign access to give a group or user access to a page.":"No entries yet."}</p>}{rows.slice(start,start+limit).map(x=>
 <article key={page===4&&x.Site?'site:'+x.ID:x.ID}>{page===0&&<ServiceIcon name={x.Name} icon={x.Icon}/>}<div className="identity"><strong>{x.Name||x.Title}</strong><small>{page===0?(homes.find(h=>h.ID===x.HomeGroup)?.Name??''):
 page===4?(x.Site?(x.Site.Slug?'/status/'+x.Site.Slug+'/':'Public status page'):x.ID==='SignIn'?'Visible before sign-in':x.ID==='Home'?'Allowed networks':'Signed-in administrators'):
 page===3?pageName(x.SiteID)+' · '+utc(x.Start).replace('T',' ')+' UTC'+(x.End?' — '+utc(x.End).replace('T',' ')+' UTC':' · Ongoing'):x.Hidden?'Hidden':''}</small></div>
 {page===0&&<><button className="inspect" aria-label={'Monitor '+x.Name} onClick={()=>{jump(7);inspect(x.ID)}}><Mark kind="pulse"/>{x.Paused?'Paused':'Monitor'}</button>{visibility(x)}</>}
 {x.Site&&page!==4?<><small>{x.Site.Slug?'/status/'+x.Site.Slug+'/':'/'} · {x.Site.Enabled?'Published':'Draft'}</small>
 {admin&&<details className="pageAlerts"><summary>Discord · {x.Site.Alerts?'Enabled':'Off'}</summary>
 <p>Page ID <code>{x.ID}</code></p><small>Configure this ID in the notifier credential first. Only published services use this channel. Page maintenance suppresses alerts for this page.</small>
 <button disabled={busy} onClick={()=>{if(confirm((x.Site?.Alerts?'Disable':'Enable')+' Discord outage and recovery alerts for '+pageName(x.ID)+'?'))void submit('alerts',x.ID,{Enabled:!x.Site?.Alerts},true)}}>{x.Site.Alerts?'Disable alerts':'Enable alerts'}</button></details>}
 {(admin||roles[x.ID]==='editor')&&x.ID!=='default'&&<button disabled={busy} onClick={()=>edit({...x,PageMode:true})}>Page monitors</button>}
 {admin&&x.ID!=='default'&&<button disabled={busy} onClick={()=>edit(x)}>Services & address</button>}
 {admin||roles[x.ID]==='editor'?<button disabled={busy} onClick={()=>design(x.Site!)}>Appearance & notice</button>:<details><summary>View settings</summary><p>{x.Site.Notice||'No notice'}</p><small>{x.Site.Theme.Font||'System'} · {x.Site.Theme.WallpaperID||'flat'}</small></details>}</>:
 <>{x.Grant&&<><small>{x.Grant.Group?'Group':'User'} · {sites.find(v=>v.ID===x.Grant?.SiteID)?.Theme.Title||'Status'} · {x.Grant.Role}</small>
 <button disabled={busy} onClick={()=>{if(confirm('Revoke access to this page?'))void submit('revoke',x.ID,{})}}>Revoke</button></>}
 {admin&&page===3&&<button disabled={busy} onClick={()=>{if(confirm('Permanently remove “'+x.Title+'” from '+pageName(x.SiteID)+'? This can change maintenance suppression.'))void submit('delete-event',x.ID,{},true)}}>Delete event</button>}
 <button disabled={busy} onClick={()=>{edit(x);notify('')}}><Mark kind="edit"/>Edit</button></>}
 {(page===1||page===2)&&actions(x)}</article>)}</div>
 {rows.length>0&&rows.length<=10&&(q||audience!=='all')&&<small role="status">1–{rows.length} of {rows.length}</small>}
 {rows.length>10&&<div className="row pagination"><small>{rows.length?start+1:0}–{Math.min(start+limit,rows.length)} of {rows.length}</small>
 <select aria-label="Rows per page" className="rowLimit" value={limit} onChange={e=>{resize(Number(e.target.value));skip(0)}}>{[10,25,50,100].map(n=><option key={n} value={n}>{n} rows</option>)}</select>
 <button disabled={!start} onClick={()=>skip(start-limit)}>Previous</button>
 <button disabled={start+limit>=rows.length} onClick={()=>skip(start+limit)}>Next</button></div>}</>}
 </section></main></>
}
mount(<Management/>)
