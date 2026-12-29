import {useEffect,useState} from 'react'
import {createRoot} from 'react-dom/client'
export function mount(view:React.ReactNode){
  createRoot(document.getElementById('root')!).render(view)
}
// Date is second-precision. Measure elapsed time independently of client clock changes.
export function serverClock(res:Response){
  const date=Date.parse(res.headers.get('Date')??'')
  const age=Number(res.headers.get('Age')??0)
  const base=(Number.isFinite(date)?date:Date.now())+Math.max(0,age)*1000
  const started=performance.now()
  return ()=>base+(performance.now()-started)
}
export function useFeed<T>(path:string,decode:(x:unknown)=>T,interval:number){
  const [clock,setClock]=useState<()=>number>(()=>Date.now)
  const [data,setData]=useState<T>()
  const [failed,setFailed]=useState(false)
  useEffect(()=>{
    let stopped=false, timer=0
    const controller=new AbortController()
    async function read(){
      try{
        const res=await fetch(path,{cache:'no-store',redirect:'error',credentials:path.endsWith('.json')?'omit':'same-origin',
          signal:AbortSignal.any([controller.signal,AbortSignal.timeout(8000)])})
        if(!res.ok) throw Error()
        const time=serverClock(res)
        const value=decode(await res.json())
        if(!stopped){setClock(()=>time);setData(value);setFailed(false)}
      }catch{
        if(!stopped){setFailed(true);setData(undefined)}
      }finally{if(!stopped)timer=window.setTimeout(read,interval)}
    }
    read()
    return ()=>{stopped=true;controller.abort();clearTimeout(timer)}
  },[path,decode,interval])
  return {data,failed,clock}
}

export type Theme={Logo?:string,Favicon?:string,Position?:string,Title?:string,Font?:string,Size?:number,Panel?:string,Ink?:string,Image?:string,Background?:string,Accent?:string,WallpaperID?:string,Dimming?:number,
  PanelTransparency?:number,ButtonTransparency?:number,Button?:string,ButtonInk?:string}
export function surface(hex:string,transparency:number){
  const alpha=Number.isFinite(transparency)?1-Math.max(0,Math.min(100,transparency))/100:1
  return hex+Math.round(alpha*255).toString(16).padStart(2,'0')
}
export function pngURL(icon?:string){
 return icon&&icon.length<=22000&&/^png:[A-Za-z0-9+/]+={0,2}$/.test(icon)?'data:image/png;base64,'+icon.slice(4):''
}
export function useTheme(t:Theme|undefined,background:string,accent:string,lake=false){
  useEffect(()=>{
    const colour=(s:string|undefined,fallback:string)=>s&&/^#[a-f0-9]{6}$/i.test(s)?s:fallback
    const bg=colour(t?.Background,background)
    const image=t?.WallpaperID==='lake'||(!t?.WallpaperID&&lake)
    const body=document.body
    body.style.backgroundPosition=t?.Position||'center'
    const logo=pngURL(t?.Logo)
    body.dataset.logo=logo?'custom':'default'
    body.style.setProperty('--brand-logo',logo?'url("'+logo+'")':'none')
    const favicon=pngURL(t?.Favicon)
    let link=document.querySelector<HTMLLinkElement>('link[data-tianshi]')
    if(!link){link=document.createElement('link');link.rel='icon';link.dataset.tianshi='';document.head.append(link)}
    if(link.href!==(favicon||'data:,'))link.href=favicon||'data:,'
    body.dataset.theme='active'
    body.dataset.wall=image?'lake':'flat'
    const custom=t?.WallpaperID==='custom'&&t.Image&&t.Image.length<=524288&&/^[a-zA-Z0-9+/]+={0,2}$/.test(t.Image)
    if(custom){
      body.dataset.wall='custom'
      body.style.setProperty('--photo','url("data:image/jpeg;base64,'+t?.Image+'")')
    }else body.style.removeProperty('--photo')
    const light=!custom&&!image&&[1,3,5].reduce((a,k,i)=>a+parseInt(bg.slice(k,k+2),16)*[.21,.72,.07][i],0)>148
    body.dataset.light=light?'yes':'no'
    body.style.setProperty('--bg',bg)
    body.style.setProperty('--ink',colour(t?.Ink,light?'#132340':'#f1f7ff'))
    const fonts:Record<string,string>={system:'system-ui',sans:'Arial,sans-serif',serif:'Georgia,serif',mono:'monospace',humanist:'"Trebuchet MS",sans-serif'}
    body.style.fontFamily=t?.Font&&Object.hasOwn(fonts,t.Font)?fonts[t.Font]:fonts.system
    body.style.fontSize=Number.isInteger(t?.Size)&&t!.Size!>=12&&t!.Size!<=20?t!.Size+'px':'14px'
    const panel=colour(t?.Panel,'')
    if(panel)body.style.setProperty('--panel',surface(panel,t?.PanelTransparency??(custom||image?13:0)))
    else body.style.removeProperty('--panel')
    const button=colour(t?.Button,'')
    if(button){
      body.style.setProperty('--action',surface(button,t?.ButtonTransparency??0))
      body.style.setProperty('--action-ink',colour(t?.ButtonInk,'inherit'))
    }else{
      body.style.removeProperty('--action')
      body.style.removeProperty('--action-ink')
    }
    body.style.setProperty('--accent',colour(t?.Accent,accent))
    const dim=t?.WallpaperID&&Number.isFinite(t.Dimming)?t.Dimming!:60
    body.style.setProperty('--dim',String(Math.min(100,Math.max(0,dim))/100))
  },[t,background,accent,lake])
}

const marks={
 search:'M18 10a8 8 0 1 1-16 0 8 8 0 1 1 16 0m-2 6 6 6',
 cloud:'M6 18a5 5 0 0 1 0-10 7 7 0 0 1 13 3 3.5 3.5 0 0 1-1 7z',
 server:'M3 4h18v6H3zM3 14h18v6H3zM7 7h1m-1 10h1',
 folder:'M2 5h8l2 3h10v12H2z',
 link:'M6 18L18 6M7 6h11v11',
 pulse:'M2 12h5l3-9 4 18 3-9h5',
 up:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M7 12l3 3 7-7',
 degraded:'M12 3 2 21h20L12 3zm0 6v5m0 3v.2',
 down:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M8 8l8 8M16 8l-8 8',
 unknown:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M9 9a3 3 0 1 1 4 3l-1 2m0 3v.2',
 clock:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M12 6v6l4 2',
 calendar:'M3 5h18v16H3zM3 10h18M8 3v4m8-4v4',
 add:'M12 4v16M4 12h16',
 edit:'M4 16 16 4l4 4L8 20H4zM13 7l4 4',
 exit:'M10 4H4v16h6M9 12h12m-5-5 5 5-5 5',
 eye:'M2 12Q12 -3 22 12 12 27 2 12zm13 0a3 3 0 1 1-6 0 3 3 0 0 1 6 0',
 lock:'M5 10h14v11H5zM8 10V7a4 4 0 1 1 8 0v3'
}
export function Mark({kind}:{kind:keyof typeof marks}){
 return <svg className="mark" aria-hidden="true" width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round"><path d={marks[kind]}/></svg>
}
