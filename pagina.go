// Página web do ARA 251: verde-azulado escuro, mapa em grade com
// pinos desenhados das coordenadas reais e rotas em pílulas.
package main

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 251 · Mapas Colaborativos</title>
<style>
:root{--fundo:#04211d;--vidro:rgba(94,234,212,.08);--borda:rgba(94,234,212,.28);
--teal:#2dd4bf;--texto:#ecfdf5;--suave:#8fd8c8}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:var(--texto);
background:radial-gradient(900px 500px at 12% -10%,#065f46,transparent),
radial-gradient(700px 420px at 96% 0,#0f766e,transparent),var(--fundo);min-height:100vh}
header{display:flex;align-items:center;gap:16px;padding:26px 36px 6px;flex-wrap:wrap}
.logo{width:54px;height:54px;border-radius:50% 50% 50% 6px;transform:rotate(-45deg);
background:linear-gradient(135deg,#2dd4bf,#059669);display:grid;place-items:center}
.logo b{transform:rotate(45deg);color:#04211d;font-size:19px}
h1{margin:0;font-size:30px}h1 span{color:var(--teal)}
.sub{color:var(--suave)}
nav{margin-left:auto;display:flex;gap:8px;flex-wrap:wrap}
.pilula{border:1px solid var(--borda);background:var(--vidro);color:var(--texto);
border-radius:999px;padding:8px 16px;cursor:pointer;font-size:14px}
.pilula.ativa{background:var(--teal);color:#04211d;font-weight:700;border-color:var(--teal)}
main{display:grid;grid-template-columns:minmax(0,1.8fr) minmax(280px,1fr);gap:22px;
padding:22px 36px 40px;max-width:1280px;margin:auto}
@media(max-width:900px){main{grid-template-columns:1fr}}
.cartao{background:var(--vidro);border:1px solid var(--borda);border-radius:24px;
padding:24px;backdrop-filter:blur(10px)}
#mapa{width:100%;height:auto;display:block}
.numeros{display:grid;grid-template-columns:repeat(4,1fr);gap:14px;margin-top:18px}
.num{background:rgba(4,33,29,.55);border:1px solid var(--borda);border-radius:18px;padding:14px}
.num b{font-size:36px;display:block}.num span{color:var(--suave);font-size:13px}
.num .teal{color:var(--teal)}
h3{margin:0 0 14px;font-size:18px}
.lugar{display:flex;justify-content:space-between;gap:10px;padding:10px 0;
border-bottom:1px solid rgba(94,234,212,.15)}
.lugar .cat{color:var(--suave);font-size:13px}
.lugar .nota{color:#facc15;font-weight:800;white-space:nowrap}
footer{padding:0 36px 30px;color:var(--suave);font-size:13px;max-width:1280px;margin:auto}
</style></head><body>
<header><div class="logo"><b>251</b></div>
<div><h1>Mapas <span>Colaborativos</span></h1>
<div class="sub">lugares e rotas mapeados pela comunidade · 127.0.0.1:2510 · tudo local</div></div>
<nav id="rotas" aria-label="Rotas"></nav></header>
<main>
<section class="cartao"><h3 id="titulo">Carregando…</h3>
<svg id="mapa" viewBox="0 0 720 460" role="img" aria-label="Mapa em grade com pinos"></svg>
<div class="numeros" id="numeros"></div></section>
<aside class="cartao"><h3>Mais bem avaliados</h3><div id="melhores"></div>
<h3 style="margin-top:22px">Categorias</h3><div id="categorias"></div></aside>
</main>
<footer>ARA 251 roda só na sua máquina: coordenadas e notas não saem daqui;
segredos na entrada são mascarados antes de qualquer exibição.</footer>
<script>
const CORES=['#2dd4bf','#34d399','#38bdf8','#a3e635','#facc15','#f472b6'];
let dados=null, rotaAtiva=0;
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
function desenhar(){
  const lugares=dados.lugares;
  const lats=lugares.map(l=>l.lat), lons=lugares.map(l=>l.lon);
  const minLat=Math.min(...lats),maxLat=Math.max(...lats),minLon=Math.min(...lons),maxLon=Math.max(...lons);
  const X=lon=>50+(lon-minLon)/((maxLon-minLon)||1)*620;
  const Y=lat=>420-(lat-minLat)/((maxLat-minLat)||1)*380;
  let svg='';
  for(let i=0;i<=8;i++){ svg+='<line x1="'+(50+i*77.5)+'" y1="30" x2="'+(50+i*77.5)+'" y2="430" stroke="rgba(94,234,212,.14)"/>';
    svg+='<line x1="50" y1="'+(30+i*50)+'" x2="670" y2="'+(30+i*50)+'" stroke="rgba(94,234,212,.14)"/>'; }
  const rota=dados.rotas[rotaAtiva];
  if(rota){ const porNome=Object.fromEntries(lugares.map(l=>[l.nome,l]));
    const pontos=rota.pontos.map(n=>X(porNome[n].lon)+','+Y(porNome[n].lat)).join(' ');
    svg+='<polyline points="'+pontos+'" fill="none" stroke="#facc15" stroke-width="3.5" stroke-dasharray="9 7" stroke-linecap="round"/>'; }
  lugares.forEach(l=>{ const i=dados.categorias.findIndex(c=>c.nome===l.categoria);
    const cor=CORES[Math.max(0,i)%CORES.length], x=X(l.lon), y=Y(l.lat);
    svg+='<g><circle cx="'+x+'" cy="'+y+'" r="17" fill="'+cor+'" opacity="0.25"/>'+
      '<path d="M'+x+' '+(y+16)+' C '+(x-11)+' '+(y+2)+' '+(x-11)+' '+(y-14)+' '+x+' '+(y-14)+
      ' C '+(x+11)+' '+(y-14)+' '+(x+11)+' '+(y+2)+' '+x+' '+(y+16)+'Z" fill="'+cor+'"/>'+
      '<circle cx="'+x+'" cy="'+(y-4)+'" r="4.5" fill="#04211d"/>'+
      '<text x="'+(x+16)+'" y="'+(y+4)+'" font-size="12.5" fill="#ecfdf5">'+esc(l.nome)+'</text></g>'; });
  document.getElementById('mapa').innerHTML=svg;
  document.querySelectorAll('.pilula').forEach((p,i)=>p.classList.toggle('ativa',i===rotaAtiva));
}
function trocarRota(i){ rotaAtiva=i; desenhar(); }
fetch('/api/demo').then(r=>r.json()).then(d=>{ dados=d;
  document.getElementById('titulo').textContent=d.mapa;
  document.getElementById('rotas').innerHTML=d.rotas.map((r,i)=>
    '<button class="pilula" onclick="trocarRota('+i+')">'+esc(r.nome)+' · '+r.total_km.toFixed(2)+' km</button>').join('');
  document.getElementById('numeros').innerHTML=
    '<div class="num"><b class="teal">'+d.indice_cobertura+'</b><span>índice de cobertura /100</span></div>'+
    '<div class="num"><b>'+d.total_lugares+'</b><span>lugares mapeados</span></div>'+
    '<div class="num"><b>'+d.celulas_ocupadas+'/'+d.celulas_total+'</b><span>células da grade ocupadas</span></div>'+
    '<div class="num"><b>'+d.contribuicoes+'</b><span>contribuições da comunidade</span></div>';
  document.getElementById('melhores').innerHTML=d.melhores.map(l=>
    '<div class="lugar"><div>'+esc(l.nome)+'<div class="cat">'+esc(l.categoria)+' · '+l.contribuicoes+' contribuições</div></div>'+
    '<div class="nota">★ '+l.avaliacao.toFixed(1)+'</div></div>').join('');
  document.getElementById('categorias').innerHTML=d.categorias.map((c,i)=>
    '<div class="lugar"><div><span style="color:'+CORES[i%CORES.length]+'">●</span> '+esc(c.nome)+'</div><div>'+c.lugares+'</div></div>').join('');
  desenhar();
});
</script></body></html>
`
