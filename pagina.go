package main

// PaginaHTML: parede de azulejos com torneira de latão, cano de cobre,
// hidrômetro de ponteiro e dígitos, e medidor de vazão. Sem CDN.
func PaginaHTML() string {
	return `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 760 — Rate Limit Lab</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#123b3c;
 background:#dfeae6;
 background-image:linear-gradient(#c3d5cd 2px,transparent 2px),linear-gradient(90deg,#c3d5cd 2px,transparent 2px);
 background-size:76px 76px}
header{padding:22px 28px 4px}
h1{margin:0;font-size:30px;letter-spacing:.5px}
h1 small{font-size:15px;color:#41605e;font-weight:normal}
.sub{color:#41605e;margin:4px 0 0}
main{display:grid;grid-template-columns:400px 1fr;gap:20px;padding:18px 28px 30px;align-items:start}
@media(max-width:900px){main{grid-template-columns:1fr}}
.painel{background:#f4f8f6;border:2px solid #8aa39b;border-radius:10px;padding:16px 18px;box-shadow:4px 5px 0 rgba(18,59,60,.18)}
.cena{text-align:center}
label{display:block;font-size:14px;margin:12px 0 4px}
input[type=range]{width:100%;accent-color:#1d7a9e}
.valor{font-family:monospace;font-weight:bold}
.botoes{display:flex;gap:8px;flex-wrap:wrap;margin-top:14px}
button{font-family:inherit;font-size:14px;padding:8px 13px;border-radius:20px;border:2px solid #8a6a2f;
 background:#e9c46a;color:#3a2c10;cursor:pointer}
button.sec{background:#fff;border-color:#8aa39b;color:#123b3c}
button:hover{filter:brightness(1.06)}
table{width:100%;border-collapse:collapse;font-size:15px}
th,td{padding:8px 6px;border-bottom:1px solid #c9d8d2;text-align:right}
th:first-child,td:first-child{text-align:left}
.barra{height:14px;background:#fff;border:1px solid #8aa39b;display:flex;min-width:130px}
.barra i{display:block;height:100%}
.ok{background:#1d7a9e}.nao{background:#b0512f}
.obs{font-size:14px;line-height:1.5}
.digitos{font-family:'Courier New',monospace}
.gota{animation:pingar 1.1s ease-in infinite}
@keyframes pingar{0%{transform:translateY(0);opacity:1}80%{transform:translateY(46px);opacity:1}100%{transform:translateY(52px);opacity:0}}
#ponteiro{transition:transform .8s ease;transform-origin:200px 300px}
#registro{transition:transform .8s ease;transform-origin:200px 96px}
footer{padding:0 28px 24px;color:#41605e;font-size:13px}
</style></head><body>
<header>
<h1>ARA 760 — Rate Limit Lab <small>· torneira com hidrômetro</small></h1>
<p class="sub">Limites testados antes do pico: abra a torneira, veja o hidrômetro girar e compare janela fixa, janela deslizante, token bucket e leaky bucket sob o mesmo tráfego. Tudo local, em 127.0.0.1:7600.</p>
</header>
<main>
<section class="painel cena" aria-label="Torneira e hidrômetro">
<svg viewBox="0 0 400 430" width="100%" role="img" aria-label="Torneira de latão sobre hidrômetro com ponteiro">
 <!-- cano de cobre -->
 <rect x="188" y="0" width="24" height="86" fill="#b87333"/>
 <rect x="188" y="0" width="7" height="86" fill="#d99a5b"/>
 <!-- registro (volante) -->
 <g id="registro">
   <circle cx="200" cy="96" r="34" fill="none" stroke="#a33b2e" stroke-width="9"/>
   <line x1="200" y1="66" x2="200" y2="126" stroke="#a33b2e" stroke-width="8"/>
   <line x1="170" y1="96" x2="230" y2="96" stroke="#a33b2e" stroke-width="8"/>
   <circle cx="200" cy="96" r="11" fill="#7c2a20"/>
 </g>
 <!-- corpo da torneira de latão -->
 <rect x="182" y="126" width="36" height="34" rx="6" fill="#c9a227"/>
 <path d="M182 140 h-64 a14 14 0 0 0 -14 14 v34 h30 v-22 h48 z" fill="#c9a227"/>
 <path d="M182 140 h-64 a14 14 0 0 0 -14 14 v6 h78 z" fill="#e3c558"/>
 <rect x="100" y="186" width="38" height="12" rx="3" fill="#8a6a2f"/>
 <text x="200" y="152" text-anchor="middle" font-size="11" fill="#5c4712" font-family="monospace">LATÃO · 429</text>
 <!-- água -->
 <g id="agua">
   <rect id="jato" x="112" y="198" width="14" height="58" fill="#57b6d9" opacity=".85"/>
   <circle class="gota" cx="119" cy="206" r="5" fill="#1d7a9e"/>
   <ellipse cx="119" cy="262" rx="34" ry="7" fill="#57b6d9" opacity=".55"/>
 </g>
 <!-- hidrômetro -->
 <circle cx="200" cy="330" r="86" fill="#123b3c"/>
 <circle cx="200" cy="330" r="76" fill="#f7f3e3"/>
 <g id="marcas"></g>
 <rect x="152" y="356" width="96" height="26" rx="4" fill="#123b3c"/>
 <text id="digitos" x="200" y="375" text-anchor="middle" font-size="19" fill="#e9c46a" class="digitos">00000</text>
 <g id="ponteiro"><line x1="200" y1="330" x2="200" y2="272" stroke="#a33b2e" stroke-width="5" stroke-linecap="round"/></g>
 <circle cx="200" cy="330" r="9" fill="#123b3c"/>
 <text x="200" y="306" text-anchor="middle" font-size="12" fill="#41605e">HIDRÔMETRO</text>
 <text x="200" y="402" text-anchor="middle" font-size="11" fill="#41605e">requisições aceitas · m³→req</text>
 <!-- medidor de vazão lateral -->
 <rect x="306" y="210" width="26" height="150" rx="12" fill="#fff" stroke="#8aa39b" stroke-width="2"/>
 <rect id="vazao" x="310" y="300" width="18" height="56" rx="8" fill="#1d7a9e"/>
 <text x="319" y="198" text-anchor="middle" font-size="11" fill="#41605e">VAZÃO</text>
 <text id="vazaoTxt" x="319" y="378" text-anchor="middle" font-size="12" fill="#123b3c" font-family="monospace">—</text>
</svg>
<label>Limite: <span class="valor" id="limiteTxt">10</span> req por janela</label>
<input type="range" id="limite" min="1" max="30" value="10">
<label>Janela: <span class="valor" id="janelaTxt">10</span> segundos</label>
<input type="range" id="janela" min="1" max="30" value="10">
<label>Cenário de tráfego</label>
<div class="botoes">
 <button class="sec" data-c="demo">Demo (fronteira)</button>
 <button class="sec" data-c="rajada">Rajada</button>
 <button class="sec" data-c="constante">Constante</button>
 <button class="sec" data-c="pico">Pico + gotejo</button>
</div>
<div class="botoes"><button id="abrir">Abrir a torneira (simular)</button></div>
</section>
<section class="painel">
<h2 style="margin-top:0">Leitura do hidrômetro</h2>
<div id="saida">Escolha o cenário e abra a torneira.</div>
</section>
</main>
<footer>ARA 760 · local e privado · o limite vale por cliente+rota · recusada = HTTP 429 na vida real.</footer>
<script>
const $=id=>document.getElementById(id);
// marcas do mostrador
let marcas='';
for(let i=0;i<12;i++){const a=i*Math.PI/6,x1=200+64*Math.sin(a),y1=330-64*Math.cos(a),x2=200+72*Math.sin(a),y2=330-72*Math.cos(a);
 marcas+='<line x1="'+x1+'" y1="'+y1+'" x2="'+x2+'" y2="'+y2+'" stroke="#41605e" stroke-width="2"/>';}
$('marcas').innerHTML=marcas;
let cenario='demo';
document.querySelectorAll('[data-c]').forEach(b=>b.onclick=()=>{cenario=b.dataset.c;simular();});
for(const id of['limite','janela'])$(id).oninput=()=>{$('limiteTxt').textContent=$('limite').value;$('janelaTxt').textContent=$('janela').value;};
function eventos(){
 const ev=[];const add=t=>ev.push({t:Math.round(t*10)/10,cliente:'cliente-1',rota:'/login'});
 if(cenario==='demo'){for(let i=0;i<15;i++)add(i*.1);for(let i=0;i<10;i++)add(19+i*.1);for(let i=0;i<10;i++)add(20+i*.1);for(let i=0;i<10;i++)add(35+i);}
 if(cenario==='rajada'){for(let i=0;i<40;i++)add(i*.05);}
 if(cenario==='constante'){for(let i=0;i<40;i++)add(i*.8);}
 if(cenario==='pico'){for(let i=0;i<25;i++)add(i*.08);for(let i=0;i<15;i++)add(12+i*1.2);}
 return ev;
}
async function simular(){
 const corpo={limite:+$('limite').value,janela_segundos:+$('janela').value,eventos:eventos()};
 const r=await fetch('/api/simular',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(corpo)});
 const d=await r.json();
 let h='<p><b>'+d.total_eventos+'</b> requisições em '+d.duracao_segundos+'s · limite '+d.limite+'/'+d.janela_segundos+'s por cliente+rota</p>';
 h+='<table><tr><th>Algoritmo</th><th>Vazão (aceitas×recusadas)</th><th>Aceitas</th><th>429</th><th>Aceitação</th><th>1º bloqueio</th><th>Rajada/1s</th></tr>';
 for(const x of d.resultados){
   const pa=100*x.aceitas/d.total_eventos,pr=100-pa;
   h+='<tr><td>'+x.nome+'</td><td><div class="barra"><i class="ok" style="width:'+pa+'%"></i><i class="nao" style="width:'+pr+'%"></i></div></td><td>'+x.aceitas+'</td><td>'+x.recusadas+'</td><td>'+x.taxa_aceitacao_pct+'%</td><td>'+(x.primeiro_bloqueio_seg==null?'—':'t='+x.primeiro_bloqueio_seg+'s')+'</td><td>'+x.maior_rajada_aceita_1s+'</td></tr>';
 }
 h+='</table><p class="obs">Mais permissivo: <b>'+d.mais_permissivo+'</b> · Mais rígido: <b>'+d.mais_rigido+'</b></p>';
 for(const o of (d.observacoes||[]))h+='<p class="obs">• '+o+'</p>';
 h+='<p class="obs"><b>Recomendação:</b> '+d.recomendacao+'</p>';
 $('saida').innerHTML=h;
 // hidrômetro: ponteiro e dígitos pela média de aceitas; registro gira; vazão sobe
 const media=d.resultados.reduce((s,x)=>s+x.aceitas,0)/d.resultados.length;
 const frac=media/d.total_eventos;
 $('ponteiro').style.transform='rotate('+(-120+240*frac)+'deg)';
 $('registro').style.transform='rotate('+(180*frac)+'deg)';
 $('digitos').textContent=String(Math.round(media)).padStart(5,'0');
 const alt=Math.max(4,146*frac);
 $('vazao').setAttribute('y',356-alt);$('vazao').setAttribute('height',alt);
 $('vazaoTxt').textContent=Math.round(100*frac)+'%';
 $('jato').setAttribute('width',4+16*frac);$('jato').setAttribute('x',119-(4+16*frac)/2);
}
$('abrir').onclick=simular;
simular();
</script></body></html>`
}
