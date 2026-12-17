package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const port = 11800

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1180 — Grief Companion</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#241a0c,transparent),radial-gradient(800px 520px at 112% 112%,#241a0c,transparent),#171208;color:#fbf3e2}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fbf3e2;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#e7c98a,#b98a3e);color:#140a10}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#d8c39a;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.heroart{width:100%;max-width:360px;display:block;margin:auto;filter:drop-shadow(0 0 14px #e7c98a55)}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#d8c39a;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #e7c98a}
.row small{color:#d8c39a}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:rgba(0,0,0,.35);color:#fbf3e2;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#e7c98a,#b98a3e);color:#140a10;cursor:pointer;margin-top:12px}
.note{color:#d8c39a;font-size:14px;line-height:1.55;margin-top:18px}
.notecard{border:1px solid #e7c98a66;border-radius:18px;padding:14px 16px;margin-top:16px;background:rgba(255,255,255,.05)}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1180</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2><svg class="heroart" viewBox="0 0 320 240" aria-hidden="true"><path d="M 126 215 A 34 34 0 0 1 194 215" fill="none" stroke="#e7c98a" stroke-width="7" stroke-linecap="round" opacity="0.25"/><path d="M 98 215 A 62 62 0 0 1 222 215" fill="none" stroke="#e7c98a" stroke-width="7" stroke-linecap="round" opacity="0.36"/><path d="M 70 215 A 90 90 0 0 1 250 215" fill="none" stroke="#e7c98a" stroke-width="7" stroke-linecap="round" opacity="0.47"/><path d="M 42 215 A 118 118 0 0 1 278 215" fill="none" stroke="#e7c98a" stroke-width="7" stroke-linecap="round" opacity="0.58"/><path d="M 14 215 A 146 146 0 0 1 306 215" fill="none" stroke="#e7c98a" stroke-width="7" stroke-linecap="round" opacity="0.69"/><circle cx="160" cy="215" r="12" fill="#e7c98a"/></svg>
<div class="notecard"><strong data-i18n="note_label"></strong><p id="note" class="note" style="margin:6px 0 0"></p></div></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="k1"></span><b id="k1">–</b></div>
<div class="kpi"><span data-i18n="k2"></span><b id="k2">–</b></div>
<div class="kpi"><span data-i18n="k3"></span><b id="k3">–</b></div>
<div class="kpi"><span data-i18n="k4"></span><b id="k4">–</b></div></div>
<h2 data-i18n="list"></h2><div id="items"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try_"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={en:{title:"Grief Companion",subtitle:"A kind daily check-in — mood, energy, sleep and support — with gentle patterns and upcoming important dates, privately on your machine.",indicators:"Indicators",try_:"Try with your data",tryhint:"Paste JSON like the example file and analyze locally. Nothing leaves this machine.",analyze:"Analyze",limits:"Honest limits: a private, local organizer. It does not replace professional, medical or psychological support, and it offers no crisis counselling. If things feel unbearable, please reach out to a trusted person or a local support line in your country.",ok:"Updated.",err:"Invalid JSON or data.",hero:"Concentric days",k1:"Check-ins",k2:"Mean mood (1–5)",k3:"Mean sleep (h)",k4:"Day streak",list:"Recent days",note_label:"For today",note_rest:"Sleep has been short — rest is allowed, nothing else is required.",note_connect:"A short message to someone trusted can help, only if you wish.",note_steady:"One day at a time. You are keeping company with yourself."},pt:{title:"Companheiro de Luto",subtitle:"Um registro diário gentil — humor, energia, sono e apoio — com padrões suaves e datas importantes que se aproximam, em privado na sua máquina.",indicators:"Indicadores",try_:"Experimente com seus dados",tryhint:"Cole JSON como o arquivo de exemplo e analise localmente. Nada sai desta máquina.",analyze:"Analisar",limits:"Limites honestos: um organizador local e privado. Não substitui apoio profissional, médico ou psicológico, e não oferece aconselhamento de crise. Se estiver insuportável, procure uma pessoa de confiança ou uma linha de apoio local do seu país.",ok:"Atualizado.",err:"JSON ou dados inválidos.",hero:"Dias concêntricos",k1:"Registros",k2:"Humor médio (1–5)",k3:"Sono médio (h)",k4:"Sequência de dias",list:"Dias recentes",note_label:"Para hoje",note_rest:"O sono tem sido curto — descansar é permitido, nada mais é exigido.",note_connect:"Uma mensagem curta a alguém de confiança pode ajudar, só se quiser.",note_steady:"Um dia de cada vez. Você está fazendo companhia a si."},es:{title:"Compañero de Duelo",subtitle:"Un registro diario amable —ánimo, energía, sueño y apoyo— con patrones suaves y fechas importantes cercanas, en privado en tu máquina.",indicators:"Indicadores",try_:"Prueba con tus datos",tryhint:"Pega JSON como el archivo de ejemplo y analiza localmente. Nada sale de esta máquina.",analyze:"Analizar",limits:"Límites honestos: un organizador local y privado. No sustituye el apoyo profesional, médico o psicológico, y no ofrece asesoramiento en crisis. Si se vuelve insoportable, busca a una persona de confianza o una línea de apoyo local de tu país.",ok:"Actualizado.",err:"JSON o datos no válidos.",hero:"Días concéntricos",k1:"Registros",k2:"Ánimo medio (1–5)",k3:"Sueño medio (h)",k4:"Racha de días",list:"Días recientes",note_label:"Para hoy",note_rest:"El sueño ha sido corto: descansar está permitido, nada más se exige.",note_connect:"Un mensaje corto a alguien de confianza puede ayudar, solo si quieres.",note_steady:"Un día a la vez. Te estás haciendo compañía."}};
let lang=localStorage.getItem("ara1180-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data;
 ["k1","k2","k3","k4"].forEach((k,i)=>document.getElementById(k).textContent=d.kpis[i]);
 document.getElementById("note").textContent=I18N[lang][d.note_key]||"";
 document.getElementById("items").innerHTML=d.items.map(it=>'<div class="row"><span><strong>'+esc(it.label)+'</strong><br><small>'+esc(it.detail)+'</small></span><strong>'+esc(it.value)+'</strong></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1180-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/review",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"checkins": [{"date": "2026-12-11", "mood": 2, "energy": 2, "sleep_h": 5.5, "support": false}, {"date": "2026-12-12", "mood": 2, "energy": 1, "sleep_h": 6.0, "support": true}, {"date": "2026-12-13", "mood": 3, "energy": 2, "sleep_h": 6.5, "support": false}, {"date": "2026-12-14", "mood": 3, "energy": 3, "sleep_h": 7.0, "support": true}, {"date": "2026-12-15", "mood": 2, "energy": 2, "sleep_h": 5.0, "support": false}, {"date": "2026-12-16", "mood": 3, "energy": 2, "sleep_h": 6.5, "support": true}, {"date": "2026-12-17", "mood": 3, "energy": 3, "sleep_h": 7.0, "support": true}], "important_dates": [{"label": "Birthday", "date": "2027-01-05"}, {"label": "First trip together", "date": "2027-03-20"}]},null,2);
apply();
</script></body></html>
`

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, "{\"ok\":true,\"agente\":\"ara1180\",\"porta\":%d}", port)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(demo())
	})
	mux.HandleFunc("/api/review", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		s, err := analyzeJSON(string(body))
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(s)
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 1180 at http://127.0.0.1:%d\n", port)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler())
}
