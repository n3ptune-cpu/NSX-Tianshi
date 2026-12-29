import {useEffect,useState} from 'react'
import {Mark,mount,useFeed,useTheme,type Theme} from './shared'
const labels={up:'Operational',down:'Outage',degraded:'Degraded',unknown:'Unknown'}
type State=keyof typeof labels
type Entry={history?:{days:number[],ms:number,latency?:number[]},name:string,state:State,group?:string}
type Notice={kind:'maintenance'|'incident',start:string,end?:string,title:string,message:string,scope?:string}
type Feed={notice?:string,title?:string,events?:Notice[],theme?:Theme,generated_at:string,services:Entry[]}
function decode(x:unknown){
  const feed=x as Feed
  if((feed?.notice!==undefined&&typeof feed.notice!=='string')||(feed?.title!==undefined&&(typeof feed.title!=='string'||Array.from(feed.title).length>80))||
    typeof feed?.generated_at!=='string'||!Number.isFinite(Date.parse(feed.generated_at))||
    !Array.isArray(feed.services)||feed.services.some(s=>typeof s?.name!=='string'||!s.name.trim()||
      typeof s.state!=='string'||!Object.hasOwn(labels,s.state)||(s.group!==undefined&&typeof s.group!=='string'))) throw Error()
  if(feed.events!==undefined&&(!Array.isArray(feed.events)||feed.events.some(e=>
    !e||!['maintenance','incident'].includes(e.kind)||typeof e.title!=='string'||typeof e.message!=='string'||
    (e.scope!==undefined&&typeof e.scope!=='string')||!Number.isFinite(Date.parse(e.start))||
    (e.end!==undefined&&!(Date.parse(e.end)>Date.parse(e.start)))||(e.kind==='maintenance'&&!e.end))))throw Error()
  for(const s of feed.services){
    const h=s.history
    if(h!==undefined&&(!h||!Array.isArray(h.days)||h.days.length!==30||
      (h.latency!==undefined&&(!Array.isArray(h.latency)||h.latency.length!==30||h.latency.some(v=>!Number.isInteger(v)||v< -1||v>60000)))||
      h.days.some(p=>!Number.isInteger(p)||p< -1||p>100)||!Number.isInteger(h.ms)||h.ms<0||h.ms>60000))throw Error()
  }
  return feed
}
function Status(){
  const [query,search]=useState(''),[filter,select]=useState<State|'all'>('all')
  const {data,failed,clock}=useFeed('./status.json',decode,30000)
  const title=data?.title?.trim()||'Tianshi'
  useEffect(()=>{document.title=title+' · Service status'},[title])
  useTheme(data?.theme,'#000000','#7aa2ff')
  const [,tick]=useState(0)
  useEffect(()=>{
    const timer=setInterval(()=>tick(x=>x+1),1000)
    return ()=>clearInterval(timer)
  },[])
  const now=clock()
  const age=data?now-Date.parse(data.generated_at):Infinity
  const stale=!Number.isFinite(age)||age< -1000||age>=120000
  const rows=data?.services??[]
  const phase=(e:Notice)=>Date.parse(e.start)>now?'Scheduled':e.end&&Date.parse(e.end)<=now?
    (e.kind==='maintenance'?'Completed':'Resolved'):'In progress'
  const rank=(e:Notice)=>phase(e)==='In progress'?0:phase(e)==='Scheduled'?1:2
  const events=[...(data?.events??[])].sort((a,b)=>rank(a)-rank(b)||(rank(a)===1?1:-1)*(Date.parse(a.start)-Date.parse(b.start)))
  const active=events.filter(e=>phase(e)==='In progress')
  const summary=!data?(failed?'Status unavailable':'Checking services…'):stale?'Updates delayed':
    active.some(e=>e.kind==='incident')?'Incident in progress':
    rows.some(s=>s.state==='down')?'Service outage':active.length?'Maintenance in progress':
    !rows.length?'No public services':
    rows.some(s=>s.state==='degraded')?'Degraded performance':
    rows.some(s=>s.state==='unknown')?'Some checks pending':'All systems operational'
  const level=!data||stale?'unknown':active.some(e=>e.kind==='incident')||rows.some(s=>s.state==='down')?'down':
    active.length||rows.some(s=>s.state==='degraded')?'degraded':rows.length&&rows.every(s=>s.state==='up')?'up':'unknown'
  const counts={up:0,down:0,degraded:0,unknown:0}
  for(const s of rows)counts[stale?'unknown':s.state]++
  const groups=new Map<string,Entry[]>()
  for(const s of rows){
    const key=s.group||'Services'
    if(filter!=='all'&&filter!==(stale?'unknown':s.state))continue
    if(!(key+' '+s.name).toLowerCase().includes(query.trim().toLowerCase()))continue
    if(!groups.has(key))groups.set(key,[])
    groups.get(key)!.push(s)
  }
  return <main className="report"><header><strong className="wordmark">{title}</strong><small>Service status</small></header>
    <div className="health" data-level={level}><h1 role="status"><Mark kind={level}/>{summary}</h1>
    {data&&<small>Last snapshot · {new Date(data.generated_at).toUTCString()}</small>}
    </div>
    {!stale&&data?.notice&&<p className="notice">{data.notice}</p>}
    {rows.length>0&&<div className="statusTools">
      <div className="stateFilters">{(['all','up','degraded','down','unknown'] as const).map(k=><button key={k} className={k} aria-pressed={filter===k} onClick={()=>select(k)}>
      <b>{k==='all'?rows.length:counts[k]}</b>{k==='all'?'All services':k==='down'?'Outages':labels[k]}</button>)}</div>
      <div className="searchbox"><Mark kind="search"/><input type="search" aria-label="Find a service or group" placeholder="Find a service or group…" value={query} onChange={e=>search(e.target.value)}/></div>
    </div>}
    {!!rows.length&&!groups.size&&<div className="row noResults">No matching services<button onClick={()=>{search('');select('all')}}>Clear filters</button></div>}
    {Array.from(groups,([group,items])=><section key={group}><h2><Mark kind="server"/>{group}<span className="count">{items.length}</span></h2>
      {items.map((s,i)=>{const state=stale?'unknown':s.state
        return <article key={i}><strong>{s.name}</strong><span className={state}><Mark kind={state}/>{labels[state]}</span>
        {!stale&&s.history&&<div className="trend">
          <div className="bars" aria-hidden="true">{s.history.days.map((p,j)=>{
            const day=new Date(Date.parse(data!.generated_at)-(29-j)*86400000).toISOString().slice(0,10)
            return <i key={j} title={day+' · '+(p<0?'No checks':p+'% successful')} className={p<0?'gap':p===100?'good':p===0?'bad':'mixed'}/>
          })}</div>
          <div className="axis"><span>29 days ago · UTC</span><span>Today</span></div>
          <small>{s.history.days[29]<0?'No checks today':s.history.days[29]+'% successful today · '+s.history.ms+' ms average'}</small>
          {s.history.latency&&<details>
            <summary><Mark kind="pulse"/>Response time</summary>
            <ResponseGraph samples={s.history.latency} end={Date.parse(data!.generated_at)}/>
          </details>}
        </div>}</article>})}
    </section>)}
    <section className="timeline"><h2><Mark kind="clock"/>Incidents &amp; maintenance</h2>
      {!events.length&&<small>{!data||stale?'Current notices unavailable':'No published events'}</small>}
      {events.map((e,i)=><details data-phase={stale?'stale':phase(e)} key={e.start+e.title+i} open={!stale&&phase(e)==='In progress'}>
        <summary><strong>{e.title}</strong><small>{e.kind==='incident'?'Incident':'Maintenance'} · {e.scope||'All services'} · {stale?'Last known notice':phase(e)}</small>
        <small><time dateTime={e.start}>{new Date(e.start).toUTCString()}</time>{e.end&&<> — <time dateTime={e.end}>{new Date(e.end).toUTCString()}</time></>}</small></summary>
        <p>{e.message}</p>
      </details>)}
    </section>
  </main>
}
function ResponseGraph({samples,end}:{samples:number[],end:number}){
  const peak=Math.max(...samples)
  if(peak<0)return <small>No response times recorded</small>
  const date=(i:number)=>new Date(end-(29-i)*86400000).toISOString().slice(0,10)
  return <figure className="latency">
    <figcaption>Daily average · UTC</figcaption>
    <div className="plot">
      {samples.map((ms,i)=>{
        const label=date(i)+' · '+(ms<0?'No samples':ms+' ms')
        return <span key={i} title={label}>{ms>=0?
          <meter aria-label={label} min={0} max={Math.max(1,peak)} value={ms}/>:
          <span aria-label={label} role="img"/>}</span>
      })}
    </div>
    <div className="axis"><span>{date(0)}</span><span>{date(29)}</span></div>
    <small>Peak daily average · {peak} ms</small>
  </figure>
}
mount(<Status/>)
