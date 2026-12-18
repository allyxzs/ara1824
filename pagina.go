package main

// Trilingual page (EN default / PT / ES).
const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1824 — Sailing Passage Planner</title><style>
*{box-sizing:border-box}body{margin:0;font-family:Inter,system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(900px 520px at 12% -10%,#60a5fa33,transparent 60%),radial-gradient(800px 500px at 95% 110%,#a78bfa33,transparent 55%),#070d18;color:#eef6ff;min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:26px 20px 46px}
.top{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:8px;align-items:center;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:8px 14px;backdrop-filter:blur(10px)}
.lang button{border:0;cursor:pointer;border-radius:999px;padding:7px 16px;font-weight:800;background:transparent;color:#cfe6ff}
.lang button.on{background:#60a5fa;color:#10131a}
h1{font-size:clamp(28px,4.6vw,46px);margin:20px 0 6px;letter-spacing:-.02em}
.sub{color:#b9d2ea;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-top:22px}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:20px;backdrop-filter:blur(12px);box-shadow:0 24px 60px rgba(0,0,0,.35)}
.hero svg{width:100%;height:320px}
.tag{color:#60a5fa;font-weight:800;text-transform:uppercase;letter-spacing:.14em;font-size:12px}
textarea{width:100%;min-height:230px;border-radius:16px;border:1px solid rgba(255,255,255,.18);background:rgba(3,8,16,.72);color:#e8f4ff;padding:14px;font-family:ui-monospace,Menlo,monospace;font-size:13px;line-height:1.5}
input[type=range]{width:100%;accent-color:#60a5fa;height:34px}
.btns{display:flex;flex-wrap:wrap;gap:10px;margin-top:12px}
button.act{border:0;cursor:pointer;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(120deg,#60a5fa,#a78bfa);color:#0c1210}
button.ghost{background:rgba(255,255,255,.09);color:#eaf5ff;border:1px solid rgba(255,255,255,.2)}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}
.metric{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:14px}
.metric b{display:block;font-size:30px;color:#60a5fa;margin-top:4px}
.metric span{color:#b9d2ea;font-size:13px}
table{width:100%;border-collapse:collapse;font-size:14px}th,td{padding:9px 8px;text-align:left;border-bottom:1px solid rgba(255,255,255,.1);overflow-wrap:anywhere}
th{color:#60a5fa}.warn{background:rgba(248,113,113,.13);border:1px solid rgba(248,113,113,.4);border-radius:16px;padding:12px 14px;margin:8px 0}
.okbox{background:rgba(74,222,128,.12);border:1px solid rgba(74,222,128,.35);border-radius:16px;padding:12px 14px}
.verdict{font-size:26px;font-weight:900;color:#60a5fa}
.foot{color:#93aec9;font-size:13px;line-height:1.6;margin-top:20px}
@media(max-width:820px){.grid{grid-template-columns:1fr!important}.hero{min-height:0!important}}
.grid{grid-template-columns:1.35fr .85fr}.hero{min-height:430px}.hero svg{height:360px}
</style></head><body><div class="wrap">
<div class="top"><span class="pill">● ARA 1824 · 127.0.0.1:18240</span>
<span class="pill lang" role="group" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></span></div>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="desc"></p><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card hero"><div class="tag" data-i18n="hero"></div><svg viewBox="0 0 800 430" role="img"><path d="M400 60 L400 300 M400 70 L545 295 L400 295 Z M385 105 L270 295 L385 295 Z" fill="rgba(255,255,255,.1)" stroke="#60a5fa" stroke-width="5" stroke-linejoin="round"/><path d="M240 315 L570 315 L510 360 L300 360 Z" fill="#60a5fa" opacity=".8"/><path d="M90 120 Q260 60 430 110 T760 90" fill="none" stroke="#a78bfa" stroke-width="5" stroke-dasharray="4 14" stroke-linecap="round"/><path d="M70 395 Q180 362 290 395 T510 395 T730 395" fill="none" stroke="#60a5fa" stroke-width="6" opacity=".8"/><circle cx="660" cy="180" r="46" fill="none" stroke="#fff" stroke-opacity=".5" stroke-width="4"/><path d="M660 140 V220 M620 180 H700 M660 132 l12 22 h-24z" fill="#a78bfa" stroke="#a78bfa" stroke-width="4"/></svg><p class="sub" data-i18n="hero_label"></p></section>
<section class="card"><div class="tag" data-i18n="controls"></div><p class="sub" data-i18n="input"></p>
<label><span data-i18n="slider"></span>: <b id="sliderval"></b></label>
<input type="range" id="slider">
<textarea id="input" spellcheck="false"></textarea>
<div class="btns"><button class="act" id="analyze" data-i18n="analyze"></button><button class="act ghost" id="demo" data-i18n="demo"></button></div>
<p class="sub" id="msg"></p></section>
<section class="card"><div class="tag" data-i18n="results"></div>
<p><span data-i18n="verdict"></span>: <span class="verdict" id="verdict">—</span></p>
<div class="tag" data-i18n="metrics"></div><div class="metrics" id="metrics"></div>
<div class="tag" style="margin-top:16px" data-i18n="warnings"></div><div id="warnings"></div></section>
<section class="card"><div class="tag" data-i18n="rows"></div><div style="overflow-x:auto"><table id="rows"></table></div></section>
</div>
<p class="foot"><b data-i18n="limits"></b>: <span data-i18n="limits_text"></span><br><span data-i18n="privacy"></span></p>
</div><script>
const I18N={"en": {"subtitle": "Local planner — your data never leaves this machine.", "hero": "Route board", "controls": "Your plan (JSON)", "input": "Edit the JSON, move the slider, then analyze.", "analyze": "Analyze", "demo": "Load demo", "results": "Results", "metrics": "Key numbers", "warnings": "Warnings", "rows": "Details", "limits": "Honest limits", "privacy": "Private by design: 127.0.0.1 only, no cloud, no telemetry, no CDN.", "loading": "Analyzing…", "error": "Could not analyze: ", "verdict": "Verdict", "none": "No warnings. Nice and clear.", "language": "Language", "v_ready": "Ready", "v_caution": "Caution", "v_blocked": "Blocked", "v_go": "Go", "v_no_go": "No-go", "v_feasible": "Feasible", "v_none_feasible": "No feasible option", "s_ok": "OK", "s_blocked": "Blocked", "s_caution": "Caution", "s_feasible": "Feasible", "s_missed": "Missed", "s_too_small": "Too small", "s_above_skill": "Above skill", "s_tight": "Tight", "s_best": "Best", "title": "ARA 1824 — Sailing Passage Planner", "hero_label": "Sail course chart · wind and legs", "slider": "Max wind you accept (kn)", "limits_text": "A planning estimate from the wind you type in — not a forecast and not navigation advice. Check official marine forecasts, charts and local rules before sailing.", "desc": "Estimates a sailing passage leg by leg: point of sail from course vs wind, effective speed, hours per leg, total time, watch shifts and wind-limit warnings.", "m_total_nm": "Total distance (nm)", "m_total_hours": "Total time (h)", "m_avg_kn": "Average speed (kn)", "m_max_wind_kn": "Max wind (kn)", "m_watch_shifts": "Watch shifts (4 h)", "w_wind_over_limit": "Wind exceeds your accepted limit on a leg.", "w_light_wind": "Very light wind: expect slow progress or motoring.", "w_upwind_leg": "A leg points close to the wind: tacking will lengthen it.", "r_name": "Leg", "r_distance_nm": "Distance (nm)", "r_point_of_sail": "Point of sail", "r_eff_kn": "Effective (kn)", "r_hours": "Hours", "r_status": "Status"}, "pt": {"subtitle": "Planejador local — seus dados nunca saem desta máquina.", "hero": "Painel da rota", "controls": "Seu plano (JSON)", "input": "Edite o JSON, mova o controle e analise.", "analyze": "Analisar", "demo": "Carregar demo", "results": "Resultados", "metrics": "Números-chave", "warnings": "Alertas", "rows": "Detalhes", "limits": "Limites honestos", "privacy": "Privado por desenho: só 127.0.0.1, sem nuvem, sem telemetria, sem CDN.", "loading": "Analisando…", "error": "Não foi possível analisar: ", "verdict": "Veredito", "none": "Sem alertas. Tudo claro.", "language": "Idioma", "v_ready": "Pronto", "v_caution": "Cuidado", "v_blocked": "Bloqueado", "v_go": "Pode ir", "v_no_go": "Não vá", "v_feasible": "Viável", "v_none_feasible": "Nenhuma opção viável", "s_ok": "OK", "s_blocked": "Bloqueado", "s_caution": "Cuidado", "s_feasible": "Viável", "s_missed": "Perdido", "s_too_small": "Pequeno demais", "s_above_skill": "Acima do nível", "s_tight": "Apertado", "s_best": "Melhor", "title": "ARA 1824 — Planejador de Travessia à Vela", "hero_label": "Carta de rumo à vela · vento e trechos", "slider": "Vento máximo aceito (nós)", "limits_text": "Uma estimativa de planejamento a partir do vento que você digita — não é previsão nem orientação de navegação. Consulte previsões marítimas oficiais, cartas e regras locais antes de velejar.", "desc": "Estima uma travessia à vela trecho a trecho: mareação pelo rumo contra o vento, velocidade efetiva, horas por trecho, tempo total, turnos de vigia e alertas de limite de vento.", "m_total_nm": "Distância total (mn)", "m_total_hours": "Tempo total (h)", "m_avg_kn": "Velocidade média (nós)", "m_max_wind_kn": "Vento máximo (nós)", "m_watch_shifts": "Turnos de vigia (4 h)", "w_wind_over_limit": "O vento passa do seu limite aceito num trecho.", "w_light_wind": "Vento muito fraco: progresso lento ou motor.", "w_upwind_leg": "Um trecho aponta perto do vento: bordejar vai alongá-lo.", "r_name": "Trecho", "r_distance_nm": "Distância (mn)", "r_point_of_sail": "Mareação", "r_eff_kn": "Efetiva (nós)", "r_hours": "Horas", "r_status": "Estado"}, "es": {"subtitle": "Planificador local — tus datos nunca salen de esta máquina.", "hero": "Panel de la ruta", "controls": "Tu plan (JSON)", "input": "Edita el JSON, mueve el control y analiza.", "analyze": "Analizar", "demo": "Cargar demo", "results": "Resultados", "metrics": "Números clave", "warnings": "Avisos", "rows": "Detalles", "limits": "Límites honestos", "privacy": "Privado por diseño: solo 127.0.0.1, sin nube, sin telemetría, sin CDN.", "loading": "Analizando…", "error": "No se pudo analizar: ", "verdict": "Veredicto", "none": "Sin avisos. Todo claro.", "language": "Idioma", "v_ready": "Listo", "v_caution": "Precaución", "v_blocked": "Bloqueado", "v_go": "Adelante", "v_no_go": "No salir", "v_feasible": "Viable", "v_none_feasible": "Ninguna opción viable", "s_ok": "OK", "s_blocked": "Bloqueado", "s_caution": "Precaución", "s_feasible": "Viable", "s_missed": "Perdido", "s_too_small": "Demasiado pequeño", "s_above_skill": "Sobre el nivel", "s_tight": "Justo", "s_best": "Mejor", "title": "ARA 1824 — Planificador de Travesía a Vela", "hero_label": "Carta de rumbo a vela · viento y tramos", "slider": "Viento máximo aceptado (nudos)", "limits_text": "Una estimación de planificación con el viento que escribes: no es un pronóstico ni consejo de navegación. Consulta pronósticos marítimos oficiales, cartas y normas locales antes de navegar.", "desc": "Estima una travesía a vela tramo a tramo: rumbo de vela según curso y viento, velocidad efectiva, horas por tramo, tiempo total, turnos de guardia y avisos de límite de viento.", "m_total_nm": "Distancia total (mn)", "m_total_hours": "Tiempo total (h)", "m_avg_kn": "Velocidad media (nudos)", "m_max_wind_kn": "Viento máximo (nudos)", "m_watch_shifts": "Turnos de guardia (4 h)", "w_wind_over_limit": "El viento supera tu límite aceptado en un tramo.", "w_light_wind": "Viento muy flojo: avance lento o motor.", "w_upwind_leg": "Un tramo apunta cerca del viento: ceñir lo alargará.", "r_name": "Tramo", "r_distance_nm": "Distancia (mn)", "r_point_of_sail": "Rumbo de vela", "r_eff_kn": "Efectiva (nudos)", "r_hours": "Horas", "r_status": "Estado"}};const DEMO={"boat_speed_kn": 6.0, "crew": 3, "max_wind_kn": 25, "legs": [{"name": "Baía → Ponta", "distance_nm": 18, "course_deg": 40, "wind_from_deg": 20, "wind_kn": 14}, {"name": "Ponta → Ilha", "distance_nm": 42, "course_deg": 95, "wind_from_deg": 10, "wind_kn": 18}, {"name": "Ilha → Farol", "distance_nm": 36, "course_deg": 160, "wind_from_deg": 15, "wind_kn": 22}, {"name": "Farol → Porto", "distance_nm": 24, "course_deg": 230, "wind_from_deg": 200, "wind_kn": 8}]};const SLIDER={"path": "max_wind_kn", "min": 10, "max": 40, "step": 1};const API="/api/plan";
let lang=localStorage.getItem("ara1824-lang")||"en";if(!I18N[lang])lang="en";
const $=id=>document.getElementById(id);
function t(k){return (I18N[lang]&&I18N[lang][k])||I18N.en[k]||k}
function applyLang(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;localStorage.setItem("ara1824-lang",lang);
document.querySelectorAll("[data-i18n]").forEach(el=>{el.textContent=t(el.getAttribute("data-i18n"))});
document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.getAttribute("data-lang")===lang));
if(window.__last)render(window.__last)}
document.querySelectorAll("[data-lang]").forEach(b=>b.addEventListener("click",()=>{lang=b.getAttribute("data-lang");applyLang()}));
function syncSlider(){try{const o=JSON.parse($("input").value);o[SLIDER.path]=Number($("slider").value);$("input").value=JSON.stringify(o,null,2);$("sliderval").textContent=$("slider").value}catch(e){}}
$("slider").min=SLIDER.min;$("slider").max=SLIDER.max;$("slider").step=SLIDER.step;$("slider").value=DEMO[SLIDER.path];
$("slider").addEventListener("input",syncSlider);
function loadDemo(){$("input").value=JSON.stringify(DEMO,null,2);$("slider").value=DEMO[SLIDER.path];$("sliderval").textContent=DEMO[SLIDER.path]}
$("demo").addEventListener("click",()=>{loadDemo();analyze()});
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;")}
function render(r){window.__last=r;$("verdict").textContent=t("v_"+r.verdict);
$("metrics").innerHTML=r.metrics.map(m=>'<div class="metric"><span>'+esc(t("m_"+m.key))+'</span><b>'+esc(m.value)+(m.unit?' <small>'+esc(m.unit)+'</small>':'')+'</b></div>').join("");
$("warnings").innerHTML=r.warnings.length?r.warnings.map(w=>'<div class="warn">'+esc(t(w))+'</div>').join(""):'<div class="okbox">'+esc(t("none"))+'</div>';
if(r.rows.length){const keys=Object.keys(r.rows[0]);
$("rows").innerHTML="<tr>"+keys.map(k=>"<th>"+esc(t("r_"+k))+"</th>").join("")+"</tr>"+r.rows.map(row=>"<tr>"+keys.map(k=>"<td>"+esc(k==="status"?t("s_"+row[k]):row[k])+"</td>").join("")+"</tr>").join("")}}
async function analyze(){$("msg").textContent=t("loading");
try{const body=$("input").value;JSON.parse(body);
const res=await fetch(API,{method:"POST",headers:{"Content-Type":"application/json"},body:body});
const data=await res.json();if(!res.ok)throw new Error(data.error||res.status);
$("msg").textContent="";render(data)}catch(e){$("msg").textContent=t("error")+e.message}}
$("analyze").addEventListener("click",analyze);
loadDemo();applyLang();analyze();
</script></body></html>
`
