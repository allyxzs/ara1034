package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1034 — Biodiversity Lab</title>
<style>
:root{--bg:#041613;--glass:rgba(16,52,46,.55);--border:rgba(94,234,212,.22);--text:#e6fff9;--muted:#9fd8cc;--accent:#2dd4bf;--lime:#b6f09c}
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:var(--text);background:radial-gradient(900px 500px at 85% -10%,rgba(45,212,191,.28),transparent 60%),radial-gradient(700px 500px at -10% 110%,rgba(182,240,156,.14),transparent 60%),var(--bg);min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:22px 16px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.logo{width:54px;height:54px;border-radius:16px;background:linear-gradient(140deg,#0d9488,#2dd4bf 55%,#b6f09c);display:grid;place-items:center;font-size:28px;box-shadow:0 8px 30px rgba(45,212,191,.35)}
h1{margin:0;font-size:clamp(24px,4vw,38px);letter-spacing:.2px}
.sub{color:var(--muted);margin:4px 0 0;max-width:640px}
.langs{display:flex;gap:6px;background:var(--glass);border:1px solid var(--border);border-radius:999px;padding:5px;backdrop-filter:blur(10px)}
.langs button{border:0;background:transparent;color:var(--muted);padding:7px 16px;border-radius:999px;cursor:pointer;font-weight:700;font-size:14px}
.langs button.on{background:var(--accent);color:#03211c}
.badge{display:inline-block;margin-top:14px;padding:5px 13px;border:1px solid var(--border);border-radius:999px;color:var(--accent);font-size:13px;background:var(--glass)}
.grid{display:grid;grid-template-columns:minmax(0,1fr) 320px;gap:18px;margin-top:18px}
@media(max-width:860px){.grid{grid-template-columns:minmax(0,1fr)}}
.card{background:var(--glass);border:1px solid var(--border);border-radius:22px;padding:20px;backdrop-filter:blur(12px);box-shadow:0 18px 50px rgba(0,0,0,.35)}
.card h2{margin:0 0 6px;font-size:20px}
.card p{color:var(--muted);margin:0 0 14px}
canvas{width:100%;height:auto;display:block;border-radius:14px;background:rgba(3,24,20,.55)}
.legend{display:flex;flex-wrap:wrap;gap:16px;margin-top:12px;color:var(--muted);font-size:13px}
.sw{display:inline-block;width:22px;height:4px;border-radius:2px;vertical-align:middle;margin-right:6px}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.stat{background:var(--glass);border:1px solid var(--border);border-radius:18px;padding:16px;backdrop-filter:blur(10px)}
.stat .n{font-size:clamp(26px,4vw,38px);font-weight:800;color:var(--accent);line-height:1.05;overflow-wrap:anywhere}
.stat .l{color:var(--muted);font-size:13px;margin-top:5px}
.ctl{margin-bottom:16px}
.ctl label{display:flex;justify-content:space-between;gap:10px;font-size:14px;color:var(--muted);margin-bottom:6px;flex-wrap:wrap}
.ctl output{color:var(--text);font-weight:700}
input[type=range]{width:100%;accent-color:var(--accent)}
.btns{display:flex;gap:10px;flex-wrap:wrap;margin-top:6px}
.btn{border:1px solid var(--border);background:rgba(45,212,191,.14);color:var(--text);padding:10px 18px;border-radius:999px;cursor:pointer;font-weight:700}
.btn:hover{background:rgba(45,212,191,.28)}
table{width:100%;border-collapse:collapse;font-size:14px}
th,td{padding:8px 6px;text-align:right;border-bottom:1px solid rgba(94,234,212,.14)}
th:first-child,td:first-child{text-align:left}
th{color:var(--muted);font-weight:600}
.tablewrap{overflow-x:auto}
.note{margin-top:18px;color:var(--muted);font-size:13px;border-left:3px solid var(--accent);padding-left:12px}
footer{color:var(--muted);font-size:13px;margin-top:26px;text-align:center}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand">
    <div class="logo" aria-hidden="true">🌿</div>
    <div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
  </div>
  <nav class="langs" aria-label="Language">
    <button type="button" data-lang="en">EN</button>
    <button type="button" data-lang="pt">PT</button>
    <button type="button" data-lang="es">ES</button>
  </nav>
</header>
<span class="badge" data-i18n="badge"></span>

<div class="grid">
  <section class="card">
    <h2 data-i18n="heroTitle"></h2>
    <p data-i18n="heroSub"></p>
    <canvas id="chart" width="860" height="430"></canvas>
    <div class="legend">
      <span><span class="sw" style="background:#2dd4bf"></span><span data-i18n="legendRestoration"></span></span>
      <span><span class="sw" style="background:#5b7a72"></span><span data-i18n="legendNoAction"></span></span>
      <span><span class="sw" style="background:#b6f09c"></span><span data-i18n="legendShannon"></span></span>
    </div>
    <div class="stats">
      <div class="stat"><div class="n" id="stRich">–</div><div class="l" data-i18n="richnessFinal"></div></div>
      <div class="stat"><div class="n" id="stShannon">–</div><div class="l" data-i18n="shannonFinal"></div></div>
      <div class="stat"><div class="n" id="stBase">–</div><div class="l" data-i18n="noAction"></div></div>
      <div class="stat"><div class="n" id="stGain">–</div><div class="l" data-i18n="gain"></div></div>
    </div>
    <p class="note" id="summary"></p>
  </section>

  <aside class="card">
    <h2 data-i18n="controls"></h2>
    <p data-i18n="controlsSub"></p>
    <div id="sliders"></div>
    <div class="btns">
      <button type="button" class="btn" id="btnDemo" data-i18n="demoBtn"></button>
      <button type="button" class="btn" id="btnReset" data-i18n="reset"></button>
    </div>
    <p class="note" data-i18n="note"></p>
  </aside>
</div>

<section class="card" style="margin-top:18px">
  <h2 data-i18n="scenarioCompare"></h2>
  <div class="tablewrap"><table>
    <thead><tr>
      <th data-i18n="tableYear"></th><th data-i18n="tableRichness"></th>
      <th data-i18n="tableShannon"></th><th data-i18n="tableEvenness"></th>
      <th data-i18n="tableBase"></th>
    </tr></thead>
    <tbody id="tbody"></tbody>
  </table></div>
</section>
<footer data-i18n="footer"></footer>
</div>

<script>
const I18N = {
"en": {
"title": "ARA 1034 — Biodiversity Lab",
"subtitle": "A greenhouse bench for restoration scenarios: plant, connect, relieve pressure — and watch richness and the Shannon index grow year by year.",
"badge": "Local & private · 127.0.0.1:10340 · no cloud",
"heroTitle": "Restoration simulator",
"heroSub": "Species richness (logistic growth toward effective capacity) and Shannon index, restoration vs. doing nothing. Move the controls — it recalculates live.",
"controls": "Scenario controls",
"controlsSub": "Every change re-runs the deterministic model on this machine.",
"years": "Horizon (years)",
"initialRichness": "Initial richness (species)",
"capacity": "Potential capacity (species)",
"area": "Planted area (ha)",
"connectivity": "Connectivity (0–1)",
"pressure": "Pressure (0–1)",
"evenness": "Initial evenness (0–1)",
"richnessFinal": "Final richness — restoration",
"shannonFinal": "Final Shannon index",
"noAction": "Final richness — no action",
"gain": "Gain vs. no action",
"effectiveCapacity": "Effective capacity",
"growthRate": "Growth rate r",
"year90": "Reaches 90% of effective capacity in year",
"year90never": "Does not reach 90% of effective capacity within the horizon.",
"legendRestoration": "Richness — restoration",
"legendNoAction": "Richness — no action",
"legendShannon": "Shannon index (scaled)",
"species": "species",
"note": "Simplified, illustrative model — not an ecological forecast and no substitute for a scientific study or field survey.",
"footer": "ARA 1034 · Biodiversity Lab · runs 100% locally, your data never leaves this machine.",
"tableYear": "Year",
"tableRichness": "Richness",
"tableShannon": "Shannon",
"tableEvenness": "Evenness",
"tableBase": "Richness (no action)",
"scenarioCompare": "Year-by-year comparison",
"reset": "Reset",
"demoBtn": "Demo scenario"
},
"pt": {
"title": "ARA 1034 — Laboratório de Biodiversidade",
"subtitle": "Uma bancada de viveiro para cenários de restauração: plante, conecte, alivie a pressão — e veja a riqueza e o índice de Shannon crescerem ano a ano.",
"badge": "Local e privado · 127.0.0.1:10340 · sem nuvem",
"heroTitle": "Simulador de restauração",
"heroSub": "Riqueza de espécies (crescimento logístico rumo à capacidade efetiva) e índice de Shannon, restauração contra não fazer nada. Mexa nos controles — recalcula na hora.",
"controls": "Controles do cenário",
"controlsSub": "Cada mudança roda de novo o modelo determinístico nesta máquina.",
"years": "Horizonte (anos)",
"initialRichness": "Riqueza inicial (espécies)",
"capacity": "Capacidade potencial (espécies)",
"area": "Área plantada (ha)",
"connectivity": "Conectividade (0–1)",
"pressure": "Pressão (0–1)",
"evenness": "Equitabilidade inicial (0–1)",
"richnessFinal": "Riqueza final — restauração",
"shannonFinal": "Índice de Shannon final",
"noAction": "Riqueza final — sem ação",
"gain": "Ganho contra sem ação",
"effectiveCapacity": "Capacidade efetiva",
"growthRate": "Taxa de crescimento r",
"year90": "Atinge 90% da capacidade efetiva no ano",
"year90never": "Não atinge 90% da capacidade efetiva no horizonte simulado.",
"legendRestoration": "Riqueza — restauração",
"legendNoAction": "Riqueza — sem ação",
"legendShannon": "Índice de Shannon (escalado)",
"species": "espécies",
"note": "Modelo simplificado e ilustrativo — não é previsão ecológica nem substitui estudo científico ou levantamento de campo.",
"footer": "ARA 1034 · Laboratório de Biodiversidade · roda 100% localmente, seus dados nunca saem desta máquina.",
"tableYear": "Ano",
"tableRichness": "Riqueza",
"tableShannon": "Shannon",
"tableEvenness": "Equitabilidade",
"tableBase": "Riqueza (sem ação)",
"scenarioCompare": "Comparação ano a ano",
"reset": "Restaurar",
"demoBtn": "Cenário demo"
},
"es": {
"title": "ARA 1034 — Laboratorio de Biodiversidad",
"subtitle": "Una mesa de vivero para escenarios de restauración: planta, conecta, alivia la presión — y observa cómo crecen la riqueza y el índice de Shannon año a año.",
"badge": "Local y privado · 127.0.0.1:10340 · sin nube",
"heroTitle": "Simulador de restauración",
"heroSub": "Riqueza de especies (crecimiento logístico hacia la capacidad efectiva) e índice de Shannon, restauración frente a no hacer nada. Mueve los controles: se recalcula al instante.",
"controls": "Controles del escenario",
"controlsSub": "Cada cambio vuelve a ejecutar el modelo determinista en esta máquina.",
"years": "Horizonte (años)",
"initialRichness": "Riqueza inicial (especies)",
"capacity": "Capacidad potencial (especies)",
"area": "Área plantada (ha)",
"connectivity": "Conectividad (0–1)",
"pressure": "Presión (0–1)",
"evenness": "Equitatividad inicial (0–1)",
"richnessFinal": "Riqueza final — restauración",
"shannonFinal": "Índice de Shannon final",
"noAction": "Riqueza final — sin acción",
"gain": "Ganancia frente a sin acción",
"effectiveCapacity": "Capacidad efectiva",
"growthRate": "Tasa de crecimiento r",
"year90": "Alcanza el 90% de la capacidad efectiva en el año",
"year90never": "No alcanza el 90% de la capacidad efectiva en el horizonte simulado.",
"legendRestoration": "Riqueza — restauración",
"legendNoAction": "Riqueza — sin acción",
"legendShannon": "Índice de Shannon (escalado)",
"species": "especies",
"note": "Modelo simplificado e ilustrativo: no es un pronóstico ecológico ni sustituye un estudio científico o un relevamiento de campo.",
"footer": "ARA 1034 · Laboratorio de Biodiversidad · funciona 100% localmente, tus datos nunca salen de esta máquina.",
"tableYear": "Año",
"tableRichness": "Riqueza",
"tableShannon": "Shannon",
"tableEvenness": "Equitatividad",
"tableBase": "Riqueza (sin acción)",
"scenarioCompare": "Comparación año a año",
"reset": "Restablecer",
"demoBtn": "Escenario demo"
}
};
const FIELDS = [
  ["anos","years",1,50,1,30],
  ["riqueza_inicial","initialRichness",1,400,1,42],
  ["capacidade","capacity",10,800,1,260],
  ["area_plantada_ha","area",0,500,1,85],
  ["conectividade","connectivity",0,1,0.01,0.72],
  ["pressao","pressure",0,1,0.01,0.28],
  ["equitabilidade_inicial","evenness",0.05,1,0.01,0.58]
];
let lang = localStorage.getItem("ara1034-lang") || "en";
if (!I18N[lang]) lang = "en";
let last = null, timer = null;
const slidersEl = document.getElementById("sliders");
FIELDS.forEach(function(f){
  const div = document.createElement("div"); div.className = "ctl";
  div.innerHTML = '<label><span data-i18n="' + f[1] + '"></span><output id="out-' + f[0] + '"></output></label>' +
    '<input type="range" id="in-' + f[0] + '" min="' + f[2] + '" max="' + f[3] + '" step="' + f[4] + '" value="' + f[5] + '">';
  slidersEl.appendChild(div);
  div.querySelector("input").addEventListener("input", function(){ syncOutputs(); schedule(); });
});
function scenario(){
  const c = {};
  FIELDS.forEach(function(f){ c[f[0]] = parseFloat(document.getElementById("in-" + f[0]).value); });
  c.anos = Math.round(c.anos);
  return c;
}
function syncOutputs(){
  FIELDS.forEach(function(f){
    const v = parseFloat(document.getElementById("in-" + f[0]).value);
    document.getElementById("out-" + f[0]).textContent = (f[4] < 1) ? v.toFixed(2) : Math.round(v);
  });
}
function applyLang(){
  const t = I18N[lang];
  document.documentElement.lang = (lang === "pt") ? "pt-BR" : lang;
  document.title = t.title;
  document.querySelectorAll("[data-i18n]").forEach(function(el){ el.textContent = t[el.dataset.i18n] || ""; });
  document.querySelectorAll(".langs button").forEach(function(b){ b.classList.toggle("on", b.dataset.lang === lang); });
  if (last) render(last);
}
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click", function(){
    lang = b.dataset.lang;
    localStorage.setItem("ara1034-lang", lang);
    applyLang();
  });
});
function schedule(){ clearTimeout(timer); timer = setTimeout(run, 120); }
function run(){
  fetch("/api/simular", {method:"POST", headers:{"Content-Type":"application/json"}, body: JSON.stringify(scenario())})
    .then(function(r){ return r.json(); })
    .then(function(res){ last = res; render(res); })
    .catch(function(){});
}
function render(res){
  const t = I18N[lang];
  document.getElementById("stRich").textContent = res.riqueza_final.toFixed(0);
  document.getElementById("stShannon").textContent = res.shannon_final.toFixed(2);
  document.getElementById("stBase").textContent = res.riqueza_sem_acao_final.toFixed(0);
  document.getElementById("stGain").textContent = "+" + res.ganho_riqueza_pct.toFixed(0) + "%";
  let s = t.effectiveCapacity + ": " + res.capacidade_efetiva.toFixed(0) + " " + t.species +
          " · " + t.growthRate + " = " + res.taxa_crescimento.toFixed(4) + ". ";
  s += (res.ano_90_por_cento >= 0) ? (t.year90 + " " + res.ano_90_por_cento + ".") : t.year90never;
  document.getElementById("summary").textContent = s;
  const tb = document.getElementById("tbody"); tb.innerHTML = "";
  res.serie.forEach(function(a){
    if (a.ano % 5 !== 0 && a.ano !== res.cenario.anos) return;
    const tr = document.createElement("tr");
    tr.innerHTML = "<td>" + a.ano + "</td><td>" + a.riqueza.toFixed(1) + "</td><td>" + a.shannon.toFixed(3) +
      "</td><td>" + a.equitabilidade.toFixed(3) + "</td><td>" + a.riqueza_sem_acao.toFixed(1) + "</td>";
    tb.appendChild(tr);
  });
  draw(res);
}
function draw(res){
  const cv = document.getElementById("chart"), ctx = cv.getContext("2d");
  const W = cv.width, H = cv.height, ml = 56, mr = 18, mt = 18, mb = 36;
  const pw = W - ml - mr, ph = H - mt - mb;
  const maxY = res.capacidade_efetiva * 1.12;
  let maxS = 0; res.serie.forEach(function(a){ if (a.shannon > maxS) maxS = a.shannon; });
  const X = function(ano){ return ml + pw * ano / res.cenario.anos; };
  const Y = function(v){ return mt + ph * (1 - v / maxY); };
  const YS = function(v){ return mt + ph * (1 - v / (maxS * 1.15)); };
  ctx.clearRect(0, 0, W, H);
  ctx.font = "12px system-ui"; ctx.fillStyle = "#9fd8cc";
  for (let i = 0; i <= 4; i++){
    const v = maxY * i / 4, y = Y(v);
    ctx.strokeStyle = "rgba(255,255,255,.12)"; ctx.beginPath(); ctx.moveTo(ml, y); ctx.lineTo(W - mr, y); ctx.stroke();
    ctx.textAlign = "right"; ctx.fillText(v.toFixed(0), ml - 8, y + 4);
  }
  ctx.textAlign = "center";
  for (let ano = 0; ano <= res.cenario.anos; ano += 5) ctx.fillText(ano, X(ano), H - mb + 20);
  function line(get, yf, color, width, dash){
    ctx.strokeStyle = color; ctx.lineWidth = width; ctx.setLineDash(dash || []);
    ctx.beginPath();
    res.serie.forEach(function(a, i){ const x = X(a.ano), y = yf(get(a)); i ? ctx.lineTo(x, y) : ctx.moveTo(x, y); });
    ctx.stroke(); ctx.setLineDash([]);
  }
  line(function(a){ return a.riqueza_sem_acao; }, Y, "#5b7a72", 2.5);
  line(function(a){ return a.shannon; }, YS, "#b6f09c", 2.5, [7, 5]);
  line(function(a){ return a.riqueza; }, Y, "#2dd4bf", 3.5);
  const lastA = res.serie[res.serie.length - 1];
  ctx.fillStyle = "#2dd4bf"; ctx.beginPath(); ctx.arc(X(lastA.ano), Y(lastA.riqueza), 5, 0, 7); ctx.fill();
  ctx.fillStyle = "#e6fff9"; ctx.textAlign = "right"; ctx.font = "bold 14px system-ui";
  ctx.fillText(lastA.riqueza.toFixed(0) + " · H' " + lastA.shannon.toFixed(2), X(lastA.ano) - 10, Y(lastA.riqueza) - 12);
}
document.getElementById("btnDemo").addEventListener("click", function(){
  FIELDS.forEach(function(f){ document.getElementById("in-" + f[0]).value = f[5]; });
  syncOutputs(); run();
});
document.getElementById("btnReset").addEventListener("click", function(){
  FIELDS.forEach(function(f){ document.getElementById("in-" + f[0]).value = f[5]; });
  syncOutputs(); run();
});
syncOutputs();
applyLang();
run();
</script>
</body>
</html>
`
