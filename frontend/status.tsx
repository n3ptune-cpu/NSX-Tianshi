import {useEffect,useState} from 'react'
import {mount,useFeed,useTheme,type Theme} from './shared'
const labels={up:'Operational',down:'Outage',degraded:'Degraded',unknown:'Unknown'}
type State=keyof typeof labels
type Entry={name:string,state:State,group?:string}
type Notice={kind:'maintenance'|'incident',start:string,end?:string,title:string,message:string,scope?:string}
type Feed={events?:Notice[],theme?:Theme,generated_at:string,services:Entry[]}
function decode(x:unknown){
  const feed=x as Feed
  if(typeof feed?.generated_at!=='string'||!Number.isFinite(Date.parse(feed.generated_at))||
    !Array.isArray(feed.services)||feed.services.some(s=>typeof s?.name!=='string'||!s.name.trim()||
      typeof s.state!=='string'||!Object.hasOwn(labels,s.state)||(s.group!==undefined&&typeof s.group!=='string'))) throw Error()
  if(feed.events!==undefined&&(!Array.isArray(feed.events)||feed.events.some(e=>
    !e||!['maintenance','incident'].includes(e.kind)||typeof e.title!=='string'||typeof e.message!=='string'||
    (e.scope!==undefined&&typeof e.scope!=='string')||!Number.isFinite(Date.parse(e.start))||
    (e.end!==undefined&&!(Date.parse(e.end)>Date.parse(e.start)))||(e.kind==='maintenance'&&!e.end))))throw Error()
  return feed
}
function Status(){
  const {data,failed}=useFeed('/status.json',decode,30000)
  useTheme(data?.theme,'#0a1c24','#78e5c4')
  const [,tick]=useState(0)
  useEffect(()=>{
    const timer=setInterval(()=>tick(x=>x+1),1000)
    return ()=>clearInterval(timer)
  },[])
  const age=data?Date.now()-Date.parse(data.generated_at):Infinity
  const stale=age<0||age>=120000
  const rows=data?.services??[]
  const now=Date.now(),events=data?.events??[]
  const phase=(e:Notice)=>Date.parse(e.start)>now?'Scheduled':e.end&&Date.parse(e.end)<=now?
    (e.kind==='maintenance'?'Completed':'Resolved'):'In progress'
  const active=events.filter(e=>phase(e)==='In progress')
  const summary=!data?(failed?'Status unavailable':'Checking services…'):stale?'Updates delayed':
    active.some(e=>e.kind==='incident')?'Incident in progress':
    rows.some(s=>s.state==='down')?'Service outage':active.length?'Maintenance in progress':
    !rows.length?'No public services':
    rows.some(s=>s.state==='degraded')?'Degraded performance':
    rows.some(s=>s.state==='unknown')?'Some checks pending':'All systems operational'
  const groups=new Map<string,Entry[]>()
  for(const s of rows){
    const key=s.group||'Services'
    if(!groups.has(key))groups.set(key,[])
    groups.get(key)!.push(s)
  }
  return <main className="report"><header><strong>Tianshi</strong><small>Service status</small></header>
    <h1 role="status">{summary}</h1>
    {data&&<small>Last snapshot · {new Date(data.generated_at).toUTCString()}</small>}
    {Array.from(groups,([group,items])=><section key={group}><h2>{group}</h2>
      {items.map((s,i)=>{const state=stale?'unknown':s.state
        return <article key={i}><strong>{s.name}</strong><span className={state}>{labels[state]}</span></article>})}
    </section>)}
    <section><h2>Incidents &amp; maintenance</h2>
      {!events.length&&<small>{!data||stale?'Current notices unavailable':'No published events'}</small>}
      {events.map((e,i)=><details key={e.start+e.title+i} open={!stale&&phase(e)==='In progress'}>
        <summary><strong>{e.title}</strong><small>{e.kind==='incident'?'Incident':'Maintenance'} · {e.scope||'All services'} · {stale?'Last known notice':phase(e)}</small>
        <small>{new Date(e.start).toUTCString()}{e.end?' — '+new Date(e.end).toUTCString():''}</small></summary>
        <p>{e.message}</p>
      </details>)}
    </section>
  </main>
}
mount(<Status/>)
