'use strict';
const $ = id => document.getElementById(id);
const all = selector => Array.from(document.querySelectorAll(selector));
const DAY = 86400000, HOUR = 3600000;
const count = n => n.toLocaleString('en-US');
const usd = new Intl.NumberFormat('en-US',{style:'currency',currency:'USD'});
const money = n => n>0 && n<.005 ? '<$0.01' : usd.format(n);
const pct = ratio => ratio>0 && ratio<.0005 ? '<0.1%' : (ratio*100).toFixed(1)+'%';
let zh=false;
const t=(english,chinese)=>zh?chinese:english;
const tokenCount=n=>count(n)+t(n===1?' token':' tokens',' Token');
const units={
  en:[[1e9,'B'],[1e6,'M'],[1e3,'k']],
  zh:[[1e12,'万亿'],[1e8,'亿'],[1e4,'万']]
};
function unit(n){
  const scales=zh?units.zh:units.en;
  for(const [i,[scale,suffix]] of scales.entries()){
    if(n<scale)continue;
    // Never round up into a unit the counter hasn't reached.
    const limit=i?scales[i-1][0]/scale:Infinity;
    const value=Math.min(Number((n/scale).toFixed(2)),limit-.01);
    return [String(value),suffix];
  }
  return [count(n),''];
}
const short=n=>unit(n).join(zh?' ':'').trim();
const rangeButtons=all('[data-range]');
const presets={};
const translations=[];
for(const attr of ['','aria-label','title']){
  const key=attr?'data-zh-'+attr:'data-zh';
  for(const node of all('['+key+']')){
    const en=attr?node.getAttribute(attr):node.textContent;
    translations.push(()=>{
      const value=t(en,node.getAttribute(key));
      if(attr)node.setAttribute(attr,value);else node.textContent=value;
    });
  }
}
function localize(chinese){
  zh=chinese;
  document.documentElement.lang=t('en','zh-CN');
  $('calendar').setAttribute('locale',t('en-US','zh-CN'));
  for(const update of translations)update();
  for(const button of rangeButtons)presets[button.dataset.range]=button.textContent;
  const button=$('language');
  button.textContent=t('中文','EN');
  button.lang=t('zh-CN','en');
  button.title=t('切换到中文','Switch to English');
  button.setAttribute('aria-label',button.title);
}
localize(false);
const pad = n => String(n).padStart(2,'0');
function el(tag,text,cls){
  const node=document.createElement(tag);
  if(text!=null) node.textContent=text;
  if(cls) node.className=cls;
  return node;
}
function row(title,values){
  const tr=el('tr'), th=el('th',title);
  th.scope='row';
  tr.append(th);
  for(const value of values) tr.append(value instanceof HTMLElement ? value : el('td',value));
  return tr;
}
function showMessage(id,text){
  $(id).hidden=!text;
  $(id).textContent=text;
}
function pressed(button,yes){ button.setAttribute('aria-pressed',String(yes)); }

