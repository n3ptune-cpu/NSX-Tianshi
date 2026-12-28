import {useEffect,useState} from 'react'
import {Mark,mount,useFeed,useTheme,type Theme} from './shared'
import {ServiceIcon} from './icons'
type Link={stats?:string[],clusterStats?:boolean,icon?:string,name:string,description:string,url:string}
type Group={name:string,links:Link[]}
type DirectoryData={Groups:Group[],Theme?:Theme,Widgets?:{Weather:boolean,City:string,Compact:boolean,Clock?:boolean,Hour12?:boolean,SameTab?:boolean,Alphabetical?:boolean,HideIcons?:boolean,Columns?:number,Proxmox:boolean},
 Weather?:{Place:string,Celsius:number,Code:number,Stale:boolean},Cluster?:{Nodes:number,CPU:number,RAM:number,RootDisk:number}}
function decode(raw:unknown){
  const x=Array.isArray(raw)?raw:(raw as DirectoryData)?.Groups
  if(!Array.isArray(x))throw Error()
  for(const g of x as Group[]){
    if(typeof g?.name!=='string'||!Array.isArray(g.links))throw Error()
    for(const l of g.links){
      if((l?.icon!==undefined&&typeof l.icon!=='string')||typeof l?.name!=='string'||typeof l.description!=='string'||typeof l.url!=='string')throw Error()
      if(l.stats!==undefined&&(!Array.isArray(l.stats)||l.stats.some((s:unknown)=>typeof s!=='string')))throw Error()
      const url=new URL(l.url)
      if(!['https:','http:'].includes(url.protocol)||url.username||url.password)throw Error()
    }
  }
  return (Array.isArray(raw)?{Groups:x}:raw) as DirectoryData
}
function Clock({hour12}:{hour12:boolean}){
 const [now,setNow]=useState(()=>new Date())
 useEffect(()=>{const timer=setInterval(()=>setNow(new Date()),10000);return ()=>clearInterval(timer)},[])
 return <time dateTime={now.toISOString()}>{now.toLocaleDateString(undefined,{weekday:'short',day:'numeric',month:'short'})} · {now.toLocaleTimeString(undefined,{hour:'2-digit',minute:'2-digit',hour12})}</time>
}
type Uptime={up:number,down:number,degraded:number,unknown:number,uptime24h:number|null,outages:string[]}
function decodeUptime(raw:unknown){
  const u=raw as Uptime
  if(![u.up,u.down,u.degraded,u.unknown].every(n=>Number.isSafeInteger(n)&&n>=0)||
     !Array.isArray(u.outages)||u.outages.length!==u.down||u.outages.some(n=>typeof n!=='string')||
     (u.uptime24h!==null&&(!Number.isFinite(u.uptime24h)||u.uptime24h<0||u.uptime24h>100)))throw Error()
  return u
}
function Availability(){
  const {data:u}=useFeed('/api/uptime',decodeUptime,30000)
  const [dismissed,dismiss]=useState('')
  const key=u?JSON.stringify(u.outages):''
  useEffect(()=>{if(u&&!u.down)dismiss('')},[u])
  if(!u||!(u.up+u.down+u.degraded+u.unknown))return null
  return <section className="availability" aria-label="Service health">
    <div><strong><Mark kind="pulse"/> Uptime</strong><span>{u.up} up</span><span className={u.down?'down':''}>{u.down} down</span>
      {!!u.degraded&&<span>{u.degraded} degraded</span>}
      {!!u.unknown&&<span>{u.unknown} unknown</span>}
      {u.uptime24h!==null&&<span>{u.uptime24h.toFixed(1)}% · 24h</span>}
    </div>
    {u.down>0&&dismissed!==key&&<aside role="status">
      <span>{u.outages.slice(0,3).join(', ')}{u.down>3?' and '+(u.down-3)+' more':''} {u.down===1?'is':'are'} down</span>
      <button onClick={()=>dismiss(key)} aria-label="Dismiss outage">Dismiss</button>
    </aside>}
  </section>
}
function Directory(){
  const [closed,toggle]=useState<Set<string>>(new Set())
  const {data,failed}=useFeed('/api/directory',decode,60000)
  const [query,search]=useState('')
  useTheme(data?.Theme,'#000000','#7aa2ff',true)
  const {Widgets:w,Weather:weather,Cluster:cluster}=data??{}
  const groups=data?.Groups.map(g=>({...g,links:g.links.filter(l=>
    [g.name,l.name,l.description].join(' ').toLowerCase().includes(query.trim().toLowerCase())
  )})).filter(g=>g.links.length)
  if(w?.Alphabetical)groups?.forEach(g=>g.links.sort((a,b)=>a.name.localeCompare(b.name,undefined,{numeric:true})))
  return <main className={w?.Compact?'directory compact':'directory'}>
    <header><strong className="wordmark">Tianshi</strong><div className="homeMeta">{w?.Clock&&<Clock hour12={!!w.Hour12}/>}<a href="/manage/">Management</a></div></header>
    <div className="toolbar"><div className="searchbox"><Mark kind="search"/><input type="search" autoComplete="off" placeholder="Search Google or filter services…"
      aria-label="Filter services or press Enter to search Google" value={query} onChange={e=>search(e.target.value)}
      onKeyDown={e=>{if(e.key==='Escape'&&!e.nativeEvent.isComposing)search('');if(e.key==='Enter'&&!e.nativeEvent.isComposing&&query.trim())
        window.open('https://www.google.com/search?q='+encodeURIComponent(query.trim()),'_blank','noopener,noreferrer')}}/>
    </div>
    {w?.Weather&&<section><strong><Mark kind="cloud"/>{weather?weather.Place+' · '+weather.Celsius+'°C':w.City+' · Weather unavailable'}</strong>
      <small>{weather?.Stale?'Last known · ':''}<a href="https://open-meteo.com/" target="_blank" rel="noreferrer">Open-Meteo</a> · GeoNames</small></section>}
    {w?.Proxmox&&!data?.Groups.some(g=>g.links.some(l=>l.clusterStats))&&<section className="clusterWidget">
      <div className="clusterTitle"><strong><Mark kind="server"/>Proxmox cluster</strong>{cluster&&<small>{cluster.Nodes} {cluster.Nodes===1?'node':'nodes'}</small>}</div>
      {cluster?<>
      <div className="metrics">{(['CPU','RAM','RootDisk'] as const).map(k=><label key={k}>{k==='RootDisk'?'Root disk':k} {cluster[k]}%<meter max={100} value={cluster[k]}/></label>)}</div></>:<small>Readings unavailable</small>}</section>}
    </div>
    {!groups?.length&&<p role="status">{failed?'Directory unavailable':data?'No matching services':'Loading…'}</p>}
    {data&&<Availability/>}
    <div className="grid" data-columns={w?.Columns}>{groups?.map(g=>{
      const open=!!query.trim()||!closed.has(g.name)
      return <section key={g.name}>
      <h2><button className="groupToggle" disabled={!!query.trim()} aria-expanded={open} onClick={()=>{
       const next=new Set(closed);if(open)next.add(g.name);else next.delete(g.name);toggle(next)
      }}><Mark kind="folder"/>{g.name} <span className="count">{g.links.length}</span><span aria-hidden="true">{open?'−':'+'}</span></button></h2>{open&&<div className="entries">{g.links.map((l,j)=>
      <a key={j} href={l.url} rel="noreferrer" target={w?.SameTab?"_self":"_blank"}>{!w?.HideIcons&&<ServiceIcon icon={l.icon} name={l.name}/>}<span><strong>{l.name}</strong><small>{l.description}</small>
        {!!l.stats?.length&&<span className="cardStats">{l.stats.map(stat=><span key={stat}>{stat}</span>)}</span>}
        {l.clusterStats&&w?.Proxmox&&<span className="cardStats">{cluster?
          <><span>CPU {cluster.CPU}%</span><span>RAM {cluster.RAM}%</span><span>Disk {cluster.RootDisk}%</span><span>{cluster.Nodes} nodes</span></>:
          'Cluster readings unavailable'}</span>}</span><Mark kind="link"/></a>)}</div>}
    </section>})}</div>
  </main>
}
mount(<Directory/>)
