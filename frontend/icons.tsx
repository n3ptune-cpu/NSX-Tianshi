import {useState} from 'react'

const glyphs:Record<string,[string,string]>={
  Server:['#aaafff','M3 4h18v6H3zM3 14h18v6H3zM7 7h1m-1 10h1'],
  Network:['#6ed3ff','M9 3h6v5H9zM3 16h6v5H3zM15 16h6v5h-6zM12 8v4M6 16v-4h12v4'],
  Storage:['#7ce4d0','M4 6a8 3 0 1 0 16 0a8 3 0 1 0-16 0M4 6v12a8 3 0 0 0 16 0V6M4 12a8 3 0 0 0 16 0'],
  Activity:['#77e4b5','M2 12h5l3-9 4 18 3-9h5'],
  Shield:['#ffc378','M12 2l8 3v6q0 7-8 11-8-4-8-11V5zM8 11l3 3 5-5'],
  Cloud:['#8cc6ff','M6 18a5 5 0 0 1 0-10 7 7 0 0 1 13 3 3.5 3.5 0 0 1-1 7z'],
  Book:['#c9a1ff','M12 6Q7 3 2 5v14q5-2 10 1 5-3 10-1V5q-5-2-10 1v14'],
  Calendar:['#ff9fc4','M4 5h16v16H4zM8 3v4m8-4v4M4 10h16M8 14h1m3 0h1m3 0h1'],
  Code:['#a1c9ff','M7 7l-5 5 5 5M17 7l5 5-5 5M14 4l-4 16'],
  Media:['#ffab8b','M3 4h18v16H3zM10 8l6 4-6 4z'],
  Mail:['#89dbf1','M3 5h18v14H3zM3 6l9 7 9-7'],
  Terminal:['#a9e790','M3 4h18v16H3zM7 9l3 3-3 3m6 0h4']
}

export function ServiceIcon({icon='',name=''}:{icon?:string,name?:string}){
  if(icon.startsWith('png:')&&icon.length<=22000&&/^[A-Za-z0-9+/]+=*$/.test(icon.slice(4)))
    return <img className="serviceIcon logo" src={'data:image/png;base64,'+icon.slice(4)} alt=""/>
  const glyph=Object.hasOwn(glyphs,icon)?glyphs[icon]:undefined
  if(!glyph)return <span className="serviceIcon initial" aria-hidden="true">{Array.from(name.trim())[0]?.toUpperCase()||'✦'}</span>
  return <span className="serviceIcon" aria-hidden="true" style={{color:glyph[0]}}>
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round"><path d={glyph[1]}/></svg>
  </span>
}

export function IconPicker({initial,name}:{initial?:string,name?:string}){
  const [icon,setIcon]=useState(initial||'')
  const [error,setError]=useState('')
  return <div className="picker">
    <input type="hidden" name="Icon" value={icon}/>
    <div className="row"><strong>Home icon</strong><ServiceIcon icon={icon} name={name}/></div>
    <div className="choices">{['',...Object.keys(glyphs)].map(key=>
      <button key={key} type="button" aria-pressed={icon===key} title={key||'Initial'} aria-label={key||'Initial'}
        onClick={()=>{setIcon(key);setError('')}}><ServiceIcon icon={key} name={name}/></button>)}</div>
    <label>Or upload a PNG logo · 128 × 128 px and 16 KiB maximum
      <input type="file" accept="image/png" onChange={async e=>{
        const file=e.target.files?.[0]
        if(!file)return
        e.target.value=''
        try{
          if(file.type!=='image/png'||file.size>16384)throw Error()
          const bytes=new Uint8Array(await file.arrayBuffer())
          const view=new DataView(bytes.buffer)
          if(view.getUint32(0)!==0x89504e47||view.getUint32(16)>128||view.getUint32(20)>128)throw Error()
          setIcon('png:'+btoa(String.fromCharCode(...bytes)));setError('')
        }catch{setError('Choose a PNG up to 128 × 128 px and 16 KiB.')}
      }}/>
    </label>
    {error&&<small role="alert">{error}</small>}
  </div>
}
