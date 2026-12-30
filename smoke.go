//go:build smoke

package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/options"
)

// A separate native test build. No developer logs or test hooks ship.
func init() {
	configureTest = func(o *options.App) {
		root, err := os.MkdirTemp("", "usage-check")
		if err != nil {
			panic(err)
		}
		if err = os.MkdirAll(filepath.Join(root, "sessions"), 0700); err != nil {
			panic(err)
		}
		test := desktop(root, filepath.Join(root, "cache"), root)
		*o = *test
		o.SingleInstanceLock = nil
		o.StartHidden = false
		finish := func(code int, msg string) {
			fmt.Println(msg)
			os.RemoveAll(root)
			os.Exit(code)
		}
		time.AfterFunc(50*time.Second, func() { finish(1, "Webview did not report results") })
		o.AssetServer.Middleware = func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/", "/index.html":
					body, _ := files.ReadFile("web/index.html")
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					w.Write(bytes.Replace(body, []byte("</head>"), []byte("<script src=\"/probe.js\"></script></head>"), 1))
				case "/probe.js":
					w.Header().Set("Content-Type", "text/javascript")
					w.Write([]byte(probe))
				case "/pricing":
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprint(w, `{"currency":"USD","asOf":"2026-01-01","checked":1,"models":{"gpt-fixture":[{"short":{"input":20,"output":100,"cached":10}}]}}`)
				case "/fixture":
					data := fmt.Sprintf("{\"type\":\"session_meta\",\"payload\":{\"id\":\"demo\",\"cwd\":\"/test/Example\"}}\n{\"type\":\"turn_context\",\"payload\":{\"model\":\"gpt-fixture\"}}\n{\"timestamp\":%q,\"type\":\"event_msg\",\"payload\":{\"type\":\"token_count\",\"info\":{\"last_token_usage\":{\"total_tokens\":457,\"input_tokens\":420,\"cached_input_tokens\":200,\"output_tokens\":37}}}}\n", time.Now().UTC().Format(time.RFC3339Nano))
					err := os.WriteFile(filepath.Join(root, "sessions", "example.jsonl"), []byte(data), 0600)
					if err != nil {
						finish(1, "fixture failed")
					}
					fmt.Fprint(w, "ready")
				case "/append":
					f, err := os.OpenFile(filepath.Join(root, "sessions", "example.jsonl"), os.O_APPEND|os.O_WRONLY, 0600)
					if err != nil {
						finish(1, "append open")
					}
					_, err = fmt.Fprintf(f, `{"timestamp":%q,"type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":1000000,"cached_input_tokens":500000,"output_tokens":1000,"total_tokens":1001000}}}}`+"\n", time.Now().UTC().Format(time.RFC3339Nano))
					if f.Close() != nil || err != nil {
						finish(1, "append write")
					}
					fmt.Fprint(w, "ready")
				case "/passed":
					finish(0, "PASS native start, no logs, refresh, local totals, calendar, switch, auto pricing, details, live usage, bilingual units")
				case "/failed":
					finish(1, "Webview error: "+r.URL.Query().Get("reason"))
				default:
					next.ServeHTTP(w, r)
				}
			})
		}
	}
}

const probe = `
const fail = what => fetch('/failed?reason='+encodeURIComponent(what));
window.addEventListener('error',e=>fail(e.message));
window.addEventListener('unhandledrejection',e=>fail(String(e.reason)));
window.addEventListener('load',async()=>{
 const id=s=>document.getElementById(s);
 async function until(test,tag){
  for(let i=0;i<100;i++){if(test())return;await new Promise(resolve=>setTimeout(resolve,100))}
  throw Error(tag+' '+id('notice').textContent+' '+id('introTitle').textContent)
 }
 await until(()=>!id('tryAgain').hidden && id('introTitle').textContent.includes('No local Codex logs'),'empty');
 await fetch('/fixture');
 id('tryAgain').click();
 await until(()=>!id('dashboard').hidden && !id('refresh').disabled,'refresh');
 if(!id('rows').textContent.includes('Example')||id('tokenTotal').textContent!=='457')throw Error('project total');
 id('dateButton').click();
 await until(()=>id('dates').offsetHeight>0 && document.querySelector('calendar-month').shadowRoot?.querySelector('button'),'calendar');
 document.querySelector('[data-range="history"]').click();
 document.querySelector('[data-group="models"]').click();
 await until(()=>id('amount').textContent==='$0.01','automatic model cost');
 if(id('priceButton').textContent.trim()||!id('priceButton').querySelector('circle')||id('prices').open)throw Error('price icon');
 id('priceButton').click();
 if(!id('prices').open||!id('priceRows').textContent.includes('$20')||!id('estimateNote').textContent.includes('Last checked'))throw Error('pricing details');
 id('closePrice').click();
 id('refresh').click();
 await until(()=>!id('refresh').disabled,'second refresh');
 if(!id('rows').textContent.includes('gpt-fixture')||id('tokenTotal').textContent!=='457'||id('amount').textContent!=='$0.01')throw Error('retention');
 await fetch('/append');
 await until(()=>id('tokenTotal').textContent==='1,001,457','live append');
 if(id('amount').textContent!=='$15.11'||id('tokenShort').dataset.unit!=='M')throw Error('live price or short form');
 await until(()=>!id('tokenTotal').querySelector('.reel'),'reel completion');
 if(!id('rows').textContent.includes('gpt-fixture'))throw Error('live grouping');
 const unitsMatch=cases=>cases.every(([value,expected])=>short(value)===expected);
 if(!unitsMatch([[999,'999'],[1000,'1k'],[999999,'999.99k'],[1e6,'1M'],[1e9,'1B']]))throw Error('English units');
 id('language').click();
 await until(()=>document.documentElement.lang==='zh-CN','Chinese language');
 if(!unitsMatch([[9999,'9,999'],[10000,'1 万'],[99999999,'9999.99 万'],[1e8,'1 亿'],[1e12,'1 万亿']]))throw Error('Chinese units');
 if(id('tokenShort').dataset.value!=='100.15'||id('tokenShort').dataset.unit!=='万'||!id('rows').textContent.includes('gpt-fixture')||!id('estimateNote').textContent.includes('上次核对'))throw Error('Chinese dashboard');
 id('language').click();
 await until(()=>document.documentElement.lang==='en' && id('usageTitle').textContent==='Token usage','English language');
 await fetch('/passed');
});
`