// Calendar boundaries use the system time zone. Rolling hours use elapsed time.
const clock=new Intl.DateTimeFormat('en-GB',{hour:'2-digit',minute:'2-digit',hourCycle:'h23'});
function localISO(t){
  const d=new Date(t);
  return [d.getFullYear(),pad(d.getMonth()+1),pad(d.getDate())].join('-');
}
function midnight(iso){
  const [y,m,d]=iso.split('-').map(Number);
  return new Date(y,m-1,d).getTime();
}
function addDays(t,n){
  const d=new Date(t);d.setDate(d.getDate()+n);return d.getTime();
}
function nextDay(t){return addDays(floorDay(t),1)}
function wallTime(day,hm){
  const [y,m,d]=day.split('-').map(Number),[hour,minute]=hm.split(':').map(Number);
  const t=new Date(y,m-1,d,hour,minute).getTime();
  return clock.format(t)===hm?t:NaN;
}
const floorDay = t => midnight(localISO(t));
function md(t){const [,m,d]=localISO(t).split('-');return Number(m)+'/'+pad(d)}
function label(a,b,withTime=false){
  return withTime ? md(a)+' '+clock.format(a)+' – '+md(b)+' '+clock.format(b)
    : localISO(a)===localISO(b) ? md(a) : md(a)+' – '+md(b);
}
function wholeMonth(t){
  const [y,m]=localISO(t).split('-').map(Number);
  return {y,m,next:midnight((m===12?y+1:y)+'-'+pad(m%12+1)+'-01')};
}
let doc,modelRates,baseDate,period,total,previous,items,projectRows,modelRows;
let preset='7',custom=null,group='projects',picked=null,expanded=false,working=false,offset=0;
const saved=new URLSearchParams(location.hash.slice(1));
if(Object.hasOwn(presets,saved.get('range')))preset=saved.get('range');
if(saved.get('group')==='models')group='models';
if(saved.has('from') && saved.has('to')){
  custom=[Number(saved.get('from')),Number(saved.get('to'))];
  preset='custom';
}
if(/^-?\d{1,5}$/.test(saved.get('step')||''))offset=Number(saved.get('step'));
function saveChoice(){
  const hash=new URLSearchParams({range:preset,group});
  if(preset==='custom'){hash.set('from',custom[0]);hash.set('to',custom[1])}
  if(offset)hash.set('step',offset);
  try{history.replaceState(null,'','#'+hash);}catch{}
}
function inMonth(t,delta){
  const [y,m]=localISO(t).split('-').map(Number);
  return midnight(localISO(new Date(y,m-1+delta,1)));
}
function span(step){
  const now=doc.asOf,day=floorDay(now),first=floorDay(doc.base);
  let start=day,days=1;
  switch(preset){
    case 'history':return {start:first,end:now};
    case 'custom':{
      if(custom[0]===floorDay(custom[0]) && custom[1]===nextDay(custom[1])-1){
        days=Math.round((custom[1]+1-custom[0])/DAY);
        start=custom[0];break;
      }
      const length=custom[1]-custom[0]+1;
      return {start:custom[0]+step*length,end:custom[1]+step*length};
    }
    case '1h':case '24h':{
      const length=preset==='24h'?DAY:HOUR;
      return {start:now+(step-1)*length,end:now+step*length-(step===0?0:1)};
    }
    case '7':case '30':
      days=Number(preset);start=addDays(day,1-days);break;
    case 'yesterday':start=addDays(day,-1);break;
    case 'week':
      start=addDays(day,-((new Date(day).getDay()+6)%7));days=7;break;
    case 'month':
      return {start:inMonth(day,step),end:inMonth(day,step+1)-1};
  }
  start=addDays(start,step*days);
  return {start,end:addDays(start,days)-1};
}
function range(){
  const first=floorDay(doc.base);
  if(preset==='custom' && (!custom.every(Number.isSafeInteger)||custom[0]<first||custom[0]>doc.asOf||custom[1]<custom[0]||custom[1]>=nextDay(doc.asOf))){
    preset='7';offset=0;
  }
  let s=span(offset);
  if(s.start>doc.asOf || s.end<first){offset=0;s=span(0)}
  const a=s.start,b=Math.min(s.end,doc.asOf);
  const duration=b-a+1,shift=s.start-span(offset-1).start,monthly=duration>62*DAY;
  const hourly=floorDay(a)===floorDay(b)||duration<=DAY+1;
  const step=duration<=15*60000?60000:duration<=90*60000?300000:duration<=6*HOUR?900000:HOUR;
  // Do not compare periods with mismatched daylight-saving boundaries, or months of unequal length.
  const compare=preset!=='history' && !monthly && a-shift>=first && b-shift<a+1 &&
    [a,b,a-shift,b-shift].every(x=>new Date(x).getTimezoneOffset()===new Date(a).getTimezoneOffset()) &&
    (preset!=='month' || b-s.start+1<=shift);
  return {a,b,shift,hourly,monthly,compare,step};
}
function buckets(p){
  const list=[];
  let start=p.a;
  while(start<=p.b){
    let stop, name, axis;
    if(p.hourly){
      stop=Math.min(p.b,start+p.step-1);
      if(p.b-stop===1)stop=p.b;
      axis=clock.format(start);name=md(start)+' '+axis+' – '+clock.format(stop+1);
    }else if(p.monthly){
      const month=wholeMonth(start);
      stop=Math.min(p.b,month.next-1);
      axis=t(new Date(start).toLocaleString('en-US',{month:'short'}),month.m+'月');name=label(start,stop);
    }else{
      stop=Math.min(p.b,nextDay(start)-1);
      name=axis=md(start);
    }
    list.push({start,stop,name,axis,tokens:0,prior:0,usd:0,priced:0});
    start=stop+1;
  }
  return list;
}
function blank(){
  return {tokens:0,input:0,cached:0,output:0,requests:0,usd:0,missing:0,priced:0,parts:[0,0,0],long:false};
}
function book(map,key){
  if(!map.has(key)) map.set(key,blank());
  return map.get(key);
}
// Exact IDs take precedence. Only strip a dated snapshot suffix if its
// base ID exists. Never substitute another model family's prices.
function ratesFor(model,models){
  const id=model.toLowerCase();
  const get=key=>Object.hasOwn(models,key)?models[key]:null;
  return get(id)||get(id.replace(/-\d{4}-\d{2}-\d{2}$/,''));
}
function priceRecord(r){
  const versions=modelRates[r[2]], input=r[3],cached=Math.min(input,r[4]),output=r[5];
  if(!versions) return {parts:[0,0,0],usd:0,missing:Math.max(r[7],input+output),priced:0,long:false};
  const t=doc.base+r[0];
  let idx=versions.length-1;
  while(idx>0 && t<versions[idx].from)idx--;
  const version=versions[idx],long=!!version.long && input>version.limit;
  const rate=long?version.long:version.short;
  const parts=[(input-cached)*rate.input/1e6,cached*(rate.cached??0)/1e6,output*rate.output/1e6];
  const priced=input+output-(rate.cached==null?cached:0);
  return {parts,usd:parts[0]+parts[1]+parts[2],missing:Math.max(input+output,r[7])-priced,
    priced,long,rate,idx,early:t<(version.from||baseDate)};
}
function add(s,r,c){
  s.tokens+=r[7];s.input+=r[3];s.cached+=Math.min(r[3],r[4]);s.output+=r[5];s.requests++;
  s.usd+=c.usd;s.missing+=c.missing;s.priced+=c.priced;
  s.long=s.long||c.long;
  for(let i=0;i<3;i++) s.parts[i]+=c.parts[i];
}
function firstRecord(t){
  let lo=0, hi=doc.records.length;
  while(lo<hi){
    const m=(lo+hi)>>1;
    if(doc.records[m][0]+doc.base<t)lo=m+1;else hi=m;
  }
  return lo;
}
function summarize(){
  period=range();items=buckets(period);total=blank();previous=blank();
  projectRows=new Map();modelRows=new Map();
  let index=0;
  const {a,b,shift}=period;
  if(period.compare){
    for(let i=firstRecord(a-shift);i<doc.records.length;i++){
      const r=doc.records[i], t=r[0]+doc.base+shift;
      if(t>b || ((preset==='24h'||preset==='1h') && t===b && offset===0))break;
      while(t>items[index].stop)index++;
      add(previous,r,priceRecord(r));items[index].prior+=r[7];
    }
  }
  index=0;
  for(let i=firstRecord(a);i<doc.records.length;i++){
    const r=doc.records[i],t=r[0]+doc.base;
    if(t>b)break;
    while(t>items[index].stop)index++;
    const cost=priceRecord(r), bin=items[index];
    bin.tokens+=r[7];bin.usd+=cost.usd;bin.priced+=cost.priced;
    add(total,r,cost);
    add(book(projectRows,doc.projects[r[1]]),r,cost);
    const model=book(modelRows,doc.models[r[2]]);
    add(model,r,cost);
    if(cost.rate){
      model.used??=new Map();
      model.used.set(cost.rate,{idx:cost.idx,long:cost.long});
      if(cost.early)model.early=true;
    }
  }
  if(!items.some(x=>x.start===picked)) picked=null;
}
function fee(s){
  if(!s.priced)return t('Unpriced','未计价');
  return money(s.usd);
}
// Keep the real value in the text layer for copying and accessibility.
// Decorative reels are clipped to one line and align by decimal place.
const reducedMotion=matchMedia('(prefers-reduced-motion: reduce)');
function displayNumber(node,text,animate){
  const before=node.textContent;
  if(text===before)return;
  const old=before.replace(/\D/g,''),next=text.replace(/\D/g,'');
  if(!animate||!old||!next||document.hidden||reducedMotion.matches||!node.animate){
    node.textContent=text;
    return;
  }
  const dir=Number(next)>=Number(old)?1:-1;
  const fragment=document.createDocumentFragment(),tracks=[];
  let place=next.length;
  for(const char of text){
    if(!/\d/.test(char)){fragment.append(char);continue}
    place--;
    const prev=old.at(-1-place);
    if(prev==null || prev===char){fragment.append(char);continue}
    const from=Number(prev),to=Number(char);
    const steps=[from];
    while(steps.at(-1)!==to)steps.push((steps.at(-1)+dir+10)%10);
    const digit=el('span',char,'reel'),track=el('span',null,'reel-track');
    track.setAttribute('aria-hidden','true');
    track.dataset.steps=(dir>0?steps:steps.reverse()).join('\n');
    digit.append(track);
    fragment.append(digit);
    tracks.push({track,place,steps:steps.length-1});
  }
  node.replaceChildren(fragment);
  if(!tracks.length)return;
  const running=tracks.map(({track,place,steps})=>{
    const frames=['translateY(0%)','translateY(-'+steps*100+'%)'];
    if(dir<0)frames.reverse();
    const duration=430+steps*36+Math.max(0,4-place)*32;
    return track.animate(frames.map(transform=>({transform})),{
      duration,easing:'cubic-bezier(.2,.65,.24,1)',fill:'forwards'
    }).finished;
  });
  Promise.allSettled(running).then(()=>{
    if(node.contains(tracks[0].track))node.textContent=text;
  });
}
function showChange(id,current,prior,label){
  const node=$(id);
  node.hidden=!period.compare || !total.requests || prior<=0 || current==null;
  if(node.hidden)return;
  const diff=current/prior-1;
  const direction=Math.abs(diff)<1e-10?'flat':diff>0?'up':'down';
  const explanation=t({up:'Up',down:'Down',flat:'No change'},{up:'较上期增长',down:'较上期下降',flat:'较上期持平'})[direction];
  const percent=direction==='flat'?'0.0%':pct(Math.abs(diff));
  node.dataset.direction=direction;
  node.querySelector('.explain').textContent=explanation;
  node.querySelector('.percentage').textContent=percent;
  node.setAttribute('aria-label',explanation+' '+percent+t(' vs. prior period. ','，')+label);
}
function metrics(animate){
  const digits=count(total.tokens);
  const [value,suffix]=unit(total.tokens);
  const compact=$('tokenShort');
  compact.dataset.value=value;
  compact.dataset.unit=suffix;
  $('tokenTotal').classList.toggle('compact',!!suffix);
  $('tokenTotal').setAttribute('aria-label',tokenCount(total.tokens));
  displayNumber($('tokenDigits'),digits,animate);
  showChange('delta',total.tokens,previous.tokens,t('Previous usage ','上期用量 ')+tokenCount(previous.tokens));
  showChange('feeDelta',total.priced?total.usd:null,previous.usd,t('Previous estimate ','上期估算费用 ')+fee(previous));
  const {a,b,compare,shift}=period;
  $('legend').replaceChildren(el('span',label(a,b)));
  if(compare) $('legend').append(el('span',label(a-shift,b-shift)));
  const sameDay=compare && localISO(a-shift)===localISO(b);
  if(sameDay){
    const hours=(start,end)=>clock.format(start)+' – '+clock.format(end);
    $('legend').firstChild.textContent=hours(a,b);
    $('legend').lastChild.textContent=hours(a-shift,b-shift);
  }else if(preset==='24h'||preset==='1h'||(preset==='custom'&&period.hourly)){
    $('legend').firstChild.textContent=t('From ','')+md(a)+' '+clock.format(a)+t('',' 起');
    if(compare) $('legend').lastChild.textContent=t('From ','')+md(a-shift)+' '+clock.format(a-shift)+t('',' 起');
  }
  const amount=total.requests?fee(total):'—';
  $('amount').setAttribute('aria-label',amount);
  displayNumber($('amount'),amount,animate);
  $('parts').replaceChildren(...t(['Uncached input','Cached input','Output incl. reasoning'],['未缓存输入','缓存读取','输出（含推理）']).map((name,i)=>{
    const n=[total.input-total.cached,total.cached,total.output][i],td=el('td',short(n));
    td.title=tokenCount(n);
    return row(name,[td,total.priced?money(total.parts[i]):'—']);
  }));
  $('hit').textContent=total.input?pct(total.cached/total.input):'—';
  pricingDetails();
}
function when(t){return localISO(t)+' '+clock.format(t)}
function pricingDetails(){
  const p=doc.pricing;
  const source=p.checked?t('Last checked ','上次核对时间为 ')+when(p.checked):
    t('Using built-in rates from '+p.asOf,'使用 '+p.asOf+' 的内置价格');
  const issue=p.offline?t(' Could not update rates.','本次未能更新价格。'):
    p.unsaved?t(' Updated rates are only available in this session.','本次更新仅在当前窗口有效。'):'';
  $('estimateNote').textContent=t('Estimated at standard OpenAI API rates. ','按 OpenAI API 标准价估算，')+source+t('.','。')+issue;
  const rows=[],limits=new Set();
  let early=false,observed=false;
  for(const [model,summary] of sorted(modelRows)){
    const versions=ratesFor(model,p.models);
    if(!summary.used){rows.push(row(model,['—','—','—']));continue}
    if(summary.early)early=true;
    for(const [rate,{idx,long}] of summary.used){
      const version=versions[idx],next=versions[idx+1];
      const tr=row(model,[rate.input,rate.cached,rate.output].map(v=>v==null?'—':'$'+v));
      const labels=[];
      if(long){limits.add(version.limit);labels.push(t('Long context','长上下文'))}
      if(idx>0){
        labels.push(t('From ','')+when(version.from)+t('',' 起'));
        if(!version.effective)observed=true;
      }else if(next){
        labels.push(t('Before ','')+when(next.from)+t('',' 前'));
        if(!next.effective)observed=true;
      }
      for(const label of labels)tr.firstChild.append(el('small',label));
      rows.push(tr);
    }
  }
  $('priceRows').replaceChildren(...rows);
  const limit=limits.size===1?count([...limits][0]):'';
  showMessage('adjust',limit?t(
    'Long-context rates apply to the whole request if input exceeds '+limit+' tokens, including cached input.',
    '单次输入含缓存超过 '+limit+' 个 Token 时，整次请求按表中的长上下文单价计算。'):
    limits.size?t('Long-context rates apply to the entire request. Thresholds vary by model and date.',
      '长上下文单价适用于整次请求，门槛以当期模型规则为准。'):'');
  showMessage('historyNote',(observed?t('If no effective date is published, new rates apply from the first local check that found them. ',
    '官方未注明生效日期的调价，从本机首次读到新价时算起。'):'')+
    (early?t('Earlier usage is estimated at the earliest known rate for that model.',
    '早于本机价格记录的用量，按该模型最早可查的单价估算。'):''));
  const incomplete=total.missing?t(' Usage details or rates are missing for '+tokenCount(total.missing)+' in this period.',
    '本期有 '+count(total.missing)+' 个 Token 缺少用量明细或单价。'):'';
  const priorMissing=period.compare && previous.missing?t(' The previous period has '+tokenCount(previous.missing)+' without prices.',
    '上期有 '+count(previous.missing)+' 个 Token 未计价。'):'';
  showMessage('unpriced',incomplete||priorMissing?t('Estimates and cost changes include priced usage only.',
    '估算费用和涨跌幅仅按已计价用量计算。')+incomplete+priorMissing:'');
  $('coverage').textContent=t(count(total.requests)+(total.requests===1?' request':' requests')+' totaling '+tokenCount(total.tokens)+'. Your actual bill may differ.',
    '所选时段有 '+count(total.requests)+' 次请求，共 '+count(total.tokens)+' 个 Token。实际费用以账单为准。');
}
function sorted(map){return [...map].sort((a,b)=>b[1].tokens-a[1].tokens)}
function distribution(quiet=false){
  const isProject=group==='projects', key=isProject?t('Project','项目'):t('Model','模型'), bin=items.find(x=>x.start===picked);
  let source=isProject?projectRows:modelRows;
  if(bin){
    source=new Map();
    for(let i=firstRecord(bin.start);i<doc.records.length;i++){
      const r=doc.records[i];
      if(r[0]+doc.base>bin.stop) break;
      add(book(source,isProject?doc.projects[r[1]]:doc.models[r[2]]),r,priceRecord(r));
    }
  }
  const ranked=sorted(source),sum=bin?bin.tokens:total.tokens;
  const clear=$('selection');
  clear.hidden=!bin;
  if(bin){
    clear.textContent=bin.name+'  ×';
    clear.setAttribute('aria-label',t('Clear filter for '+bin.name,'取消 '+bin.name+' 的时段筛选'));
    clear.title=t('Show the whole period','恢复整个时段的用量');
  }
  all('[data-group]').forEach(b=>pressed(b,b.dataset.group===group));
  $('nameCol').textContent=key;
  $('tableTitle').textContent=(bin?bin.name:label(period.a,period.b))+t(' usage by '+key.toLowerCase(),' 按'+key+'统计的用量');
  const lines=ranked.slice(0,expanded?undefined:5).map(([name,v])=>{
    const share=sum?v.tokens/sum:0;
    const td=el('td',null,'share'),gauge=el('div',null,'gauge'),track=el('div',null,'track'),fill=el('i');
    fill.style.width=share*100+'%';track.append(fill);gauge.append(track,el('span',pct(share)));td.append(gauge);
    const number=el('td',short(v.tokens));number.title=tokenCount(v.tokens);
    const price=el('td',fee(v));
    return row(isProject&&!name?t('Uncategorized','未归类'):name,[td,el('td',count(v.requests),'requests'),number,price]);
  });
  $('rows').replaceChildren(...lines);
  $('empty').hidden=ranked.length>0;
  $('more').hidden=ranked.length<=5;
  $('more').setAttribute('aria-expanded',String(expanded));
  const noun=key.toLowerCase()+(ranked.length===1?'':'s');
  $('more').textContent=expanded?t('Show less','收起'+key+'列表'):
    t('Show all '+ranked.length+' '+noun,'查看全部 '+ranked.length+' 个'+key);
  if(!quiet)$('feedback').textContent=$('tableTitle').textContent+
    t(', '+ranked.length+' '+noun+'.','，共 '+ranked.length+' 个'+key+'。');
}
function axisScale(){
  const max=Math.max(...items.flatMap(x=>[x.tokens,x.prior]));
  if(!max)return [1,1];
  const base=10**Math.floor(Math.log10(max/3.5));
  const step=[1,1.5,2,2.5,3,4,5,6,8,10].map(n=>n*base).find(n=>n*4>=max);
  return [step,Math.ceil(max/step)];
}
function axisLabel(n){
  if(!n)return '0';
  return short(Number(n.toFixed(2)));
}
function hideTip(){$('tip').hidden=true}
function tip(button,bin){
  const tip=$('tip');
  tip.replaceChildren(el('b',bin.name));
  const current=el('div');
  current.append(el('span',tokenCount(bin.tokens)),el('span',bin.priced?money(bin.usd):''));
  tip.append(current);
  if(period.compare){
    const before=el('div');
    before.append(el('span',md(bin.start-period.shift)+(period.hourly?' '+clock.format(bin.start-period.shift):'')+t('',' 用量')),el('span',tokenCount(bin.prior)));
    tip.append(before);
  }
  tip.hidden=false;
  const w=tip.offsetWidth,bx=button.offsetLeft,chartWidth=$('chart').clientWidth;
  const pos=bx>chartWidth/2 ? bx-w-8 : bx+button.clientWidth+8;
  tip.style.left=Math.max(-32,Math.min(pos,chartWidth-w))+'px';
  tip.style.top='6px';
}
function selectBucket(timestamp){
  picked=timestamp===picked?null:timestamp;
  expanded=false;
  all('.bucket').forEach((b,i)=>pressed(b,items[i].start===picked));
  distribution();
}
function chart(){
  const tooltipOpen=!$('tip').hidden;
  hideTip();
  const [step,n]=axisScale(),ceiling=step*n;
  const ticks=[];
  for(let j=0;j<=n;j++){
    if(n===1 && j===1 && !items.some(x=>x.tokens||x.prior))break;
    const t=el('div',null,'tick');
    t.style.bottom=(j*100/n)+'%';t.append(el('span',axisLabel(j*step)));ticks.push(t);
  }
  $('ticks').replaceChildren(...ticks);
  const columns=$('columns');
  columns.classList.toggle('dense',items.length>14);
  // Reuse the buttons so polling doesn't steal focus or interrupt a click.
  const focused=columns.contains(document.activeElement)?document.activeElement:null;
  while(columns.children.length>items.length)columns.lastChild.remove();
  items.forEach((x,i)=>{
    const b=columns.children[i]||el('button',null,'bucket');
    if(!b.isConnected)columns.append(b);
    b.replaceChildren();
    b.tabIndex=(focused?.isConnected?b===focused:picked===null?i===0:x.start===picked)?0:-1;
    b.setAttribute('aria-label',x.name+t(' usage ',' 用量 ')+tokenCount(x.tokens)+t(', ','，')+
      (x.priced?t('estimated cost ','估算费用 ')+money(x.usd)+t(', ','，'):'')+
      (period.compare?t('previous usage ','上期用量 ')+tokenCount(x.prior)+t(', ','，'):'')+
      t('filter details below','筛选下方明细'));
    pressed(b,x.start===picked);
    const mark=(tokens,cls)=>{
      const bar=el('i',null,cls);bar.style.height=tokens*100/ceiling+'%';bar.setAttribute('aria-hidden','true');b.append(bar);
    };
    if(period.compare)mark(x.prior,'previous');
    mark(x.tokens,'current');
    b.append(el('span',x.axis));
    b.onpointerenter=e=>{if(e.pointerType!=='touch')tip(b,x)};
    b.onpointerleave=()=>hideTip();
    b.onfocus=()=>{
      for(const child of columns.children)child.tabIndex=child===b?0:-1;
      if(b.matches(':focus-visible'))tip(b,x);
    };
    b.onblur=hideTip;
    b.onclick=()=>{selectBucket(x.start);hideTip()};
    b.onkeydown=e=>{
      if(e.key==='Escape'){hideTip();return}
      const target={ArrowRight:i+1,ArrowLeft:i-1,Home:0,End:items.length-1}[e.key];
      if(target!=null){
        e.preventDefault();
        columns.children[Math.min(items.length-1,Math.max(0,target))].focus();
      }
    };
  });
  adjustLabels();
  if(tooltipOpen){
    const button=columns.querySelector(':hover')?.closest('.bucket')||columns.querySelector(':focus-visible');
    if(button)tip(button,items[Array.from(columns.children).indexOf(button)]);
  }
}
function adjustLabels(){
  if(!items)return;
  const width=$('columns').clientWidth;
  const labels=all('.bucket span'),last=labels.length-1;
  if(!width || last<0)return;
  for(const s of labels){s.hidden=false;s.style.left='';s.style.right='';}
  const sizes=labels.map(s=>s.offsetWidth);
  const cell=width/labels.length;
  if(sizes[0]>cell)labels[0].style.left='0';
  if(sizes[last]>cell)labels[last].style.right='0';
  const rects=labels.map(s=>s.getBoundingClientRect());
  // Spread the visible labels across the full span and keep both endpoints.
  const minGap=period.hourly?12:8;
  let chosen=[0,last];
  for(let count=labels.length;count>=3;count--){
    const indices=Array.from({length:count},(_,i)=>Math.round(i*last/(count-1)));
    if(indices.every((idx,i)=>i===0 || rects[idx].left-rects[indices[i-1]].right>=minGap)){
      chosen=indices;break;
    }
  }
  labels.forEach((s,i)=>s.hidden=!chosen.includes(i));
}
new ResizeObserver(()=>{hideTip();adjustLabels()}).observe($('columns'));
function stamp(){
  const time=$('stamp'),when=new Date(doc.asOf);
  time.dateTime=when.toISOString();
  const day=el('span',md(doc.asOf),'stampDay'),hm=el('span',clock.format(doc.asOf)+':'+pad(when.getSeconds()));
  const word=el('span',t('Updated ',' 更新'),'stampLabel');
  time.replaceChildren(...(zh?[day,' ',hm,word]:[word,day,' ',hm]));
  time.title=localISO(doc.asOf)+' '+clock.format(doc.asOf)+t(' local time. Read '+count(doc.files)+' local log files.','（本机时间）读取了 '+count(doc.files)+' 份本机日志');
}
function render(animate=false,quiet=false){
  if(animate && picked!=null && (preset==='1h'||preset==='24h')){
    picked+=span(offset).start-period.a;
  }
  summarize();
  stamp();periodHead();
  $('dashboard').hidden=false;
  metrics(animate);chart();distribution(quiet);
}
const dateButton=$('dateButton'),dates=$('dates'),cal=$('calendar');
let draftDays=[],draftFull=false,edited=false,manualTime=false;
const pair=(start,end)=>{
  const sameDay=localISO(start)===localISO(end);
  const a=md(start)+' '+clock.format(start),b=(sameDay?'':md(end)+' ')+clock.format(end);
  return a+' – '+b;
};
function periodHead(){
  const {a,b}=period;
  const active=offset===0?preset:preset==='today'&&offset===-1?'yesterday':preset==='yesterday'&&offset===1?'today':'';
  const rolling=preset==='1h'||preset==='24h';
  const precise=(preset==='custom' && (custom[0]!==floorDay(custom[0]) || custom[1]!==nextDay(custom[1])-1)) || rolling;
  const current=localISO(doc.asOf)===localISO(Date.now());
  const relative=active && active!=='custom' && (current || !['today','yesterday','week','month'].includes(active));
  let title=relative?presets[active]:'';
  let detail=precise?pair(a,b):label(a,b);
  if(rolling && !offset){
    detail=preset==='24h'?t('From ','')+md(a)+' '+clock.format(a)+t('',' 起'):clock.format(a)+' – '+clock.format(b);
  }
  if(localISO(a).slice(0,4)!==localISO(doc.asOf).slice(0,4)){
    detail=localISO(a).slice(0,4)+'/'+detail;
  }
  $('periodName').textContent=title || detail;
  $('periodText').textContent=title?detail:'';
  $('periodText').hidden=!title;
  dateButton.disabled=false;
  dateButton.setAttribute('aria-label',t('Choose period, ','选择时段，')+title+' '+pair(a,b));
  $('prevPeriod').disabled=preset==='history' || span(offset-1).end<floorDay(doc.base);
  $('nextPeriod').disabled=preset==='history' || span(offset+1).start>=doc.asOf;
  all('[data-range]').forEach(button=>{
    const k=button.dataset.range;
    button.disabled=k==='yesterday' && floorDay(doc.base)>=floorDay(doc.asOf);
    button.textContent=current?presets[k]:(t({today:'Latest day',yesterday:'Day before',week:'Latest week',month:'Latest month'},{today:'当日',yesterday:'前一天',week:'当周',month:'当月'})[k]||presets[k]);
    pressed(button,active===k);
  });
}
function changePeriod(k,step=0){
  if(!doc)return;
  preset=k;offset=step;picked=null;expanded=false;
  render();saveChoice();
}
$('prevPeriod').onclick=()=>changePeriod(preset,offset-1);
$('nextPeriod').onclick=()=>changePeriod(preset,offset+1);
function closeDates(){
  if(dates.hidePopover)dates.hidePopover();else{dates.classList.remove('legacy-open');dateButton.setAttribute('aria-expanded','false')}
  dateButton.focus({preventScroll:true});
}
function positionPanel(){
  const rect=dateButton.getBoundingClientRect();
  const top=Math.max(8,Math.min(rect.bottom+10,window.innerHeight-dates.offsetHeight-10));
  dates.style.top=top+'px';
  dates.style.left=Math.max(8,Math.min(rect.left+rect.width/2-dates.offsetWidth/2,window.innerWidth-dates.offsetWidth-8))+'px';
}
function updateDays(start,end){
  draftDays=[start,end];
  $('fromDay').textContent=md(midnight(start));
  $('toDay').textContent=md(midnight(end));
  $('fromDay').title=start;$('toDay').title=end;
  showMessage('invalid','');
}
function fullDays(){
  manualTime=false;
  draftFull=true;
  $('fromTime').value='00:00';
  $('toTime').value=draftDays[1]===localISO(doc.asOf)?clock.format(doc.asOf):'23:59';
  showMessage('invalid','');
}
function openDates(){
  const {a,b}=period;
  edited=false;manualTime=false;
  updateDays(localISO(a),localISO(b));
  cal.min=localISO(doc.base);cal.max=localISO(doc.asOf);cal.today=localISO(doc.asOf);
  cal.tentative='';cal.value=draftDays.join('/');cal.focusedDate=draftDays[1];
  $('fromTime').value=clock.format(a);$('toTime').value=clock.format(b);
  draftFull=preset!=='1h' && preset!=='24h' && (preset!=='custom'||(a===floorDay(a) && custom[1]===nextDay(custom[1])-1));
  requestAnimationFrame(positionPanel);
}
cal.addEventListener('rangestart',e=>{
  const iso=e.detail.toISOString().slice(0,10);
  updateDays(iso,iso);
  edited=true;if(!manualTime)fullDays();
});
cal.addEventListener('change',e=>{
  if(e.target!==cal)return;
  updateDays(...cal.value.split('/'));
  edited=true;if(!manualTime)fullDays();
});
for(const id of ['fromTime','toTime']){
  $(id).oninput=()=>{draftFull=false;manualTime=true;edited=true;showMessage('invalid','')};
}
$('fullDays').onclick=()=>{edited=true;fullDays()};
dates.addEventListener('beforetoggle',e=>{
  dateButton.setAttribute('aria-expanded',String(e.newState==='open'));
  if(e.newState==='open')openDates();
});
new ResizeObserver(()=>{if(dates.classList.contains('legacy-open') || (dates.showPopover && dates.matches(':popover-open')))positionPanel()}).observe(dates);
window.addEventListener('resize',()=>{if(dates.classList.contains('legacy-open') || (dates.showPopover && dates.matches(':popover-open')))positionPanel()});
if(!dates.showPopover){
  dateButton.onclick=()=>{
    if(dates.classList.contains('legacy-open'))return closeDates();
    dates.classList.add('legacy-open');dateButton.setAttribute('aria-expanded','true');openDates();
  };
  document.addEventListener('keydown',e=>{if(e.key==='Escape' && dates.classList.contains('legacy-open'))closeDates()});
  document.addEventListener('pointerdown',e=>{if(dates.classList.contains('legacy-open')&&!dates.contains(e.target)&&!dateButton.contains(e.target))closeDates()});
}
$('dateForm').onsubmit=e=>{
  e.preventDefault();
  if(!edited){closeDates();return}
  const start=$('fromTime'),end=$('toTime');
  if(!start.validity.valid||!end.validity.valid){
    showMessage('invalid',t('Enter both start and end times.','请填写完整的开始时间和结束时间。'));return;
  }
  const a=wallTime(draftDays[0],start.value);
  const b=(draftFull?nextDay(midnight(draftDays[1])):wallTime(draftDays[1],end.value)+60000)-1;
  if(!Number.isFinite(a)||!Number.isFinite(b)){showMessage('invalid',t('Choose a time that exists in your local time zone.','所选时间在本机时区不存在，请重新选择。'));return;}
  if(b<a){showMessage('invalid',t('End time must be on or after start time.','结束时间不能早于开始时间。'));return;}
  if(a>doc.asOf || (!draftFull && b>=doc.asOf+60000)){
    showMessage('invalid',t('Usage is available through ','本机用量只更新到 ')+md(doc.asOf)+' '+clock.format(doc.asOf)+t('.','。'));return;
  }
  custom=[a,b];closeDates();changePeriod('custom');
};
$('cancelDate').onclick=closeDates;
all('[data-range]').forEach(b=>b.onclick=()=>{closeDates();changePeriod(b.dataset.range)});
$('priceButton').onclick=()=>$('prices').showModal();
$('closePrice').onclick=()=>$('prices').close();
all('[data-group]').forEach(b=>b.onclick=()=>{
  if(group===b.dataset.group)return;
  group=b.dataset.group;expanded=false;distribution();saveChoice();
});
$('more').onclick=()=>{
  const anchor=$('more').getBoundingClientRect().top;
  expanded=!expanded;distribution();
  if(!expanded){
    const shift=$('more').getBoundingClientRect().top-anchor;
    if(shift<0) window.scrollBy(0,shift);
  }
};
$('selection').onclick=()=>{
  const idx=items.findIndex(x=>x.start===picked);selectBucket(null);
  $('columns').children[idx]?.focus({preventScroll:true});hideTip();
};
let lastPrices,checking=false;
async function checkPrices(){
  if(checking)return;
  checking=true;
  try{
    const result=await fetch('/pricing',{method:'POST',headers:{'X-CodexUsage':'local'},cache:'no-store'});
    if(!result.ok)throw new Error();
    const pricing=await result.json();
    if(!pricing?.models || pricing.currency!=='USD')throw new Error();
    if(doc && (pricing.checked||0)>(doc.pricing.checked||0)){
      accept({...doc,pricing},true,true);
    }else if(doc){
      doc.pricing=pricing;
      pricingDetails();
    }
    lastPrices=pricing;
  }catch{
    if(doc){doc.pricing.offline=true;pricingDetails()}
  }finally{checking=false}
}
function accept(payload,animate=false,quiet=false){
  if(!payload?.records?.length || !payload.pricing?.models || !Number.isFinite(payload.asOf))throw new Error();
  const old=doc,oldRates=modelRates,oldBase=baseDate;
  try{
    doc=payload;
    baseDate=Date.parse(doc.pricing.asOf+'T00:00:00Z');
    modelRates=doc.models.map(m=>ratesFor(m,doc.pricing.models));
    render(animate,quiet);
  }catch(err){
    doc=old;modelRates=oldRates;baseDate=oldBase;
    if(doc)render();
    throw err;
  }
}
function intro(title,body,retry){
  $('introTitle').textContent=title;
  $('introBody').textContent=body;
  $('tryAgain').hidden=!retry;
  $('intro').hidden=false;
}
const pollInterval=2000;
let pollTimer,usageRevision=0,manualQueued=false;
function schedulePoll(){
  clearTimeout(pollTimer);
  if(!document.hidden)pollTimer=setTimeout(()=>refresh(true),pollInterval);
}
function advanceTime(now){
  if(!doc)return;
  const last=doc.asOf;
  doc.asOf=now;
  if(preset==='1h' || preset==='24h' || Math.floor(last/60000)!==Math.floor(now/60000)){
    render(true,true);
  }else{
    stamp();
  }
}
function updateWarnings({inaccessible,skipped}){
  const warnings=[];
  if(inaccessible)warnings.push(t('Could not read '+inaccessible+(inaccessible===1?' file or folder':' files or folders'),inaccessible+' 个文件或目录无法读取'));
  if(skipped)warnings.push(t('Skipped '+skipped+(skipped===1?' record':' records'),skipped+' 条用量记录无法统计'));
  const notice=warnings.length?warnings.join(t('. ','，'))+t('. Usage may be incomplete.','，统计结果可能不完整。'):'';
  if($('notice').textContent!==notice)showMessage('notice',notice);
}
async function refresh(auto=false){
  if(working){if(!auto)manualQueued=true;return}
  clearTimeout(pollTimer);
  if(auto && document.hidden)return;
  working=true;
  const btn=$('refresh');
  if(!auto){
    btn.disabled=true;btn.dataset.busy='true';btn.setAttribute('aria-busy','true');
    $('feedback').textContent=t('Reading local usage.','正在读取本机用量。');showMessage('notice','');
    if(!doc)intro(t('Reading local usage','正在读取本机用量'),t('The first scan of your Codex logs may take a moment.','首次打开需要整理本机的 Codex 日志。'),false);
  }
  try{
    const headers={'X-CodexUsage':'local'};
    if(auto && usageRevision)headers['X-Usage-Revision']=String(usageRevision);
    const response=await fetch('/refresh',{method:'POST',headers,cache:'no-store'});
    const latest=await response.json();
    if(!response.ok)throw Object.assign(new Error(),{reason:latest.error});
    if(latest.prefix){
      if(!doc || latest.prefix>doc.records.length || latest.base!==doc.base)throw new Error();
      latest.records=doc.records.slice(0,latest.prefix).concat(latest.records);
    }
    if(latest.unchanged){
      advanceTime(latest.asOf);
    }else if(!latest.records.length){
      doc=null;$('dashboard').hidden=true;
      for(const id of ['prevPeriod','nextPeriod','dateButton'])$(id).disabled=true;
      intro(latest.files?t('No usage yet','还没有可统计的用量'):t('No local Codex logs found','没有找到本机 Codex 日志'),
        latest.files?t('These logs have no token counts yet. Complete a Codex task, then refresh.','当前日志没有可用的 Token 记录。完成一次 Codex 任务后再刷新。'):t('Run a Codex task on this computer, then refresh. For a custom log directory, set CODEX_HOME.','请在这台电脑上使用一次 Codex，然后刷新。自定义日志目录可通过 CODEX_HOME 指定。'),true);
    }else{
      if(lastPrices && (lastPrices.checked||0)>=(latest.pricing.checked||0))latest.pricing=lastPrices;
      accept(latest,!!doc,auto);
      $('intro').hidden=true;
      if(!auto)$('feedback').textContent=t('Updated usage, ','用量已更新，合计 ')+tokenCount(total.tokens)+t('.','。');
    }
    usageRevision=latest.revision||0;
    updateWarnings(latest);
  }catch(err){
    usageRevision=0;
    const message=err.reason==='no_directory'?t('Cannot locate the Codex log directory.','无法定位本机 Codex 日志。'):
      err.reason?t('Check access to the Codex logs and compressed files.','无法读取 Codex 日志，请检查目录权限和压缩文件。'):
      t('Could not calculate usage. Please try again.','无法完成用量统计，请稍后重试。');
    if(!doc)intro(t('Could not read usage','读取失败'),message,true);
    else if($('notice').hidden || !auto)showMessage('notice',message+t(' Showing the last available totals.','仍显示上次读取的用量。'));
  }finally{
    working=false;
    if(!auto){
      btn.disabled=false;delete btn.dataset.busy;btn.removeAttribute('aria-busy');
      checkPrices();
    }
    if(!doc)$('stamp').textContent='';
    if(manualQueued){manualQueued=false;refresh()}
    else schedulePoll();
  }
}
$('refresh').onclick=()=>refresh();
$('tryAgain').onclick=()=>refresh();
window.addEventListener('online',checkPrices);
document.addEventListener('visibilitychange',()=>{
  if(document.hidden)clearTimeout(pollTimer);
  else{refresh(true);checkPrices()}
});
setInterval(checkPrices,15*60*1000);

async function language(next){
  const button=$('language');
  button.disabled=true;
  try{
    const headers={'X-CodexUsage':'local'};
    if(next)headers['X-Language']=next;
    const response=await fetch('/language',{method:'POST',headers,cache:'no-store'});
    if(!response.ok)throw new Error();
    const result=await response.json();
    if(!['en','zh'].includes(result.language))throw new Error();
    localize(result.language==='zh');
    if(doc){render();updateWarnings(doc)}
    if(result.unsaved)showMessage('notice',t('Language changed for this session only.','语言选择仅在本次打开期间有效。'));
  }catch{
    if(next)showMessage('notice',t('Could not switch languages. Try again.','切换语言失败，请重试。'));
  }finally{
    button.disabled=false;
    if(!doc)refresh();
  }
}
$('language').onclick=()=>language(zh?'en':'zh');
language();
