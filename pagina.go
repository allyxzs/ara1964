package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Thai Flavor Balance Lab · ara1964</title>
<style>
:root{--acc:#a78bfa;--acc2:#f43f5e}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#a78bfa33,transparent),radial-gradient(700px 420px at 0% 110%,#f43f5e26,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(25px,4.4vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:var(--acc)}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px)}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:var(--acc);color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008}
.hero svg{max-width:100%;height:auto}.hero p{color:var(--acc);font-weight:700;margin:8px 0 0;font-size:17px}
.form{display:grid;gap:14px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:var(--acc);color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:var(--acc);border:1.5px solid var(--acc);border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#a78bfa14;border:1px solid #a78bfa55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px}.stat b{display:block;font-size:26px;color:var(--acc);word-break:break-word}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
main{max-width:860px}.wrap{display:grid;grid-template-columns:1fr;gap:18px}.hero{text-align:center}.form{grid-template-columns:repeat(auto-fit,minmax(150px,1fr))}.stat{border-radius:999px;text-align:center;padding:18px 10px}
</style></head><body>
<header><div><h1><span class="num">ara1964</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 340 240" width="340" height="240" role="img" aria-label="balance bowls chilies"><rect x="164" y="34" width="12" height="150" rx="6" fill="#a78bfa"/><rect x="36" y="44" width="268" height="10" rx="5" fill="#a78bfa"/><circle cx="170" cy="36" r="13" fill="#f43f5e"/><path d="M64 54 L34 118 M64 54 L94 118" stroke="#c4b5fd" stroke-width="3"/><path d="M22 118 a42 30 0 0 0 84 0 z" fill="#141d2d" stroke="#a78bfa" stroke-width="4"/><path d="M276 54 L246 118 M276 54 L306 118" stroke="#c4b5fd" stroke-width="3"/><path d="M234 118 a42 30 0 0 0 84 0 z" fill="#141d2d" stroke="#f43f5e" stroke-width="4"/><g fill="#f43f5e"><path d="M48 112 q4-16 18-18 q-2 14-12 20 z"/><path d="M66 114 q6-14 18-14 q-4 12-14 16 z"/></g><g fill="#a78bfa"><circle cx="262" cy="108" r="8"/><circle cx="282" cy="104" r="8"/><circle cx="300" cy="110" r="7"/></g><rect x="118" y="190" width="104" height="14" rx="7" fill="#a78bfa" opacity="0.6"/><path d="M170 184 l-26 22 h52 z" fill="#f43f5e" opacity="0.8"/></svg><div><p id="t-hero"></p><div class="note" id="t-note"></div></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Thai Flavor Balance Lab", "subtitle": "Sweet, sour, salty and hot — balanced on the scale", "hero": "Two bowls on the balance: chilies against lime", "run": "Balance the dish", "demo": "Load demo", "result": "Adjusted seasoning", "note": "Profiles are starting points; taste and adjust gradually.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "f_dish": "Dish", "f_servings": "Servings", "f_sweet": "Sweet target 0–10", "f_sour": "Sour target 0–10", "f_salty": "Salty target 0–10", "f_hot": "Hot target 0–10", "opt_tom_yum": "Tom yum", "opt_pad_thai": "Pad thai", "opt_green_curry": "Green curry", "opt_som_tam": "Som tam", "opt_massaman": "Massaman", "r_dish": "Dish", "r_servings": "Servings", "r_fish_sauce_ml": "Fish sauce (ml)", "r_lime_ml": "Lime juice (ml)", "r_sugar_g": "Sugar (g)", "r_chili_g": "Chili (g)", "r_tamarind_ml": "Tamarind (ml)", "r_balance_score": "Balance score / 100", "r_dominant": "Dominant taste", "r_warnings": "Notes", "w_very_hot": "Very hot target: add chili in stages and warn the table.", "w_unbalanced": "Far from the classic profile; expect a different dish character.", "w_taste_gradually": "Add two thirds first, taste, then finish seasoning."}, "pt": {"title": "Thai Flavor Balance Lab", "subtitle": "Doce, azedo, salgado e picante — equilibrados na balança", "hero": "Duas tigelas na balança: pimentas contra limão", "run": "Equilibrar o prato", "demo": "Carregar demo", "result": "Tempero ajustado", "note": "Os perfis são pontos de partida; prove e ajuste aos poucos.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "f_dish": "Prato", "f_servings": "Porções", "f_sweet": "Doce alvo 0–10", "f_sour": "Azedo alvo 0–10", "f_salty": "Salgado alvo 0–10", "f_hot": "Picante alvo 0–10", "opt_tom_yum": "Tom yum", "opt_pad_thai": "Pad thai", "opt_green_curry": "Curry verde", "opt_som_tam": "Som tam", "opt_massaman": "Massaman", "r_dish": "Prato", "r_servings": "Porções", "r_fish_sauce_ml": "Molho de peixe (ml)", "r_lime_ml": "Suco de limão (ml)", "r_sugar_g": "Açúcar (g)", "r_chili_g": "Pimenta (g)", "r_tamarind_ml": "Tamarindo (ml)", "r_balance_score": "Nota de equilíbrio / 100", "r_dominant": "Sabor dominante", "r_warnings": "Observações", "w_very_hot": "Alvo muito picante: adicione a pimenta em etapas e avise a mesa.", "w_unbalanced": "Longe do perfil clássico; espere outro caráter de prato.", "w_taste_gradually": "Adicione dois terços primeiro, prove e finalize o tempero."}, "es": {"title": "Thai Flavor Balance Lab", "subtitle": "Dulce, ácido, salado y picante — equilibrados en la balanza", "hero": "Dos cuencos en la balanza: chiles contra lima", "run": "Equilibrar el plato", "demo": "Cargar demo", "result": "Sazón ajustada", "note": "Los perfiles son puntos de partida; prueba y ajusta poco a poco.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "f_dish": "Plato", "f_servings": "Porciones", "f_sweet": "Dulce objetivo 0–10", "f_sour": "Ácido objetivo 0–10", "f_salty": "Salado objetivo 0–10", "f_hot": "Picante objetivo 0–10", "opt_tom_yum": "Tom yum", "opt_pad_thai": "Pad thai", "opt_green_curry": "Curry verde", "opt_som_tam": "Som tam", "opt_massaman": "Massaman", "r_dish": "Plato", "r_servings": "Porciones", "r_fish_sauce_ml": "Salsa de pescado (ml)", "r_lime_ml": "Jugo de lima (ml)", "r_sugar_g": "Azúcar (g)", "r_chili_g": "Chile (g)", "r_tamarind_ml": "Tamarindo (ml)", "r_balance_score": "Nota de equilibrio / 100", "r_dominant": "Sabor dominante", "r_warnings": "Notas", "w_very_hot": "Objetivo muy picante: añade el chile por etapas y avisa a la mesa.", "w_unbalanced": "Lejos del perfil clásico; espera otro carácter de plato.", "w_taste_gradually": "Añade dos tercios primero, prueba y termina la sazón."}};
var FIELDS=[{"id": "dish", "type": "select", "options": ["tom_yum", "pad_thai", "green_curry", "som_tam", "massaman"], "default": "pad_thai"}, {"id": "servings", "type": "number", "options": null, "default": 2}, {"id": "sweet", "type": "number", "options": null, "default": 7}, {"id": "sour", "type": "number", "options": null, "default": 6}, {"id": "salty", "type": "number", "options": null, "default": 6}, {"id": "hot", "type": "number", "options": null, "default": 5}];
var lang=localStorage.getItem("ara1964-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type="number";inp.step="any";}
    inp.id="in-"+fd.id;inp.value=fd.default;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);if(el)vals[fd.id]=el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined)document.getElementById("in-"+fd.id).value=vals[fd.id];});
}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){return t("w_"+x)!==("w_"+x)?t("w_"+x):x;}).join(" ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!==("r_"+k)?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var v=document.getElementById("in-"+fd.id).value;
    p[fd.id]=fd.type==="select"?v:Number(v);});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/balance",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1964-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
