/* textos en inglés: la clave es el texto en español; en las plantillas, con {0}, {1}… donde van los valores */
const EN=/*EN*/{};
let RAW=false;/* true mientras se arma un CSV: el archivo sale igual en los dos idiomas */
function _t(s){return LANG==="en"&&!RAW&&Object.hasOwn(EN,s)?EN[s]:s.replace(/@\w+$/,"")}
function _l(q,...v){let key=q[0];for(let i=1;i<q.length;i++)key+="{"+(i-1)+"}"+q[i];
 if(LANG==="en"&&!RAW&&Object.hasOwn(EN,key))return EN[key].replace(/\{(\d+)\}/g,(m,i)=>i<v.length?`${v[i]}`:m);
 let s=q[0];for(let i=1;i<q.length;i++)s+=`${v[i-1]}`+q[i];return s}
/* la parte fija de la pagina */
(()=>{document.documentElement.lang=LANG;
 if(LANG==="en"){const one=s=>{const k=s.replace(/\s+/g," ").trim();return k&&Object.hasOwn(EN,k)?s.match(/^\s*/)[0]+EN[k]+s.match(/\s*$/)[0]:s};
  const w=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT);
  for(let n;n=w.nextNode();)if(!/^(SCRIPT|STYLE)$/.test(n.parentNode.nodeName))n.nodeValue=one(n.nodeValue);
  for(const e of document.querySelectorAll("[title],[placeholder],[aria-label],[alt],[label]"))for(const a of["title","placeholder","aria-label","alt","label"])if(e.hasAttribute(a))e.setAttribute(a,one(e.getAttribute(a)));
  for(const a of document.querySelectorAll('a[href="FAQ.html"]'))a.href="FAQ_en.html"}
 /* cambiar de idioma recarga la pagina; se guarda recien al salir, por si se cancela por cambios sin guardar */
 const sel=document.getElementById("lang");let next="";sel.value=LANG;
 addEventListener("pagehide",()=>{if(next)try{localStorage.setItem("lang",next)}catch(e){}});
 sel.onchange=()=>{next=sel.value;setTimeout(()=>{next="";sel.value=LANG},3000);location.reload()}})();
