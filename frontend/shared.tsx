import {useEffect,useState} from 'react'
import {createRoot} from 'react-dom/client'
export function mount(view:React.ReactNode){
  createRoot(document.getElementById('root')!).render(view)
}
export function useFeed<T>(path:string,decode:(x:unknown)=>T,interval:number){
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
        const value=decode(await res.json())
        if(!stopped){setData(value);setFailed(false)}
      }catch{
        if(!stopped){setFailed(true);setData(undefined)}
      }finally{if(!stopped)timer=window.setTimeout(read,interval)}
    }
    read()
    return ()=>{stopped=true;controller.abort();clearTimeout(timer)}
  },[path,decode,interval])
  return {data,failed}
}

export type Theme={Image?:string,Background?:string,Accent?:string,WallpaperID?:string,Dimming?:number}
export function useTheme(t:Theme|undefined,background:string,accent:string,lake=false){
  useEffect(()=>{
    const colour=(s:string|undefined,fallback:string)=>s&&/^#[a-f0-9]{6}$/i.test(s)?s:fallback
    const bg=colour(t?.Background,background)
    const image=t?.WallpaperID==='lake'||(!t?.WallpaperID&&lake)
    const body=document.body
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
    body.style.setProperty('--ink',light?'#132340':'#f1f7ff')
    body.style.setProperty('--accent',colour(t?.Accent,accent))
    const dim=t?.WallpaperID&&Number.isFinite(t.Dimming)?t.Dimming!:60
    body.style.setProperty('--dim',String(Math.min(100,Math.max(0,dim))/100))
  },[t,background,accent,lake])
}
