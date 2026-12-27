import {build} from 'esbuild'
import {mkdir,writeFile,readFile,readdir} from 'node:fs/promises'
import assert from 'node:assert/strict'
for(const [name,title] of Object.entries({status:'Service status',home:'Home',management:'Management'})){
  const dir='dist/'+name
  await mkdir(dir,{recursive:true})
  const result=await build({entryPoints:[name+'.tsx'],bundle:true,minify:true,metafile:true,
    outfile:dir+'/app.js',define:{'process.env.NODE_ENV':'"production"'},legalComments:'eof'})
  const inputs=Object.keys(result.metafile.inputs).filter(p=>!p.includes('node_modules/'))
  if(name==='status') assert.deepEqual(inputs.sort(),['shared.tsx','status.tsx'])
  const raw=await readFile('base.css','utf8')
  const base=raw.split('body:has(.directory)')[0]
  const split=name==='status'?base:name==='management'?base+raw.slice(raw.indexOf('.workspace{')):raw.split('.workspace{')[0]
  const css=split.replace('url(lake.svg)','url("data:image/svg+xml,'+encodeURIComponent("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 1600 950\" preserveAspectRatio=\"xMidYMid slice\"><defs><linearGradient id=\"sky\" x2=\"0\" y2=\"1\"><stop stop-color=\"#12274d\"/><stop offset=\".56\" stop-color=\"#7766aa\"/><stop offset=\".72\" stop-color=\"#eab3bf\"/><stop offset=\"1\" stop-color=\"#254365\"/></linearGradient><radialGradient id=\"glow\"><stop stop-color=\"#ffefe0\"/><stop offset=\"1\" stop-color=\"#ffbbdd\" stop-opacity=\"0\"/></radialGradient></defs><path fill=\"url(#sky)\" d=\"M0 0h1600v950H0z\"/><circle fill=\"url(#glow)\" cx=\"1240\" cy=\"292\" r=\"290\"/><circle fill=\"#fff5ec\" cx=\"1240\" cy=\"292\" r=\"102\"/><path fill=\"#655891\" d=\"M0 400L342 610 550 505 694 588 899 510 1040 550 1394 398 1600 455V680H0Z\"/><path fill=\"#334774\" d=\"M0 421L262 555 407 532 815 680H0ZM930 680L1190 575 1395 536 1600 355V680Z\"/><path fill=\"#1e3657\" d=\"M0 500L380 668 700 718 0 890ZM1600 493L1310 667 1130 700 1600 814Z\"/><path fill=\"#102640\" d=\"M0 680L340 812 920 950H0ZM1600 718L1030 950H1600Z\"/></svg>")+'")')
  await writeFile(dir+'/app.css',css)
  await writeFile(dir+'/index.html','<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="referrer" content="no-referrer"><title>'+title+' · Tianshi</title><link rel="stylesheet" href="./app.css"><div id="root"></div><script defer src="./app.js"></script></html>')
  assert.deepEqual((await readdir(dir)).sort(),['app.css','app.js','index.html'])
  if(name==='status') assert.doesNotMatch(await readFile(dir+'/app.js','utf8'),/\/api\/|\/auth\/|google\.com|privateName|open-meteo/i)
  console.log(name,inputs)
}
