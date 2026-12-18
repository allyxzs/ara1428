package main

const paginaHTML = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1428 — Spacesuit Systems</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(1000px 600px at 80% -10%,#e7e5e433,transparent),#070b14;color:#eef2f7}
.wrap{max-width:1060px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{font-size:clamp(28px,5vw,46px);margin:4px 0}.sub{color:#aeb9c9;max-width:640px}.pill{display:inline-block;padding:5px 12px;border:1px solid #e7e5e466;border-radius:999px;color:#e7e5e4;font-size:13px}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button{background:#ffffff14;color:#eef2f7;border:1px solid #ffffff2a;border-radius:999px;padding:7px 14px;cursor:pointer}
.langs button.on{background:#e7e5e4;color:#0b0f16;font-weight:700;border-color:#e7e5e4}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:14px;margin:18px 0}
.card{background:#ffffff10;border:1px solid #ffffff1f;border-radius:20px;padding:18px;backdrop-filter:blur(10px)}
.kpi{font-size:42px;font-weight:800;color:#e7e5e4;word-break:break-word}.lab{color:#aeb9c9;font-size:14px}
.hero{margin:18px 0;padding:20px;border-radius:22px;background:linear-gradient(135deg,#ffffff12,#ffffff05);border:1px solid #ffffff1f;overflow:hidden}
.corridor{display:flex;gap:8px;flex-wrap:wrap}.corridor span{flex:1 1 90px;text-align:center;padding:26px 4px;border:2px solid #ffffff30;border-radius:14px;letter-spacing:2px;font-size:13px}
.corridor span.on{border-color:#e7e5e4;color:#e7e5e4;box-shadow:0 0 22px #e7e5e444 inset}
.ringwrap{display:flex;justify-content:center}.ring{width:190px;height:190px;border:14px solid #ffffff1c;border-top-color:#e7e5e4;border-right-color:#e7e5e4;border-radius:50%;position:relative;animation:spin 14s linear infinite}
.ring i{position:absolute;width:16px;height:16px;border-radius:50%;background:#e7e5e4}.ring i:nth-child(1){top:8px;left:50%}.ring i:nth-child(2){bottom:8px;left:20%}.ring i:nth-child(3){bottom:8px;right:20%}.ring i:nth-child(4){top:45%;right:-8px}
@keyframes spin{to{transform:rotate(360deg)}}
.suit svg,.crater svg{width:100%;max-height:230px;fill:none;stroke:#cbd5e1;stroke-width:3}.suit .on,.crater .on{stroke:#e7e5e4;fill:#e7e5e433}
textarea{width:100%;min-height:170px;background:#0b1220;color:#dbeafe;border:1px solid #ffffff2a;border-radius:14px;padding:12px;font-family:ui-monospace,monospace}
.btn{background:#e7e5e4;color:#0b0f16;border:0;border-radius:999px;padding:11px 22px;font-weight:700;cursor:pointer;margin:10px 8px 0 0}
.btn.ghost{background:#ffffff14;color:#eef2f7;border:1px solid #ffffff2a}pre{background:#0b1220;border-radius:14px;padding:14px;overflow:auto;max-height:360px}
footer{color:#8b96a8;font-size:13px;margin:22px 0}#status{color:#e7e5e4;min-height:20px}
</style></head><body><div class="wrap">
<header><div><span class="pill">ARA 1428 · 127.0.0.1:14280</span><h1 data-i="title"></h1><p class="sub" data-i="subtitle"></p></div>
<div><div class="lab" data-i="lang"></div><div class="langs"><button data-l="en">EN</button><button data-l="pt">PT</button><button data-l="es">ES</button></div></div></header>
<div class="hero suit"><svg viewBox="0 0 200 160"><circle cx="100" cy="34" r="24"/><rect x="66" y="62" width="68" height="56" rx="14"/><rect x="80" y="74" width="40" height="26" rx="6" class="on"/><path d="M66 72 L34 118 M134 72 L166 118 M82 118 L76 152 M118 118 L124 152"/></svg></div>
<section class="grid"><div class="card"><div class="kpi" id="k0">–</div><div class="lab" data-i="m0"></div></div>
<div class="card"><div class="kpi" id="k1">–</div><div class="lab" data-i="m1"></div></div>
<div class="card"><div class="kpi" id="k2">–</div><div class="lab" data-i="m2"></div></div></section>
<section class="card"><label class="lab" data-i="input"></label><textarea id="inp" spellcheck="false"></textarea>
<button class="btn" id="run" data-i="run"></button><button class="btn ghost" id="demoBtn" data-i="demo"></button>
<p id="status"></p><div class="lab" data-i="result"></div><pre id="out">{}</pre></section>
<footer data-i="footer"></footer></div>
<script>
var I18N={"en": {"run": "Run analysis", "input": "Input (JSON)", "result": "Result", "ready": "Ready — local only, nothing leaves this machine.", "done": "Analysis complete.", "error": "Could not analyze: check the JSON.", "demo": "Load demo data", "lang": "Language", "footer": "Local-first ARA agent · 127.0.0.1 only · no telemetry", "title": "Spacesuit Systems", "subtitle": "Every EVA system checked before the airlock opens.", "m0": "EVA verdict", "m1": "Endurance (min)", "m2": "Warnings"}, "pt": {"run": "Executar análise", "input": "Entrada (JSON)", "result": "Resultado", "ready": "Pronto — só local, nada sai desta máquina.", "done": "Análise concluída.", "error": "Não foi possível analisar: confira o JSON.", "demo": "Carregar dados de demonstração", "lang": "Idioma", "footer": "Agente ARA local · só 127.0.0.1 · sem telemetria", "title": "Spacesuit Systems", "subtitle": "Cada sistema do traje conferido antes de abrir a eclusa.", "m0": "Veredito EVA", "m1": "Autonomia (min)", "m2": "Alertas"}, "es": {"run": "Ejecutar análisis", "input": "Entrada (JSON)", "result": "Resultado", "ready": "Listo — solo local, nada sale de esta máquina.", "done": "Análisis completado.", "error": "No se pudo analizar: revisa el JSON.", "demo": "Cargar datos de demostración", "lang": "Idioma", "footer": "Agente ARA local · solo 127.0.0.1 · sin telemetría", "title": "Spacesuit Systems", "subtitle": "Cada sistema del traje revisado antes de abrir la esclusa.", "m0": "Veredicto EVA", "m1": "Autonomía (min)", "m2": "Alertas"}};var KEYS="verdict,endurance_min,warnings_count".split(",");var lang=localStorage.getItem("ara1428-lang")||"en";
function t(k){return I18N[lang][k]||k}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i]").forEach(function(e){e.textContent=t(e.getAttribute("data-i"))});
 document.querySelectorAll(".langs button").forEach(function(b){b.classList.toggle("on",b.getAttribute("data-l")===lang)});
 document.getElementById("status").textContent=t("ready")}
document.querySelectorAll(".langs button").forEach(function(b){b.onclick=function(){lang=b.getAttribute("data-l");localStorage.setItem("ara1428-lang",lang);apply()}});
function show(r){KEYS.forEach(function(k,i){document.getElementById("k"+i).textContent=(r[k]===undefined?"–":r[k])});
 document.getElementById("out").textContent=JSON.stringify(r,null,2)}
function loadDemo(){fetch("/api/demo").then(function(x){return x.json()}).then(function(d){
 document.getElementById("inp").value=JSON.stringify(d.input,null,2);show(d.result)}).catch(function(){document.getElementById("status").textContent=t("error")})}
document.getElementById("demoBtn").onclick=loadDemo;
document.getElementById("run").onclick=function(){var body;
 try{body=JSON.parse(document.getElementById("inp").value)}catch(e){document.getElementById("status").textContent=t("error");return}
 fetch("/api/check",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)})
 .then(function(x){return x.json()}).then(function(r){if(r.error){document.getElementById("status").textContent=t("error")+" "+r.error;return}
  show(r);document.getElementById("status").textContent=t("done")}).catch(function(){document.getElementById("status").textContent=t("error")})};
apply();loadDemo();
</script></body></html>`
