package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1340 — Classic Cinema Curator</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;background:radial-gradient(900px 480px at 50% -10%,#3a2c07,transparent),#070605;color:#f3e9cf}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,215,94,.07);border:1px solid rgba(255,215,94,.35);border-radius:999px;padding:6px}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e8d9a8;font-weight:700;cursor:pointer;font-family:inherit}
.pill button.on{background:linear-gradient(90deg,#c9a227,#ffd75e);color:#241a02}
.marquee{margin-top:22px;border:3px solid #c9a227;border-radius:28px;padding:34px 26px 30px;text-align:center;background:linear-gradient(180deg,#171204,#0b0903);box-shadow:0 0 60px rgba(255,190,40,.18),inset 0 0 80px rgba(0,0,0,.7);position:relative;overflow:hidden}
.bulbs{display:flex;justify-content:space-between;gap:4px;padding:0 6px}
.bulb{width:13px;height:13px;border-radius:50%;background:#5c4712;flex:none}
.bulb.lit{background:#ffd75e;box-shadow:0 0 14px 4px rgba(255,205,70,.75)}
h1{font-size:clamp(32px,6vw,60px);margin:16px 0 2px;letter-spacing:.04em;text-transform:uppercase;color:#ffd75e;text-shadow:0 0 26px rgba(255,190,40,.45)}
.now{letter-spacing:.5em;text-transform:uppercase;color:#c9a227;font-size:13px}
.sub{color:#d8c69a;max-width:760px;margin:12px auto 4px;line-height:1.55}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:20px}
.kpi{background:rgba(255,215,94,.06);border:1px solid rgba(255,215,94,.28);border-radius:20px;padding:16px}
.kpi b{font-size:34px;display:block;color:#ffd75e}.kpi span{color:#cbbd8f;font-size:12px;text-transform:uppercase;letter-spacing:.1em}
h2{color:#ffd75e;letter-spacing:.06em;text-transform:uppercase;font-size:20px;margin:30px 0 12px}
.posters{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:16px}
.poster{border:2px solid #c9a227;border-radius:14px;padding:18px 16px;background:linear-gradient(165deg,#241a05,#0d0a04 65%);min-height:230px;display:flex;flex-direction:column;gap:6px;box-shadow:0 18px 40px rgba(0,0,0,.55)}
.poster .yr{font-size:40px;font-weight:800;color:#ffd75e;line-height:1}
.poster .ttl{font-size:21px;font-style:italic;color:#fff3d6}
.poster .meta{color:#cbbd8f;font-size:14px;line-height:1.5}
.poster .tag{margin-top:auto;display:flex;flex-wrap:wrap;gap:6px}
.chip{border:1px solid rgba(255,215,94,.5);border-radius:999px;padding:3px 10px;font-size:12px;color:#f5d97e}
.chip.bad{border-color:#e0653a;color:#ffb59a}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:18px}
.card{background:rgba(255,215,94,.05);border:1px solid rgba(255,215,94,.25);border-radius:24px;padding:20px}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:11px 4px;border-bottom:1px dashed rgba(255,215,94,.25)}
textarea{width:100%;min-height:140px;border-radius:16px;border:1px solid rgba(255,215,94,.4);background:#0b0903;color:#f3e9cf;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#c9a227,#ffd75e);color:#241a02;cursor:pointer;margin-top:12px;font-family:inherit}
.note{color:#bfae82;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1340</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="marquee"><div class="bulbs" id="bulbsTop"></div>
<p class="now" data-i18n="nowshowing"></p><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="bulbs" id="bulbsBot" style="margin-top:18px"></div></section>
<div class="kpis">
<div class="kpi"><span data-i18n="used"></span><b id="k-used">–</b></div>
<div class="kpi"><span data-i18n="remaining"></span><b id="k-rem">–</b></div>
<div class="kpi"><span data-i18n="catalog"></span><b id="k-cat">–</b></div>
<div class="kpi"><span data-i18n="diversity"></span><b id="k-div">–</b></div>
<div class="kpi"><span data-i18n="meanimp"></span><b id="k-imp">–</b></div></div>
<h2 data-i18n="program"></h2><div class="posters" id="posters"></div>
<div class="grid">
<section class="card"><h2 data-i18n="gaps"></h2><div id="gaps"></div></section>
<section class="card"><h2 data-i18n="restoration"></h2><div id="queue"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="curate"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{nowshowing:"Now showing",title:"Classic Cinema Curator",subtitle:"A private marquee for your archive: pick a program under a minute budget that maximizes decade, genre and country diversity — plus collection gaps and the restoration queue.",used:"Minutes used",remaining:"Minutes left",catalog:"Catalog titles",diversity:"Diversity score",meanimp:"Mean importance",program:"The program — poster wall",gaps:"Collection gaps",missingdec:"Missing decades",missinggenre:"Missing genres",thindec:"Thin decades (1 title)",restoration:"Restoration queue",try:"Curate your catalog",tryhint:"Paste JSON like the example ({\"budget_minutes\":480,\"films\":[...]}) and curate locally.",curate:"Curate program",limits:"Honest limits: selection is a documented greedy heuristic over the data you provide — it cannot judge artistic merit beyond your importance scores. The demo catalog uses public-domain classics with approximate data.",ok:"Program updated.",err:"Invalid JSON or catalog.",min:"min",copy:"copy",imp:"importance",none:"none",priority:"priority",excellent:"excellent",good:"good",fair:"fair",fragile:"fragile",critical:"critical"},
pt:{nowshowing:"Em cartaz",title:"Curador de Cinema Clássico",subtitle:"Uma marquise privada para o seu acervo: monte um programa sob orçamento de minutos maximizando diversidade de décadas, gêneros e países — com lacunas da coleção e fila de restauração.",used:"Minutos usados",remaining:"Minutos restantes",catalog:"Títulos no acervo",diversity:"Índice de diversidade",meanimp:"Importância média",program:"O programa — cartazera",gaps:"Lacunas do acervo",missingdec:"Décadas ausentes",missinggenre:"Gêneros ausentes",thindec:"Décadas frágeis (1 título)",restoration:"Fila de restauração",try:"Faça a curadoria do seu acervo",tryhint:"Cole JSON como o exemplo ({\"budget_minutes\":480,\"films\":[...]}) e faça a curadoria localmente.",curate:"Montar programa",limits:"Limites honestos: a seleção é uma heurística gulosa documentada sobre os dados fornecidos — não julga mérito artístico além das suas notas de importância. O catálogo demo usa clássicos de domínio público com dados aproximados.",ok:"Programa atualizado.",err:"JSON ou catálogo inválido.",min:"min",copy:"cópia",imp:"importância",none:"nenhuma",priority:"prioridade",excellent:"excelente",good:"boa",fair:"regular",fragile:"frágil",critical:"crítica"},
es:{nowshowing:"En cartelera",title:"Curador de Cine Clásico",subtitle:"Una marquesina privada para tu archivo: arma un programa bajo un presupuesto de minutos maximizando la diversidad de décadas, géneros y países — con vacíos de la colección y cola de restauración.",used:"Minutos usados",remaining:"Minutos restantes",catalog:"Títulos en el archivo",diversity:"Índice de diversidad",meanimp:"Importancia media",program:"El programa — cartelera",gaps:"Vacíos del archivo",missingdec:"Décadas ausentes",missinggenre:"Géneros ausentes",thindec:"Décadas frágiles (1 título)",restoration:"Cola de restauración",try:"Haz la curaduría de tu archivo",tryhint:"Pega JSON como el ejemplo ({\"budget_minutes\":480,\"films\":[...]}) y haz la curaduría localmente.",curate:"Armar programa",limits:"Límites honestos: la selección es una heurística voraz documentada sobre los datos aportados — no juzga mérito artístico más allá de tus notas de importancia. El catálogo demo usa clásicos de dominio público con datos aproximados.",ok:"Programa actualizado.",err:"JSON o catálogo no válido.",min:"min",copy:"copia",imp:"importancia",none:"ninguna",priority:"prioridad",excellent:"excelente",good:"buena",fair:"regular",fragile:"frágil",critical:"crítica"}};
let lang=localStorage.getItem("ara1340-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function bulbs(id){const el=document.getElementById(id);el.innerHTML="";for(let i=0;i<28;i++){const s=document.createElement("span");s.className="bulb";el.appendChild(s);}}
bulbs("bulbsTop");bulbs("bulbsBot");
let tick=0;setInterval(()=>{tick++;document.querySelectorAll(".bulb").forEach((b,i)=>b.classList.toggle("lit",(i+tick)%2===0));},450);
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-used").textContent=d.used_minutes+" "+t.min;
 document.getElementById("k-rem").textContent=d.remaining_minutes+" "+t.min;
 document.getElementById("k-cat").textContent=d.catalog_size;
 document.getElementById("k-div").textContent=d.diversity_score;
 document.getElementById("k-imp").textContent=d.mean_importance;
 document.getElementById("posters").innerHTML=d.program.map(p=>'<article class="poster"><div class="yr">'+p.year+'</div><div class="ttl">'+esc(p.title)+'</div><div class="meta">'+esc(p.director)+' · '+esc(p.country)+'<br>'+esc(p.genre)+' · '+p.duration_min+' '+t.min+'</div><div class="tag"><span class="chip">'+t.imp+' '+p.importance+'/10</span><span class="chip'+((p.copy_state==="fragile"||p.copy_state==="critical")?" bad":"")+'">'+t.copy+': '+(t[p.copy_state]||p.copy_state)+'</span></div></article>').join("");
 const g=(label,arr)=>'<div class="row"><span>'+label+'</span><strong>'+(arr.length?arr.map(esc).join(", "):t.none)+'</strong></div>';
 document.getElementById("gaps").innerHTML=g(t.missingdec,d.missing_decades.map(x=>x+"s"))+g(t.missinggenre,d.missing_genres)+g(t.thindec,d.thin_decades.map(x=>x+"s"));
 document.getElementById("queue").innerHTML=d.restoration_queue.map(r=>'<div class="row"><span><strong>'+esc(r.title)+'</strong> ('+r.year+')</span><span>'+t.copy+': '+(t[r.copy_state]||r.copy_state)+' · '+t.priority+' '+r.priority+'</span></div>').join("")||'<div class="row">'+t.none+'</div>';}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1340-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/curate",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({budget_minutes:300,films:[{title:"Nosferatu",year:1922,director:"F. W. Murnau",country:"Germany",genre:"horror",duration_min:94,copy_state:"critical",importance:9.8},{title:"Modern Times",year:1936,director:"Charlie Chaplin",country:"USA",genre:"comedy",duration_min:87,copy_state:"good",importance:9.4}]},null,2);
apply();
</script></body></html>`
