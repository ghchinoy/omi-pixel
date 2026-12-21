// Vendored @ghchinoy/lustrous-lit@0.3.1 (lit@3.3.3) bundled with esbuild@0.28.2 via service/web/vendor-lustrous.sh
var Ho={background:"#f8fafc","on-background":"#0f172a",surface:"#ffffff","surface-bright":"#ffffff","surface-dim":"#f1f5f9","surface-background":"#f8fafc","surface-container-low":"#f4f7fb","surface-container":"#f1f5f9","surface-container-high":"#e2e8f0","surface-container-highest":"#d5dee9","surface-accent":"#dbeafe","on-surface":"#0f172a","on-surface-control":"#0f172a","on-surface-variant":"#475569","on-surface-low":"rgba(15, 23, 42, 0.08)",outline:"#64748b","outline-variant":"#cbd5e1",primary:"#1d4ed8","on-primary":"#ffffff","primary-container":"#dbeafe","on-primary-container":"#1e3a8a",accent:"#1d4ed8","on-accent":"#ffffff","accent-container":"#e0e7ff","on-accent-container":"#1e1b4b","user-bubble":"#dbeafe","accent-fixed":"#2563eb",tertiary:"#0f766e","on-tertiary":"#ffffff","tertiary-container":"#ccfbf1","on-tertiary-container":"#134e4a",positive:"#047857","on-positive":"#ffffff","positive-container":"#d1fae5","on-positive-container":"#065f46",warning:"#b45309","on-warning":"#ffffff","warning-container":"#fef3c7","on-warning-container":"#92400e",error:"#b91c1c","on-error":"#ffffff","error-container":"#fee2e2","on-error-container":"#991b1b",white:"#ffffff",black:"#000000","state-hover":"color-mix(in srgb, currentColor 8%, transparent)","state-pressed":"color-mix(in srgb, currentColor 13%, transparent)","state-focus":"color-mix(in srgb, currentColor 10%, transparent)","state-disabled":"rgba(15, 23, 42, 0.10)","state-disabled-label":"rgba(15, 23, 42, 0.38)",scrim:"rgba(15, 23, 42, 0.32)","scrim-immersive":"rgba(10, 14, 23, 0.92)",elevation1:"rgba(15, 23, 42, 0.07)",elevation2:"rgba(15, 23, 42, 0.14)","category-cobalt":"#dbeafe","on-category-cobalt":"#1e40af","category-emerald":"#d1fae5","on-category-emerald":"#065f46","category-amber":"#fef3c7","on-category-amber":"#92400e","category-rose":"#ffe4e6","on-category-rose":"#9f1239","category-violet":"#ede9fe","on-category-violet":"#5b21b6","category-teal":"#ccfbf1","on-category-teal":"#115e59","code-background":"#0f172a","code-primary-text":"#f8fafc","code-comment":"rgba(248, 250, 252, 0.62)","code-outline":"rgba(248, 250, 252, 0.14)","code-grey-text":"#94a3b8","code-blue-text":"#60a5fa","code-pink-text":"#f472b6","code-yellow-text":"#fbbf24","code-green-text":"#34d399","code-red-text":"#f87171","code-purple-text":"#a78bfa","code-teal-text":"#2dd4bf",data1:"#1d4ed8","data1-hover":"#3b82f6","data1-focus":"#3b82f6","data1-pressed":"#1e40af",data2:"#0f766e","data2-hover":"#14b8a6","data2-focus":"#14b8a6","data2-pressed":"#115e59",data3:"#6d28d9","data3-hover":"#8b5cf6","data3-focus":"#8b5cf6","data3-pressed":"#5b21b6",data4:"#b45309","data4-hover":"#f59e0b","data4-focus":"#f59e0b","data4-pressed":"#92400e",data5:"#be123c","data5-hover":"#f43f5e","data5-focus":"#f43f5e","data5-pressed":"#9f1239"},ys={background:"#0b0f17","on-background":"#e2e8f0",surface:"#111827","surface-bright":"#1f2937","surface-dim":"#0d131f","surface-background":"#0b0f17","surface-container-low":"#151d2e","surface-container":"#1a2336","surface-container-high":"#232f46","surface-container-highest":"#2e3c56","surface-accent":"#172554","on-surface":"#f1f5f9","on-surface-control":"#f1f5f9","on-surface-variant":"#9aa9be","on-surface-low":"rgba(241, 245, 249, 0.10)",outline:"#8496ae","outline-variant":"#334155",primary:"#93c5fd","on-primary":"#0c2461","primary-container":"#1e3a8a","on-primary-container":"#dbeafe",accent:"#60a5fa","on-accent":"#081226","accent-container":"#1e2b58","on-accent-container":"#e0e7ff","user-bubble":"#1e3a8a","accent-fixed":"#3b82f6",tertiary:"#5eead4","on-tertiary":"#042f2e","tertiary-container":"#115e59","on-tertiary-container":"#ccfbf1",positive:"#34d399","on-positive":"#022c22","positive-container":"#064e3b","on-positive-container":"#d1fae5",warning:"#fbbf24","on-warning":"#451a03","warning-container":"#78350f","on-warning-container":"#fef3c7",error:"#f87171","on-error":"#450a0a","error-container":"#7f1d1d","on-error-container":"#fee2e2","state-disabled":"rgba(241, 245, 249, 0.12)","state-disabled-label":"rgba(241, 245, 249, 0.38)",scrim:"rgba(0, 0, 0, 0.56)","scrim-immersive":"rgba(8, 12, 20, 0.92)",elevation1:"rgba(0, 0, 0, 0.36)",elevation2:"rgba(0, 0, 0, 0.52)","category-cobalt":"#172554","on-category-cobalt":"#bfdbfe","category-emerald":"#064e3b","on-category-emerald":"#a7f3d0","category-amber":"#451a03","on-category-amber":"#fde68a","category-rose":"#4c0519","on-category-rose":"#fecdd3","category-violet":"#2e1065","on-category-violet":"#ddd6fe","category-teal":"#134e4a","on-category-teal":"#99f6e4","code-background":"#0d131f","code-primary-text":"#f1f5f9","code-comment":"rgba(241, 245, 249, 0.62)","code-outline":"rgba(241, 245, 249, 0.14)","code-grey-text":"#94a3b8","code-blue-text":"#93c5fd","code-pink-text":"#f9a8d4","code-yellow-text":"#fde047","code-green-text":"#6ee7b7","code-red-text":"#fca5a5","code-purple-text":"#c4b5fd","code-teal-text":"#5eead4",data1:"#60a5fa","data1-hover":"#93c5fd","data1-focus":"#93c5fd","data1-pressed":"#3b82f6",data2:"#2dd4bf","data2-hover":"#5eead4","data2-focus":"#5eead4","data2-pressed":"#14b8a6",data3:"#a78bfa","data3-hover":"#c4b5fd","data3-focus":"#c4b5fd","data3-pressed":"#8b5cf6",data4:"#fbbf24","data4-hover":"#fde68a","data4-focus":"#fde68a","data4-pressed":"#f59e0b",data5:"#fb7185","data5-hover":"#fda4af","data5-focus":"#fda4af","data5-pressed":"#f43f5e"},vi={"backdrop-filter":"blur(36px) saturate(180%)",background:"rgba(248, 250, 252, 0.78)","background-hover":"rgba(226, 232, 240, 0.86)","border-color":"rgba(15, 23, 42, 0.14)",highlight:"rgba(255, 255, 255, 0.6)"},No={"backdrop-filter":"blur(26px) saturate(180%)",background:"rgba(17, 24, 39, 0.76)","background-hover":"rgba(31, 41, 55, 0.86)","border-color":"rgba(241, 245, 249, 0.16)",highlight:"rgba(241, 245, 249, 0.18)"},ji={"on-surface":"#0f172a","on-surface-control":"#0f172a","on-surface-low":"rgba(15, 23, 42, 0.14)","on-surface-variant":"#0f172a","state-disabled":"transparent","state-focus":"rgba(15, 23, 42, 0.08)","state-hover":"rgba(15, 23, 42, 0.08)","state-pressed":"rgba(15, 23, 42, 0.14)",surface:vi.background,"surface-bright":vi.background,"surface-container":"rgba(15, 23, 42, 0.08)","surface-container-high":"rgba(15, 23, 42, 0.14)","surface-container-highest":"rgba(15, 23, 42, 0.14)","surface-container-low":"transparent","surface-dim":"rgba(15, 23, 42, 0.14)"},Fo={elevation1:"0 1px 2px 0 rgba(15, 23, 42, 0.08), 0 4px 16px -2px rgba(15, 23, 42, 0.14)",elevation2:`0 1.375rem 3.125rem rgba(15, 23, 42, 0.16), inset 0 0.0625rem 0.03125rem ${vi.highlight}`},qs={xs:"4px",s:"8px",m:"12px",l:"16px",xl:"20px","2xl":"24px","3xl":"32px","4xl":"48px"},Kt={none:"0px",xs:"4px",s:"6px",m:"10px",l:"14px",xl:"20px","2xl":"28px",full:"9999px"},Ui={base:"0",modal:"30000",dropdown:"40000",tooltip:"50000",snackbar:"60000"},jr={width:"2.5px",offset:"2px","inset-offset":"-2.5px"},Ur={display:'"Google Sans Flex", "Google Sans Display", "Google Sans", -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif',body:'"Google Sans Flex", "Google Sans Text", "Google Sans", -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif',sans:'"Google Sans Flex", "Google Sans Text", "Google Sans", -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif',code:'"Google Sans Code", "Google Sans Mono", "Roboto Mono", ui-monospace, SFMono-Regular, Menlo, monospace'},O={mobile:"(max-width: 768px)",aboveMobile:"(width > 768px)",desktop:"(min-width: 769px)",shellMobile:"(max-width: 959.98px)",shellDesktop:"(min-width: 960px)",reducedMotion:"(prefers-reduced-motion: reduce)",forcedColors:"(forced-colors: active)",darkMode:"(prefers-color-scheme: dark)"},qe={"display-large":{family:"display",size:"44px",lineHeight:"52px",weight:500,axes:"'wdth' 100, 'wght' 500, 'ROND' 25",letterSpacing:"-0.02em"},"display-medium":{family:"display",size:"36px",lineHeight:"44px",weight:500,axes:"'wdth' 100, 'wght' 500, 'ROND' 25",letterSpacing:"-0.015em"},"display-small":{family:"display",size:"30px",lineHeight:"38px",weight:520,axes:"'wdth' 100, 'wght' 520, 'ROND' 20",letterSpacing:"-0.01em"},"headline-large":{family:"display",size:"26px",lineHeight:"34px",weight:560,axes:"'wdth' 100, 'wght' 560, 'ROND' 10",letterSpacing:"-0.01em"},"headline-medium":{family:"display",size:"22px",lineHeight:"28px",weight:560,axes:"'wdth' 100, 'wght' 560, 'ROND' 10",letterSpacing:"-0.005em"},"headline-small":{family:"display",size:"18px",lineHeight:"24px",weight:600,axes:"'wdth' 98, 'wght' 600, 'ROND' 10"},"body-large":{family:"body",size:"17px",lineHeight:"26px",weight:400,axes:"'wdth' 98, 'wght' 400, 'ROND' 0"},"body-large-emphasized":{family:"body",size:"17px",lineHeight:"26px",weight:560,axes:"'wdth' 98, 'wght' 560, 'ROND' 0"},"body-medium":{family:"body",size:"15px",lineHeight:"22px",weight:400,axes:"'wdth' 98, 'wght' 400, 'ROND' 0"},"body-medium-emphasized":{family:"body",size:"15px",lineHeight:"22px",weight:560,axes:"'wdth' 98, 'wght' 560, 'ROND' 0"},"body-small":{family:"body",size:"13px",lineHeight:"18px",weight:400,axes:"'wdth' 98, 'wght' 400, 'ROND' 0"},"body-small-emphasized":{family:"body",size:"13px",lineHeight:"18px",weight:580,axes:"'wdth' 98, 'wght' 580, 'ROND' 0"},lead:{family:"display",size:"20px",lineHeight:"28px",weight:430,axes:"'wdth' 99, 'wght' 430, 'ROND' 10"},blockquote:{family:"body",size:"20px",lineHeight:"30px",italic:!0},callout:{family:"body",size:"16px",lineHeight:"24px",weight:500,axes:"'wdth' 98, 'wght' 500, 'ROND' 0"},caption:{family:"body",size:"12px",lineHeight:"16px",weight:450,axes:"'wdth' 98, 'wght' 450, 'ROND' 0"},code:{family:"code",size:"14px",lineHeight:"20px",weight:400},overline:{family:"body",size:"11px",lineHeight:"16px",weight:650,axes:"'wdth' 100, 'wght' 650, 'ROND' 0",letterSpacing:"0.06em",textTransform:"uppercase"}},Vr={"display-large-size":"44px","display-large-line-height":"52px","display-medium-size":"36px","display-medium-line-height":"44px","display-small-size":"30px","display-small-line-height":"38px","headline-large-size":"26px","headline-large-line-height":"34px","headline-medium-size":"22px","headline-medium-line-height":"28px","headline-small-size":"18px","headline-small-line-height":"24px","body-large-size":"17px","body-large-line-height":"26px","body-medium-size":"15px","body-medium-line-height":"22px","body-small-size":"13px","body-small-line-height":"18px","lead-size":"20px","lead-line-height":"28px","callout-size":"16px","callout-line-height":"24px","caption-size":"12px","caption-line-height":"16px","overline-size":"11px","overline-line-height":"16px"},qr={"display-large-size":"36px","display-large-line-height":"44px","display-medium-size":"30px","display-medium-line-height":"38px","display-small-size":"26px","display-small-line-height":"34px","headline-large-size":"22px","headline-large-line-height":"28px","headline-medium-size":"18px","headline-medium-line-height":"24px"},Vi={"display-large":"display-medium","display-medium":"display-small","display-small":"headline-large","headline-large":"headline-medium","headline-medium":"headline-small"},Kr={m:"44px",s:"36px",xs:"28px"},Wr={m:"44px",s:"36px",xs:"28px"},Gr={xs:"16px",s:"20px",m:"24px",l:"32px",xl:"40px"},Ks={labelSize:"13px",labelLineHeight:"17px",paddingInline:"8px",contentGap:"8px",badgePaddingInline:"8px"},Ws={xs:16,s:20,m:24,l:32,xl:40},Yr={xs:1.85,s:1.75,m:1.65,l:1.35,xl:1.3},ht={instant:"0ms",short50:"50ms",short100:"100ms",short150:"150ms",short200:"200ms",medium250:"250ms",medium300:"300ms",medium350:"350ms",medium400:"400ms",long450:"450ms",long500:"500ms",long600:"600ms",extralong750:"750ms",extralong1000:"1000ms"},pt={standard:"cubic-bezier(0.2, 0, 0, 1)","standard-decelerate":"cubic-bezier(0, 0, 0, 1)","standard-accelerate":"cubic-bezier(0.3, 0, 1, 1)","standard-neutral":"cubic-bezier(0.62, 0, 0.33, 1)",linear:"cubic-bezier(0, 0, 1, 1)",emphasized:"cubic-bezier(0.35, 0, 0, 1)","emphasized-decelerate":"cubic-bezier(0.05, 0.7, 0.1, 1)","emphasized-accelerate":"cubic-bezier(0.3, 0, 0.8, 0.15)","spring-standard":"cubic-bezier(0.27, 1.06, 0.18, 1)"},Zr={"fade-through":`${ht.short50} ${pt.linear}`,"fast-fade":`${ht.short100} ${pt.linear}`,fade:`${ht.short150} ${pt.linear}`,"scale-in":`${ht.short150} ${pt.standard}`,"scale-out":`${ht.short100} ${pt["standard-neutral"]}`,lateral:`${ht.medium350} ${pt.standard}`,"shared-axis-x":`${ht.medium350} ${pt.standard}`,"shared-axis-y":`${ht.medium350} ${pt.standard}`,"fast-shared-axis-y":`${ht.short200} ${pt.standard}`,"bottom-enter":`${ht.long450} ${pt.emphasized}`,"bottom-exit":`${ht.medium250} ${pt["standard-neutral"]}`,"container-transform-enter":`${ht.long450} ${pt.emphasized}`,"container-transform-exit":`${ht.long450} ${pt.emphasized}`,"fast-spatial":`${ht.medium350} ${pt["spring-standard"]}`,"default-spatial":`${ht.long500} ${pt["spring-standard"]}`,"slow-spatial":`${ht.extralong750} ${pt["spring-standard"]}`};var qi=globalThis,Ki=qi.ShadowRoot&&(qi.ShadyCSS===void 0||qi.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,jo=Symbol(),Xr=new WeakMap,yi=class{constructor(t,e,i){if(this._$cssResult$=!0,i!==jo)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=t,this.t=e}get styleSheet(){let t=this.o,e=this.t;if(Ki&&t===void 0){let i=e!==void 0&&e.length===1;i&&(t=Xr.get(e)),t===void 0&&((this.o=t=new CSSStyleSheet).replaceSync(this.cssText),i&&Xr.set(e,t))}return t}toString(){return this.cssText}},R=s=>new yi(typeof s=="string"?s:s+"",void 0,jo),f=(s,...t)=>{let e=s.length===1?s[0]:t.reduce((i,r,o)=>i+(n=>{if(n._$cssResult$===!0)return n.cssText;if(typeof n=="number")return n;throw Error("Value passed to 'css' function must be a 'css' function result: "+n+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(r)+s[o+1],s[0]);return new yi(e,s,jo)},Jr=(s,t)=>{if(Ki)s.adoptedStyleSheets=t.map(e=>e instanceof CSSStyleSheet?e:e.styleSheet);else for(let e of t){let i=document.createElement("style"),r=qi.litNonce;r!==void 0&&i.setAttribute("nonce",r),i.textContent=e.cssText,s.appendChild(i)}},Uo=Ki?s=>s:s=>s instanceof CSSStyleSheet?(t=>{let e="";for(let i of t.cssRules)e+=i.cssText;return R(e)})(s):s;var{is:Qa,defineProperty:tl,getOwnPropertyDescriptor:el,getOwnPropertyNames:sl,getOwnPropertySymbols:il,getPrototypeOf:ol}=Object,Wi=globalThis,Qr=Wi.trustedTypes,rl=Qr?Qr.emptyScript:"",nl=Wi.reactiveElementPolyfillSupport,xi=(s,t)=>s,wi={toAttribute(s,t){switch(t){case Boolean:s=s?rl:null;break;case Object:case Array:s=s==null?s:JSON.stringify(s)}return s},fromAttribute(s,t){let e=s;switch(t){case Boolean:e=s!==null;break;case Number:e=s===null?null:Number(s);break;case Object:case Array:try{e=JSON.parse(s)}catch{e=null}}return e}},Gi=(s,t)=>!Qa(s,t),tn={attribute:!0,type:String,converter:wi,reflect:!1,useDefault:!1,hasChanged:Gi};Symbol.metadata??=Symbol("metadata"),Wi.litPropertyMetadata??=new WeakMap;var Ce=class extends HTMLElement{static addInitializer(t){this._$Ei(),(this.l??=[]).push(t)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(t,e=tn){if(e.state&&(e.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(t)&&((e=Object.create(e)).wrapped=!0),this.elementProperties.set(t,e),!e.noAccessor){let i=Symbol(),r=this.getPropertyDescriptor(t,i,e);r!==void 0&&tl(this.prototype,t,r)}}static getPropertyDescriptor(t,e,i){let{get:r,set:o}=el(this.prototype,t)??{get(){return this[e]},set(n){this[e]=n}};return{get:r,set(n){let l=r?.call(this);o?.call(this,n),this.requestUpdate(t,l,i)},configurable:!0,enumerable:!0}}static getPropertyOptions(t){return this.elementProperties.get(t)??tn}static _$Ei(){if(this.hasOwnProperty(xi("elementProperties")))return;let t=ol(this);t.finalize(),t.l!==void 0&&(this.l=[...t.l]),this.elementProperties=new Map(t.elementProperties)}static finalize(){if(this.hasOwnProperty(xi("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(xi("properties"))){let e=this.properties,i=[...sl(e),...il(e)];for(let r of i)this.createProperty(r,e[r])}let t=this[Symbol.metadata];if(t!==null){let e=litPropertyMetadata.get(t);if(e!==void 0)for(let[i,r]of e)this.elementProperties.set(i,r)}this._$Eh=new Map;for(let[e,i]of this.elementProperties){let r=this._$Eu(e,i);r!==void 0&&this._$Eh.set(r,e)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(t){let e=[];if(Array.isArray(t)){let i=new Set(t.flat(1/0).reverse());for(let r of i)e.unshift(Uo(r))}else t!==void 0&&e.push(Uo(t));return e}static _$Eu(t,e){let i=e.attribute;return i===!1?void 0:typeof i=="string"?i:typeof t=="string"?t.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(t=>this.enableUpdating=t),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(t=>t(this))}addController(t){(this._$EO??=new Set).add(t),this.renderRoot!==void 0&&this.isConnected&&t.hostConnected?.()}removeController(t){this._$EO?.delete(t)}_$E_(){let t=new Map,e=this.constructor.elementProperties;for(let i of e.keys())this.hasOwnProperty(i)&&(t.set(i,this[i]),delete this[i]);t.size>0&&(this._$Ep=t)}createRenderRoot(){let t=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Jr(t,this.constructor.elementStyles),t}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(t=>t.hostConnected?.())}enableUpdating(t){}disconnectedCallback(){this._$EO?.forEach(t=>t.hostDisconnected?.())}attributeChangedCallback(t,e,i){this._$AK(t,i)}_$ET(t,e){let i=this.constructor.elementProperties.get(t),r=this.constructor._$Eu(t,i);if(r!==void 0&&i.reflect===!0){let o=(i.converter?.toAttribute!==void 0?i.converter:wi).toAttribute(e,i.type);this._$Em=t,o==null?this.removeAttribute(r):this.setAttribute(r,o),this._$Em=null}}_$AK(t,e){let i=this.constructor,r=i._$Eh.get(t);if(r!==void 0&&this._$Em!==r){let o=i.getPropertyOptions(r),n=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:wi;this._$Em=r;let l=n.fromAttribute(e,o.type);this[r]=l??this._$Ej?.get(r)??l,this._$Em=null}}requestUpdate(t,e,i,r=!1,o){if(t!==void 0){let n=this.constructor;if(r===!1&&(o=this[t]),i??=n.getPropertyOptions(t),!((i.hasChanged??Gi)(o,e)||i.useDefault&&i.reflect&&o===this._$Ej?.get(t)&&!this.hasAttribute(n._$Eu(t,i))))return;this.C(t,e,i)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(t,e,{useDefault:i,reflect:r,wrapped:o},n){i&&!(this._$Ej??=new Map).has(t)&&(this._$Ej.set(t,n??e??this[t]),o!==!0||n!==void 0)||(this._$AL.has(t)||(this.hasUpdated||i||(e=void 0),this._$AL.set(t,e)),r===!0&&this._$Em!==t&&(this._$Eq??=new Set).add(t))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(e){Promise.reject(e)}let t=this.scheduleUpdate();return t!=null&&await t,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[r,o]of this._$Ep)this[r]=o;this._$Ep=void 0}let i=this.constructor.elementProperties;if(i.size>0)for(let[r,o]of i){let{wrapped:n}=o,l=this[r];n!==!0||this._$AL.has(r)||l===void 0||this.C(r,void 0,o,l)}}let t=!1,e=this._$AL;try{t=this.shouldUpdate(e),t?(this.willUpdate(e),this._$EO?.forEach(i=>i.hostUpdate?.()),this.update(e)):this._$EM()}catch(i){throw t=!1,this._$EM(),i}t&&this._$AE(e)}willUpdate(t){}_$AE(t){this._$EO?.forEach(e=>e.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(t)),this.updated(t)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(t){return!0}update(t){this._$Eq&&=this._$Eq.forEach(e=>this._$ET(e,this[e])),this._$EM()}updated(t){}firstUpdated(t){}};Ce.elementStyles=[],Ce.shadowRootOptions={mode:"open"},Ce[xi("elementProperties")]=new Map,Ce[xi("finalized")]=new Map,nl?.({ReactiveElement:Ce}),(Wi.reactiveElementVersions??=[]).push("2.1.2");var qo=globalThis,en=s=>s,Yi=qo.trustedTypes,sn=Yi?Yi.createPolicy("lit-html",{createHTML:s=>s}):void 0,Ko="$lit$",Ae=`lit$${Math.random().toFixed(9).slice(2)}$`,Wo="?"+Ae,al=`<${Wo}>`,Ss=document,$i=()=>Ss.createComment(""),ki=s=>s===null||typeof s!="object"&&typeof s!="function",Go=Array.isArray,cn=s=>Go(s)||typeof s?.[Symbol.iterator]=="function",Vo=`[ 	
\f\r]`,Si=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,on=/-->/g,rn=/>/g,xs=RegExp(`>|${Vo}(?:([^\\s"'>=/]+)(${Vo}*=${Vo}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),nn=/'/g,an=/"/g,dn=/^(?:script|style|textarea|title)$/i,Yo=s=>(t,...e)=>({_$litType$:s,strings:t,values:e}),d=Yo(1),u=Yo(2),Bd=Yo(3),Et=Symbol.for("lit-noChange"),c=Symbol.for("lit-nothing"),ln=new WeakMap,ws=Ss.createTreeWalker(Ss,129);function un(s,t){if(!Go(s)||!s.hasOwnProperty("raw"))throw Error("invalid template strings array");return sn!==void 0?sn.createHTML(t):t}var hn=(s,t)=>{let e=s.length-1,i=[],r,o=t===2?"<svg>":t===3?"<math>":"",n=Si;for(let l=0;l<e;l++){let h=s[l],p,m,g=-1,v=0;for(;v<h.length&&(n.lastIndex=v,m=n.exec(h),m!==null);)v=n.lastIndex,n===Si?m[1]==="!--"?n=on:m[1]!==void 0?n=rn:m[2]!==void 0?(dn.test(m[2])&&(r=RegExp("</"+m[2],"g")),n=xs):m[3]!==void 0&&(n=xs):n===xs?m[0]===">"?(n=r??Si,g=-1):m[1]===void 0?g=-2:(g=n.lastIndex-m[2].length,p=m[1],n=m[3]===void 0?xs:m[3]==='"'?an:nn):n===an||n===nn?n=xs:n===on||n===rn?n=Si:(n=xs,r=void 0);let $=n===xs&&s[l+1].startsWith("/>")?" ":"";o+=n===Si?h+al:g>=0?(i.push(p),h.slice(0,g)+Ko+h.slice(g)+Ae+$):h+Ae+(g===-2?l:$)}return[un(s,o+(s[e]||"<?>")+(t===2?"</svg>":t===3?"</math>":"")),i]},Ci=class s{constructor({strings:t,_$litType$:e},i){let r;this.parts=[];let o=0,n=0,l=t.length-1,h=this.parts,[p,m]=hn(t,e);if(this.el=s.createElement(p,i),ws.currentNode=this.el.content,e===2||e===3){let g=this.el.content.firstChild;g.replaceWith(...g.childNodes)}for(;(r=ws.nextNode())!==null&&h.length<l;){if(r.nodeType===1){if(r.hasAttributes())for(let g of r.getAttributeNames())if(g.endsWith(Ko)){let v=m[n++],$=r.getAttribute(g).split(Ae),C=/([.?@])?(.*)/.exec(v);h.push({type:1,index:o,name:C[2],strings:$,ctor:C[1]==="."?Xi:C[1]==="?"?Ji:C[1]==="@"?Qi:ks}),r.removeAttribute(g)}else g.startsWith(Ae)&&(h.push({type:6,index:o}),r.removeAttribute(g));if(dn.test(r.tagName)){let g=r.textContent.split(Ae),v=g.length-1;if(v>0){r.textContent=Yi?Yi.emptyScript:"";for(let $=0;$<v;$++)r.append(g[$],$i()),ws.nextNode(),h.push({type:2,index:++o});r.append(g[v],$i())}}}else if(r.nodeType===8)if(r.data===Wo)h.push({type:2,index:o});else{let g=-1;for(;(g=r.data.indexOf(Ae,g+1))!==-1;)h.push({type:7,index:o}),g+=Ae.length-1}o++}}static createElement(t,e){let i=Ss.createElement("template");return i.innerHTML=t,i}};function $s(s,t,e=s,i){if(t===Et)return t;let r=i!==void 0?e._$Co?.[i]:e._$Cl,o=ki(t)?void 0:t._$litDirective$;return r?.constructor!==o&&(r?._$AO?.(!1),o===void 0?r=void 0:(r=new o(s),r._$AT(s,e,i)),i!==void 0?(e._$Co??=[])[i]=r:e._$Cl=r),r!==void 0&&(t=$s(s,r._$AS(s,t.values),r,i)),t}var Zi=class{constructor(t,e){this._$AV=[],this._$AN=void 0,this._$AD=t,this._$AM=e}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(t){let{el:{content:e},parts:i}=this._$AD,r=(t?.creationScope??Ss).importNode(e,!0);ws.currentNode=r;let o=ws.nextNode(),n=0,l=0,h=i[0];for(;h!==void 0;){if(n===h.index){let p;h.type===2?p=new Gs(o,o.nextSibling,this,t):h.type===1?p=new h.ctor(o,h.name,h.strings,this,t):h.type===6&&(p=new to(o,this,t)),this._$AV.push(p),h=i[++l]}n!==h?.index&&(o=ws.nextNode(),n++)}return ws.currentNode=Ss,r}p(t){let e=0;for(let i of this._$AV)i!==void 0&&(i.strings!==void 0?(i._$AI(t,i,e),e+=i.strings.length-2):i._$AI(t[e])),e++}},Gs=class s{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(t,e,i,r){this.type=2,this._$AH=c,this._$AN=void 0,this._$AA=t,this._$AB=e,this._$AM=i,this.options=r,this._$Cv=r?.isConnected??!0}get parentNode(){let t=this._$AA.parentNode,e=this._$AM;return e!==void 0&&t?.nodeType===11&&(t=e.parentNode),t}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(t,e=this){t=$s(this,t,e),ki(t)?t===c||t==null||t===""?(this._$AH!==c&&this._$AR(),this._$AH=c):t!==this._$AH&&t!==Et&&this._(t):t._$litType$!==void 0?this.$(t):t.nodeType!==void 0?this.T(t):cn(t)?this.k(t):this._(t)}O(t){return this._$AA.parentNode.insertBefore(t,this._$AB)}T(t){this._$AH!==t&&(this._$AR(),this._$AH=this.O(t))}_(t){this._$AH!==c&&ki(this._$AH)?this._$AA.nextSibling.data=t:this.T(Ss.createTextNode(t)),this._$AH=t}$(t){let{values:e,_$litType$:i}=t,r=typeof i=="number"?this._$AC(t):(i.el===void 0&&(i.el=Ci.createElement(un(i.h,i.h[0]),this.options)),i);if(this._$AH?._$AD===r)this._$AH.p(e);else{let o=new Zi(r,this),n=o.u(this.options);o.p(e),this.T(n),this._$AH=o}}_$AC(t){let e=ln.get(t.strings);return e===void 0&&ln.set(t.strings,e=new Ci(t)),e}k(t){Go(this._$AH)||(this._$AH=[],this._$AR());let e=this._$AH,i,r=0;for(let o of t)r===e.length?e.push(i=new s(this.O($i()),this.O($i()),this,this.options)):i=e[r],i._$AI(o),r++;r<e.length&&(this._$AR(i&&i._$AB.nextSibling,r),e.length=r)}_$AR(t=this._$AA.nextSibling,e){for(this._$AP?.(!1,!0,e);t!==this._$AB;){let i=en(t).nextSibling;en(t).remove(),t=i}}setConnected(t){this._$AM===void 0&&(this._$Cv=t,this._$AP?.(t))}},ks=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(t,e,i,r,o){this.type=1,this._$AH=c,this._$AN=void 0,this.element=t,this.name=e,this._$AM=r,this.options=o,i.length>2||i[0]!==""||i[1]!==""?(this._$AH=Array(i.length-1).fill(new String),this.strings=i):this._$AH=c}_$AI(t,e=this,i,r){let o=this.strings,n=!1;if(o===void 0)t=$s(this,t,e,0),n=!ki(t)||t!==this._$AH&&t!==Et,n&&(this._$AH=t);else{let l=t,h,p;for(t=o[0],h=0;h<o.length-1;h++)p=$s(this,l[i+h],e,h),p===Et&&(p=this._$AH[h]),n||=!ki(p)||p!==this._$AH[h],p===c?t=c:t!==c&&(t+=(p??"")+o[h+1]),this._$AH[h]=p}n&&!r&&this.j(t)}j(t){t===c?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,t??"")}},Xi=class extends ks{constructor(){super(...arguments),this.type=3}j(t){this.element[this.name]=t===c?void 0:t}},Ji=class extends ks{constructor(){super(...arguments),this.type=4}j(t){this.element.toggleAttribute(this.name,!!t&&t!==c)}},Qi=class extends ks{constructor(t,e,i,r,o){super(t,e,i,r,o),this.type=5}_$AI(t,e=this){if((t=$s(this,t,e,0)??c)===Et)return;let i=this._$AH,r=t===c&&i!==c||t.capture!==i.capture||t.once!==i.once||t.passive!==i.passive,o=t!==c&&(i===c||r);r&&this.element.removeEventListener(this.name,this,i),o&&this.element.addEventListener(this.name,this,t),this._$AH=t}handleEvent(t){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,t):this._$AH.handleEvent(t)}},to=class{constructor(t,e,i){this.element=t,this.type=6,this._$AN=void 0,this._$AM=e,this.options=i}get _$AU(){return this._$AM._$AU}_$AI(t){$s(this,t)}},pn={M:Ko,P:Ae,A:Wo,C:1,L:hn,R:Zi,D:cn,V:$s,I:Gs,H:ks,N:Ji,U:Qi,B:Xi,F:to},ll=qo.litHtmlPolyfillSupport;ll?.(Ci,Gs),(qo.litHtmlVersions??=[]).push("3.3.3");var Ai=(s,t,e)=>{let i=e?.renderBefore??t,r=i._$litPart$;if(r===void 0){let o=e?.renderBefore??null;i._$litPart$=r=new Gs(t.insertBefore($i(),o),o,void 0,e??{})}return r._$AI(s),r};var Zo=globalThis,Ke=class extends Ce{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let t=super.createRenderRoot();return this.renderOptions.renderBefore??=t.firstChild,t}update(t){let e=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(t),this._$Do=Ai(e,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return Et}};Ke._$litElement$=!0,Ke.finalized=!0,Zo.litElementHydrateSupport?.({LitElement:Ke});var cl=Zo.litElementPolyfillSupport;cl?.({LitElement:Ke});(Zo.litElementVersions??=[]).push("4.2.2");var mn=s=>Object.entries(s).filter(([,t])=>t!==void 0).map(([t,e])=>`--lustrous-color-${t}: ${e};`).join(`
`),Ee=(s,t)=>Object.entries(t).filter(([,e])=>e!==void 0).map(([e,i])=>`${s}${e}: ${i};`).join(`
`),bn=`
--lustrous-elevation-level1: 0 1px 2px 0 var(--lustrous-color-elevation1), 0 4px 12px -2px var(--lustrous-color-elevation1);
--lustrous-elevation-level2: 0 4px 8px -2px var(--lustrous-color-elevation1), 0 16px 32px -4px var(--lustrous-color-elevation2);
--lustrous-text-muted: var(--lustrous-color-on-surface-variant);
--lustrous-surface-control: var(--lustrous-color-surface-container-high);
--lustrous-button-accent-background: var(--lustrous-color-accent);
--lustrous-button-accent-foreground: var(--lustrous-color-on-accent);
--lustrous-button-accent-muted-foreground: var(--lustrous-color-on-accent);
`,dl=[Ee("--lustrous-platter-",vi),Ee("--lustrous-platter-",ji),`--lustrous-platter-elevation-level1: ${Fo.elevation1};`,`--lustrous-platter-elevation-level2: ${Fo.elevation2};`,`--lustrous-platter-submenu-open-bg: ${ji["state-pressed"]};`].join(`
`),ul=Object.fromEntries(Object.keys(ji).map(s=>[s,ys[s]??Ho[s]])),hl=[Ee("--lustrous-platter-",No),Ee("--lustrous-platter-",ul),`--lustrous-platter-elevation-level1: 0 1px 2px 0 ${ys.elevation1}, 0 4px 12px -2px ${ys.elevation1};`,`--lustrous-platter-elevation-level2: 0 4px 8px -2px ${ys.elevation1}, 0 16px 32px -4px ${ys.elevation2};`,`--lustrous-platter-submenu-open-bg: ${No["background-hover"]};`].join(`
`),pl=[...Object.entries(qs).map(([s,t])=>`--lustrous-space-${s}: ${t};`),...Object.entries(Kt).map(([s,t])=>`--lustrous-radius-${s}: ${t};`),...Object.entries(Ui).map(([s,t])=>`--lustrous-z-${s}: ${t};`),...Object.entries(Ur).map(([s,t])=>`--lustrous-font-${s}: ${t};`),Ee("--lustrous-type-scale-",Vr),Ee("--lustrous-button-size-",Kr),Ee("--lustrous-icon-button-size-",Wr),Ee("--lustrous-icon-size-",Gr),...Object.entries(jr).map(([s,t])=>`--lustrous-focus-ring-${s}: ${t};`),...Object.entries(ht).map(([s,t])=>`--lustrous-duration-${s}: ${t};`),...Object.entries(pt).map(([s,t])=>`--lustrous-easing-${s}: ${t};`),...Object.entries(Zr).map(([s,t])=>`--lustrous-motion-${s}: ${t};`),"--lustrous-link-underline-color: currentColor;","--lustrous-link-underline-thickness: 0.08em;","--lustrous-snackbar-top-offset: 0px;","--lustrous-snackbar-bottom-offset: 0px;","--lustrous-tooltip-max-width: 200px;",`--lustrous-menu-compact-label-size: ${Ks.labelSize};`,`--lustrous-menu-compact-label-line-height: ${Ks.labelLineHeight};`,`--lustrous-menu-compact-padding-inline: ${Ks.paddingInline};`,`--lustrous-menu-compact-content-gap: ${Ks.contentGap};`,`--lustrous-menu-compact-badge-padding-inline: ${Ks.badgePaddingInline};`].join(`
`),Xo=`${mn(Ho)}
${dl}
${bn}
color-scheme: light;`,Jo=`${mn(ys)}
${hl}
${bn}
color-scheme: dark;`,fl=Ee("--lustrous-type-scale-",qr),ml='[data-theme="dark"], [data-lustrous-theme="dark"]',bl='[data-theme="light"], [data-lustrous-theme="light"]',gl='[data-theme="system"], [data-lustrous-theme="system"]',vl={"display-large":["display-large-size","display-large-line-height"],"display-medium":["display-medium-size","display-medium-line-height"],"display-small":["display-small-size","display-small-line-height"],"headline-large":["headline-large-size","headline-large-line-height"],"headline-medium":["headline-medium-size","headline-medium-line-height"],"headline-small":["headline-small-size","headline-small-line-height"],"body-large":["body-large-size","body-large-line-height"],"body-large-emphasized":["body-large-size","body-large-line-height"],"body-medium":["body-medium-size","body-medium-line-height"],"body-medium-emphasized":["body-medium-size","body-medium-line-height"],"body-small":["body-small-size","body-small-line-height"],"body-small-emphasized":["body-small-size","body-small-line-height"],lead:["lead-size","lead-line-height"],callout:["callout-size","callout-line-height"],caption:["caption-size","caption-line-height"],overline:["overline-size","overline-line-height"]};function Ys(s){let t=qe[s],e=vl[s],i=[`font-family: var(--lustrous-font-${t.family});`,`font-size: ${e?`var(--lustrous-type-scale-${e[0]})`:t.size};`,`line-height: ${e?`var(--lustrous-type-scale-${e[1]})`:t.lineHeight};`,`font-weight: ${t.weight??400};`,`font-style: ${t.italic?"italic":"normal"};`,`font-variation-settings: ${t.axes??"normal"};`];return t.letterSpacing&&i.push(`letter-spacing: ${t.letterSpacing};`),t.textTransform&&i.push(`text-transform: ${t.textTransform};`),i.join(" ")}function yl(s){let t=qe[s];return[`font-weight: ${t.weight??400};`,`font-variation-settings: ${t.axes??"normal"};`,`letter-spacing: ${t.letterSpacing??"normal"};`,`text-transform: ${t.textTransform??"none"};`].join(" ")}function y(s){return R(Ys(s))}var gn=[...Object.keys(qe).map(s=>`.lustrous-${s} { ${Ys(s)} }`),`@media ${O.mobile} {`,...Object.entries(Vi).map(([s,t])=>`.lustrous-${s} { ${yl(t)} }`),"}"].join(`
`),vn=`@layer lustrous {
:root {
${Xo}
${pl}
}
${bl} {
${Xo}
}
${ml} {
${Jo}
}
@media ${O.mobile} {
  :root {
${fl}
  }
}
@media (prefers-color-scheme: dark) {
  ${gl} {
${Jo}
  }
}
.lustrous-root {
  background-color: var(--lustrous-color-background);
  color: var(--lustrous-color-on-background);
  font-family: var(--lustrous-font-body);
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}
${gn}
}
`,xl=R(vn),Xd=R(gn),yn=R(Jo),Jd=R(Xo),fn=new WeakSet;function xn(s=globalThis.document){if(!s||fn.has(s))return;fn.add(s);let t=xl.styleSheet;if(t&&"adoptedStyleSheets"in s){s.adoptedStyleSheets=[...s.adoptedStyleSheets,t];return}let i=(s instanceof Document?s:s.ownerDocument).createElement("style");i.dataset.lustrousTheme="",i.textContent=vn,(s instanceof Document?s.head:s).append(i)}function Qd(s,t={}){let e=t.root??globalThis.document?.documentElement;if(e&&(e.dataset.theme=s,t.storageKey))try{globalThis.localStorage?.setItem(t.storageKey,s)}catch{}}function tu(s,t="system"){try{let e=globalThis.localStorage?.getItem(s);if(e==="light"||e==="dark"||e==="system")return e}catch{}return t}function eu(s=globalThis.document?.documentElement??null){let t=s;for(;t;){let e=t.getAttribute("data-theme")??t.getAttribute("data-lustrous-theme");if(e==="light"||e==="dark")return e;if(e==="system")break;t=t.parentElement??t.getRootNode().host??null}return globalThis.matchMedia?.("(prefers-color-scheme: dark)").matches?"dark":"light"}var Qo=f`
  svg.lustrous-icon {
    display: inline-block;
    flex-shrink: 0;
    pointer-events: none;
    vertical-align: -0.16em;
  }
  svg.lustrous-icon-directional:dir(rtl) {
    transform: scaleX(-1);
  }
  svg.lustrous-icon-inline-end {
    transform: scaleX(-1);
  }
  svg.lustrous-icon-inline-end:dir(rtl) {
    transform: none;
  }
  :where(svg.lustrous-icon-xs) {
    width: var(--lustrous-icon-size-xs);
    height: var(--lustrous-icon-size-xs);
  }
  :where(svg.lustrous-icon-s) {
    width: var(--lustrous-icon-size-s);
    height: var(--lustrous-icon-size-s);
  }
  :where(svg.lustrous-icon-m) {
    width: var(--lustrous-icon-size-m);
    height: var(--lustrous-icon-size-m);
  }
  :where(svg.lustrous-icon-l) {
    width: var(--lustrous-icon-size-l);
    height: var(--lustrous-icon-size-l);
  }
  :where(svg.lustrous-icon-xl) {
    width: var(--lustrous-icon-size-xl);
    height: var(--lustrous-icon-size-xl);
  }
`,k=f`
  :host {
    box-sizing: border-box;
  }
  :host([hidden]) {
    display: none !important;
  }
  *,
  *::before,
  *::after {
    box-sizing: border-box;
  }
  @media (prefers-reduced-motion: reduce) {
    *,
    *::before,
    *::after {
      transition-duration: 0.01ms !important;
      animation-duration: 0.01ms !important;
    }
  }
  ${Qo}
`,ft=f`
  .state-layer.state-layer {
    position: relative;
    isolation: isolate;
  }
  .state-layer::after {
    content: "";
    position: absolute;
    inset: 0;
    z-index: -1;
    border-radius: inherit;
    background-color: var(--lustrous-color-state-hover);
    opacity: 0;
    pointer-events: none;
    transition: opacity 150ms ease-in-out;
  }
  .state-layer:hover::after {
    opacity: 1;
  }
  .state-layer:focus-visible:not(:hover)::after {
    background-color: var(--lustrous-color-state-focus);
    opacity: 1;
  }
  .state-layer:active::after {
    background-color: var(--lustrous-color-state-pressed);
    opacity: 1;
  }
  .state-layer:disabled::after,
  .state-layer[aria-disabled="true"]::after {
    opacity: 0;
  }
  .state-layer[aria-disabled="true"]:not(:disabled):focus-visible::after {
    background-color: var(--lustrous-color-state-focus);
    opacity: 1;
  }
`,Q=f`
  .focus-ring {
    outline: none;
  }
  .focus-ring:focus-visible {
    outline: var(--lustrous-focus-ring-width) solid currentColor;
    outline-offset: var(--lustrous-focus-ring-offset);
  }
  @media (forced-colors: active) {
    .focus-ring:focus-visible {
      outline-color: Highlight;
    }
  }
`;var tr={close:"Close",dismiss:"Dismiss",notificationBanner:"Notification banner",notifications:"Notifications",backToMainMenu:"Back to main menu"},wn=tr;function iu(s){wn=s?{...tr,...s}:tr}function Wt(){return wn}var ue=new Map,eo;function $n(s,t){for(let e of[...s.listeners])s.listeners.has(e)&&e(t)}function kn(s){s.attached&&(s.attached=!1,s.mql.removeEventListener?.("change",s.onChange))}function Cn(s,t){s.mql=t;let e=i=>{if(!s.attached||s.onChange!==e)return;let r=typeof i?.matches=="boolean"?i.matches:t.matches===!0;$n(s,r)};s.onChange=e,t.addEventListener?.("change",e),s.attached=!0}function wl(s){eo=s;let t=[];for(let[e,i]of[...ue.entries()]){let r=i.mql.matches===!0;if(kn(i),i.listeners.size===0||typeof s!="function"){typeof s!="function"&&i.listeners.clear(),ue.delete(e);continue}let o=s.call(globalThis,e);if(!o){i.listeners.clear(),ue.delete(e);continue}Cn(i,o);let n=o.matches===!0;n!==r&&t.push([i,n])}for(let[e,i]of t)$n(e,i)}function Sn(){let s=typeof globalThis.matchMedia=="function"?globalThis.matchMedia:void 0;return eo!==s&&wl(s),s}var se=class{constructor(t,e){this.host=t,this.matches=!1,this.onChange=r=>{this.matches=r,this.host.requestUpdate()},this.query=e in O?O[e]:e;let i=Sn();if(i){let r=ue.get(this.query);if(r)this.matches=r.mql.matches===!0;else{let o=i.call(globalThis,this.query);o&&(this.initialSeed={mm:i,mql:o},this.matches=o.matches===!0)}}t.addController(this)}hostConnected(){let t=Sn();if(this.initialSeed&&this.initialSeed.mm!==t&&(this.initialSeed=void 0),this.entry&&t&&this.entry.attached&&ue.get(this.query)===this.entry){this.matches=this.entry.mql.matches===!0;return}let e=this.initialSeed;if(this.hostDisconnected(),!t){this.matches=!1;return}let i=ue.get(this.query);if(!i){let r=e&&e.mm===t?e.mql:t.call(globalThis,this.query);if(!r){this.matches=!1;return}eo=t,i={mql:r,listeners:new Set,onChange:()=>{},attached:!1},Cn(i,r),ue.set(this.query,i)}i.listeners.add(this.onChange),this.entry=i,this.matches=i.mql.matches===!0}hostDisconnected(){let t=this.entry;this.entry=void 0,this.initialSeed=void 0,t&&(t.listeners.delete(this.onChange),t.listeners.size===0&&(t.attached&&kn(t),ue.get(this.query)===t&&ue.delete(this.query),ue.size===0&&(eo=void 0)))}},so=class{constructor(t){this.mobile=new se(t,"mobile"),this.shellMobile=new se(t,"shellMobile"),t.addController(this)}get isMobile(){return this.mobile.matches}get isDesktop(){return!this.mobile.matches}get isShellMobile(){return this.shellMobile.matches}get isShellDesktop(){return!this.shellMobile.matches}hostConnected(){}};function au(s,t=globalThis.document){if(!t||t.querySelector("style[data-lustrous-fonts]"))return;let e=String(s??new URL("../../fonts/",import.meta.url)).replace(/\/?$/,"/"),i=(o,n,l,h="normal",p="")=>`@font-face { font-family: "${o}"; src: url("${e}${n}") format("woff2"); font-weight: ${l}; font-style: ${h}; font-display: swap; ${p} }`,r=t.createElement("style");r.dataset.lustrousFonts="",r.textContent=[i("Google Sans Flex","GoogleSansFlex-latin.woff2","1 1000","normal","font-stretch: 75% 100%;"),i("Google Sans Code","GoogleSansCode-latin.woff2","300 800"),i("Google Sans Code","GoogleSansCode-Italic-latin.woff2","300 800","italic")].join(`
`),t.head.append(r)}var Sl={esc:{key:"escape",displayKey:"Esc",ariaKey:"Escape"},escape:{key:"escape",displayKey:"Esc",ariaKey:"Escape"},enter:{key:"enter",displayKey:"Enter",ariaKey:"Enter"},return:{key:"enter",displayKey:"Enter",ariaKey:"Enter"},space:{key:" ",displayKey:"Space",ariaKey:"Space"},tab:{key:"tab",displayKey:"Tab",ariaKey:"Tab"},backspace:{key:"backspace",displayKey:"Backspace",ariaKey:"Backspace"},delete:{key:"delete",displayKey:"Delete",ariaKey:"Delete"},left:{key:"arrowleft",displayKey:"\u2190",ariaKey:"ArrowLeft"},arrowleft:{key:"arrowleft",displayKey:"\u2190",ariaKey:"ArrowLeft"},right:{key:"arrowright",displayKey:"\u2192",ariaKey:"ArrowRight"},arrowright:{key:"arrowright",displayKey:"\u2192",ariaKey:"ArrowRight"},up:{key:"arrowup",displayKey:"\u2191",ariaKey:"ArrowUp"},arrowup:{key:"arrowup",displayKey:"\u2191",ariaKey:"ArrowUp"},down:{key:"arrowdown",displayKey:"\u2193",ariaKey:"ArrowDown"},arrowdown:{key:"arrowdown",displayKey:"\u2193",ariaKey:"ArrowDown"}};function Zs(){return typeof navigator>"u"?!1:/mac/iu.test(navigator.userAgent)}function $l(s){return`\u2068${s}\u2069`}function cu(s,t){return`${s} (${$l(t)})`}function kl(s){let t=s.trim();if(!t)return[];let e=[],i="";for(let r=0;r<t.length;r+=1){let o=t[r]??"";o==="+"&&i.length>0&&r<t.length-1?(e.push(i.trim()),i=""):i+=o}return i.length>0&&e.push(i.trim()),e}function On(s){let t=kl(s),e=!1,i=!1,r=!1,o=!1,n=!1,l="",h="",p="";for(let v of t){let $=v.toLowerCase();if($==="mod")e=!0;else if($==="meta"||$==="cmd"||$==="command")i=!0;else if($==="ctrl"||$==="control")r=!0;else if($==="shift")o=!0;else if($==="alt"||$==="option"||$==="opt")n=!0;else{let C=Sl[$];C?(l=C.key,h=C.displayKey,p=C.ariaKey):v.length===1?(l=v.toLowerCase(),h=v.toUpperCase(),p=v.toUpperCase()):(l=$,h=v,p=v)}}let m=l.length===1&&!/^[a-z0-9]$/i.test(l);return{key:l,displayKey:h,ariaKey:p,mod:e,meta:i,ctrl:r,shift:o,alt:n,ignoreShift:!o&&m}}function or(s){let t=typeof s=="string"?[s]:s,e=[];for(let i of t){let r=On(i);r.key&&e.push(r)}return e}function Cl(s,t){return!s||t.length!==1?!1:s.length===4&&s.startsWith("Key")?s.slice(3).toLowerCase()===t:s.length===6&&s.startsWith("Digit")?s.slice(5)===t:!1}function sr(s,t,e){if(!t.key||typeof s.key!="string"||!(t.ignoreShift?s.key===t.key:s.key.toLowerCase()===t.key||Cl(s.code,t.key)))return!1;let r=t.meta||e&&t.mod,o=t.ctrl||!e&&t.mod;return s.metaKey===r&&s.ctrlKey===o&&(t.ignoreShift||s.shiftKey===t.shift)&&s.altKey===t.alt}function du(s,t,e=Zs()){if(typeof s.key!="string")return!1;let i=or(t);for(let r of i)if(sr(s,r,e))return!0;return!1}function io(s,t=Zs()){let e=typeof s=="string"?s:s[0]??"",i=On(e);if(!i.key)return[];let r=i.ctrl||!t&&i.mod,o=i.alt,n=i.shift,l=i.meta||t&&i.mod,h=[];return r&&h.push(t?"\u2303":"Ctrl"),o&&h.push(t?"\u2325":"Alt"),n&&h.push(t?"\u21E7":"Shift"),l&&h.push(t?"\u2318":"Meta"),h.push(i.displayKey),h}function uu(s,t=Zs()){let e=io(s,t);return e.length===0?"":t?e.join(""):e.join("+")}function hu(s,t=Zs()){let e=or(s),i=e.some(o=>o.mod),r=[];for(let o of e){if(!t&&i&&o.meta&&!o.mod&&!o.ctrl)continue;let n=[],l=o.ctrl||!t&&o.mod,h=o.meta||t&&o.mod;l&&n.push("Control"),h&&n.push("Meta"),o.alt&&n.push("Alt"),o.shift&&n.push("Shift"),n.push(o.ariaKey);let p=n.join("+");r.includes(p)||r.push(p)}return r.join(" ")}var zt="root",Al="data-lustrous-shortcut-scope";function Ei(s){return typeof s=="function"?s():s}function An(s){if(typeof s.composedPath=="function"){let t=s.composedPath();if(t.length>0)return t[0]??null}return s.target}function En(s){if(!(s instanceof Element))return!1;if(s instanceof HTMLElement){if(s.isContentEditable)return!0;let{tagName:t}=s;if(t==="INPUT"||t==="TEXTAREA"||t==="SELECT")return!0}return s.closest('[contenteditable="true"]')!==null}function Tn(s){return s instanceof KeyboardEvent&&(s.isComposing||s.keyCode===229)}function El(s){return s.mod||s.meta||s.ctrl||s.alt||s.key==="escape"}function Tl(s){return s.mod||s.meta||s.ctrl||s.alt}function Ll(s,t){if(s.hasAttribute("data-closed")||s instanceof HTMLDialogElement&&!s.open||s.hasAttribute("popover")&&!s.matches(":popover-open")||t&&s.hasAttribute(Al)||s.querySelector("nav")||s.closest("nav"))return!1;let e=s.getRootNode();return!(e instanceof ShadowRoot&&e.host.localName==="lustrous-sidebar-drawer")}function _n(s){if(typeof document>"u")return!1;let t=e=>{for(let i of e.querySelectorAll('[aria-modal="true"], dialog[open]'))if(Ll(i,s))return!0;for(let i of e.querySelectorAll("*"))if(i.shadowRoot&&t(i.shadowRoot))return!0;return!1};return t(document)}function Ln(){return _n(!0)}function pu(){return _n(!1)}var ir=class{constructor(){this.activeScopes=new Map,this.registrations=new Map,this.subscriberCounts=new Map,this.activeShortcutListeners=new Set,this.scopeListeners=new Set,this.eventStates=new WeakMap,this.activeShortcutsSnapshot=new Set,this.nextScopeOrder=0,this.isListeningOnWindow=!1,this.handleCaptureKeyDown=t=>{this.dispatchKeyDown(t,"capture")},this.handleBubbleKeyDown=t=>{this.dispatchKeyDown(t,"bubble")}}activateScope(t,e=zt){this.nextScopeOrder+=1,this.activeScopes.set(t,{id:t,parentId:e,order:this.nextScopeOrder}),this.syncWindowListeners(),this.notifyScopeListeners();let i=!1;return()=>{i||(i=!0,this.activeScopes.delete(t)&&(this.syncWindowListeners(),this.notifyScopeListeners()))}}hasActiveScope(t){return this.activeScopes.has(t)}getTopScopeId(){if(this.activeScopes.size===0)return zt;let t=new Map;for(let[h,p]of this.activeScopes){let m=Ei(p.parentId);t.set(h,m===h?zt:m)}let e=new Map,i=!0;for(;i;){i=!1;for(let[h,p]of this.activeScopes){if(e.has(h))continue;let m=t.get(h)??zt;(m===zt||e.has(m))&&(e.set(h,p),i=!0)}}if(e.size===0)return zt;let r=new Set;for(let h of e.keys())r.add(t.get(h)??zt);let o=zt,n=-1,l=-1;for(let h of e.values()){if(r.has(h.id))continue;let p=h.order,m=h,g=new Set;for(;m&&!g.has(m.id);){g.add(m.id),m.order>p&&(p=m.order);let v=t.get(m.id)??zt;m=e.get(v)}(p>n||p===n&&h.order>l)&&(n=p,l=h.order,o=h.id)}return o}subscribeScopes(t){return this.scopeListeners.add(t),()=>{this.scopeListeners.delete(t)}}canScopeHandleEscape(t,e,i){let r=e instanceof KeyboardEvent?e:this.activeEscapeEvent??e,o=r?this.ensureEventState(r):void 0,n=o?o.topScopeId:this.getTopScopeId(),l=o?o.hasExternalModal:Ln();if(o?.claimed&&i?.claimToken&&o.claimedBy===i.claimToken)return!0;if(l||o?.claimed||n!==t||Tn(r))return!1;if(!i?.ignoreScopeRegistrations){let h=Zs(),p=r instanceof KeyboardEvent,m=p&&En(An(r));for(let g of this.registrations.values())if(!(!g.enabled||Ei(g.scopeId)!==t||p&&g.phase==="capture"||m&&!g.allowInInput)){for(let v of g.chords)if(v.key==="escape"&&!v.mod&&!v.meta&&!v.ctrl&&!v.shift&&!v.alt&&(!p||sr(r,v,h)))return!1}}return o&&(o.claimed=!0,o.claimedBy=i?.claimToken),!0}registerShortcut(t){let e=or(t.keys),i=e.length===0||e.some(l=>El(l)),r=e.some(l=>Tl(l)),o=Symbol("shortcut");this.registrations.set(o,{token:o,id:t.id,scopeId:t.scopeId,chords:e,enabled:t.enabled,phase:t.phase,priority:t.priority??0,allowInInput:t.allowInInput??i,allowRepeat:t.allowRepeat??!1,suppressWhenBlocked:t.suppressWhenBlocked??r,onTrigger:t.onTrigger,onTriggered:t.onTriggered});let n=t.id&&t.enabled?this.registerActiveShortcut(t.id):void 0;return this.syncWindowListeners(),()=>{this.registrations.delete(o),n?.(),this.syncWindowListeners()}}registerActiveShortcut(t){let e=this.subscriberCounts.get(t)??0;this.subscriberCounts.set(t,e+1),e===0&&this.rebuildActiveShortcutsSnapshot();let i=!1;return()=>{if(i)return;i=!0;let r=(this.subscriberCounts.get(t)??1)-1;r<=0?(this.subscriberCounts.delete(t),this.rebuildActiveShortcutsSnapshot()):this.subscriberCounts.set(t,r)}}getActiveShortcutIds(){return this.activeShortcutsSnapshot}subscribeActiveShortcuts(t){return this.activeShortcutListeners.add(t),()=>{this.activeShortcutListeners.delete(t)}}resetForTesting(){let t=this.subscriberCounts.size>0||this.activeShortcutsSnapshot.size>0,e=this.activeScopes.size>0;if(clearTimeout(this.clearEscapeTimer),this.activeEscapeEvent=void 0,this.subscriberCounts.clear(),this.activeShortcutsSnapshot=new Set,this.activeScopes.clear(),this.registrations.clear(),this.syncWindowListeners(),t)for(let i of this.activeShortcutListeners)i();e&&this.notifyScopeListeners()}ensureEventState(t){let e=this.eventStates.get(t);if(e)return e;let i={topScopeId:this.getTopScopeId(),hasExternalModal:Ln(),claimed:!1};return this.eventStates.set(t,i),t instanceof KeyboardEvent&&t.key==="Escape"&&(this.activeEscapeEvent=t,clearTimeout(this.clearEscapeTimer),this.clearEscapeTimer=setTimeout(()=>{this.activeEscapeEvent===t&&(this.activeEscapeEvent=void 0)},0)),i}dispatchKeyDown(t,e){let i=this.ensureEventState(t);if(Tn(t)||t.defaultPrevented||i.claimed||i.hasExternalModal)return;let r=Zs(),o=En(An(t)),n=[];for(let l of this.registrations.values())Ei(l.scopeId)===i.topScopeId&&l.phase===e&&this.canRegistrationMatchEvent(t,l,r,o)&&n.push(l);n.length>1&&n.sort((l,h)=>h.priority-l.priority);for(let l of n){if(t.repeat&&!l.allowRepeat){t.preventDefault(),e==="capture"&&t.stopPropagation(),i.claimed=!0,i.claimedBy=l.token;return}if(l.onTrigger(t)!==!1){t.preventDefault(),e==="capture"&&t.stopPropagation(),i.claimed=!0,i.claimedBy=l.token,l.onTriggered?.();return}}if(e==="capture"&&!i.claimed&&i.topScopeId!==zt){for(let l of this.registrations.values())if(Ei(l.scopeId)===i.topScopeId&&l.phase==="bubble"&&this.canRegistrationMatchEvent(t,l,r,o))return;for(let l of this.registrations.values()){let h=Ei(l.scopeId);if(!(!l.suppressWhenBlocked||h===i.topScopeId||h!==zt&&!this.activeScopes.has(h)||!this.canRegistrationMatchEvent(t,l,r,o))){t.preventDefault(),t.stopPropagation(),i.claimed=!0,i.claimedBy=l.token;return}}}}canRegistrationMatchEvent(t,e,i,r){if(!e.enabled||!e.allowInInput&&r)return!1;for(let o of e.chords)if(sr(t,o,i))return!0;return!1}rebuildActiveShortcutsSnapshot(){let t=new Set;for(let[e,i]of this.subscriberCounts)i>0&&t.add(e);this.activeShortcutsSnapshot=t;for(let e of this.activeShortcutListeners)e()}notifyScopeListeners(){for(let t of this.scopeListeners)t()}syncWindowListeners(){if(typeof window>"u")return;let t=this.registrations.size>0||this.activeScopes.size>0;t&&!this.isListeningOnWindow?(window.addEventListener("keydown",this.handleCaptureKeyDown,!0),window.addEventListener("keydown",this.handleBubbleKeyDown,!1),this.isListeningOnWindow=!0):!t&&this.isListeningOnWindow&&(window.removeEventListener("keydown",this.handleCaptureKeyDown,!0),window.removeEventListener("keydown",this.handleBubbleKeyDown,!1),this.isListeningOnWindow=!1)}},er;function Xs(){return er||(er=new ir),er}function fu(s){return Xs().registerActiveShortcut(s)}function mu(){return Xs().getActiveShortcutIds()}function bu(){Xs().resetForTesting()}var Mn=0;function Ml(){return Mn+=1,`lustrous-scope-${Mn}`}var Cs=new WeakMap;function Rl(s){return s instanceof Element&&s.assignedSlot?s.assignedSlot:s.parentNode?s.parentNode:typeof ShadowRoot<"u"&&s instanceof ShadowRoot?s.host:null}function Dn(s,t,e){for(let i=s;i;i=Rl(i)){let r=Cs.get(i);if(!r||r.size===0)continue;let o;for(let n of r)n!==e&&n.manager===t&&n.active&&(o=n);if(o)return o}}var Tt=class s{constructor(t,e={}){this.scopeId=Ml(),this.claimToken=Symbol("scope-escape-claim"),this.connected=!1,this.host=t,this._active=e.active??!0,this.parentOption=e.parent,this.manager=e.manager??(e.parent instanceof s?e.parent.manager:Xs()),this.ignoreScopeRegistrations=e.ignoreScopeRegistrations??!1,this.reactive=e.reactive??!1,t.addController(this)}get active(){return this._active}setActive(t){this._active!==t&&(this._active=t,this.syncActivation())}get providedScopeId(){return this._active?this.scopeId:this.resolveParentScopeId()}get isTopScope(){return this.manager.getTopScopeId()===this.providedScopeId}canHandleEscape(t){return this.manager.canScopeHandleEscape(this.providedScopeId,t,{ignoreScopeRegistrations:!this._active||this.ignoreScopeRegistrations,claimToken:this.claimToken})}hostConnected(){if(this.connected=!0,typeof Node<"u"&&this.host instanceof Node){let t=Cs.get(this.host);t||(t=new Set,Cs.set(this.host,t)),t.add(this)}this.reactive&&(this.unsubScopes=this.manager.subscribeScopes(()=>this.host.requestUpdate())),this.syncActivation()}hostDisconnected(){if(this.connected=!1,this.unsubScopes?.(),this.unsubScopes=void 0,this.deactivateFn?.(),this.deactivateFn=void 0,typeof Node<"u"&&this.host instanceof Node){let t=Cs.get(this.host);t?.delete(this),t?.size===0&&Cs.delete(this.host)}}resolveParentScopeId(){if(typeof this.parentOption=="string")return this.parentOption;if(this.parentOption instanceof s)return this.parentOption.providedScopeId;if(typeof Node<"u"&&this.host instanceof Node){let t=Dn(this.host,this.manager,this);if(t)return t.providedScopeId}return zt}syncActivation(){let t=this.connected||(typeof this.host.isConnected=="boolean"?this.host.isConnected:!1);if(this._active&&t){if(!this.deactivateFn){if(typeof Node<"u"&&this.host instanceof Node){let e=Cs.get(this.host);e||(e=new Set,Cs.set(this.host,e)),e.add(this)}this.deactivateFn=this.manager.activateScope(this.scopeId,()=>this.resolveParentScopeId())}}else this.deactivateFn&&(this.deactivateFn(),this.deactivateFn=void 0)}},As=class{constructor(t,e){this.connected=!1,this.host=t,this.options=e,t.addController(this)}get enabled(){return this.options.enabled??!0}setEnabled(t){this.enabled!==t&&(this.options={...this.options,enabled:t},this.syncRegistration())}update(t){this.options={...this.options,...t},this.syncRegistration()}hostConnected(){this.connected=!0,this.syncRegistration()}hostDisconnected(){this.connected=!1,this.unregisterFn?.(),this.unregisterFn=void 0}resolveManager(){return this.options.manager?this.options.manager:this.options.scope instanceof Tt?this.options.scope.manager:Xs()}resolveScopeId(t){if(typeof this.options.scope=="string")return this.options.scope;if(this.options.scope instanceof Tt)return this.options.scope.providedScopeId;if(typeof Node<"u"&&this.host instanceof Node){let e=Dn(this.host,t);if(e)return e.providedScopeId}return zt}syncRegistration(){this.unregisterFn?.(),this.unregisterFn=void 0;let t=this.connected||(typeof this.host.isConnected=="boolean"?this.host.isConnected:!1),e=typeof this.options.keys=="string"?this.options.keys.trim().length>0:this.options.keys.length>0;if(!t||!this.enabled||!e)return;let i=this.resolveManager();this.unregisterFn=i.registerShortcut({id:this.options.id,scopeId:()=>this.resolveScopeId(i),keys:this.options.keys,enabled:!0,phase:this.options.phase??"bubble",priority:this.options.priority,allowInInput:this.options.allowInInput,allowRepeat:this.options.allowRepeat,suppressWhenBlocked:this.options.suppressWhenBlocked,onTrigger:r=>this.options.onTrigger(r)})}},Rn=class{constructor(t,e=Xs()){this.host=t,this.manager=e,t.addController(this)}get ids(){return this.manager.getActiveShortcutIds()}hostConnected(){this.unsub=this.manager.subscribeActiveShortcuts(()=>this.host.requestUpdate())}hostDisconnected(){this.unsub?.(),this.unsub=void 0}};var Bn=new Set,In=!1;function Ol(s){if(In||typeof s.matchMedia!="function")return;In=!0;let t=()=>{for(let e of Bn)for(let i of e.elementStyles){let r=i instanceof CSSStyleSheet?i:i.styleSheet;if(r)try{let o=r.insertRule("@media all {}",r.cssRules.length);r.deleteRule(o)}catch{}}};for(let e of[O.mobile,O.shellMobile])s.matchMedia(e).addEventListener("change",t)}var S=class extends Ke{constructor(){super(...arguments),this.lustrousHydrated=!!this.shadowRoot}connectedCallback(){xn(this.ownerDocument),Bn.add(this.constructor);let t=this.ownerDocument.defaultView;t&&Ol(t),super.connectedCallback()}firstUpdated(t){if(super.firstUpdated(t),!!this.lustrousHydrated)for(let e of this.renderRoot.querySelectorAll("slot"))e.dispatchEvent(new Event("slotchange",{bubbles:!0}))}};var b=s=>(t,e)=>{e!==void 0?e.addInitializer(()=>{customElements.define(s,t)}):customElements.define(s,t)};var _l={attribute:!0,type:String,converter:wi,reflect:!1,hasChanged:Gi},Dl=(s=_l,t,e)=>{let{kind:i,metadata:r}=e,o=globalThis.litPropertyMetadata.get(r);if(o===void 0&&globalThis.litPropertyMetadata.set(r,o=new Map),i==="setter"&&((s=Object.create(s)).wrapped=!0),o.set(e.name,s),i==="accessor"){let{name:n}=e;return{set(l){let h=t.get.call(this);t.set.call(this,l),this.requestUpdate(n,h,s,!0,l)},init(l){return l!==void 0&&this.C(n,void 0,s,l),l}}}if(i==="setter"){let{name:n}=e;return function(l){let h=this[n];t.call(this,l),this.requestUpdate(n,h,s,!0,l)}}throw Error("Unsupported decorator location: "+i)};function a(s){return(t,e)=>typeof e=="object"?Dl(s,t,e):((i,r,o)=>{let n=r.hasOwnProperty(o);return r.constructor.createProperty(o,i),n?Object.getOwnPropertyDescriptor(r,o):void 0})(s,t,e)}function x(s){return a({...s,state:!0,attribute:!1})}var We=(s,t,e)=>(e.configurable=!0,e.enumerable=!0,Reflect.decorate&&typeof t!="object"&&Object.defineProperty(s,t,e),e);function I(s,t){return(e,i,r)=>{let o=n=>n.renderRoot?.querySelector(s)??null;if(t){let{get:n,set:l}=typeof i=="object"?e:r??(()=>{let h=Symbol();return{get(){return this[h]},set(p){this[h]=p}}})();return We(e,i,{get(){let h=n.call(this);return h===void 0&&(h=o(this),(h!==null||this.hasUpdated)&&l.call(this,h)),h}})}return We(e,i,{get(){return o(this)}})}}var Il;function oo(s){return(t,e)=>We(t,e,{get(){return(this.renderRoot??(Il??=document.createDocumentFragment())).querySelectorAll(s)}})}var Pn="cubic-bezier(0, 0, 0.2, 1)",Bl=[{opacity:0,transform:"scale(0.85)"},{opacity:1,transform:"scale(1)"}];function Ge(s,t="var(--_lustrous-transform-origin, center)"){return`
@keyframes lustrous-expand-in {
  from { opacity: 0; transform: scale(0.85); }
  to { opacity: 1; transform: scale(1); }
}
${s} {${t?`
  transform-origin: ${t};`:""}
  animation: lustrous-expand-in 150ms ${Pn};
}
@media (prefers-reduced-motion: reduce) {
  ${s} { animation: none; }
}`}function bt(){return typeof window>"u"||typeof window.matchMedia!="function"?!1:window.matchMedia("(prefers-reduced-motion: reduce)").matches}function zn(s){typeof s.animate=="function"&&(bt()||s.animate(Bl,{duration:150,easing:Pn}))}function z(s,t,e=""){return Object.entries(t).map(([i,r])=>`:host([${s}="${i}"])${e?` ${e}`:""} { ${r} }`).join(`
`)}function P(...s){return R(s.join(`
`))}var Hn=Object.keys(qs);function Es(){let s={none:"0px",0:"0px"};for(let t of Hn)s[t]=`var(--lustrous-space-${t})`;return s}function Pl(){let s={...Es(),auto:"auto"};for(let t of Hn)s[`-${t}`]=`calc(-1 * var(--lustrous-space-${t}))`;return s}var zl=[["",s=>[s]],["-block",s=>[`${s}-block`]],["-inline",s=>[`${s}-inline`]],["-top",s=>[`${s}-top`]],["-bottom",s=>[`${s}-bottom`]],["-start",s=>[`${s}-inline-start`]],["-end",s=>[`${s}-inline-end`]]],Hl=new Set(["","-block","-inline"]);function Gt(s,t=""){let e=s==="padding"?Es():Pl();return zl.map(([i,r])=>{let o=Object.fromEntries(Object.entries(e).map(([l,h])=>[l,r(s).map(p=>`${p}: ${h};`).join(" ")])),n=z(`${s}${i}`,o,t);return s!=="padding"||!Hl.has(i)?n:`${n}
@media ${O.mobile} {
${z(`mobile-${s}${i}`,o,t)}
}`}).join(`
`)}function Js(){let s=Es(),t=e=>Object.fromEntries(Object.entries(s).map(([i,r])=>[i,`${e}: ${r};`]));return[z("gap",t("gap")),`@media ${O.mobile} {
${z("mobile-gap",t("gap"))}
}`,z("row-gap",t("row-gap")),z("column-gap",t("column-gap"))].join(`
`)}function ro(){return z("border-radius",Object.fromEntries(Object.keys(Kt).map(s=>[s,`border-radius: var(--lustrous-radius-${s});`])))}function Nn(){return z("z-index",{...Object.fromEntries(Object.keys(Ui).map(s=>[s,`z-index: var(--lustrous-z-${s});`])),1:"z-index: 1;"})}function W(s,t,e){return z(s,Object.fromEntries(e.map(i=>[i,`${t}: ${i};`])))}var Nl={mobile:"mobile",desktop:"desktop","shell-mobile":"shellMobile","shell-desktop":"shellDesktop"};function Fn(){return Object.entries(Nl).map(([s,t])=>{let e=O[t];return`@media ${e} { :host([hidden-on="${s}"]) { display: none !important; } }
@media not all and ${e} { :host([shown-on="${s}"]) { display: none !important; } }`}).join(`
`)}function Te(s,t){if(!(s==null||s===""))return typeof s=="number"||/^-?\d+(\.\d+)?$/.test(s)?`${s}px`:s==="full"?"100%":s==="viewport"?t==="x"?"100vw":"100vh":s}function F(s,t,e){s.style&&(e===void 0?s.style.removeProperty(t):s.style.setProperty(t,e))}var M=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Lt=(s,t="var(--lustrous-color-on-surface)",e="var(--lustrous-color-on-surface-variant)",i)=>`background-color: ${s}; color: ${t}; --lustrous-text-muted: ${e};${i?` --lustrous-surface-control: ${i};`:""}`,Ti=s=>Lt(`var(--lustrous-color-${s}-container)`,`var(--lustrous-color-on-${s}-container)`,`var(--lustrous-color-on-${s}-container)`),Fl=z("background",{none:"background-color: transparent;",code:Lt("var(--lustrous-color-code-background)","var(--lustrous-color-code-primary-text)","var(--lustrous-color-code-grey-text)"),surface:Lt("var(--lustrous-color-surface)",void 0,void 0,"var(--lustrous-color-surface-container-high)"),"surface-accent":Lt("var(--lustrous-color-surface-accent)",void 0,void 0,"var(--lustrous-color-surface-bright)"),"surface-bright":Lt("var(--lustrous-color-surface-bright)",void 0,void 0,"var(--lustrous-color-surface-container-high)"),"surface-dim":Lt("var(--lustrous-color-surface-dim)",void 0,void 0,"var(--lustrous-color-surface-bright)"),"surface-inverted":Lt("var(--lustrous-color-on-surface)","var(--lustrous-color-surface)","color-mix(in srgb, var(--lustrous-color-surface) 74%, var(--lustrous-color-on-surface))"),"surface-container":Lt("var(--lustrous-color-surface-container)",void 0,void 0,"var(--lustrous-color-surface-bright)"),"surface-container-low":Lt("var(--lustrous-color-surface-container-low)",void 0,void 0,"var(--lustrous-color-surface-container-high)"),"surface-container-high":Lt("var(--lustrous-color-surface-container-high)",void 0,void 0,"var(--lustrous-color-surface-bright)"),"surface-container-highest":Lt("var(--lustrous-color-surface-container-highest)",void 0,void 0,"var(--lustrous-color-surface-bright)"),"user-bubble":Lt("var(--lustrous-color-user-bubble)","var(--lustrous-color-on-surface)","color-mix(in srgb, var(--lustrous-color-on-surface) 72%, transparent)","var(--lustrous-color-surface-bright)"),"primary-container":Ti("primary"),"tertiary-container":Ti("tertiary"),"error-container":Ti("error"),"positive-container":Ti("positive"),"warning-container":Ti("warning"),"accent-container":Lt("var(--lustrous-color-accent-container)","var(--lustrous-color-on-accent-container)"),"on-surface-low":Lt("var(--lustrous-color-on-surface-low)")}),Ts="1px solid var(--lustrous-color-outline-variant)",jl=`
:host([border]:not([border="false"])) { border: ${Ts}; }
:host([border-block]) { border-block: ${Ts}; }
:host([border-inline]) { border-inline: ${Ts}; }
:host([border-top]) { border-top: ${Ts}; }
:host([border-bottom]) { border-bottom: ${Ts}; }
:host([border-start]) { border-inline-start: ${Ts}; }
:host([border-end]) { border-inline-end: ${Ts}; }
`,Ul=`
:host([shadow]:not([shadow="false"]):not([shadow="2"])) { box-shadow: var(--lustrous-elevation-level1); }
:host([shadow="2"]) { box-shadow: var(--lustrous-elevation-level2); }
`,Vl=`
:host([focus-ring]) {
  outline: none;
}
:host([focus-ring]:not([focus-ring="false"]):focus-visible) {
  outline: var(--lustrous-focus-ring-width) solid currentColor;
}
:host([focus-ring]:not([focus-ring="false"]):not([focus-ring="inset"]):focus-visible) {
  outline-offset: var(--lustrous-focus-ring-offset);
}
:host([focus-ring="inset"]:focus-visible) {
  outline-offset: var(--lustrous-focus-ring-inset-offset);
}
:host([focus-ring="false"]:focus-visible) {
  outline: none;
}
@media ${O.forcedColors} {
  :host([focus-ring]:not([focus-ring="false"]):focus-visible) {
    outline-color: Highlight;
  }
}
`,rr=["auto","clip","hidden","scroll","visible"],ql=new Set(["top","bottom","left","right","start","end","inset"]),jn=new Set(Object.keys(qs));function Kl(s,t){if(typeof s=="string"){if(s==="none")return"0";if(jn.has(s))return`var(--lustrous-space-${s})`;if(s.startsWith("-")&&jn.has(s.slice(1)))return`calc(-1 * var(--lustrous-space-${s.slice(1)}))`}return Te(s,t)}var Un=[["width","width","x"],["height","height","y"],["min-width","min-width","x"],["min-height","min-height","y"],["max-width","max-width","x"],["max-height","max-height","y"],["top","top","y"],["bottom","bottom","y"],["left","left","x"],["right","right","x"],["start","inset-inline-start","x"],["end","inset-inline-end","x"],["inset","inset","x"]],Vn=["block","flex","inline-block","inline-flex","none","grid","inline-grid","inline"],Wl={full:"100%",auto:"auto","fit-content":"fit-content","min-content":"min-content","max-content":"max-content"},Gl=`@media ${O.mobile} {
${W("mobile-display","display",Vn)}
${z("mobile-width",Object.fromEntries(Object.entries(Wl).map(([s,t])=>[s,`width: ${t};`])))}
}`,Yl={center:["center"],top:["top center"],bottom:["bottom center"],start:["center left","center right"],end:["center right","center left"],"top-start":["top left","top right"],"top-end":["top right","top left"],"bottom-start":["bottom left","bottom right"],"bottom-end":["bottom right","bottom left"]},Zl=["fade-through","fast-fade","fade","scale","shared-axis-x","shared-axis-y","fast-shared-axis-y","bottom-sheet","container-transform"],Xl=Zl.map(s=>`:not([animate="${s}"])`).join(""),Jl=[Ge(`:host([animate]:not([animate="false"])${Xl})`,null),":host([animate]) { transform-origin: var(--_lustrous-transform-origin, center); }",...Object.entries(Yl).map(([s,[t,e]])=>`:host([animate="${s}"]) { transform-origin: ${t}; }${e?`
:host([animate="${s}"]:dir(rtl)) { transform-origin: ${e}; }`:""}`),`
@keyframes lustrous-anim-fade-in { from { opacity: 0; } to { opacity: 1; } }
@keyframes lustrous-anim-fade-out { from { opacity: 1; } to { opacity: 0; } }
@keyframes lustrous-anim-scale-in { from { opacity: 0; transform: scale(0.85); } to { opacity: 1; transform: scale(1); } }
@keyframes lustrous-anim-shared-axis-x-start { from { opacity: 0; transform: translateX(-16px); } to { opacity: 1; transform: translateX(0); } }
@keyframes lustrous-anim-shared-axis-x-end { from { opacity: 0; transform: translateX(16px); } to { opacity: 1; transform: translateX(0); } }
@keyframes lustrous-anim-shared-axis-y { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: translateY(0); } }
@keyframes lustrous-anim-bottom-enter { from { opacity: 0; transform: translateY(24px); } to { opacity: 1; transform: translateY(0); } }
@keyframes lustrous-anim-container-transform { from { opacity: 0; transform: scale(0.96); } to { opacity: 1; transform: scale(1); } }

:host([animate="fade-through"]) { animation: lustrous-anim-fade-in var(--lustrous-duration-short50) var(--lustrous-easing-linear) both; }
:host([animate="fast-fade"]) { animation: lustrous-anim-fade-in var(--lustrous-duration-short100) var(--lustrous-easing-linear) both; }
:host([animate="fade"]) { animation: lustrous-anim-fade-in var(--lustrous-duration-short150) var(--lustrous-easing-linear) both; }
:host([animate="fade"][data-ending-style]) {
  animation-name: lustrous-anim-fade-out;
  animation-duration: var(--lustrous-duration-short100);
}
@media (prefers-reduced-motion: reduce) {
  :host([animate="fade"]),
  :host([animate="fade"][data-ending-style]) {
    animation-name: none;
  }
}
:host([animate="scale"]) { animation: lustrous-anim-scale-in var(--lustrous-duration-short150) var(--lustrous-easing-standard) both; }
:host([animate="shared-axis-x"]) { animation: lustrous-anim-shared-axis-x-start var(--lustrous-duration-medium350) var(--lustrous-easing-standard) both; }
:host([animate="shared-axis-x"]:dir(rtl)) { animation-name: lustrous-anim-shared-axis-x-end; }
:host([animate="shared-axis-y"]) { animation: lustrous-anim-shared-axis-y var(--lustrous-duration-medium350) var(--lustrous-easing-standard) both; }
:host([animate="fast-shared-axis-y"]) { animation: lustrous-anim-shared-axis-y var(--lustrous-duration-short200) var(--lustrous-easing-standard) both; }
:host([animate="bottom-sheet"]) { animation: lustrous-anim-bottom-enter var(--lustrous-duration-long450) var(--lustrous-easing-emphasized) both; }
:host([animate="container-transform"]) { animation: lustrous-anim-container-transform var(--lustrous-duration-long450) var(--lustrous-easing-emphasized) both; }
  `].join(`
`),Ql=["fade-through","fast-fade","fade","scale","lateral","shared-axis-x","shared-axis-y","fast-shared-axis-y","bottom","container-transform","fast-spatial","default-spatial","slow-spatial"],tc=Ql.map(s=>`:not([transition="${s}"])`).join(""),ec=`
:host([transition]:not([transition="false"])${tc}) {
  transition-duration: var(--lustrous-duration-short150);
  transition-property: opacity, background-color, border-color, color, fill, stroke, box-shadow;
  transition-timing-function: var(--lustrous-easing-linear);
}
:host([transition="fade-through"]) { transition-duration: var(--lustrous-duration-short50); transition-property: opacity, background-color, border-color, color, box-shadow; transition-timing-function: var(--lustrous-easing-linear); }
:host([transition="fast-fade"]) { transition-duration: var(--lustrous-duration-short100); transition-property: opacity, background-color, border-color, color, box-shadow; transition-timing-function: var(--lustrous-easing-linear); }
:host([transition="fade"]) { transition-duration: var(--lustrous-duration-short150); transition-property: opacity, background-color, border-color, color, box-shadow; transition-timing-function: var(--lustrous-easing-linear); }
:host([transition="scale"]) { transition-duration: var(--lustrous-duration-short150); transition-property: transform, opacity, background-color, box-shadow; transition-timing-function: var(--lustrous-easing-standard); }
:host([transition="lateral"]) { transition-duration: var(--lustrous-duration-medium350); transition-property: transform, width, height, max-width, max-height, flex-grow, inset-inline-start, inset-inline-end, opacity, background-color; transition-timing-function: var(--lustrous-easing-standard); }
:host([transition="shared-axis-x"]), :host([transition="shared-axis-y"]) { transition-duration: var(--lustrous-duration-medium350); transition-property: transform, opacity; transition-timing-function: var(--lustrous-easing-standard); }
:host([transition="fast-shared-axis-y"]) { transition-duration: var(--lustrous-duration-short200); transition-property: transform, opacity; transition-timing-function: var(--lustrous-easing-standard); }
:host([transition="bottom"]) { transition-duration: var(--lustrous-duration-long450); transition-property: transform, opacity; transition-timing-function: var(--lustrous-easing-emphasized); }
:host([transition="container-transform"]) { transition-duration: var(--lustrous-duration-long450); transition-property: transform, width, height, border-radius, opacity, background-color, box-shadow; transition-timing-function: var(--lustrous-easing-emphasized); }
:host([transition="fast-spatial"]) { transition-duration: var(--lustrous-duration-medium350); transition-property: transform, width, height, opacity, background-color, border-color, box-shadow; transition-timing-function: var(--lustrous-easing-spring-standard); }
:host([transition="default-spatial"]) { transition-duration: var(--lustrous-duration-long500); transition-property: transform, width, height, opacity, background-color, border-color, box-shadow; transition-timing-function: var(--lustrous-easing-spring-standard); }
:host([transition="slow-spatial"]) { transition-duration: var(--lustrous-duration-extralong750); transition-property: transform, width, height, opacity, background-color, border-color, box-shadow; transition-timing-function: var(--lustrous-easing-spring-standard); }
@media (prefers-reduced-motion: reduce) {
  :host([transition]) {
    transition-duration: var(--lustrous-duration-instant);
    transition-property: none;
  }
}
`,sc=Un.map(([s,t])=>`:host([${s}]) { ${t}: var(--_lustrous-${s}); }`).join(`
`),wt=[k,f`
    :host {
      display: block;
      min-width: 0;
    }
    :host([align]:not([text-align])) {
      text-align: inherit;
    }
  `,P(W("display","display",Vn),W("position","position",["relative","absolute","fixed","sticky","static"]),Gt("padding"),Gt("margin"),Fl,jl,ro(),Ul,Vl,W("cursor","cursor",["default","pointer","not-allowed","text","move"]),W("overflow","overflow",rr),W("overflow-x","overflow-x",rr),W("overflow-y","overflow-y",rr),Nn(),W("text-align","text-align",["start","end","center","justify","inherit"]),W("white-space","white-space",["normal","nowrap","pre","pre-wrap","pre-line"]),W("overflow-wrap","overflow-wrap",["normal","break-word","anywhere"]),sc,Gl,Fn(),Jl,ec)],A=class extends S{constructor(){super(...arguments),this.border=!1,this.borderBlock=!1,this.borderInline=!1,this.borderTop=!1,this.borderBottom=!1,this.borderStart=!1,this.borderEnd=!1}static{this.styles=wt}willUpdate(t){super.willUpdate(t);for(let[e,,i]of Un){let r=e.replace(/-([a-z])/g,(o,n)=>n.toUpperCase());if(t.has(r)){let o=this[r];F(this,`--_lustrous-${e}`,ql.has(e)?Kl(o,i):Te(o,i))}}}render(){return d`<slot></slot>`}};M([a({reflect:!0})],A.prototype,"padding",void 0);M([a({reflect:!0,attribute:"padding-block"})],A.prototype,"paddingBlock",void 0);M([a({reflect:!0,attribute:"padding-inline"})],A.prototype,"paddingInline",void 0);M([a({reflect:!0,attribute:"padding-top"})],A.prototype,"paddingTop",void 0);M([a({reflect:!0,attribute:"padding-bottom"})],A.prototype,"paddingBottom",void 0);M([a({reflect:!0,attribute:"padding-start"})],A.prototype,"paddingStart",void 0);M([a({reflect:!0,attribute:"padding-end"})],A.prototype,"paddingEnd",void 0);M([a({reflect:!0,attribute:"mobile-padding"})],A.prototype,"mobilePadding",void 0);M([a({reflect:!0,attribute:"mobile-padding-block"})],A.prototype,"mobilePaddingBlock",void 0);M([a({reflect:!0,attribute:"mobile-padding-inline"})],A.prototype,"mobilePaddingInline",void 0);M([a({reflect:!0})],A.prototype,"margin",void 0);M([a({reflect:!0,attribute:"margin-block"})],A.prototype,"marginBlock",void 0);M([a({reflect:!0,attribute:"margin-inline"})],A.prototype,"marginInline",void 0);M([a({reflect:!0,attribute:"margin-top"})],A.prototype,"marginTop",void 0);M([a({reflect:!0,attribute:"margin-bottom"})],A.prototype,"marginBottom",void 0);M([a({reflect:!0,attribute:"margin-start"})],A.prototype,"marginStart",void 0);M([a({reflect:!0,attribute:"margin-end"})],A.prototype,"marginEnd",void 0);M([a({reflect:!0})],A.prototype,"display",void 0);M([a({reflect:!0,attribute:"mobile-display"})],A.prototype,"mobileDisplay",void 0);M([a({reflect:!0})],A.prototype,"position",void 0);M([a({reflect:!0})],A.prototype,"background",void 0);M([a({type:Boolean,reflect:!0})],A.prototype,"border",void 0);M([a({type:Boolean,reflect:!0,attribute:"border-block"})],A.prototype,"borderBlock",void 0);M([a({type:Boolean,reflect:!0,attribute:"border-inline"})],A.prototype,"borderInline",void 0);M([a({type:Boolean,reflect:!0,attribute:"border-top"})],A.prototype,"borderTop",void 0);M([a({type:Boolean,reflect:!0,attribute:"border-bottom"})],A.prototype,"borderBottom",void 0);M([a({type:Boolean,reflect:!0,attribute:"border-start"})],A.prototype,"borderStart",void 0);M([a({type:Boolean,reflect:!0,attribute:"border-end"})],A.prototype,"borderEnd",void 0);M([a({reflect:!0,attribute:"border-radius"})],A.prototype,"borderRadius",void 0);M([a({reflect:!0})],A.prototype,"shadow",void 0);M([a({reflect:!0,attribute:"focus-ring",converter:{fromAttribute:s=>s===null?void 0:s==="false"?!1:s===""||s==="true"?!0:s,toAttribute:s=>s==null?null:s===!1?"false":s===!0?"":String(s)}})],A.prototype,"focusRing",void 0);M([a({reflect:!0})],A.prototype,"cursor",void 0);M([a({reflect:!0})],A.prototype,"overflow",void 0);M([a({reflect:!0,attribute:"overflow-x"})],A.prototype,"overflowX",void 0);M([a({reflect:!0,attribute:"overflow-y"})],A.prototype,"overflowY",void 0);M([a({reflect:!0,attribute:"z-index"})],A.prototype,"zIndex",void 0);M([a({reflect:!0,attribute:"text-align"})],A.prototype,"textAlign",void 0);M([a({reflect:!0,attribute:"white-space"})],A.prototype,"whiteSpace",void 0);M([a({reflect:!0,attribute:"overflow-wrap"})],A.prototype,"overflowWrap",void 0);M([a({reflect:!0})],A.prototype,"width",void 0);M([a({reflect:!0,attribute:"mobile-width"})],A.prototype,"mobileWidth",void 0);M([a({reflect:!0})],A.prototype,"height",void 0);M([a({reflect:!0,attribute:"min-width"})],A.prototype,"minWidth",void 0);M([a({reflect:!0,attribute:"min-height"})],A.prototype,"minHeight",void 0);M([a({reflect:!0,attribute:"max-width"})],A.prototype,"maxWidth",void 0);M([a({reflect:!0,attribute:"max-height"})],A.prototype,"maxHeight",void 0);M([a({reflect:!0})],A.prototype,"top",void 0);M([a({reflect:!0})],A.prototype,"bottom",void 0);M([a({reflect:!0})],A.prototype,"left",void 0);M([a({reflect:!0})],A.prototype,"right",void 0);M([a({reflect:!0})],A.prototype,"start",void 0);M([a({reflect:!0})],A.prototype,"end",void 0);M([a({reflect:!0})],A.prototype,"inset",void 0);M([a({reflect:!0,attribute:"animate",converter:{fromAttribute:s=>s===null||s==="false"?void 0:s===""||s==="true"?"auto":s,toAttribute:s=>s==null||s===!1?null:s===!0||s==="auto"?"":String(s)}})],A.prototype,"animateFrom",void 0);M([a({reflect:!0,attribute:"transition",converter:{fromAttribute:s=>s===null||s==="false"?void 0:s===""||s==="true"?!0:s,toAttribute:s=>s==null||s===!1?null:s===!0?"":String(s)}})],A.prototype,"transition",void 0);M([a({reflect:!0,attribute:"hidden-on"})],A.prototype,"hiddenOn",void 0);M([a({reflect:!0,attribute:"shown-on"})],A.prototype,"shownOn",void 0);A=M([b("lustrous-box")],A);var ct=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},nr=["stretch","flex-start","center","flex-end","baseline"],Gn=P(`:host([grow]) { flex-grow: var(--_lustrous-grow); }
   :host([shrink]) { flex-shrink: var(--_lustrous-shrink); }
   :host([basis]) { flex-basis: var(--_lustrous-basis); }
   :host([order]) { order: var(--_lustrous-order); }`,W("align-self","align-self",nr)),qn=(s,t)=>s==null||s===!1||s==="false"?s===!1||s==="false"?"0":void 0:s===!0||s===""||s==="true"?t:String(s),Ye=class extends A{static{this.styles=[...wt,Gn]}willUpdate(t){if(super.willUpdate(t),t.has("grow")&&F(this,"--_lustrous-grow",qn(this.grow,"1")),t.has("shrink")&&F(this,"--_lustrous-shrink",qn(this.shrink,"1")),t.has("basis")){let e=this.basis;F(this,"--_lustrous-basis",e===void 0?void 0:typeof e=="number"||/^\d+$/.test(e)?`${e}px`:e)}t.has("order")&&F(this,"--_lustrous-order",this.order===void 0?void 0:String(this.order))}};ct([a({reflect:!0})],Ye.prototype,"grow",void 0);ct([a({reflect:!0})],Ye.prototype,"shrink",void 0);ct([a({reflect:!0})],Ye.prototype,"basis",void 0);ct([a({reflect:!0,attribute:"align-self"})],Ye.prototype,"alignSelf",void 0);ct([a({type:Number,reflect:!0})],Ye.prototype,"order",void 0);Ye=ct([b("lustrous-flex-item")],Ye);var Kn=["row","column","row-reverse","column-reverse"],Wn=["flex-start","center","flex-end","space-between","space-around","space-evenly"],ic=[f`
    :host {
      display: flex;
    }
    :host([inline]) {
      display: inline-flex;
    }
  `,P(W("direction","flex-direction",Kn),W("wrap","flex-wrap",["nowrap","wrap","wrap-reverse"]),W("align","align-items",nr),W("justify","justify-content",Wn),Js(),`@media ${O.mobile} {
${z("mobile-direction",Object.fromEntries(Kn.map(s=>[s,`flex-direction: ${s};`])))}
${z("mobile-align",Object.fromEntries(nr.map(s=>[s,`align-items: ${s};`])))}
${z("mobile-justify",Object.fromEntries(Wn.map(s=>[s,`justify-content: ${s};`])))}
}`)],et=class extends Ye{constructor(){super(...arguments),this.inline=!1}static{this.styles=[...wt,Gn,...ic]}};ct([a({reflect:!0})],et.prototype,"direction",void 0);ct([a({reflect:!0,attribute:"mobile-direction"})],et.prototype,"mobileDirection",void 0);ct([a({reflect:!0})],et.prototype,"align",void 0);ct([a({reflect:!0,attribute:"mobile-align"})],et.prototype,"mobileAlign",void 0);ct([a({reflect:!0})],et.prototype,"justify",void 0);ct([a({reflect:!0,attribute:"mobile-justify"})],et.prototype,"mobileJustify",void 0);ct([a({reflect:!0})],et.prototype,"wrap",void 0);ct([a({reflect:!0})],et.prototype,"gap",void 0);ct([a({reflect:!0,attribute:"mobile-gap"})],et.prototype,"mobileGap",void 0);ct([a({reflect:!0,attribute:"row-gap"})],et.prototype,"rowGap",void 0);ct([a({reflect:!0,attribute:"column-gap"})],et.prototype,"columnGap",void 0);ct([a({type:Boolean,reflect:!0})],et.prototype,"inline",void 0);et=ct([b("lustrous-flex")],et);var mt=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Yn=["stretch","start","end","center","baseline","flex-start","flex-end"];function ar(s){if(!(s==null||s===""))return typeof s=="number"||/^\d+$/.test(s)?`repeat(${s}, minmax(0, 1fr))`:s}var oc=[f`
    :host {
      display: grid;
    }
    :host([inline]) {
      display: inline-grid;
    }
    :host([columns]) {
      grid-template-columns: var(--_lustrous-columns);
    }
    :host([rows]) {
      grid-template-rows: var(--_lustrous-rows);
    }
  `,P(W("align","align-items",Yn),W("justify","justify-content",["stretch","start","end","center","space-between","space-around","space-evenly","flex-start","flex-end"]),W("auto-flow","grid-auto-flow",["row","column","row dense","column dense","dense"]),Js(),`@media ${O.mobile} { :host([mobile-columns]) { grid-template-columns: var(--_lustrous-mobile-columns); } ${z("mobile-align",Object.fromEntries(Yn.map(s=>[s,`align-items: ${s};`])))} }`)],Mt=class extends A{constructor(){super(...arguments),this.inline=!1}static{this.styles=[...wt,...oc]}willUpdate(t){super.willUpdate(t),t.has("columns")&&F(this,"--_lustrous-columns",ar(this.columns)),t.has("mobileColumns")&&F(this,"--_lustrous-mobile-columns",ar(this.mobileColumns)),t.has("rows")&&F(this,"--_lustrous-rows",ar(this.rows))}};mt([a({reflect:!0})],Mt.prototype,"columns",void 0);mt([a({reflect:!0,attribute:"mobile-columns"})],Mt.prototype,"mobileColumns",void 0);mt([a({reflect:!0})],Mt.prototype,"rows",void 0);mt([a({reflect:!0})],Mt.prototype,"gap",void 0);mt([a({reflect:!0,attribute:"mobile-gap"})],Mt.prototype,"mobileGap",void 0);mt([a({reflect:!0,attribute:"row-gap"})],Mt.prototype,"rowGap",void 0);mt([a({reflect:!0,attribute:"column-gap"})],Mt.prototype,"columnGap",void 0);mt([a({reflect:!0})],Mt.prototype,"align",void 0);mt([a({reflect:!0,attribute:"mobile-align"})],Mt.prototype,"mobileAlign",void 0);mt([a({reflect:!0})],Mt.prototype,"justify",void 0);mt([a({reflect:!0,attribute:"auto-flow"})],Mt.prototype,"autoFlow",void 0);mt([a({type:Boolean,reflect:!0})],Mt.prototype,"inline",void 0);Mt=mt([b("lustrous-grid")],Mt);var Zn=s=>{if(!(s==null||s===""))return s==="full"?"1 / -1":`span ${s}`},rc=f`
  :host([col-span]),
  :host([col]) {
    grid-column: var(--_lustrous-col);
  }
  :host([row-span]),
  :host([row]) {
    grid-row: var(--_lustrous-row);
  }
`,Qs=class extends A{static{this.styles=[...wt,rc]}willUpdate(t){super.willUpdate(t),(t.has("colSpan")||t.has("col"))&&F(this,"--_lustrous-col",this.col||Zn(this.colSpan)),(t.has("rowSpan")||t.has("row"))&&F(this,"--_lustrous-row",this.row||Zn(this.rowSpan))}};mt([a({reflect:!0,attribute:"col-span"})],Qs.prototype,"colSpan",void 0);mt([a({reflect:!0,attribute:"row-span"})],Qs.prototype,"rowSpan",void 0);mt([a({reflect:!0})],Qs.prototype,"col",void 0);mt([a({reflect:!0})],Qs.prototype,"row",void 0);Qs=mt([b("lustrous-grid-item")],Qs);var St=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Xe="lustrous-sticky-start",ao="data-lustrous-sticky-start";function cr(s,t){s.dispatchEvent(new CustomEvent(Xe,{detail:{active:t,source:s},bubbles:!0,composed:!0}))}function nc(s,t){for(let e=t;e;){if(e===s)return!0;e=(e instanceof Element?e.assignedSlot:null)??e.parentNode??e.host??null}return!1}function Xn(s){if(s==null)return"auto";if(typeof s=="number")return Number.isFinite(s)?`${s}px`:"auto";let t=s.trim();return t?/^-?\d+(?:\.\d+)?$/.test(t)?`${t}px`:t:"auto"}var no="var(--_lustrous-scrim-size, 36px)",Ze=(s,t)=>`linear-gradient(to bottom, ${s?`transparent 0, black min(${no}, var(--_ys, 0px))`:"black 0"}, ${t?`black calc(100% - min(${no}, var(--_ye, 0px))), transparent 100%`:"black 100%"})`,ie=(s,t)=>`linear-gradient(to var(--_x-dir, right), ${s?`transparent 0, black min(${no}, var(--_xs, 0px))`:"black 0"}, ${t?`black calc(100% - min(${no}, var(--_xe, 0px))), transparent 100%`:"black 100%"})`,lr=["auto","hidden","scroll","visible"],yt=class extends A{constructor(){super(...arguments),this.scrim="both",this.scrimSize=36,this.overflowEdgeThreshold=2,this.suppressStartScrim=!1,this.scrollbar="hover",this.compact=!1,this.label="",this.canScrollX=!1,this.canScrollY=!1,this.stickyStartActive=!1,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0,this.stickySources=new Set,this.hasSlottedStickyStart=!1,this.syncViewportFocusVisible=()=>{let t=this.viewport;this.setViewportFocusVisible(!!(t&&t.matches(":focus-visible")))},this.onViewportBlur=()=>{this.setViewportFocusVisible(!1)},this.onStickyStartChange=t=>{let e=t;e.stopPropagation();let i=e.detail?.source??(t.target instanceof Element?t.target:null);i&&(e.detail.active&&i.isConnected?this.stickySources.add(i):this.stickySources.delete(i),this.syncStickyStartState())},this.onSlotChange=t=>{this.scanSlottedStickyStart(t.currentTarget)}}static{this.styles=[...wt,f`
      :host {
        display: flex !important;
        flex-direction: column;
        overflow: hidden !important;
        padding: 0 !important;
        min-height: 0;
      }
      .viewport {
        --_lustrous-scrim-size: 36px;
        --_x-dir: right;
        --_scroll-pad-top: auto;
        --_scroll-pad-bottom: auto;
        scroll-padding-top: var(--_scroll-pad-top);
        scroll-padding-bottom: var(--_scroll-pad-bottom);
        flex: 1 1 auto;
        min-height: 0;
        width: 100%;
        overflow-x: hidden;
        overflow-y: auto;
        overscroll-behavior: contain;
        outline: none;
        scrollbar-width: thin;
        scrollbar-color: transparent transparent;
        transition: scrollbar-color 150ms ease-in-out;
        border-radius: inherit;
      }
      .viewport.scrim-responsive {
        --_lustrous-scrim-size: var(--_lustrous-scrim-size-desktop, 36px);
      }
      @media ${R(O.mobile)} {
        .viewport.scrim-responsive {
          --_lustrous-scrim-size: var(--_lustrous-scrim-size-mobile, 36px);
        }
      }
      /* Route focus-ring to the outer host when the scrollable viewport matches :focus-visible
         so dynamic edge scrims on .viewport never fade the ring. */
      :host([focus-ring]:not([focus-ring="false"]):state(viewport-focus-visible)) {
        outline: var(--lustrous-focus-ring-width) solid currentColor;
      }
      :host([focus-ring]:not([focus-ring="false"]):not([focus-ring="inset"]):state(viewport-focus-visible)) {
        outline-offset: var(--lustrous-focus-ring-offset);
      }
      :host([focus-ring="inset"]:state(viewport-focus-visible)) {
        outline-offset: var(--lustrous-focus-ring-inset-offset);
      }
      :host([focus-ring="false"]:state(viewport-focus-visible)) {
        outline: none;
      }
      :host(:hover) .viewport,
      .viewport:focus-within,
      :host([scrollbar="always"]) .viewport {
        scrollbar-color: var(--lustrous-color-surface-container-highest) transparent;
      }
      .viewport:active {
        scrollbar-color: var(--lustrous-color-outline) transparent;
      }
      :host([scrollbar="hidden"]) .viewport {
        scrollbar-width: none;
      }
      :host([scrollbar="hidden"]) .viewport::-webkit-scrollbar {
        display: none;
      }
      .content {
        display: flex;
        flex-direction: column;
        box-sizing: border-box;
        min-height: 100%;
        width: 100%;
      }
      :host([overflow-x="auto"]) .content,
      :host([overflow-x="scroll"]) .content,
      :host([overflow="auto"]) .content,
      :host([overflow="scroll"]) .content,
      .scroll-x .content {
        min-width: fit-content;
      }
      :host(:dir(rtl)) .viewport {
        --_x-dir: left;
      }
      :host([dir="ltr"]) .viewport {
        --_x-dir: right;
      }
      :host([dir="rtl"]) .viewport {
        --_x-dir: left;
      }
      @media (forced-colors: active) {
        .viewport {
          scrollbar-color: auto;
        }
        :host([focus-ring]:not([focus-ring="false"]):state(viewport-focus-visible)) {
          outline-color: Highlight;
        }
      }
    `,P(W("overflow","overflow",lr).replaceAll(") {",") .viewport {"),W("overflow-x","overflow-x",lr).replaceAll(") {",") .viewport {"),W("overflow-y","overflow-y",lr).replaceAll(") {",") .viewport {"),Gt("padding",".content"),`.viewport.scrim-y-both { mask-image: ${Ze(!0,!0)}; }
       .viewport.scrim-y-start { mask-image: ${Ze(!0,!1)}; }
       .viewport.scrim-y-end { mask-image: ${Ze(!1,!0)}; }
       .viewport.scrim-x-both { mask-image: ${ie(!0,!0)}; }
       .viewport.scrim-x-start { mask-image: ${ie(!0,!1)}; }
       .viewport.scrim-x-end { mask-image: ${ie(!1,!0)}; }
       .viewport.scrim-xy-both { mask-image: ${Ze(!0,!0)}, ${ie(!0,!0)}; mask-composite: intersect; }
       .viewport.scrim-xy-start { mask-image: ${Ze(!0,!1)}, ${ie(!0,!1)}; mask-composite: intersect; }
       .viewport.scrim-xy-end { mask-image: ${Ze(!1,!0)}, ${ie(!1,!0)}; mask-composite: intersect; }
       .viewport.scrim-y-both.sticky-start { mask-image: ${Ze(!1,!0)}; }
       .viewport.scrim-y-start.sticky-start { mask-image: none; }
       .viewport.scrim-xy-both.sticky-start { mask-image: ${Ze(!1,!0)}, ${ie(!0,!0)}; mask-composite: intersect; }
       .viewport.scrim-xy-start.sticky-start { mask-image: ${ie(!0,!1)}; mask-composite: add; }
       @media (max-height: 480px) {
         .viewport.scrim-y-both,
         .viewport.scrim-y-both.sticky-start,
         .viewport.scrim-y-start,
         .viewport.scrim-y-start.sticky-start,
         .viewport.scrim-y-end { mask-image: none; }
         .viewport.scrim-xy-both,
         .viewport.scrim-xy-both.sticky-start { mask-image: ${ie(!0,!0)}; mask-composite: add; }
         .viewport.scrim-xy-start,
         .viewport.scrim-xy-start.sticky-start { mask-image: ${ie(!0,!1)}; mask-composite: add; }
         .viewport.scrim-xy-end { mask-image: ${ie(!1,!0)}; mask-composite: add; }
       }`)]}static get observedAttributes(){return[...super.observedAttributes,"dir"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),t==="dir"&&e!==i&&this.measure()}setViewportFocusVisible(t){let e=this.internals?.states;e&&(t?e.add("viewport-focus-visible"):e.delete("viewport-focus-visible"))}get scrollElement(){return this.viewport}containsOwnStickyAttr(t){if(t.hasAttribute(ao))return!0;if(t.tagName==="LUSTROUS-SCROLLABLE-BOX")return!1;for(let e of t.children)if(this.containsOwnStickyAttr(e))return!0;return!1}syncStickyStartState(){for(let t of this.stickySources)(!t.isConnected||!nc(this,t))&&this.stickySources.delete(t);this.stickyStartActive=this.stickySources.size>0||this.hasSlottedStickyStart}scanSlottedStickyStart(t){let e=t?.assignedElements({flatten:!0})??[];this.hasSlottedStickyStart=e.some(i=>this.containsOwnStickyAttr(i)),this.syncStickyStartState()}syncScrimVars(){let t=this.viewport;if(!t?.style)return;let e=Number.isFinite(this.scrimSize)?Math.max(0,this.scrimSize):36;if(this.mobileScrimSize!==void 0&&Number.isFinite(this.mobileScrimSize)){let i=Math.max(0,this.mobileScrimSize);t.style.removeProperty("--_lustrous-scrim-size"),t.style.setProperty("--_lustrous-scrim-size-desktop",`${e}px`),t.style.setProperty("--_lustrous-scrim-size-mobile",`${i}px`)}else t.style.removeProperty("--_lustrous-scrim-size-desktop"),t.style.removeProperty("--_lustrous-scrim-size-mobile"),t.style.setProperty("--_lustrous-scrim-size",`${e}px`)}connectedCallback(){super.connectedCallback(),this.addEventListener(Xe,this.onStickyStartChange)}disconnectedCallback(){super.disconnectedCallback(),this.removeEventListener(Xe,this.onStickyStartChange),this.setViewportFocusVisible(!1),this.ro?.disconnect()}firstUpdated(t){super.firstUpdated(t),this.syncScrimVars(),this.ro=new ResizeObserver(()=>this.measure()),this.ro.observe(this.viewport),this.ro.observe(this.renderRoot.querySelector(".content")),this.scanSlottedStickyStart(this.renderRoot.querySelector("slot:not([name])")),this.measure()}updated(t){super.updated(t),(t.has("scrimSize")||t.has("mobileScrimSize"))&&this.viewport&&this.syncScrimVars(),t.has("scrollPaddingTop")&&this.viewport?.style&&this.viewport.style.setProperty("--_scroll-pad-top",Xn(this.scrollPaddingTop)),t.has("scrollPaddingBottom")&&this.viewport?.style&&this.viewport.style.setProperty("--_scroll-pad-bottom",Xn(this.scrollPaddingBottom)),(t.has("overflow")||t.has("overflowX")||t.has("overflowY")||t.has("overflowEdgeThreshold"))&&this.measure()}onScroll(){this.measure(),this.dispatchEvent(new Event("scroll"))}measure(){let t=this.viewport;if(!t?.style)return;this.syncStickyStartState();let e=getComputedStyle(t),i=e.overflowY==="auto"||e.overflowY==="scroll",r=e.overflowX==="auto"||e.overflowX==="scroll",o=Math.max(0,Number.isFinite(this.overflowEdgeThreshold)?this.overflowEdgeThreshold:2),n=t.scrollHeight-t.clientHeight,l=t.scrollWidth-t.clientWidth;this.canScrollY=i&&n>o,this.canScrollX=r&&l>o;let h=m=>m<=o?0:m,p=Math.abs(t.scrollLeft);t.style.setProperty("--_ys",`${h(Math.max(0,t.scrollTop))}px`),t.style.setProperty("--_ye",`${h(Math.max(0,n-t.scrollTop))}px`),t.style.setProperty("--_xs",`${h(p)}px`),t.style.setProperty("--_xe",`${h(Math.max(0,l-p))}px`)}get scrimMode(){return this.scrim==="true"?"both":this.scrim==="false"?"none":this.scrim}render(){let t=this.scrimMode,e=`${this.canScrollX?"x":""}${this.canScrollY?"y":""}`,i=t!=="none"&&e?`scrim-${e}-${t}`:"",r=this.mobileScrimSize!==void 0&&Number.isFinite(this.mobileScrimSize)?"scrim-responsive":"",o=this.suppressStartScrim||this.stickyStartActive?"sticky-start":"",n=!!this.label;return d`<div
      part="viewport"
      class="viewport ${i} ${r} ${o} ${this.canScrollX?"scroll-x":""}"
      role=${n?"region":c}
      aria-label=${n?this.label:c}
      tabindex=${this.canScrollX||this.canScrollY?"0":c}
      @scroll=${this.onScroll}
      @focus=${this.syncViewportFocusVisible}
      @blur=${this.onViewportBlur}
      @keydown=${this.syncViewportFocusVisible}
      @pointerdown=${this.syncViewportFocusVisible}
    >
      <div part="content" class="content"><slot @slotchange=${this.onSlotChange}></slot></div>
    </div>`}};St([a({reflect:!0})],yt.prototype,"scrim",void 0);St([a({type:Number,reflect:!0,attribute:"scrim-size"})],yt.prototype,"scrimSize",void 0);St([a({type:Number,reflect:!0,attribute:"mobile-scrim-size"})],yt.prototype,"mobileScrimSize",void 0);St([a({type:Number,attribute:"overflow-edge-threshold"})],yt.prototype,"overflowEdgeThreshold",void 0);St([a({attribute:"scroll-padding-top"})],yt.prototype,"scrollPaddingTop",void 0);St([a({attribute:"scroll-padding-bottom"})],yt.prototype,"scrollPaddingBottom",void 0);St([a({type:Boolean,reflect:!0,attribute:"suppress-start-scrim"})],yt.prototype,"suppressStartScrim",void 0);St([a({reflect:!0})],yt.prototype,"scrollbar",void 0);St([a({type:Boolean,reflect:!0})],yt.prototype,"compact",void 0);St([a()],yt.prototype,"label",void 0);St([I(".viewport")],yt.prototype,"viewport",void 0);St([x()],yt.prototype,"canScrollX",void 0);St([x()],yt.prototype,"canScrollY",void 0);St([x()],yt.prototype,"stickyStartActive",void 0);yt=St([b("lustrous-scrollable-box")],yt);var Ls="position: absolute; width: 1px; height: 1px; margin: -1px; padding: 0; border: 0; overflow: hidden; clip-path: inset(50%); white-space: nowrap;",Yt=R(`.sr-only { ${Ls} }`);var xt=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},ac="linear-gradient(90deg, #000 0%, #000 38%, rgba(0, 0, 0, 0.55) 44%, rgba(0, 0, 0, 0.35) 50%, rgba(0, 0, 0, 0.55) 56%, #000 62%, #000 100%)",lc=`
@keyframes lustrous-text-shimmer-sweep {
  0% {
    mask-position: 100% 0;
  }
  20% {
    animation-timing-function: cubic-bezier(0.5, 0, 0.701732, 0.495819);
    mask-position: 100% 0;
  }
  59.15% {
    animation-timing-function: cubic-bezier(0.302435, 0.381352, 0.55, 0.956352);
    mask-position: 50% 0;
  }
  100% {
    mask-position: 0% 0;
  }
}
@keyframes lustrous-text-shimmer-sweep-rtl {
  0% {
    mask-position: 0% 0;
  }
  20% {
    animation-timing-function: cubic-bezier(0.5, 0, 0.701732, 0.495819);
    mask-position: 0% 0;
  }
  59.15% {
    animation-timing-function: cubic-bezier(0.302435, 0.381352, 0.55, 0.956352);
    mask-position: 50% 0;
  }
  100% {
    mask-position: 100% 0;
  }
}
`;function Jn(s,t){return`${lc}
${s} {
  animation-name: lustrous-text-shimmer-sweep;
  animation-duration: 2s;
  animation-timing-function: var(--lustrous-easing-linear);
  animation-delay: -400ms;
  animation-iteration-count: infinite;
  mask-image: ${ac};
  mask-position: 100% 0;
  mask-repeat: no-repeat;
  mask-size: 260% 100%;
}
${t} {
  animation-name: lustrous-text-shimmer-sweep-rtl;
  mask-position: 0% 0;
}
@media ${O.reducedMotion} {
  ${s},
  ${t} {
    animation: none;
    mask-image: none;
  }
}
@media ${O.forcedColors} {
  ${s},
  ${t} {
    animation: none;
    mask-image: none;
  }
}
`}var Gh=R(Jn(".lustrous-text-shimmer",".lustrous-text-shimmer:dir(rtl)")),cc=Jn(":host([shimmer])",":host([shimmer]:dir(rtl))");function dc(s){let t=qe[s];return[`font-weight: ${t.weight??400};`,`font-variation-settings: ${t.axes??"normal"};`,`letter-spacing: ${t.letterSpacing??"normal"};`,`text-transform: ${t.textTransform??"none"};`].join(" ")}var uc=z("variant",Object.fromEntries(Object.keys(qe).map(s=>[s,Ys(s)]))),hc=z("tone",{default:"color: inherit;",error:"color: var(--lustrous-color-error);",positive:"color: var(--lustrous-color-positive);",warning:"color: var(--lustrous-color-warning);",primary:"color: var(--lustrous-color-primary);",tertiary:"color: var(--lustrous-color-tertiary);"}),rt=class extends S{constructor(){super(...arguments),this.variant="body-medium",this.muted=!1,this.shimmer=!1,this.block=!1,this.visuallyHidden=!1,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0,this.managedHeadingRole=!1,this.managedAriaLevel=!1}static{this.styles=[k,P(`:host { display: inline; margin: 0; ${Ys("body-medium")} }`,uc,hc,":host([muted]) { color: var(--lustrous-text-muted); }",cc,":host([block]), :host([heading]) { display: block; }",z("wrap",{wrap:"white-space: normal;",nowrap:"white-space: nowrap;","pre-wrap":"white-space: pre-wrap;",truncate:"display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;"}),":host([max-lines]) { display: -webkit-box; -webkit-box-orient: vertical; overflow: hidden; -webkit-line-clamp: var(--_lustrous-max-lines); line-clamp: var(--_lustrous-max-lines); }",z("max-lines",{1:"--_lustrous-max-lines: 1;",2:"--_lustrous-max-lines: 2;",3:"--_lustrous-max-lines: 3;"}),W("text-align","text-align",["start","end","center","justify"]),W("overflow-wrap","overflow-wrap",["normal","break-word","anywhere"]),Gt("padding"),Gt("margin"),`@media ${O.mobile} {
${z("variant",Object.fromEntries(Object.entries(Vi).map(([t,e])=>[t,dc(e)])))}
${z("mobile-variant",Object.fromEntries(Object.keys(qe).map(t=>[t,Ys(t)])))}
}`,`:host([visually-hidden]) { ${Ls} }`)]}willUpdate(t){if(super.willUpdate(t),t.has("heading")){let e=this.heading,i=typeof e=="number"&&Number.isInteger(e)&&e>=1&&e<=6?e:void 0,r=typeof this.hasAttribute=="function"&&this.hasAttribute("role")&&this.getAttribute("role")!=="heading";if(this.internals&&(this.internals.role=i&&!r?"heading":null,this.internals.ariaLevel=i&&!r?String(i):null),typeof this.setAttribute=="function")if(i){if(!r){this.getAttribute("role")!=="heading"&&this.setAttribute("role","heading"),this.managedHeadingRole=!0;let o=String(i);this.getAttribute("aria-level")!==o&&this.setAttribute("aria-level",o),this.managedAriaLevel=!0}}else this.managedHeadingRole&&this.getAttribute("role")==="heading"&&this.removeAttribute("role"),this.managedHeadingRole=!1,this.managedAriaLevel&&this.removeAttribute("aria-level"),this.managedAriaLevel=!1}}render(){return d`<slot></slot>`}};xt([a({reflect:!0})],rt.prototype,"variant",void 0);xt([a({reflect:!0,attribute:"mobile-variant"})],rt.prototype,"mobileVariant",void 0);xt([a({reflect:!0})],rt.prototype,"tone",void 0);xt([a({type:Boolean,reflect:!0})],rt.prototype,"muted",void 0);xt([a({type:Boolean,reflect:!0})],rt.prototype,"shimmer",void 0);xt([a({reflect:!0})],rt.prototype,"wrap",void 0);xt([a({type:Number,reflect:!0,attribute:"max-lines"})],rt.prototype,"maxLines",void 0);xt([a({reflect:!0,attribute:"text-align"})],rt.prototype,"textAlign",void 0);xt([a({reflect:!0,attribute:"overflow-wrap"})],rt.prototype,"overflowWrap",void 0);xt([a({type:Boolean,reflect:!0})],rt.prototype,"block",void 0);xt([a({type:Boolean,reflect:!0,attribute:"visually-hidden"})],rt.prototype,"visuallyHidden",void 0);xt([a({type:Number,reflect:!0})],rt.prototype,"heading",void 0);xt([a({reflect:!0})],rt.prototype,"padding",void 0);xt([a({reflect:!0,attribute:"mobile-padding"})],rt.prototype,"mobilePadding",void 0);xt([a({reflect:!0})],rt.prototype,"margin",void 0);rt=xt([b("lustrous-text")],rt);var pc=.4,ea="\\p{Script=Hebrew}\\p{Script=Arabic}\\p{Script=Syriac}\\p{Script=Thaana}\\p{Script=Nko}\\p{Script=Adlam}\\p{Script=Mandaic}\\p{Script=Samaritan}\\uFB1D-\\uFDFF\\uFE70-\\uFEFC",Je=new RegExp(`(?!\\p{Nd})[${ea}]`,"u"),Ht=new RegExp(`(?![${ea}])\\p{L}`,"u"),fc=/^\p{M}$/u,mc=/[\u200B-\u200F\u202A-\u202E\u2060\u2066-\u2069\uFEFF]/gu,bc=/\b(?:https?:\/\/|mailto:|www\.)\S+/giu,gc=/\b[\w.+-]+@[\w.-]+\.[A-Za-z]{2,}\b/gu,vc=/(?:^|(?<=[\s([{"'\u2010-\u2015\u05BE-]))(?:~|\.\.?)?\/[A-Za-z0-9_.-]+(?:\/[A-Za-z0-9_.-]+)+/gu,yc=/\b[A-Za-z0-9_.-]+(?:\/[A-Za-z0-9_.-]+){2,}\b/gu,xc=/\b[A-Za-z]:\\[A-Za-z0-9_.\\-]+/gu,wc=/[-\u05BE\u2010-\u2015/]+/u,Sc=/\/+/u,$c=new Set(["adlm","ae","ar","arc","arz","azb","ckb","dv","fa","glk","he","iw","ji","khw","ks","lrc","mzn","nqo","pnb","prs","ps","sd","skr","syr","ug","ur","yi"]),kc=new Set(["adlm","arab","aran","hebr","mand","nkoo","samr","syrc","thaa"]);function Li(){return typeof globalThis.document<"u"&&globalThis.document.documentElement?.getAttribute("dir")?.toLowerCase()==="rtl"?"rtl":"ltr"}function dr(s){return Je.test(s)}function Cc(s){return Ht.test(s)}function Ac(s){return s.replace(mc,"").replace(bc," ").replace(gc," ").replace(xc," ").replace(vc," ").replace(yc," ")}function lo(s){if(!s)return{rtlWords:0,ltrWords:0};let t=Ac(s).trim();if(!t)return{rtlWords:0,ltrWords:0};let e=0,i=0;for(let r of t.split(/\s+/u)){if(!r)continue;let o=r.includes("/")?r.split(Sc):[r];for(let n of o){if(!n)continue;let l=Je.test(n),h=Ht.test(n);if(l&&h)for(let p of n.split(wc))p&&(Je.test(p)&&(e+=1),Ht.test(p)&&(i+=1));else l?e+=1:h&&(i+=1)}}return{rtlWords:e,ltrWords:i}}function co(s,t){let e=s+t;return e<=0?"neutral":s/e>=pc?"rtl":"ltr"}function oe(s){let{rtlWords:t,ltrWords:e}=lo(s);return co(t,e)}function Zt(s,t){return s==="ltr"||s==="rtl"?s:t??Li()}function Ec(s){if(!s)return;let t=s.trim().replaceAll("_","-").toLowerCase();if(!t)return;let e=t.split("-").filter(Boolean),i=e[0];if(!(!i||!/^[a-z]{2,8}$/u.test(i))){for(let r=1;r<e.length;r+=1){let o=e[r];if(!o||o.length===1)break;if(o.length===4){if(kc.has(o))return"rtl";if(/^[a-z]{4}$/u.test(o))return"ltr"}}return $c.has(i)?"rtl":"ltr"}}function sa(s,t,e){let i=Ec(s),r=oe(t);return r==="neutral"?i??e??Li():i==="rtl"&&dr(t)?"rtl":i==="ltr"&&!dr(t)?"ltr":Zt(r,i??e)}function Rt(s,t){let e=s.codePointAt(t);return e===void 0?"":String.fromCodePoint(e)}function Tc(s){return s===" "||s==="	"}function Ms(s){return s>="0"&&s<="9"}function ia(s,t){if(t===0)return!0;let e=s[t-1]??"",i=s[t]??"";return e===" "||e==="	"||e===`
`||e==="\r"||e==="("||e==="["||e==="{"||e==='"'||e==="'"||i!=="-"&&(e==="-"||e==="\u05BE"||e>="\u2010"&&e<="\u2015")}function ur(s){return s==="@"||s==="#"||s==="$"||s==="/"||s==="~"||s==="."||s==="-"||s==="_"||s==="*"||s==="&"}function Lc(s){return s==="+"||s==="#"||s==="$"||s==="*"||s==="&"||s==="="||s==="~"||s==="^"||s==="\\"}function Mc(s){return s==="."||s==="-"||s===":"||s==="@"||s==="?"||s==="'"||s==="\u2019"}function Qn(s){return!!s&&(Ht.test(s)||Ms(s)||s==="/"||s===":"||s==="_"||s==="-")}function oa(s,t){if(s[t]!=="<")return t;let i=(s[t+1]??"")==="/"?t+2:t+1,r=Rt(s,i);if(!r||!Ht.test(r))return t;let o=i+r.length;for(;o<s.length;){let n=Rt(s,o);if(!n||n===`
`||n==="\r"||n==="<"||Je.test(n))return t;if(n===">")return o+1;o+=n.length}return t}function ra(s,t){let e=Rt(s,t);if(!ur(e)||!ia(s,t))return!1;let i=t;for(;i<s.length;){let r=Rt(s,i);if(!ur(r)){if(r==="{"&&s[t]==="$"){let o=Rt(s,i+1);return!!o&&Ht.test(o)}return!!r&&Ht.test(r)}i+=r.length}return!1}function na(s,t){if(!Ms(s[t]??"")||!ia(s,t))return!1;let e=t;for(;e<s.length&&Ms(s[e]??"");)e+=1;let i=s[e]??"";if(i!=="-"&&i!=="_")return!1;let r=Rt(s,e+1);return!!r&&Ht.test(r)}function aa(s,t){let e=Rt(s,t);return e?Ht.test(e)||e==="<"&&oa(s,t)>t||ra(s,t)?!0:na(s,t):!1}function ta(s,t){let e=oa(s,t);if(e>t)return{end:e,isTechnical:!0};let i=t,r=!1,o=!1,n=!1,l=!1;if(ra(s,t))for(r=!0;i<s.length;){let _=Rt(s,i);if(!ur(_))break;i+=_.length}else na(s,t)&&(o=!0);let h=0,p=0,m=0,g=0,v=-1,$=-1;for(;i<s.length;){let _=Rt(s,i);if(!_||_===`
`||_==="\r"||Je.test(_))break;let q=h+p+m+g;if(Ht.test(_)){l=!0,i+=_.length;continue}if(fc.test(_)||Ms(_)||_==="_"){i+=_.length;continue}if(Lc(_)){n=!0,i+=_.length;continue}if(_==="("){q===0&&(v=i),h+=1,i+=1;continue}if(_==="["){q===0&&(v=i),p+=1,i+=1;continue}if(_==="{"){q===0&&(v=i),m+=1,i+=1;continue}if(_==="<"&&(l||q>0)){q===0&&(v=i),g+=1,i+=1;continue}if(_===")"){if(h===0)break;h-=1,i+=1,h+p+m+g===0&&(v=-1,$=i);continue}if(_==="]"){if(p===0)break;p-=1,i+=1,h+p+m+g===0&&(v=-1,$=i);continue}if(_==="}"){if(m===0)break;m-=1,i+=1,h+p+m+g===0&&(v=-1,$=i);continue}if(_===">"){if(g===0)break;g-=1,i+=1,h+p+m+g===0&&(v=-1,$=i);continue}if(q>0){i+=_.length;continue}if(_==="-"&&s[i+1]==="-"){for(n=!0;s[i]==="-";)i+=1;continue}if(_==="/"){let lt=Rt(s,i+1);if(Qn(lt)){i+=1;continue}(!lt||!Je.test(lt)&&lt!==`
`&&lt!=="\r")&&(i+=1);break}if(Mc(_)){let lt=Rt(s,i+_.length);if(Qn(lt)){i+=_.length;continue}}break}if(h+p+m+g>0&&v>=t&&(i=v),!l||i<=t)return{end:t,isTechnical:!1};let C=s.slice(t,i),T=$>t&&$<=i,D=r||o||T||n||C.endsWith("/")||C.endsWith("_");return{end:i,isTechnical:D}}function Rc(s,t){let e=s[t],i=e==="("?")":e==="["?"]":"";if(!i)return{end:t,isTechnical:!1};let r=1,o=t+1,n=o,l=!1,h=!1;for(;o<s.length&&r>0;){let p=Rt(s,o);if(!p||p===`
`||p==="\r"||Je.test(p))return{end:t,isTechnical:!1};if(Ht.test(p)&&(l=!0),p===e)r+=1;else if(p===i&&(r-=1,r===0)){let m=s.slice(n,o);return l&&uo(m).length>0&&(h=!0),l||o>n&&/^[0-9.\-_ ]+$/u.test(m)?{end:o+1,isTechnical:l?h:!1}:{end:t,isTechnical:!1}}o+=p.length}return{end:t,isTechnical:!1}}function Oc(s,t){if(!Ms(s[t]??""))return t;let e=t;for(;e<s.length;){let r=s[e]??"";if(Ms(r)){e+=1;continue}if((r==="."||r==="-")&&Ms(s[e+1]??"")){e+=1;continue}break}let i=Rt(s,e);return i&&(Je.test(i)||Ht.test(i))?t:e}function _c(s,t){let e=ta(s,t);if(e.end<=t)return{end:t,isTechnical:!1};let i=e.end,r=e.isTechnical;for(;i<s.length;){let o=i;for(;o<s.length&&Tc(s[o]??"");)o+=1;if(o===i||o>=s.length)break;if(aa(s,o)){let h=ta(s,o);if(h.end>o){i=h.end,r=r||h.isTechnical;continue}}let n=s[o];if(n==="("||n==="["){let h=Rc(s,o);if(h.end>o){i=h.end,r=r||h.isTechnical;continue}}let l=Oc(s,o);if(l>o){i=l;continue}break}return{end:i,isTechnical:r}}function uo(s){if(!s||!Ht.test(s))return[];let t=[],e=0;for(;e<s.length;){if(aa(s,e)){let r=_c(s,e);if(r.end>e){r.isTechnical&&t.push({start:e,end:r.end}),e=r.end;continue}}let i=Rt(s,e);e+=i.length||1}return t}function Le(s,t){if(!s)return c;if(t!=="rtl")return s;let e=uo(s);if(e.length===0)return s;let i=[],r=0;for(let o of e)o.start>r&&i.push(s.slice(r,o.start)),i.push(d`<bdi dir="ltr">${s.slice(o.start,o.end)}</bdi>`),r=o.end;return r<s.length&&i.push(s.slice(r)),i}var re=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o};var ti=new WeakSet,ho=new WeakSet,hr=null,Dc="data-lustrous-prose-direction-reset";function la(s){return s instanceof Element&&s.assignedSlot?s.assignedSlot:s instanceof ShadowRoot?s.host:s.parentNode}function da(s){let t=la(s);for(;t;){if(t instanceof Element&&t.hasAttribute(Dc))return null;if(t instanceof HTMLElement&&t.tagName==="LUSTROUS-PROSE-DIRECTION-SCOPE")return t;t=la(t)}return null}function ca(s){let t=s;t.hasConnected&&typeof t.reconnectScope=="function"&&t.reconnectScope()}function Xt(s){let t=new Set;for(let e of s){t.has(e)||(t.add(e),(e.tagName==="LUSTROUS-PROSE-DIRECTION-SCOPE"||e.tagName==="LUSTROUS-PROSE-TEXT")&&ca(e));for(let i of e.querySelectorAll("lustrous-prose-direction-scope, lustrous-prose-text"))t.has(i)||(t.add(i),ca(i))}}var Mi=class extends S{constructor(){super(...arguments),this.alignStart=!1,this.alignWithParent=!1,this.rtlTotal=0,this.ltrTotal=0,this.parentScope=null,this.subscribers=new Set,this.arrivedWithShadowRoot=!!this.shadowRoot,this.hasConnected=!1,this.onSlotChange=()=>{this.syncDirection()}}static{this.styles=[k,f`
      :host {
        display: contents;
      }
    `]}get estimatedDir(){return co(this.rtlTotal,this.ltrTotal)}get effectiveFallback(){return this.fallbackDir==="ltr"||this.fallbackDir==="rtl"?this.fallbackDir:this.parentScope?.effectiveDir??Li()}get resolvedDir(){return Zt(this.estimatedDir,this.effectiveFallback)}get effectiveDir(){return this.getExplicitChildDir()??this.resolvedDir}get childAlignedDir(){let t=this.getExplicitChildDir();return this.alignStart&&(t!==void 0||this.estimatedDir!=="neutral")?this.effectiveDir:null}connectedCallback(){super.connectedCallback(),this.hasConnected=!0,this.connectParentScope(),!!1&&!this.hasUpdated&&!this.arrivedWithShadowRoot&&!this.hasAttribute("defer-hydration")&&this.performUpdate();for(let t of this.querySelectorAll("lustrous-prose-direction-scope, lustrous-prose-text")){let e=t;t!==this&&e.hasConnected&&typeof e.reconnectScope=="function"&&e.reconnectScope()}this.syncDirection()}disconnectedCallback(){super.disconnectedCallback(),this.hasConnected=!1,this.parentUnregister?.(),this.parentUnregister=void 0,this.parentUnsubscribe?.(),this.parentUnsubscribe=void 0,this.parentScope=null}reconnectScope(){this.isConnected&&(this.connectParentScope(),this.syncDirection())}connectParentScope(){let t=da(this);if(t===this.parentScope){this.syncParentRegistration();return}this.parentUnregister?.(),this.parentUnregister=void 0,this.parentUnsubscribe?.(),this.parentUnsubscribe=void 0,this.parentScope=t,this.parentScope&&(this.parentUnsubscribe=this.parentScope.subscribe(()=>{this.syncDirection()})),this.syncParentRegistration()}syncParentRegistration(){this.parentUnregister?.(),this.parentUnregister=void 0,this.isConnected&&this.parentScope&&(this.rtlTotal>0||this.ltrTotal>0)&&(this.parentUnregister=this.parentScope.registerSample(this.rtlTotal,this.ltrTotal))}subscribe(t){return this.subscribers.add(t),()=>{this.subscribers.delete(t)}}registerSample(t,e){if(t===0&&e===0)return()=>{};this.rtlTotal+=t,this.ltrTotal+=e,this.syncParentRegistration(),this.syncDirection();let i=!0;return()=>{i&&(i=!1,this.rtlTotal=Math.max(0,this.rtlTotal-t),this.ltrTotal=Math.max(0,this.ltrTotal-e),this.syncParentRegistration(),this.syncDirection())}}getTargetChild(){return typeof this.firstElementChild>"u"?null:this.firstElementChild}getExplicitChildDir(){let t=this.getTargetChild();if(t&&t.hasAttribute("dir")&&!ti.has(t)){let e=t.getAttribute("dir");if(e==="ltr"||e==="rtl")return e}}hasExplicitChildTextAlign(t){return!!(t.hasAttribute("text-align")||t.style.textAlign&&!ho.has(t))}applyToTarget(){if(!this.isConnected)return;let t=this.resolvedDir,e=this.effectiveDir;this.getAttribute("dir")!==e&&this.setAttribute("dir",e);let i=this.getTargetChild();if(!i)return;if(this.getExplicitChildDir()===void 0&&(ti.add(i),i.getAttribute("dir")!==t)){hr=i;try{i.setAttribute("dir",t)}finally{hr=null}}let o=this.parentScope?.childAlignedDir??null;this.alignWithParent&&!this.hasExplicitChildTextAlign(i)&&o!==null&&o!==e?(ho.add(i),i.style.textAlign="end"):ho.has(i)&&(i.style.removeProperty("text-align"),ho.delete(i))}syncDirection(){this.applyToTarget();let t=this.effectiveDir,e=this.childAlignedDir;if(t!==this.lastNotifiedEffectiveDir||e!==this.lastNotifiedAlignedDir){this.lastNotifiedEffectiveDir=t,this.lastNotifiedAlignedDir=e;for(let i of this.subscribers)i()}}updated(t){super.updated(t),this.syncDirection()}render(){return d`<slot @slotchange=${this.onSlotChange}></slot>`}};re([a({type:Boolean,reflect:!0,attribute:"align-start"})],Mi.prototype,"alignStart",void 0);re([a({type:Boolean,reflect:!0,attribute:"align-with-parent"})],Mi.prototype,"alignWithParent",void 0);re([a({reflect:!0,attribute:"fallback-dir"})],Mi.prototype,"fallbackDir",void 0);Mi=re([b("lustrous-prose-direction-scope")],Mi);var Qe=class extends rt{constructor(){super(...arguments),this.slottedText="",this.hasElementChildren=!1,this.scopeTick=0,this.selfStampedDir=!1,this.hasConnected=!1,this.parentScope=null,this.lastRegisteredRtl=0,this.lastRegisteredLtr=0,this.onSlotChange=()=>{this.readLightDom()}}static{this.styles=[...rt.styles,f`
      :host([data-align-end]:not([text-align])) {
        text-align: end;
      }
      bdi {
        display: inline;
      }
      slot[hidden] {
        display: none !important;
      }
    `]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),t==="dir"&&!this.selfStampedDir&&hr!==this&&(ti.delete(this),this.explicitDir=i==="ltr"||i==="rtl"?i:void 0,this.requestUpdate())}connectedCallback(){if(this.hasAttribute("dir")&&!this.selfStampedDir&&!ti.has(this)){let t=this.getAttribute("dir");(t==="ltr"||t==="rtl")&&(this.explicitDir=t)}super.connectedCallback(),this.hasConnected=!0,this.connectScope(),this.readLightDom(),typeof MutationObserver<"u"&&(this.observer=new MutationObserver(()=>{this.readLightDom()}),this.observer.observe(this,{childList:!0,characterData:!0,subtree:!0}))}disconnectedCallback(){super.disconnectedCallback(),this.hasConnected=!1,this.observer?.disconnect(),this.observer=void 0,this.unregisterSample?.(),this.unregisterSample=void 0,this.lastRegisteredRtl=0,this.lastRegisteredLtr=0,this.unsubscribeScope?.(),this.unsubscribeScope=void 0,this.parentScope=null}reconnectScope(){this.isConnected&&(this.connectScope(),this.updateScopeRegistration(!0),this.syncHostAttributes(),this.requestUpdate())}connectScope(){let t=da(this);t!==this.parentScope&&(this.unregisterSample?.(),this.unregisterSample=void 0,this.lastRegisteredRtl=0,this.lastRegisteredLtr=0,this.unsubscribeScope?.(),this.unsubscribeScope=void 0,this.parentScope=t,this.parentScope&&(this.unsubscribeScope=this.parentScope.subscribe(()=>{this.scopeTick+=1,this.syncHostAttributes()})))}readLightDom(){if(typeof this.childNodes>"u")return;let t=this.textContent??"",e=[...this.childNodes].some(r=>r.nodeType===1),i=t!==this.slottedText;this.slottedText=t,this.hasElementChildren=e,(i||!this.unregisterSample)&&this.updateScopeRegistration(!1),this.syncHostAttributes()}updateScopeRegistration(t){let{rtlWords:e,ltrWords:i}=lo(this.slottedText);!t&&e===this.lastRegisteredRtl&&i===this.lastRegisteredLtr&&(this.unregisterSample!==void 0||e===0&&i===0)||(this.unregisterSample?.(),this.unregisterSample=void 0,this.lastRegisteredRtl=e,this.lastRegisteredLtr=i,this.parentScope&&(e>0||i>0)&&(this.unregisterSample=this.parentScope.registerSample(e,i)))}get effectiveFallback(){return this.fallbackDir==="ltr"||this.fallbackDir==="rtl"?this.fallbackDir:this.parentScope?.effectiveDir??Li()}get resolvedDir(){if(this.explicitDir)return this.explicitDir;let t=this.effectiveFallback;if(this.language)return sa(this.language,this.slottedText,t);let{rtlWords:e,ltrWords:i}=lo(this.slottedText);return Zt(co(e,i),t)}get shouldInlineIsolate(){return typeof this.inlineIsolate=="boolean"?this.inlineIsolate:this.wrap==="truncate"||this.wrap==="nowrap"}syncHostAttributes(){if(!this.isConnected)return;let t=this.shouldInlineIsolate,e=this.resolvedDir;t?this.hasAttribute("dir")&&(this.selfStampedDir=!0,this.removeAttribute("dir"),ti.delete(this),this.selfStampedDir=!1):this.getAttribute("dir")!==e&&(this.selfStampedDir=!0,ti.add(this),this.setAttribute("dir",e),this.selfStampedDir=!1);let i=this.parentScope?.childAlignedDir??null;!t&&this.textAlign===void 0&&i!==null&&i!==e?this.hasAttribute("data-align-end")||this.setAttribute("data-align-end",""):this.hasAttribute("data-align-end")&&this.removeAttribute("data-align-end")}willUpdate(t){super.willUpdate(t),this.scopeTick,this.syncHostAttributes()}updated(t){super.updated(t),this.syncHostAttributes()}render(){let t=this.resolvedDir,e=this.shouldInlineIsolate,r=!this.hasElementChildren&&t==="rtl"&&this.slottedText.length>0&&uo(this.slottedText).length>0?d`${Le(this.slottedText,t)}<slot hidden @slotchange=${this.onSlotChange}></slot>`:d`<slot @slotchange=${this.onSlotChange}></slot>`;return e&&this.slottedText?d`<bdi part="bdi" dir=${t}>${r}</bdi>`:r}};re([a({reflect:!0})],Qe.prototype,"language",void 0);re([a({reflect:!0,attribute:"fallback-dir"})],Qe.prototype,"fallbackDir",void 0);re([a({type:Boolean,reflect:!0,attribute:"inline-isolate"})],Qe.prototype,"inlineIsolate",void 0);re([x()],Qe.prototype,"slottedText",void 0);re([x()],Qe.prototype,"hasElementChildren",void 0);re([x()],Qe.prototype,"scopeTick",void 0);Qe=re([b("lustrous-prose-text")],Qe);var Rs=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o};function Ic(s){let t="s";for(let e of Object.keys(Ws))Math.abs(Ws[e]-s)<Math.abs(Ws[t]-s)&&(t=e);return t}var Ri=new Map,po=new Set;function pp(s){for(let[t,e]of Object.entries(s))Ri.set(t,e),e.directional?po.add(t):po.delete(t)}function fp(){Ri.clear(),po.clear()}function Bc(s){switch(s){case"activity":return u`<polyline points="22 12 18 12 15 21 9 3 6 12 2 12" />`;case"add":return u`<line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" />`;case"addImage":return u`<path d="M19 11V5.5A2 2 0 0 0 17 3.5H5.5a2 2 0 0 0-2 2V17a2 2 0 0 0 2 2H11" /><circle cx="8.5" cy="8.5" r="1.5" /><path d="m3.5 15.5 4.5-4.5 3.5 3.5" /><path d="M17.5 14v6M14.5 17h6" />`;case"archive":return u`<rect x="3.5" y="4" width="17" height="4.5" rx="1" /><path d="M5 8.5v10A1.5 1.5 0 0 0 6.5 20h11a1.5 1.5 0 0 0 1.5-1.5v-10" /><path d="M10 12.5h4" />`;case"arrowBack":return u`<line x1="19.5" y1="12" x2="5" y2="12" /><polyline points="11 6 5 12 11 18" />`;case"arrowCircleDown":return u`<circle cx="12" cy="12" r="9" /><line x1="12" y1="7.5" x2="12" y2="16" /><polyline points="8.5 12.5 12 16 15.5 12.5" />`;case"arrowDownward":return u`<line x1="12" y1="4.5" x2="12" y2="19" /><polyline points="6 13 12 19 18 13" />`;case"arrowDropDown":return u`<polygon points="7.5 10 12 14.5 16.5 10" />`;case"arrowForward":return u`<line x1="4.5" y1="12" x2="19" y2="12" /><polyline points="13 6 19 12 13 18" />`;case"arrowForwardIos":return u`<polyline points="8 3.5 16.5 12 8 20.5" />`;case"arrowOutward":case"ExternalLink":return u`<line x1="6.5" y1="17.5" x2="17.5" y2="6.5" /><polyline points="8 6.5 17.5 6.5 17.5 16" />`;case"arrowUpward":return u`<line x1="12" y1="19.5" x2="12" y2="5" /><polyline points="6 11 12 5 18 11" />`;case"aspectRatio":return u`<rect x="3" y="5" width="18" height="14" rx="2" /><polyline points="6.5 11.5 6.5 8.5 9.5 8.5" /><polyline points="17.5 12.5 17.5 15.5 14.5 15.5" />`;case"attachMoney":return u`<path d="M12 3.5v17" /><path d="M16 7.5c-.6-1.4-2.1-2.3-4-2.3-2.4 0-4 1.3-4 3.1 0 4.2 8 2.3 8 6.6 0 1.8-1.7 3.1-4 3.1-2 0-3.6-1-4.2-2.6" />`;case"avatar":case"person":return u`<circle cx="12" cy="8" r="4" /><path d="M4.5 20.5v-1a5 5 0 0 1 5-5h5a5 5 0 0 1 5 5v1" />`;case"bell":return u`<path d="M18 8.5a6 6 0 0 0-12 0c0 6-2.5 7.5-2.5 7.5h17S18 14.5 18 8.5z" /><path d="M10 19a2 2 0 0 0 4 0" />`;case"bolt":return u`<polygon points="13 3 5.5 13.5 11.5 13.5 10.5 21 18.5 10.5 12.5 10.5" />`;case"book":return u`<path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z" /><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z" />`;case"bookmark":return u`<path d="M6 4h12a1 1 0 0 1 1 1v15.5l-7-4-7 4V5a1 1 0 0 1 1-1z" />`;case"brush":return u`<path d="M9.5 14.5 18.8 5.2a2.1 2.1 0 0 1 3 3L12.5 17.5" /><path d="M9.5 14.5a3.5 3.5 0 0 0-5 3.2c0 1.2-.8 2-1.5 2.3 1.4.5 3.2.5 4.5-.5a3.5 3.5 0 0 0 2-5z" />`;case"building":return u`<rect x="4" y="3" width="16" height="18" rx="2" /><path d="M9 7h2M13 7h2M9 11h2M13 11h2M9 15h2M13 15h2M10 21v-3h4v3" />`;case"calendar":case"event":return u`<rect x="4" y="5" width="16" height="15" rx="2" /><path d="M4 9.5h16M8.5 3v4M15.5 3v4" /><rect x="13" y="13" width="3.5" height="3.5" rx="0.5" />`;case"cancel":return u`<circle cx="12" cy="12" r="9" /><line x1="9" y1="9" x2="15" y2="15" /><line x1="15" y1="9" x2="9" y2="15" />`;case"check":return u`<polyline points="20 6 9 17 4 12" />`;case"checkBox":return u`<rect x="4" y="4" width="16" height="16" rx="2.5" /><polyline points="8 12 11 15 16.5 9.5" />`;case"checkBoxOutlineBlank":return u`<rect x="4" y="4" width="16" height="16" rx="2.5" />`;case"checkCircle":return u`<circle cx="12" cy="12" r="9" /><polyline points="16 9.5 10.5 15 8 12.5" />`;case"checkSmall":return u`<polyline points="17 8.5 10.5 15 7 11.5" />`;case"chevronDown":return u`<polyline points="6 9 12 15 18 9" />`;case"chevronLeft":return u`<polyline points="15 6 9 12 15 18" />`;case"chevronRight":return u`<polyline points="9 6 15 12 9 18" />`;case"chevronRightAlt":return u`<polyline points="10 7 15 12 10 17" />`;case"chevronUp":return u`<polyline points="18 15 12 9 6 15" />`;case"clock":return u`<circle cx="12" cy="12" r="9" /><polyline points="12 7 12 12 15.5 14" />`;case"close":return u`<line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" />`;case"cloud":return u`<path d="M7 18.5a4.5 4.5 0 0 1-.6-8.96A6 6 0 0 1 18 9.5a4 4 0 0 1 0 9z" />`;case"cloudDone":return u`<path d="M7 18.5a4.5 4.5 0 0 1-.6-8.96A6 6 0 0 1 18 9.5a4 4 0 0 1 0 9z" /><polyline points="9.5 13.5 11.5 15.5 15 12" />`;case"cloudOff":return u`<path d="M7 18.5a4.5 4.5 0 0 1-.6-8.96A6 6 0 0 1 18 9.5a4 4 0 0 1 0 9z" /><line x1="4" y1="4" x2="20" y2="20" />`;case"code":return u`<polyline points="16 18 22 12 16 6" /><polyline points="8 6 2 12 8 18" />`;case"codeOff":return u`<polyline points="8 7 3 12 8 17" /><polyline points="16 7 21 12 16 17" /><line x1="4" y1="3" x2="20" y2="21" />`;case"compass":case"explore":return u`<circle cx="12" cy="12" r="9" /><polygon points="16.2 7.8 14 14 7.8 16.2 10 10" />`;case"contrast":return u`<circle cx="12" cy="12" r="8.5" /><path d="M12 3.5a8.5 8.5 0 0 0 0 17z" fill="currentColor" stroke="none" />`;case"copy":return u`<rect x="9" y="9" width="12" height="12" rx="2" /><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />`;case"cropLandscape":return u`<rect x="3.5" y="6" width="17" height="12" rx="2" />`;case"cropPortrait":return u`<rect x="6" y="3.5" width="12" height="17" rx="2" />`;case"cropSquare":return u`<rect x="4.5" y="4.5" width="15" height="15" rx="2" />`;case"darkMode":return u`<path d="M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5z" />`;case"database":return u`<ellipse cx="12" cy="6" rx="7.5" ry="2.5" /><path d="M4.5 6v12c0 1.4 3.4 2.5 7.5 2.5s7.5-1.1 7.5-2.5V6" /><path d="M4.5 12c0 1.4 3.4 2.5 7.5 2.5s7.5-1.1 7.5-2.5" />`;case"delete":return u`<polyline points="4.5 6.5 19.5 6.5" /><path d="M8.5 6.5V4.5a1 1 0 0 1 1-1h5a1 1 0 0 1 1 1v2" /><path d="M6.5 6.5l1 13a1.5 1.5 0 0 0 1.5 1.4h6a1.5 1.5 0 0 0 1.5-1.4l1-13" /><line x1="10" y1="11" x2="10" y2="16.5" /><line x1="14" y1="11" x2="14" y2="16.5" />`;case"devices":return u`<path d="M4 16V6.5A1.5 1.5 0 0 1 5.5 5h12A1.5 1.5 0 0 1 19 6.5V8" /><path d="M2.5 19h11" /><rect x="16" y="10" width="5.5" height="9" rx="1.25" />`;case"docs":return u`<rect x="4.5" y="3" width="15" height="18" rx="2" /><line x1="8" y1="8" x2="16" y2="8" /><line x1="8" y1="12" x2="16" y2="12" /><line x1="8" y1="16" x2="13" y2="16" />`;case"domain":return u`<path d="M3.5 20.5V4.5a1 1 0 0 1 1-1h7a1 1 0 0 1 1 1v16" /><path d="M12.5 8.5h7a1 1 0 0 1 1 1v11" /><line x1="2.5" y1="20.5" x2="21.5" y2="20.5" /><path d="M7 7.5h2M7 11.5h2M7 15.5h2M15.5 12.5h2M15.5 16.5h2" />`;case"download":return u`<line x1="12" y1="4" x2="12" y2="15.5" /><polyline points="7.5 11 12 15.5 16.5 11" /><path d="M5 15v3.5A1.5 1.5 0 0 0 6.5 20h11a1.5 1.5 0 0 0 1.5-1.5V15" />`;case"draw":case"edit":return u`<path d="M4 20h4L18.5 9.5a2.12 2.12 0 0 0-3-3L5 17z" /><line x1="14" y1="8" x2="17" y2="11" />`;case"encrypted":return u`<path d="M12 3 4.5 6v5.5c0 4.7 3.2 8.4 7.5 9.5 4.3-1.1 7.5-4.8 7.5-9.5V6z" /><rect x="9" y="11" width="6" height="5" rx="1" /><path d="M10 11V9.5a2 2 0 0 1 4 0V11" />`;case"error":return u`<circle cx="12" cy="12" r="9" /><line x1="12" y1="7.5" x2="12" y2="12.75" /><circle cx="12" cy="16.25" r="0.85" fill="currentColor" stroke="none" />`;case"extension":return u`<path d="M5 8.5a1.5 1.5 0 0 1 1.5-1.5H10V6a2 2 0 1 1 4 0v1h3.5A1.5 1.5 0 0 1 19 8.5V12h-1a2 2 0 1 0 0 4h1v3.5a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 5 19.5v-3.5h1a2 2 0 1 0 0-4H5z" />`;case"favorite":return u`<path d="M12 20.2 4.9 13.4a4.8 4.8 0 0 1 6.8-6.8L12 6.9l.3-.3a4.8 4.8 0 0 1 6.8 6.8z" />`;case"features":return u`<rect x="3.5" y="3.5" width="7" height="7" rx="1.5" /><circle cx="17" cy="7" r="3.5" /><rect x="3.5" y="13.5" width="7" height="7" rx="1.5" /><path d="M17 13.5v7M13.5 17h7" />`;case"filter":case"filterAlt":return u`<path d="M4 5h16l-6 7.5V19l-4-2v-4.5z" />`;case"filterList":return u`<line x1="4" y1="7" x2="20" y2="7" /><line x1="7" y1="12" x2="17" y2="12" /><line x1="10" y1="17" x2="14" y2="17" />`;case"finance":return u`<line x1="18" y1="20" x2="18" y2="10" /><line x1="12" y1="20" x2="12" y2="4" /><line x1="6" y1="20" x2="6" y2="14" />`;case"flag":return u`<path d="M5.5 21V4" /><path d="M5.5 4.5h11l-2 4 2 4h-11" />`;case"folder":return u`<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z" />`;case"folderOpen":return u`<path d="M3.5 18.5V6A1.5 1.5 0 0 1 5 4.5h4.5l2 2.5H19A1.5 1.5 0 0 1 20.5 8.5V10" /><path d="M3.5 18.5L6 11h16l-2.5 7.5z" />`;case"formatBold":return u`<path d="M7.5 4.5h6a3.75 3.75 0 0 1 0 7.5h-6V4.5z" /><path d="M7.5 12h7a4 4 0 0 1 0 8h-7v-8z" />`;case"formatItalic":return u`<line x1="10" y1="4.5" x2="18" y2="4.5" /><line x1="6" y1="19.5" x2="14" y2="19.5" /><line x1="14.5" y1="4.5" x2="9.5" y2="19.5" />`;case"formatListBulleted":return u`<circle cx="5" cy="6.5" r="1.2" fill="currentColor" stroke="none" /><circle cx="5" cy="12" r="1.2" fill="currentColor" stroke="none" /><circle cx="5" cy="17.5" r="1.2" fill="currentColor" stroke="none" /><line x1="9.5" y1="6.5" x2="20" y2="6.5" /><line x1="9.5" y1="12" x2="20" y2="12" /><line x1="9.5" y1="17.5" x2="20" y2="17.5" />`;case"formatListNumbered":return u`<line x1="10" y1="6.5" x2="20" y2="6.5" /><line x1="10" y1="12" x2="20" y2="12" /><line x1="10" y1="17.5" x2="20" y2="17.5" /><path d="M4.5 5.2h1.3v3.6M4.3 8.8h2" /><path d="M4.2 10.8h2a1 1 0 0 1 0 1.6l-2 1.6h2.3" /><path d="M4.2 16h2a.9.9 0 0 1 0 1.5.9.9 0 0 1 0 1.5h-2" />`;case"formatUnderlined":return u`<path d="M7 4.5v6.5a5 5 0 0 0 10 0V4.5" /><line x1="5" y1="19.5" x2="19" y2="19.5" />`;case"globe":case"language":return u`<circle cx="12" cy="12" r="8.5" /><path d="M3.5 12h17" /><path d="M12 3.5c2.3 2.4 3.5 5.2 3.5 8.5s-1.2 6.1-3.5 8.5c-2.3-2.4-3.5-5.2-3.5-8.5s1.2-6.1 3.5-8.5z" />`;case"grid":return u`<rect x="3" y="3" width="7" height="7" rx="1.5" /><rect x="14" y="3" width="7" height="7" rx="1.5" /><rect x="14" y="14" width="7" height="7" rx="1.5" /><rect x="3" y="14" width="7" height="7" rx="1.5" />`;case"group":case"users":return u`<circle cx="9" cy="8.5" r="3.5" /><path d="M2.5 20v-1a5 5 0 0 1 5-5h3a5 5 0 0 1 5 5v1" /><path d="M15.5 5.2a3.5 3.5 0 0 1 0 6.6" /><path d="M18.5 14.3a5 5 0 0 1 3 4.7v1" />`;case"groups":return u`<circle cx="12" cy="7.5" r="2.75" /><path d="M7.5 19v-1.5a4.5 4.5 0 0 1 9 0V19" /><circle cx="5.5" cy="9.5" r="2" /><path d="M2.5 19v-1a3 3 0 0 1 3-3" /><circle cx="18.5" cy="9.5" r="2" /><path d="M21.5 19v-1a3 3 0 0 0-3-3" />`;case"headset":return u`<path d="M3 18v-6a9 9 0 0 1 18 0v6" /><path d="M21 19a2 2 0 0 1-2 2h-1a2 2 0 0 1-2-2v-3a2 2 0 0 1 2-2h3zM3 19a2 2 0 0 0 2 2h1a2 2 0 0 0 2-2v-3a2 2 0 0 0-2-2H3z" />`;case"helpOutline":return u`<circle cx="12" cy="12" r="9" /><path d="M9.6 9.6a2.5 2.5 0 1 1 3.4 2.3c-.6.3-1 .9-1 1.6v.4" /><circle cx="12" cy="16.75" r="0.85" fill="currentColor" stroke="none" />`;case"hideImage":return u`<path d="M20.5 16.5V6a2 2 0 0 0-2-2H8" /><path d="M4.5 4.9A2 2 0 0 0 3.5 6.7V18a2 2 0 0 0 2 2h11.3a2 2 0 0 0 1.8-1" /><path d="M3.5 16l4.5-4.5 3 3" /><line x1="3" y1="3" x2="21" y2="21" />`;case"home":return u`<path d="M4 10.5 12 3.5l8 7V20a1 1 0 0 1-1 1h-4.5v-6h-5v6H5a1 1 0 0 1-1-1z" />`;case"hourglassEmpty":return u`<path d="M7 3.5h10M7 20.5h10" /><path d="M8 3.5v3a4 4 0 0 0 1.6 3.2L12 12l2.4-2.3A4 4 0 0 0 16 6.5v-3" /><path d="M8 20.5v-3a4 4 0 0 1 1.6-3.2L12 12l2.4 2.3a4 4 0 0 1 1.6 3.2v3" />`;case"info":return u`<circle cx="12" cy="12" r="9" /><line x1="12" y1="16" x2="12" y2="11.5" /><circle cx="12" cy="8.25" r="0.85" fill="currentColor" stroke="none" />`;case"keyboard":return u`<rect x="2.5" y="5.5" width="19" height="13" rx="2" /><path d="M6.5 9.5h1M10 9.5h1M13.5 9.5h1M17 9.5h.5M6.5 12.5h1M10 12.5h1M13.5 12.5h1M17 12.5h.5M8 15.5h8" />`;case"label":return u`<path d="M3.5 7A1.5 1.5 0 0 1 5 5.5h10a1.5 1.5 0 0 1 1.2.6l4.3 5.9-4.3 5.9a1.5 1.5 0 0 1-1.2.6H5A1.5 1.5 0 0 1 3.5 17z" />`;case"layers":return u`<polygon points="12 2 2 7 12 12 22 7 12 2" /><polyline points="2 12 12 17 22 12" /><polyline points="2 17 12 22 22 17" />`;case"lightbulb":return u`<path d="M9 18h6M10 21h4" /><path d="M12 3a6 6 0 0 0-3.6 10.8c.7.6 1.1 1.4 1.1 2.2v.5h5V16c0-.8.4-1.6 1.1-2.2A6 6 0 0 0 12 3z" />`;case"lightMode":return u`<circle cx="12" cy="12" r="4" /><path d="M12 3v2M12 19v2M3 12h2M19 12h2M5.6 5.6l1.4 1.4M17 17l1.4 1.4M18.4 5.6 17 7M7 17l-1.4 1.4" />`;case"link":return u`<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" /><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" />`;case"locationOn":case"place":return u`<path d="M12 21.5s-6.5-6.2-6.5-11.5a6.5 6.5 0 0 1 13 0c0 5.3-6.5 11.5-6.5 11.5z" /><circle cx="12" cy="10" r="2.5" />`;case"lock":return u`<rect x="5" y="10.5" width="14" height="10" rx="2" /><path d="M8 10.5V7.5a4 4 0 0 1 8 0v3" /><circle cx="12" cy="15.5" r="1" fill="currentColor" stroke="none" />`;case"mail":return u`<rect x="3" y="5" width="18" height="14" rx="2" /><polyline points="3.5 6 12 12.5 20.5 6" />`;case"megaphone":return u`<path d="m3 11 18-5v12L3 14v-3z" /><path d="M11.6 16.8a3 3 0 1 1-5.8-1.6" />`;case"menu":return u`<line x1="4" y1="7" x2="20" y2="7" /><line x1="4" y1="12" x2="20" y2="12" /><line x1="4" y1="17" x2="20" y2="17" />`;case"menuBook":return u`<path d="M12 6.5C10.5 5.3 8.3 4.5 6 4.5c-1.1 0-2.1.2-3 .5v13c.9-.3 1.9-.5 3-.5 2.3 0 4.5.8 6 2" /><path d="M12 6.5c1.5-1.2 3.7-2 6-2 1.1 0 2.1.2 3 .5v13c-.9-.3-1.9-.5-3-.5-2.3 0-4.5.8-6 2V6.5z" />`;case"mic":return u`<rect x="9" y="3" width="6" height="11.5" rx="3" /><path d="M6 11.5a6 6 0 0 0 12 0" /><path d="M12 17.5V21" />`;case"micOff":return u`<path d="M15 10.5V6a3 3 0 0 0-5.6-1.5" /><path d="M9 9v2.5a3 3 0 0 0 4.6 2.5" /><path d="M18 11.5a6 6 0 0 1-.7 2.8M6 11.5a6 6 0 0 0 9.4 4.9" /><path d="M12 17.5V21" /><line x1="4" y1="4" x2="20" y2="20" />`;case"modeAuto":return u`<circle cx="12" cy="12" r="8.5" /><path d="M9 16l3-8 3 8" /><line x1="10" y1="13.5" x2="14" y2="13.5" />`;case"moreHoriz":return u`<circle cx="5.5" cy="12" r="1.4" fill="currentColor" stroke="none" /><circle cx="12" cy="12" r="1.4" fill="currentColor" stroke="none" /><circle cx="18.5" cy="12" r="1.4" fill="currentColor" stroke="none" />`;case"moreVert":return u`<circle cx="12" cy="5.5" r="1.4" fill="currentColor" stroke="none" /><circle cx="12" cy="12" r="1.4" fill="currentColor" stroke="none" /><circle cx="12" cy="18.5" r="1.4" fill="currentColor" stroke="none" />`;case"networkNode":return u`<circle cx="18" cy="5" r="2.75" /><circle cx="6" cy="12" r="2.75" /><circle cx="18" cy="19" r="2.75" /><line x1="8.5" y1="13.4" x2="15.5" y2="17.6" /><line x1="15.5" y1="6.4" x2="8.5" y2="10.6" />`;case"newReleases":return u`<polygon points="12 2.5 14.7 4.7 18.2 4.3 19.3 7.7 21.5 10.3 20.1 13.5 21.1 16.9 17.8 18.3 16.4 21.5 12.9 20.5 9.7 21.5 7.1 19.3 3.7 18.2 4.3 14.7 2.5 12 4.7 9.3 4.3 5.8 7.7 4.7 9.7 2.5 12 4.2" /><line x1="12" y1="8" x2="12" y2="13" /><circle cx="12" cy="16" r="0.95" fill="currentColor" stroke="none" />`;case"note":return u`<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" /><polyline points="14 2 14 8 20 8" /><line x1="8" y1="13" x2="16" y2="13" /><line x1="8" y1="17" x2="13" y2="17" />`;case"notes":return u`<line x1="4" y1="7" x2="20" y2="7" /><line x1="4" y1="12" x2="20" y2="12" /><line x1="4" y1="17" x2="14" y2="17" />`;case"openInNew":return u`<path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" /><polyline points="15 3 21 3 21 9" /><line x1="10" y1="14" x2="21" y2="3" />`;case"package":return u`<path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z" /><polyline points="3.3 7 12 12 20.7 7" /><line x1="12" y1="22" x2="12" y2="12" />`;case"palette":return u`<path d="M12 3a9 9 0 0 0 0 18 1.8 1.8 0 0 0 1.8-1.8c0-.5-.2-.9-.5-1.2-.3-.3-.4-.7-.4-1.1a1.8 1.8 0 0 1 1.8-1.8H16a5 5 0 0 0 5-5c0-4-4-7.1-9-7.1z" /><circle cx="7.5" cy="11.5" r="1.1" fill="currentColor" stroke="none" /><circle cx="10" cy="7.5" r="1.1" fill="currentColor" stroke="none" /><circle cx="14.5" cy="7.5" r="1.1" fill="currentColor" stroke="none" /><circle cx="16.8" cy="11" r="1.1" fill="currentColor" stroke="none" />`;case"pause":return u`<line x1="9" y1="6" x2="9" y2="18" /><line x1="15" y1="6" x2="15" y2="18" />`;case"pauseCircle":return u`<circle cx="12" cy="12" r="9" /><line x1="10" y1="9" x2="10" y2="15" /><line x1="14" y1="9" x2="14" y2="15" />`;case"personAlert":return u`<circle cx="9.5" cy="8" r="3.75" /><path d="M3 20v-1a4.75 4.75 0 0 1 4.75-4.75h3.5A4.75 4.75 0 0 1 16 19v1" /><line x1="19.5" y1="7.5" x2="19.5" y2="12.5" /><circle cx="19.5" cy="15.75" r="0.95" fill="currentColor" stroke="none" />`;case"phone":return u`<path d="M5 4h3.5l1.5 4-2 1.5a11 11 0 0 0 6.5 6.5l1.5-2 4 1.5V19a1.5 1.5 0 0 1-1.6 1.5A16 16 0 0 1 3.5 5.6 1.5 1.5 0 0 1 5 4z" />`;case"photo":case"picture":return u`<rect x="3.5" y="3.5" width="17" height="17" rx="2.5" /><circle cx="9" cy="9" r="1.75" /><path d="m3.5 17 5-5 4 4 2.5-2.5 5.5 5.5" />`;case"photoCamera":return u`<path d="M20.5 19a1.5 1.5 0 0 1-1.5 1.5H5A1.5 1.5 0 0 1 3.5 19V8.5A1.5 1.5 0 0 1 5 7h2.5L9 4.5h6L16.5 7H19a1.5 1.5 0 0 1 1.5 1.5z" /><circle cx="12" cy="13.5" r="3.5" />`;case"photoLibrary":return u`<rect x="7" y="3.5" width="13.5" height="13.5" rx="2" /><path d="M3.5 7.5V19A1.5 1.5 0 0 0 5 20.5h11.5" /><path d="m9.5 14 3-3.5 2.5 2.8 2-2.3 2 3" />`;case"pin":return u`<path d="M9 3.5h6l-1 5.5 3.5 3.5v1.5h-11V12.5L10 9z" /><line x1="12" y1="14" x2="12" y2="20.5" />`;case"play":case"playArrow":return u`<path d="M8 5.5v13a1 1 0 0 0 1.5.86l10-6.5a1 1 0 0 0 0-1.72l-10-6.5A1 1 0 0 0 8 5.5z" />`;case"playCircle":return u`<circle cx="12" cy="12" r="9" /><path d="M10 8.5v7l5.5-3.5z" />`;case"plug":return u`<path d="M12 22v-5M9 8V2M15 8V2" /><path d="M18 8v5a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V8Z" />`;case"progressActivity":return u`<path d="M21 12a9 9 0 1 1-9-9" />`;case"provisional":return u`<circle cx="12" cy="12" r="8.5" /><path d="M12 3.5a8.5 8.5 0 0 1 0 17z" fill="currentColor" stroke="none" />`;case"redo":return u`<polyline points="16 5 20 9 16 13" /><path d="M20 9H10a5.5 5.5 0 0 0 0 11h5" />`;case"refresh":return u`<polyline points="23 4 23 10 17 10" /><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10" />`;case"remove":return u`<line x1="5" y1="12" x2="19" y2="12" />`;case"replay":return u`<polyline points="12.5 2.5 9 5.5 12.5 8.5" /><path d="M9 5.5h3a7 7 0 1 1-6.5 4.4" />`;case"rocketLaunch":return u`<path d="M14.5 9.5c3-3 5.5-5.5 5.5-5.5s-2.5 2.5-5.5 5.5" /><path d="M12 15 9 12c2.2-4.5 6-7.5 11-8-.5 5-3.5 8.8-8 11z" /><path d="M9 12 5.5 13 4 15.5l3.5.5M12 15l-1 3.5-2.5 1.5-.5-3.5" /><path d="M5.5 18.5c-1 1-1.5 2-1.5 2s1-.5 2-1.5" />`;case"route":return u`<circle cx="6" cy="18.5" r="2.5" /><circle cx="18" cy="5.5" r="2.5" /><path d="M8.5 18.5H16a3 3 0 0 0 0-6.5H8a3 3 0 0 1 0-6.5h7.5" />`;case"scale":return u`<line x1="12" y1="3" x2="12" y2="21" /><path d="M5 7h14" /><path d="M5 7 2.5 13h5L5 7Z" /><path d="M19 7l-2.5 6h5L19 7Z" /><line x1="8" y1="21" x2="16" y2="21" />`;case"science":return u`<path d="M9.5 3.5h5M10.5 3.5v6L5.2 18.2A1.5 1.5 0 0 0 6.5 20.5h11a1.5 1.5 0 0 0 1.3-2.3L13.5 9.5v-6" /><path d="M7.5 15h9" />`;case"search":return u`<circle cx="11" cy="11" r="7" /><line x1="20" y1="20" x2="16" y2="16" />`;case"sell":return u`<path d="M3.5 12.6V4.5a1 1 0 0 1 1-1h8.1a1 1 0 0 1 .7.3l7.4 7.4a1 1 0 0 1 0 1.4l-8.1 8.1a1 1 0 0 1-1.4 0l-7.4-7.4a1 1 0 0 1-.3-.7z" /><circle cx="8" cy="8" r="1.5" />`;case"send":return u`<path d="M3.5 19.5 20.5 12 3.5 4.5 6.5 12z" /><line x1="6.5" y1="12" x2="13.5" y2="12" />`;case"settings":case"settingsAlt":return u`<circle cx="12" cy="12" r="3" /><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.6.77 1.02 1.51 1H21a2 2 0 1 1 0 4h-.09c-.74.02-1.25.44-1.51 1z" />`;case"share":return u`<circle cx="6" cy="6" r="2.5" /><circle cx="18" cy="6" r="2.5" /><circle cx="12" cy="18" r="2.5" /><path d="M8.5 6h7M7.3 8.2l3.4 7.6M16.7 8.2l-3.4 7.6" />`;case"share2":return u`<path d="M12 15V3.5" /><polyline points="7.5 8 12 3.5 16.5 8" /><path d="M7 11H6a1.5 1.5 0 0 0-1.5 1.5v6A1.5 1.5 0 0 0 6 20h12a1.5 1.5 0 0 0 1.5-1.5v-6A1.5 1.5 0 0 0 18 11h-1" />`;case"shield":return u`<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />`;case"shuffle":return u`<polyline points="16 4 20 4 20 8" /><line x1="4" y1="20" x2="20" y2="4" /><polyline points="20 16 20 20 16 20" /><line x1="14.5" y1="14.5" x2="20" y2="20" /><line x1="4" y1="4" x2="9.5" y2="9.5" />`;case"sideNav":case"collapseEnd":return u`<rect x="3.5" y="4.5" width="17" height="15" rx="2.5" /><line x1="9.5" y1="4.5" x2="9.5" y2="19.5" />`;case"skipNext":return u`<polygon points="5.5 6 14.5 12 5.5 18" /><line x1="18" y1="6" x2="18" y2="18" />`;case"skipPrevious":return u`<line x1="6" y1="6" x2="6" y2="18" /><polygon points="18.5 6 9.5 12 18.5 18" />`;case"sliders":return u`<line x1="4" y1="6" x2="20" y2="6" /><line x1="4" y1="12" x2="20" y2="12" /><line x1="4" y1="18" x2="20" y2="18" /><circle cx="9" cy="6" r="2" fill="var(--lustrous-color-surface-bright)" /><circle cx="15" cy="12" r="2" fill="var(--lustrous-color-surface-bright)" /><circle cx="10" cy="18" r="2" fill="var(--lustrous-color-surface-bright)" />`;case"star":return u`<polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2" />`;case"stop":return u`<rect x="6" y="6" width="12" height="12" rx="2" />`;case"subdirectoryArrowRight":return u`<path d="M6 4v8.5a2.5 2.5 0 0 0 2.5 2.5H19" /><polyline points="15 11 19 15 15 19" />`;case"subtitles":return u`<rect x="3.5" y="5" width="17" height="14" rx="2.5" /><path d="M7 12.5h3M12.5 12.5H17M7 16h7M16.5 16h.5" />`;case"sync":return u`<path d="M19.5 12a7.5 7.5 0 0 1-12.9 5.2" /><path d="M4.5 12a7.5 7.5 0 0 1 12.9-5.2" /><polyline points="17.5 3 17.5 7 13.5 7" /><polyline points="6.5 21 6.5 17 10.5 17" />`;case"target":return u`<circle cx="12" cy="12" r="9" /><circle cx="12" cy="12" r="5" /><circle cx="12" cy="12" r="1.25" fill="currentColor" />`;case"terminal":return u`<rect x="3" y="4" width="18" height="16" rx="2.5" /><path d="m7.5 9.5 3 2.5-3 2.5" /><path d="M12.5 14.5h4" />`;case"timeline":return u`<circle cx="4.5" cy="16.5" r="1.75" /><circle cx="9.5" cy="11" r="1.75" /><circle cx="14.5" cy="15" r="1.75" /><circle cx="19.5" cy="8" r="1.75" /><line x1="5.7" y1="15.2" x2="8.3" y2="12.3" /><line x1="10.9" y1="12.1" x2="13.1" y2="13.9" /><line x1="15.5" y1="13.6" x2="18.5" y2="9.4" />`;case"trendingDown":return u`<polyline points="3 7 9.5 13.5 13.5 9.5 21 17" /><polyline points="15 17 21 17 21 11" />`;case"trendingFlat":return u`<line x1="3" y1="12" x2="20" y2="12" /><polyline points="16 8 20 12 16 16" />`;case"trendingUp":return u`<polyline points="3 17 9.5 10.5 13.5 14.5 21 7" /><polyline points="15 7 21 7 21 13" />`;case"undo":return u`<polyline points="8 5 4 9 8 13" /><path d="M4 9h10a5.5 5.5 0 0 1 0 11H9" />`;case"unlock":return u`<rect x="5" y="10.5" width="14" height="10" rx="2" /><path d="M8 10.5V7.5a4 4 0 0 1 7.6-1.8" /><circle cx="12" cy="15.5" r="1" fill="currentColor" stroke="none" />`;case"unpin":return u`<path d="M9 3.5h6l-1 5.5 3.5 3.5v1.5h-11V12.5L10 9z" /><line x1="12" y1="14" x2="12" y2="20.5" /><line x1="4" y1="4" x2="20" y2="20" />`;case"upload":return u`<line x1="12" y1="15.5" x2="12" y2="4" /><polyline points="7.5 8.5 12 4 16.5 8.5" /><path d="M5 15v3.5A1.5 1.5 0 0 0 6.5 20h11a1.5 1.5 0 0 0 1.5-1.5V15" />`;case"verifiedUser":return u`<path d="M12 3 4.5 6v5.5c0 4.7 3.2 8.4 7.5 9.5 4.3-1.1 7.5-4.8 7.5-9.5V6z" /><polyline points="8.5 12 11 14.5 15.5 10" />`;case"visibility":return u`<path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z" /><circle cx="12" cy="12" r="3" />`;case"visibilityOff":return u`<path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z" /><circle cx="12" cy="12" r="3" /><line x1="4" y1="4" x2="20" y2="20" />`;case"volumeOff":return u`<path d="M4 9.5v5h3.5L12 19V5L7.5 9.5z" /><path d="m16 9.5 5 5M21 9.5l-5 5" />`;case"volumeUp":return u`<path d="M4 9.5v5h3.5L12 19V5L7.5 9.5z" /><path d="M15.5 9a4 4 0 0 1 0 6M18 6.5a7.5 7.5 0 0 1 0 11" />`;case"warning":return u`<path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" /><line x1="12" y1="9" x2="12" y2="13" /><circle cx="12" cy="17" r="0.85" fill="currentColor" stroke="none" />`;case"wifiOff":return u`<path d="M2.5 9a15 15 0 0 1 19 0M6 12.5a10 10 0 0 1 12 0M9.5 16a5 5 0 0 1 5 0" /><circle cx="12" cy="19.25" r="1" fill="currentColor" stroke="none" /><line x1="4" y1="4" x2="20" y2="20" />`;case"work":return u`<rect x="3.5" y="7.5" width="17" height="12" rx="2" /><path d="M9 7.5V6a1.5 1.5 0 0 1 1.5-1.5h3A1.5 1.5 0 0 1 15 6v1.5M3.5 12.5h17" />`;case"arrowSplit":return u`<path d="M4 12h6l4-5h6M10 12l4 5h6m-2.5-12.5 2.5 2.5-2.5 2.5m0 5 2.5 2.5-2.5 2.5" />`;case"assignment":return u`<rect x="5" y="4.5" width="14" height="16.5" rx="2" /><path d="M9.5 4.5a2.5 2.5 0 0 1 5 0M8.5 10.5h7m-7 3.5h7m-7 3.5H13" />`;case"autorenew":return u`<path d="M18.5 8.5A7 7 0 0 0 6.3 7.9M6 4.5v3.8h3.8M5.5 15.5a7 7 0 0 0 12.2.6M18 19.5v-3.8h-3.8" />`;case"backspace":return u`<path d="M20 6H9.2a1.8 1.8 0 0 0-1.4.7L3.5 12l4.3 5.3a1.8 1.8 0 0 0 1.4.7H20a1.5 1.5 0 0 0 1.5-1.5v-9A1.5 1.5 0 0 0 20 6Zm-8 3.5 5 5m0-5-5 5" />`;case"bookmarkSpark":return u`<path d="M13.5 4H7a2 2 0 0 0-2 2v14l6-3.5 6 3.5v-8.5" /><path d="M18.5 3c.3 1.7 1.1 2.5 2.8 2.8-1.7.3-2.5 1.1-2.8 2.8-.3-1.7-1.1-2.5-2.8-2.8 1.7-.3 2.5-1.1 2.8-2.8z" fill="currentColor" stroke="none" />`;case"chatPasteGo":return u`<path d="M19 11V6a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v12l3.5-3H11m3 2h6.5m-2.5-2.5 2.5 2.5-2.5 2.5" />`;case"chatSpark2":return u`<path d="M13 4.5H5.5a2 2 0 0 0-2 2v13l3.5-3h10a2 2 0 0 0 2-2V11" /><path d="M18.5 3c.3 1.7 1.1 2.5 2.8 2.8-1.7.3-2.5 1.1-2.8 2.8-.3-1.7-1.1-2.5-2.8-2.8 1.7-.3 2.5-1.1 2.8-2.8z" fill="currentColor" stroke="none" />`;case"codeBlocks":return u`<rect x="3.5" y="3.5" width="17" height="17" rx="2.5" /><path d="m10 9.5-2.5 2.5L10 14.5m4-5 2.5 2.5-2.5 2.5" />`;case"compareArrows":return u`<path d="M16 9H4m3.5-3.5L4 9l3.5 3.5M8 15h12m-3.5-3.5L20 15l-3.5 3.5" />`;case"contacts":return u`<rect x="4" y="3.5" width="16" height="17" rx="2" /><circle cx="12" cy="10" r="2.5" /><path d="M7.5 17a4.8 4.8 0 0 1 9 0" />`;case"forward10":return u`<path d="M12 5a7.5 7.5 0 1 0 7.2 5.4M12 2.5 14.8 5 12 7.5m-2.5 3V15" /><rect x="12" y="10.5" width="2.8" height="4.5" rx="1.4" />`;case"health":return u`<path d="M12 20.2S4 15 4 9.3A4.6 4.6 0 0 1 12 6.4a4.6 4.6 0 0 1 8 2.9c0 5.7-8 10.9-8 10.9ZM9 12h1.8l1-2 1.2 4 1-2H15" />`;case"lassoSelect":return u`<ellipse cx="12" cy="10.5" rx="8" ry="5.5" stroke-dasharray="3 2.5" /><circle cx="9.5" cy="16" r="2" /><path d="M9.5 18c0 1.4-1 2.4-2.4 2.4" />`;case"markChatRead":return u`<path d="M19 11V6a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v12l3.5-3H11m3 1.5 2.2 2.2 4.3-4.4" />`;case"markChatUnread":return u`<path d="M13.5 4H5a2 2 0 0 0-2 2v12l3.5-3H17a2 2 0 0 0 2-2v-2.5" /><circle cx="18" cy="6" r="2.5" />`;case"public":return u`<circle cx="12" cy="12" r="8.5" /><ellipse cx="12" cy="12" rx="3.8" ry="8.5" /><path d="M3.6 12h16.8" />`;case"recordVoiceOver":return u`<circle cx="9" cy="9" r="3.25" /><path d="M3.5 19a5.8 5.8 0 0 1 11 0M15.8 7.5a3.8 3.8 0 0 1 0 5m2.5-7.3a7 7 0 0 1 0 9.6" />`;case"replay10":return u`<path d="M12 5a7.5 7.5 0 1 1-7.2 5.4M12 2.5 9.2 5 12 7.5m-2.5 3V15" /><rect x="12" y="10.5" width="2.8" height="4.5" rx="1.4" />`;case"searchActivity":return u`<circle cx="10.5" cy="10.5" r="6.5" /><path d="m15.2 15.2 4.8 4.8M7.5 10.5h1.4l1-2.2 1.4 4.4 1-2.2h1.2" />`;case"smartphone":return u`<rect x="6.5" y="2.5" width="11" height="19" rx="2" /><path d="M10.5 18.5h3" />`;case"sms":return u`<path d="M5 4.5h14a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H8l-5 3v-14a2 2 0 0 1 2-2Z" /><circle cx="8.5" cy="11" r="1" fill="currentColor" stroke="none" /><circle cx="12" cy="11" r="1" fill="currentColor" stroke="none" /><circle cx="15.5" cy="11" r="1" fill="currentColor" stroke="none" />`;case"stopCircle":return u`<circle cx="12" cy="12" r="8.5" /><rect x="9.25" y="9.25" width="5.5" height="5.5" rx="0.8" />`;case"tts":return u`<path d="M4 7h7m-3.5 0v10m7-7.8a4.5 4.5 0 0 1 0 5.6m2.7-8a8 8 0 0 1 0 10.4" />`;case"voiceOverOff":return u`<circle cx="9" cy="9" r="3.25" /><path d="M3.5 19a5.8 5.8 0 0 1 11 0M16.5 7.5a4 4 0 0 1 .7 4.2M3.5 3.5l17 17" />`;case"wallet":return u`<rect x="3.5" y="5.5" width="17" height="13.5" rx="2" /><path d="M16 10h4.5v4.5H16a2.25 2.25 0 0 1 0-4.5Z" /><circle cx="16.5" cy="12.25" r="0.8" fill="currentColor" stroke="none" />`;case"accountBalance":return u`<polygon points="12 3 3.5 8 20.5 8" /><line x1="6.5" y1="8" x2="6.5" y2="17" /><line x1="12" y1="8" x2="12" y2="17" /><line x1="17.5" y1="8" x2="17.5" y2="17" /><line x1="3.5" y1="20" x2="20.5" y2="20" />`;case"addPhotoAlternate":return u`<path d="M19 13v5a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h5" /><path d="M17.5 3.5v6M14.5 6.5h6" /><circle cx="9" cy="10" r="1.5" /><path d="m4 17 4.5-4.5 3 3 2.5-2.5 5 5" />`;case"album":return u`<circle cx="12" cy="12" r="9" /><circle cx="12" cy="12" r="3" /><circle cx="12" cy="12" r="0.85" fill="currentColor" stroke="none" />`;case"altRoute":return u`<path d="M12 20.5V14c0-2.5-5-3-5-6.5V4.5" /><path d="M12 14c0-2.5 5-3 5-6.5V4.5" /><polyline points="4.5 7 7 4.5 9.5 7" /><polyline points="14.5 7 17 4.5 19.5 7" />`;case"alternateEmail":return u`<circle cx="12" cy="12" r="3.5" /><path d="M15.5 8.5v4.25a2.25 2.25 0 0 0 4.5 0V12a8 8 0 1 0-3.2 6.4" />`;case"apps":return u`<rect x="4" y="4" width="3.2" height="3.2" rx="0.8" /><rect x="10.4" y="4" width="3.2" height="3.2" rx="0.8" /><rect x="16.8" y="4" width="3.2" height="3.2" rx="0.8" /><rect x="4" y="10.4" width="3.2" height="3.2" rx="0.8" /><rect x="10.4" y="10.4" width="3.2" height="3.2" rx="0.8" /><rect x="16.8" y="10.4" width="3.2" height="3.2" rx="0.8" /><rect x="4" y="16.8" width="3.2" height="3.2" rx="0.8" /><rect x="10.4" y="16.8" width="3.2" height="3.2" rx="0.8" /><rect x="16.8" y="16.8" width="3.2" height="3.2" rx="0.8" />`;case"autoAwesome":return u`<path d="M10.5 5C10.9 8.6 13.4 11.1 17 11.5C13.4 11.9 10.9 14.4 10.5 18C10.1 14.4 7.6 11.9 4 11.5C7.6 11.1 10.1 8.6 10.5 5Z" /><path d="M18.5 3.5v4M16.5 5.5h4M18.5 16.5v3M17 18h3" />`;case"autoStories":return u`<path d="M12 7c-1.4-1.1-3.3-1.7-5.3-1.7-1.2 0-2.3.2-3.2.6v13c.9-.4 2-.6 3.2-.6 2 0 3.9.6 5.3 1.7z" /><path d="M12 7l6-3.5v12.6L12 19.9" /><path d="M20.5 6.5v13c-.9-.4-2-.6-3.2-.6" />`;case"backgroundReplace":return u`<path d="M4.5 14V6.5a2 2 0 0 1 2-2H14" stroke-dasharray="2.6 2.2" /><rect x="7.5" y="7.5" width="12.5" height="12.5" rx="2" /><circle cx="13.75" cy="11.75" r="2" /><path d="M9.8 17.8a4.3 4.3 0 0 1 7.9 0" />`;case"block":return u`<circle cx="12" cy="12" r="8.5" /><line x1="6" y1="6" x2="18" y2="18" />`;case"calendarMonth":return u`<rect x="3.5" y="5" width="17" height="15.5" rx="2" /><line x1="8" y1="3" x2="8" y2="6.5" /><line x1="16" y1="3" x2="16" y2="6.5" /><line x1="3.5" y1="9.5" x2="20.5" y2="9.5" /><circle cx="8" cy="13.25" r="1" fill="currentColor" stroke="none" /><circle cx="12" cy="13.25" r="1" fill="currentColor" stroke="none" /><circle cx="16" cy="13.25" r="1" fill="currentColor" stroke="none" /><circle cx="8" cy="16.75" r="1" fill="currentColor" stroke="none" /><circle cx="12" cy="16.75" r="1" fill="currentColor" stroke="none" /><circle cx="16" cy="16.75" r="1" fill="currentColor" stroke="none" />`;case"canvas":return u`<rect x="3.5" y="4.5" width="17" height="15" rx="2.5" /><path d="M8 15.5 14.5 9a1.41 1.41 0 0 1 2 2L10 17.5H8z" />`;case"cast":return u`<path d="M3.5 8V6.5a2 2 0 0 1 2-2h13a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2H14" /><path d="M3.5 11.5a8 8 0 0 1 8 8" /><path d="M3.5 15.25a4.25 4.25 0 0 1 4.25 4.25" /><circle cx="4" cy="19" r="0.95" fill="currentColor" stroke="none" />`;case"celebration":return u`<path d="M4 20l4.5-12 7.5 7.5z" /><path d="M14 4.5c0 1.5 1 2.5 2.5 2.5" /><path d="M19.5 9.5h1M17.5 3.5v1M20 5.5l-1 1" /><path d="M13 10l5-1.5" />`;case"checklist":return u`<polyline points="3.5 8 5.5 10 9.25 6" /><line x1="12" y1="8.25" x2="20.5" y2="8.25" /><polyline points="3.5 16 5.5 18 9.25 14" /><line x1="12" y1="16.25" x2="20.5" y2="16.25" />`;case"checkroom":return u`<path d="M12 7.5a2 2 0 1 0-2-2" /><path d="M12 7.5v2l8.2 5.5a1.2 1.2 0 0 1-.7 2.2H4.5a1.2 1.2 0 0 1-.7-2.2L12 9.5" />`;case"codeXml":return u`<polyline points="7.5 8 3.5 12 7.5 16" /><polyline points="16.5 8 20.5 12 16.5 16" /><line x1="13.75" y1="6.5" x2="10.25" y2="17.5" />`;case"collapseAll":return u`<polyline points="8 3.5 12 7.25 16 3.5" /><polyline points="8 7.5 12 11.25 16 7.5" /><polyline points="8 16.5 12 12.75 16 16.5" /><polyline points="8 20.5 12 16.75 16 20.5" />`;case"creditCard":return u`<rect x="3" y="5.5" width="18" height="13" rx="2" /><line x1="3" y1="10" x2="21" y2="10" /><line x1="6.5" y1="14.5" x2="10.5" y2="14.5" />`;case"crop169":return u`<rect x="3" y="6.5" width="18" height="11" rx="2" />`;case"crop916":return u`<rect x="6.5" y="3" width="11" height="18" rx="2" />`;case"cropFree":return u`<path d="M4 8.5V6a2 2 0 0 1 2-2h2.5" /><path d="M15.5 4H18a2 2 0 0 1 2 2v2.5" /><path d="M20 15.5V18a2 2 0 0 1-2 2h-2.5" /><path d="M8.5 20H6a2 2 0 0 1-2-2v-2.5" />`;case"dashboard":return u`<rect x="3.5" y="3.5" width="7" height="9" rx="1.5" /><rect x="3.5" y="15.5" width="7" height="5" rx="1.5" /><rect x="13.5" y="3.5" width="7" height="5" rx="1.5" /><rect x="13.5" y="11.5" width="7" height="9" rx="1.5" />`;case"designServices":return u`<path d="m4.5 19.5 1.6-4.4 10-10a2 2 0 0 1 2.8 2.8l-10 10-4.4 1.6Z" /><path d="M11.6 9.6 7.4 5.4 4.6 8.2l4.2 4.2" /><path d="m14.4 12.4 4.2 4.2-2.8 2.8-4.2-4.2" /><line x1="7.8" y1="8.6" x2="6.6" y2="9.8" /><line x1="15.4" y1="16.2" x2="14.2" y2="17.4" />`;case"desktopWindows":return u`<rect x="3" y="4" width="18" height="12.5" rx="2" /><line x1="12" y1="16.5" x2="12" y2="20" /><line x1="8" y1="20" x2="16" y2="20" />`;case"directionsCar":return u`<path d="M4.5 13l1.6-4.6A2 2 0 0 1 8 7h8a2 2 0 0 1 1.9 1.4L19.5 13" /><rect x="3.5" y="13" width="17" height="5" rx="1.5" /><path d="M6 18v1.5M18 18v1.5" /><circle cx="7.5" cy="15.5" r="0.9" fill="currentColor" stroke="none" /><circle cx="16.5" cy="15.5" r="0.9" fill="currentColor" stroke="none" />`;case"directionsRun":return u`<circle cx="14.5" cy="4.5" r="1.75" /><path d="M7.5 11 10.5 8h3.5l1.5 3.5 3.5 1" /><path d="m11.5 8-1.5 6 3.5 2.5V21" /><path d="m6 18.5 4-4.5" />`;case"directionsTransit":return u`<rect x="5" y="3.5" width="14" height="14" rx="3" /><line x1="5" y1="11.5" x2="19" y2="11.5" /><line x1="12" y1="3.5" x2="12" y2="11.5" /><circle cx="8.5" cy="14.5" r="0.9" fill="currentColor" stroke="none" /><circle cx="15.5" cy="14.5" r="0.9" fill="currentColor" stroke="none" /><line x1="8" y1="17.5" x2="6" y2="20.5" /><line x1="16" y1="17.5" x2="18" y2="20.5" />`;case"directionsWalk":return u`<circle cx="13" cy="4.75" r="1.75" /><path d="M12.25 8.5 11 14l-3 6.5" /><path d="M11 14l3.5 2.5.75 4" /><path d="M7.5 13 10.25 9.5l2-.75 2 2.75 2.75 1" />`;case"doNotDisturbOn":return u`<circle cx="12" cy="12" r="8.5" /><line x1="8" y1="12" x2="16" y2="12" />`;case"editPrompt":return u`<path d="M4 20h4L19 9a2.12 2.12 0 0 0-3-3L5 17z" /><line x1="14.5" y1="7.5" x2="17.5" y2="10.5" />`;case"editRectangle":return u`<path d="M14.5 6H5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-4.5" /><path d="M11 14.2 18.2 7a1.6 1.6 0 0 1 2.3 2.3l-7.2 7.2-3 .7.7-3Z" />`;case"editSquare":return u`<path d="M13 4.5H6.5a2 2 0 0 0-2 2v11a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2V11" /><path d="M10.5 13.5 18 6a1.75 1.75 0 0 1 2.5 2.5L13 16l-3.2.7.7-3.2Z" />`;case"enterprise":return u`<path d="M7.5 20.5V4.5a1 1 0 0 1 1-1h7a1 1 0 0 1 1 1v16" /><path d="M3.5 20.5v-9a1 1 0 0 1 1-1h3" /><path d="M16.5 10.5h3a1 1 0 0 1 1 1v9" /><line x1="2.5" y1="20.5" x2="21.5" y2="20.5" /><path d="M10.75 7.5h2.5M10.75 11h2.5M10.75 14.25h2.5M10.5 20.5v-3h3v3" />`;case"enterpriseOff":return u`<path d="M7.5 7.5V4.5a1 1 0 0 1 1-1h7a1 1 0 0 1 1 1v12" /><path d="M7.5 11.2v9.3" /><path d="M3.5 20.5v-9a1 1 0 0 1 1-1h3" /><path d="M16.5 10.5h3a1 1 0 0 1 1 1v5.5" /><line x1="2.5" y1="20.5" x2="17" y2="20.5" /><path d="M10.75 7.5h2.5M10.75 14.25h1" /><line x1="3.5" y1="3.5" x2="20.5" y2="20.5" />`;case"expandAll":return u`<polyline points="8 7.5 12 3.75 16 7.5" /><polyline points="8 11 12 7.25 16 11" /><polyline points="8 13 12 16.75 16 13" /><polyline points="8 16.5 12 20.25 16 16.5" />`;case"fileExport":return u`<path d="M13.5 3.5h-7a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2V16" /><path d="m13.5 3.5 4 4V9" /><polyline points="13.5 3.5 13.5 7.5 17.5 7.5" /><line x1="12.5" y1="13" x2="20.5" y2="13" /><polyline points="17.75 10.25 20.5 13 17.75 15.75" />`;case"financeMode":return u`<line x1="6" y1="20" x2="6" y2="15" /><line x1="12" y1="20" x2="12" y2="12.5" /><line x1="18" y1="20" x2="18" y2="10" /><polyline points="4 11 9.5 7 13.5 9.5 19.5 4.5" /><polyline points="16 4.5 19.5 4.5 19.5 8" />`;case"fitnessCenter":return u`<line x1="6.5" y1="6.5" x2="17.5" y2="17.5" /><path d="m4.5 11.5 7-7M12.5 19.5l7-7M3.5 8.5l5-5M15.5 20.5l5-5" />`;case"flight":return u`<path d="M21 15.5v-2l-8-5V4a1.5 1.5 0 0 0-3 0v4.5l-8 5v2l8-2.5V19l-2 1.5V22l3.5-1 3.5 1v-1.5L13 19v-6z" />`;case"floatLandscape2":return u`<rect x="3" y="5" width="18" height="14" rx="2" /><rect x="11.5" y="11" width="6.5" height="5" rx="1" />`;case"function":return u`<path d="M16.8 5.2a2.4 2.4 0 0 0-4.2 1.2l-1.2 11.2a2.4 2.4 0 0 1-4.2 1.2" /><line x1="8.2" y1="12" x2="15.4" y2="12" />`;case"genMedia":return u`<path d="M13 5H5.5a2 2 0 0 0-2 2v11.5a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V11" /><polygon points="9.25 10 14.25 12.75 9.25 15.5" /><path d="M18.5 3c.3 1.7 1.1 2.5 2.8 2.8-1.7.3-2.5 1.1-2.8 2.8-.3-1.7-1.1-2.5-2.8-2.8 1.7-.3 2.5-1.1 2.8-2.8Z" fill="currentColor" stroke="none" />`;case"gif2":return u`<path d="M9.2 10.2a2.6 2.6 0 0 0-2.4-1.7c-1.8 0-3 1.4-3 3.5s1.2 3.5 3 3.5c1.5 0 2.5-.9 2.6-2.4H7.2" /><line x1="12.5" y1="8.5" x2="12.5" y2="15.5" /><path d="M15.75 15.5v-7h4.5" /><line x1="15.75" y1="12" x2="19.25" y2="12" />`;case"grocery":return u`<path d="M5 8.5h14l-1.2 10.2a2 2 0 0 1-2 1.8H8.2a2 2 0 0 1-2-1.8z" /><path d="M9 8.5V7a3 3 0 0 1 6 0v1.5" />`;case"healthAndSafety":return u`<path d="M12 21.5s7.5-3.8 7.5-9.5V5.5L12 3 4.5 5.5V12c0 5.7 7.5 9.5 7.5 9.5z" /><path d="M12 9v6M9 12h6" />`;case"hiking":return u`<circle cx="13.5" cy="4.5" r="1.75" /><path d="M10.5 8.5 9 21M10.5 8.5l3 2.5 3.5 1M11.5 14.5 15 21" /><path d="M17.5 8.5v12.5" /><rect x="6" y="8.5" width="2.8" height="5" rx="1" />`;case"homeStorage":return u`<rect x="3.5" y="4" width="17" height="4.5" rx="1" /><path d="M5 8.5v10A1.5 1.5 0 0 0 6.5 20h11a1.5 1.5 0 0 0 1.5-1.5v-10" /><path d="M10 12.5h4" />`;case"hotel":return u`<line x1="3" y1="6.5" x2="3" y2="18" /><line x1="3" y1="15" x2="21" y2="15" /><path d="M10.5 15v-4.5a2 2 0 0 1 2-2h5.5a3 3 0 0 1 3 3V18" /><circle cx="6.75" cy="11.25" r="1.75" />`;case"imageEditAuto":return u`<path d="M13 4.5H5.5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V11" /><circle cx="8" cy="9" r="1.25" /><path d="m3.5 17 4.2-4.2 2.8 2.8 2.5-2.5 6.2 6.2" /><path d="M18.5 3c.3 1.7 1.1 2.5 2.8 2.8-1.7.3-2.5 1.1-2.8 2.8-.3-1.7-1.1-2.5-2.8-2.8 1.7-.3 2.5-1.1 2.8-2.8Z" fill="currentColor" stroke="none" />`;case"inbox":return u`<rect x="3.5" y="4" width="17" height="16" rx="2.5" /><path d="M3.5 13h4.75l1.5 2.5h4.5l1.5-2.5h4.75" />`;case"inkEraser":return u`<path d="m15.2 4.3 4.5 4.5a1.8 1.8 0 0 1 0 2.5L11.5 19.5H6.8l-3.1-3.1a1.8 1.8 0 0 1 0-2.5l9-9.6a1.8 1.8 0 0 1 2.5 0z" /><line x1="8.5" y1="10.8" x2="13.8" y2="16.1" /><line x1="11.5" y1="19.5" x2="20" y2="19.5" />`;case"linkOff":return u`<path d="M10.5 16H7.5a4 4 0 0 1-1.3-7.78" /><path d="M13.5 8h3a4 4 0 0 1 2.75 6.9" /><line x1="8.5" y1="12" x2="10.2" y2="12" /><line x1="3.5" y1="3.5" x2="20.5" y2="20.5" />`;case"localCafe":return u`<path d="M4.5 5.5h11v7a4.5 4.5 0 0 1-4.5 4.5H9a4.5 4.5 0 0 1-4.5-4.5z" /><path d="M15.5 6.5H18a2.5 2.5 0 0 1 0 5h-2.5" /><line x1="3.5" y1="20" x2="18.5" y2="20" />`;case"localFireDepartment":return u`<path d="M12.2 3.2c1.8 2.8 1.5 5-.2 6.8 1-.3 2-.9 2.7-2 2.4 1.6 3.6 4 3.6 6.5a6.3 6.3 0 0 1-12.6 0c0-4 2.6-7.7 6.5-11.3Z" /><path d="M12 20.8a2.5 2.5 0 0 1-2.5-2.5c0-1.5 1-2.7 2.5-3.8 1.5 1.1 2.5 2.3 2.5 3.8a2.5 2.5 0 0 1-2.5 2.5Z" />`;case"localHospital":return u`<rect x="3.5" y="3.5" width="17" height="17" rx="2.5" /><path d="M12 8v8M8 12h8" />`;case"localShipping":return u`<path d="M5.25 16.5H3.5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1H14v10.5H9.25" /><path d="M14 9.5h3.5l3 3v3a1 1 0 0 1-1 1h-.75" /><line x1="14" y1="16.5" x2="14.75" y2="16.5" /><circle cx="7.25" cy="16.75" r="2" /><circle cx="16.75" cy="16.75" r="2" />`;case"map":return u`<polygon points="3.5 6 9 3.75 15 6 20.5 3.75 20.5 18 15 20.25 9 18 3.5 20.25" /><line x1="9" y1="3.75" x2="9" y2="18" /><line x1="15" y1="6" x2="15" y2="20.25" />`;case"matchCase":return u`<path d="m3.5 17 4.25-10L12 17" /><line x1="5" y1="14" x2="10.5" y2="14" /><circle cx="17" cy="14" r="2.9" /><path d="M19.9 11.1V17" />`;case"micAlert":return u`<rect x="6.75" y="3.5" width="5.5" height="10.5" rx="2.75" /><path d="M4 11.25a5.5 5.5 0 0 0 11 0" /><line x1="9.5" y1="16.75" x2="9.5" y2="20.5" /><line x1="19.25" y1="6.5" x2="19.25" y2="12" /><circle cx="19.25" cy="15.25" r="0.95" fill="currentColor" stroke="none" />`;case"mobile3":return u`<rect x="7" y="3" width="10" height="18" rx="2.5" /><circle cx="12" cy="6" r="0.85" fill="currentColor" stroke="none" /><line x1="10" y1="18" x2="14" y2="18" />`;case"mobileChat":return u`<path d="M10.5 3.5H7.5a2 2 0 0 0-2 2v13.5a2 2 0 0 0 2 2h7a2 2 0 0 0 2-2V14" /><line x1="9.5" y1="18" x2="12.5" y2="18" /><path d="M12.5 5.5a1.5 1.5 0 0 1 1.5-1.5h5a1.5 1.5 0 0 1 1.5 1.5v4a1.5 1.5 0 0 1-1.5 1.5h-4l-2.5 2V5.5Z" />`;case"mood":return u`<circle cx="12" cy="12" r="9" /><circle cx="9" cy="10" r="1" fill="currentColor" stroke="none" /><circle cx="15" cy="10" r="1" fill="currentColor" stroke="none" /><path d="M8.5 14.5a4.5 4.5 0 0 0 7 0" />`;case"musicAudio":return u`<circle cx="9" cy="17" r="2.75" /><path d="M11.75 17V5.5l5.5 1.8v3.2l-5.5-1.8" /><path d="M17.2 13a3.6 3.6 0 0 1 0 4.6" /><path d="M19.5 11.2a6.2 6.2 0 0 1 0 8.2" />`;case"musicNote2":return u`<circle cx="7.5" cy="17.5" r="2.5" /><circle cx="16.5" cy="15.5" r="2.5" /><path d="M10 17.5V6l9-2v11.5" /><path d="M10 9.5l9-2" />`;case"noteStack":return u`<path d="M4.5 15.5V6.5a2 2 0 0 1 2-2h9" /><path d="M9.5 8h8a2 2 0 0 1 2 2v6l-4 4h-6a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2Z" /><path d="M15.5 20v-3a1 1 0 0 1 1-1h3" />`;case"openInBrowser":return u`<path d="M8.5 19H5a2 2 0 0 1-2-2V6.5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2h-3.5" /><line x1="3" y1="8.75" x2="21" y2="8.75" /><line x1="12" y1="20.5" x2="12" y2="12.25" /><polyline points="9 15.25 12 12.25 15 15.25" />`;case"park":return u`<polygon points="12 3.5 6 11.5 9.5 11.5 5 17.5 19 17.5 14.5 11.5 18 11.5" /><line x1="12" y1="17.5" x2="12" y2="21" />`;case"photoPrints":return u`<rect x="7.5" y="3.5" width="13" height="13" rx="2" /><path d="M4.5 7.5v10a2 2 0 0 0 2 2h10" /><circle cx="11.5" cy="7.5" r="1.25" /><path d="m7.5 14 3.5-3.5 2.5 2.5 2-2 5 5" />`;case"pottedPlant":return u`<path d="M7 14.5h10l-1.4 5.3a1 1 0 0 1-1 .7H9.4a1 1 0 0 1-1-.7z" /><path d="M12 14.5V9" /><path d="M12 10c0-3 2-5.5 5.5-5.5 0 3.5-2.5 5.5-5.5 5.5z" /><path d="M12 11.5C12 9 10.3 7 7 7c0 3 1.8 4.5 5 4.5z" />`;case"psychology":return u`<path d="M9 20.5v-2.2A5.5 5.5 0 0 1 5.5 13v-1a6.5 6.5 0 0 1 12.8-1.5l1.7 3h-2v2.5a2 2 0 0 1-2 2H14v2.5" /><circle cx="11.5" cy="10.5" r="2.2" />`;case"ramenDining":return u`<path d="M4 12.5h16a8 8 0 0 1-16 0z" /><line x1="9" y1="20.5" x2="15" y2="20.5" /><path d="M5 5.5 19.5 4M5 8.5h14.5" /><path d="M8 5.2v7.3M11 4.9v7.6" />`;case"repeat":return u`<polyline points="16.5 4 19.5 7 16.5 10" /><path d="M4.5 11.5V10a3 3 0 0 1 3-3h12" /><polyline points="7.5 20 4.5 17 7.5 14" /><path d="M19.5 12.5V14a3 3 0 0 1-3 3h-12" />`;case"report":return u`<polygon points="8.5 3.5 15.5 3.5 20.5 8.5 20.5 15.5 15.5 20.5 8.5 20.5 3.5 15.5 3.5 8.5" /><line x1="12" y1="8" x2="12" y2="12.75" /><circle cx="12" cy="16" r="0.9" fill="currentColor" stroke="none" />`;case"restaurant":return u`<path d="M7 3.5v6a2.5 2.5 0 0 0 5 0v-6M9.5 3.5v17" /><path d="M17 3.5v17M17 13.5h-2.5V6.5A3 3 0 0 1 17 3.5" />`;case"scheduleAuto":return u`<path d="M20.4 11A8.5 8.5 0 1 0 11 20.4" /><path d="M12 7.5V12l2.5 1.5" /><path d="M14.5 21l2.75-6.5L20 21" /><path d="M15.4 19h3.7" />`;case"screenShare":return u`<rect x="3" y="4.5" width="18" height="13" rx="2" /><line x1="8" y1="20.5" x2="16" y2="20.5" /><line x1="12" y1="14.5" x2="12" y2="8" /><polyline points="9 11 12 8 15 11" />`;case"screensaverAuto":return u`<path d="M12 18H5.5a2 2 0 0 1-2-2V6.5a2 2 0 0 1 2-2h13a2 2 0 0 1 2 2V11" /><line x1="8" y1="21" x2="12" y2="21" /><line x1="10" y1="18" x2="10" y2="21" /><path d="M14.5 21l2.75-6.5L20 21" /><path d="M15.4 19h3.7" />`;case"screenshotRegion":return u`<path d="M4 8V5.5A1.5 1.5 0 0 1 5.5 4H8" /><path d="M16 4h2.5A1.5 1.5 0 0 1 20 5.5V8" /><path d="M20 16v2.5a1.5 1.5 0 0 1-1.5 1.5H16" /><path d="M8 20H5.5A1.5 1.5 0 0 1 4 18.5V16" /><line x1="10.75" y1="4" x2="13.25" y2="4" /><line x1="10.75" y1="20" x2="13.25" y2="20" /><line x1="4" y1="10.75" x2="4" y2="13.25" /><line x1="20" y1="10.75" x2="20" y2="13.25" /><path d="M12 9.5v5M9.5 12h5" />`;case"selectWindow2":return u`<rect x="7.5" y="7.5" width="13" height="13" rx="2" /><path d="M7.5 11h13" /><path d="M4 15.5V5.5A1.5 1.5 0 0 1 5.5 4h10" />`;case"selfImprovement":return u`<circle cx="12" cy="5" r="1.75" /><path d="M12 9v5M8.5 11.5 12 9l3.5 2.5" /><path d="M6.5 18.5c1.5-2 3.5-2.5 5.5-2.5s4 .5 5.5 2.5" /><line x1="6" y1="20" x2="18" y2="20" />`;case"shoeCleats":return u`<path d="M3.5 16.5V9h5l2 3 6 1.5c2.2.5 4 1.6 4 3v1H3.5z" /><path d="M5.5 17.5v2M10 17.5v2M14.5 17.5v2M19 17.5v2" />`;case"shoppingBag":return u`<path d="M5 7.5h14l-1 12a1.5 1.5 0 0 1-1.5 1.5h-9A1.5 1.5 0 0 1 6 19.5z" /><path d="M9 9.5V6.5a3 3 0 0 1 6 0v3" />`;case"showChart":return u`<polyline points="3.5 17.5 9.25 11.25 13.25 15 20.5 6.5" />`;case"skillet":return u`<path d="M3.5 12.5h12.5l-1.2 5a2 2 0 0 1-2 1.5H6.7a2 2 0 0 1-2-1.5z" /><path d="M16 12.5 21 10" /><path d="M5 9.5h9.5M8.5 7.5h2.5" />`;case"spa":return u`<path d="M12 5.5C9.5 8.5 9 12 12 18.5c3-6.5 2.5-10 0-13z" /><path d="M12 18.5C7 17.5 4 14.5 3.5 10c4.5.5 7 3 8.5 8.5z" /><path d="M12 18.5c5-1 8-4 8.5-8.5-4.5.5-7 3-8.5 8.5z" />`;case"spoke":return u`<circle cx="12" cy="12.25" r="2.25" /><circle cx="12" cy="5" r="2" /><circle cx="5.7" cy="17" r="2" /><circle cx="18.3" cy="17" r="2" /><line x1="12" y1="7" x2="12" y2="10" /><line x1="10.2" y1="13.6" x2="7.3" y2="15.8" /><line x1="13.8" y1="13.6" x2="16.7" y2="15.8" />`;case"sportsCricket":return u`<path d="m14.8 12.2-6.8-6.8a1.4 1.4 0 0 0-2 0L4.4 7a1.4 1.4 0 0 0 0 2l6.8 6.8a1.2 1.2 0 0 0 1.7 0l1.9-1.9a1.2 1.2 0 0 0 0-1.7Z" /><line x1="13.8" y1="14.8" x2="19.2" y2="20.2" /><circle cx="17.5" cy="6.5" r="2.25" />`;case"sportsEsports":return u`<path d="M6.5 7.5h11a3.5 3.5 0 0 1 3.4 4.3l-1.1 5a2.2 2.2 0 0 1-3.8 1l-2-2.3h-4l-2 2.3a2.2 2.2 0 0 1-3.8-1l-1.1-5A3.5 3.5 0 0 1 6.5 7.5z" /><path d="M8 10.5v3M6.5 12h3" /><circle cx="15" cy="12.5" r="0.9" fill="currentColor" stroke="none" /><circle cx="17" cy="10.8" r="0.9" fill="currentColor" stroke="none" />`;case"sportsSoccer":return u`<circle cx="12" cy="12" r="8.5" /><polygon points="12 8.6 15.2 10.95 14 14.75 10 14.75 8.8 10.95" /><line x1="12" y1="8.6" x2="12" y2="3.5" /><line x1="15.2" y1="10.95" x2="20.1" y2="9.4" /><line x1="14" y1="14.75" x2="17" y2="18.9" /><line x1="10" y1="14.75" x2="7" y2="18.9" /><line x1="8.8" y1="10.95" x2="3.9" y2="9.4" />`;case"stickyNote":return u`<path d="M6 4h12a2 2 0 0 1 2 2v9l-5 5H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2Z" /><path d="M15 20v-3.5a1.5 1.5 0 0 1 1.5-1.5H20" />`;case"storefront":return u`<path d="M4 9.5l1.5-5h13l1.5 5" /><path d="M4 9.5a2.67 2.67 0 0 0 5.33 0 2.67 2.67 0 0 0 5.34 0 2.67 2.67 0 0 0 5.33 0" /><path d="M5 11.5v8h14v-8" /><path d="M10 19.5v-4h4v4" />`;case"subtitlesOff":return u`<path d="M8.5 5H18a2.5 2.5 0 0 1 2.5 2.5v9" /><path d="M3.5 7.5v9A2.5 2.5 0 0 0 6 19h10.5" /><path d="M7 12.5h2M15.5 12.5H17M7 16h5.5" /><line x1="3.5" y1="3.5" x2="20.5" y2="20.5" />`;case"teamDashboard":return u`<rect x="3.5" y="4" width="17" height="16" rx="2" /><line x1="3.5" y1="10" x2="20.5" y2="10" /><line x1="12" y1="10" x2="12" y2="20" />`;case"terrain":return u`<polygon points="14 6.5 7.5 18.5 20.5 18.5" /><polyline points="10.2 13.5 7.5 9.5 3.5 18.5 7.5 18.5" />`;case"travelExplore":return u`<path d="M18 10.5a7.5 7.5 0 1 0-7.5 7.5" /><path d="M3 10.5h15" /><path d="M10.5 3c-2 2.1-3 4.6-3 7.5s1 5.4 3 7.5M10.5 3c2 2.1 3 4.6 3 7.5" /><circle cx="17.5" cy="17.5" r="2.5" /><line x1="19.3" y1="19.3" x2="21" y2="21" />`;case"trophy":return u`<path d="M7.5 4.5h9v5.25a4.5 4.5 0 0 1-9 0V4.5Z" /><path d="M7.5 6.25H4.5v1.5a3 3 0 0 0 3 3" /><path d="M16.5 6.25h3v1.5a3 3 0 0 1-3 3" /><line x1="12" y1="14.25" x2="12" y2="19.5" /><line x1="8" y1="19.5" x2="16" y2="19.5" />`;case"unfoldLess":return u`<polyline points="8 6 12 10 16 6" /><polyline points="8 18 12 14 16 18" />`;case"unfoldMore":return u`<polyline points="8 9 12 5 16 9" /><polyline points="8 15 12 19 16 15" />`;case"voiceSelection":return u`<circle cx="8.5" cy="8.5" r="3" /><path d="M3.5 19a5.2 5.2 0 0 1 10 0" /><line x1="15.5" y1="9.5" x2="15.5" y2="13.5" /><line x1="18.25" y1="7" x2="18.25" y2="16" /><line x1="21" y1="9.5" x2="21" y2="13.5" />`;case"wbSunny":return u`<circle cx="12" cy="12" r="4" /><path d="M12 3v2M12 19v2M3 12h2M19 12h2M5.6 5.6l1.4 1.4M17 17l1.4 1.4M18.4 5.6 17 7M7 17l-1.4 1.4" />`;case"webTraffic":return u`<path d="m10.5 10.5 3.2 9.5 1.9-3.9 3.9-1.9-9-3.7Z" /><line x1="10.5" y1="4" x2="10.5" y2="6.8" /><line x1="4" y1="10.5" x2="6.8" y2="10.5" /><line x1="5.9" y1="5.9" x2="7.9" y2="7.9" /><line x1="15.1" y1="5.9" x2="13.1" y2="7.9" /><line x1="5.9" y1="15.1" x2="7.9" y2="13.1" />`;case"weekend":return u`<path d="M6 11V7.5A1.5 1.5 0 0 1 7.5 6h9A1.5 1.5 0 0 1 18 7.5V11" /><path d="M4.5 11A1.5 1.5 0 0 0 3 12.5v4A1.5 1.5 0 0 0 4.5 18h15a1.5 1.5 0 0 0 1.5-1.5v-4A1.5 1.5 0 0 0 19.5 11a1.5 1.5 0 0 0-1.5 1.5V14H6v-1.5A1.5 1.5 0 0 0 4.5 11z" />`;case"widgets":return u`<rect x="3.5" y="4.5" width="6.5" height="6.5" rx="1.2" /><rect x="3.5" y="14" width="6.5" height="6.5" rx="1.2" /><rect x="13" y="14" width="6.5" height="6.5" rx="1.2" /><polygon points="16.25 3.55 20.45 7.75 16.25 11.95 12.05 7.75" />`;case"zoomIn":return u`<circle cx="11" cy="11" r="7" /><line x1="20" y1="20" x2="16" y2="16" /><line x1="11" y1="8" x2="11" y2="14" /><line x1="8" y1="11" x2="14" y2="11" />`;case"zoomOut":return u`<circle cx="11" cy="11" r="7" /><line x1="20" y1="20" x2="16" y2="16" /><line x1="8" y1="11" x2="14" y2="11" />`;default:return u`<circle cx="12" cy="12" r="8" />`}}var pr={bolt:()=>u`<path d="M13.35 2.8 5.2 13.7h5.9l-1.1 7.5 8.8-10.9h-5.9l.45-7.5Z" fill="currentColor" stroke="none" />`,bookmarkSpark:()=>u`<path d="M7 3.75h7.1A4.4 4.4 0 0 0 17.25 9.9v10.3a.6.6 0 0 1-.9.52L11 17.65l-5.35 3.07a.6.6 0 0 1-.9-.52V6A2.25 2.25 0 0 1 7 3.75Z" fill="currentColor" stroke="none" /><path d="M18.5 2.8c.32 1.75 1.15 2.58 2.9 2.9-1.75.32-2.58 1.15-2.9 2.9-.32-1.75-1.15-2.58-2.9-2.9 1.75-.32 2.58-1.15 2.9-2.9Z" fill="currentColor" stroke="none" />`,cancel:()=>u`<path fill-rule="evenodd" d="M12 2.5a9.5 9.5 0 1 0 0 19 9.5 9.5 0 0 0 0-19ZM12 10.7 9.4 8.1 8.1 9.4 10.7 12l-2.6 2.6 1.3 1.3 2.6-2.6 2.6 2.6 1.3-1.3L13.3 12l2.6-2.6-1.3-1.3L12 10.7Z" fill="currentColor" stroke="none" />`,checkBox:()=>u`<path fill-rule="evenodd" d="M6.25 3.5h11.5A2.75 2.75 0 0 1 20.5 6.25v11.5a2.75 2.75 0 0 1-2.75 2.75H6.25A2.75 2.75 0 0 1 3.5 17.75V6.25A2.75 2.75 0 0 1 6.25 3.5Zm10.85 5.9-6.3 6.3-3.5-3.5 1.3-1.3 2.2 2.2 5-5 1.3 1.3Z" fill="currentColor" stroke="none" />`,checkCircle:()=>u`<path fill-rule="evenodd" d="M12 2.5a9.5 9.5 0 1 0 0 19 9.5 9.5 0 0 0 0-19Zm4.7 6.7-6.1 6.1-3.3-3.3 1.3-1.3 2 2 4.8-4.8 1.3 1.3Z" fill="currentColor" stroke="none" />`,error:()=>u`<path fill-rule="evenodd" d="M12 2.5a9.5 9.5 0 1 0 0 19 9.5 9.5 0 0 0 0-19Zm-.95 4.7h1.9v6.1h-1.9V7.2Zm.95 7.45a1.15 1.15 0 1 0 0 2.3 1.15 1.15 0 0 0 0-2.3Z" fill="currentColor" stroke="none" />`,favorite:()=>u`<path d="M12 20.5 4.7 13.5a5 5 0 0 1 7.05-7.08l.25.26.25-.26a5 5 0 0 1 7.05 7.08Z" fill="currentColor" stroke="none" />`,flag:()=>u`<path d="M5.5 3.25a.9.9 0 0 1 .9.9v.35h10.4a.75.75 0 0 1 .67 1.09L15.7 9l1.77 3.41a.75.75 0 0 1-.67 1.09H6.4v6.75a.9.9 0 0 1-1.8 0V4.15a.9.9 0 0 1 .9-.9Z" fill="currentColor" stroke="none" />`,folder:()=>u`<path d="M4.25 3.75h5.1l2.1 2.75h8.3A2 2 0 0 1 21.75 8.5v9.75a2 2 0 0 1-2 2h-15.5a2 2 0 0 1-2-2V5.75a2 2 0 0 1 2-2Z" fill="currentColor" stroke="none" />`,home:()=>u`<path d="M12 3.1 3.4 10.6a.6.6 0 0 0 .4 1.05H4.5v8.1a1.25 1.25 0 0 0 1.25 1.25h4v-5.75h4.5V21h4a1.25 1.25 0 0 0 1.25-1.25v-8.1h.7a.6.6 0 0 0 .4-1.05L12 3.1Z" fill="currentColor" stroke="none" />`,info:()=>u`<path fill-rule="evenodd" d="M12 2.5a9.5 9.5 0 1 0 0 19 9.5 9.5 0 0 0 0-19Zm0 4.65a1.15 1.15 0 1 0 0 2.3 1.15 1.15 0 0 0 0-2.3Zm-.95 3.75h1.9v5.9h-1.9v-5.9Z" fill="currentColor" stroke="none" />`,label:()=>u`<path d="M3.25 6.8A1.8 1.8 0 0 1 5.05 5h10.1a1.8 1.8 0 0 1 1.44.72L21 12l-4.41 6.28a1.8 1.8 0 0 1-1.44.72H5.05a1.8 1.8 0 0 1-1.8-1.8V6.8Z" fill="currentColor" stroke="none" />`,lightbulb:()=>u`<path d="M12 2.75a6.5 6.5 0 0 0-3.9 11.7c.68.52 1.15 1.28 1.15 2.1v.2a.75.75 0 0 0 .75.75h4a.75.75 0 0 0 .75-.75v-.2c0-.82.47-1.58 1.15-2.1A6.5 6.5 0 0 0 12 2.75Z" fill="currentColor" stroke="none" /><rect x="9.25" y="18.25" width="5.5" height="1.35" rx="0.675" fill="currentColor" stroke="none" /><rect x="10.25" y="20.25" width="3.5" height="1.3" rx="0.65" fill="currentColor" stroke="none" />`,lock:()=>u`<path fill-rule="evenodd" d="M12 2.75A4.75 4.75 0 0 0 7.25 7.5v2.75H6.5A2.25 2.25 0 0 0 4.25 12.5v6.25A2.25 2.25 0 0 0 6.5 21h11a2.25 2.25 0 0 0 2.25-2.25V12.5a2.25 2.25 0 0 0-2.25-2.25h-.75V7.5A4.75 4.75 0 0 0 12 2.75Zm-3 4.75a3 3 0 0 1 6 0v2.75H9V7.5Zm3 6.75a1.4 1.4 0 1 0 0 2.8 1.4 1.4 0 0 0 0-2.8Z" fill="currentColor" stroke="none" />`,pauseCircle:()=>u`<path fill-rule="evenodd" d="M12 2.5a9.5 9.5 0 1 0 0 19 9.5 9.5 0 0 0 0-19ZM8.9 8.5h2.15v7H8.9v-7Zm4.05 0h2.15v7h-2.15v-7Z" fill="currentColor" stroke="none" />`,pin:()=>u`<path d="M8.5 3.25h7a.75.75 0 0 1 .74.88L15.1 9l3.15 3.15a.75.75 0 0 1 .22.53v1.32a.75.75 0 0 1-.75.75h-4.87v5.25a.85.85 0 0 1-1.7 0v-5.25H6.28a.75.75 0 0 1-.75-.75v-1.32c0-.2.08-.39.22-.53L8.9 9 7.76 4.13a.75.75 0 0 1 .74-.88Z" fill="currentColor" stroke="none" />`,playArrow:()=>u`<path d="M7.5 5.3v13.4a1.1 1.1 0 0 0 1.68.93l10.6-6.7a1.1 1.1 0 0 0 0-1.86l-10.6-6.7A1.1 1.1 0 0 0 7.5 5.3Z" fill="currentColor" stroke="none" />`,playCircle:()=>u`<path fill-rule="evenodd" d="M12 2.5a9.5 9.5 0 1 0 0 19 9.5 9.5 0 0 0 0-19ZM9.75 8.15v7.7L16.1 12l-6.35-3.85Z" fill="currentColor" stroke="none" />`,shield:()=>u`<path d="M12 2.5 4 5.4v6.4c0 5.5 7.1 9.1 7.72 9.4a.65.65 0 0 0 .56 0C12.9 20.9 20 17.3 20 11.8V5.4L12 2.5Z" fill="currentColor" stroke="none" />`,star:()=>u`<polygon points="12 3.2 14.41 9.08 20.75 9.56 15.9 13.67 17.41 19.84 12 16.5 6.59 19.84 8.1 13.67 3.25 9.56 9.59 9.08" fill="currentColor" stroke="none" />`,stop:()=>u`<rect x="5.5" y="5.5" width="13" height="13" rx="2.25" fill="currentColor" stroke="none" />`,stopCircle:()=>u`<path fill-rule="evenodd" d="M12 2.5a9.5 9.5 0 1 0 0 19 9.5 9.5 0 0 0 0-19ZM9.1 8.5h5.8a.6.6 0 0 1 .6.6v5.8a.6.6 0 0 1-.6.6H9.1a.6.6 0 0 1-.6-.6V9.1a.6.6 0 0 1 .6-.6Z" fill="currentColor" stroke="none" />`,visibility:()=>u`<path fill-rule="evenodd" d="M2.2 12C3.9 7.8 7.5 5.2 12 5.2s8.1 2.6 9.8 6.8c-1.7 4.2-5.3 6.8-9.8 6.8S3.9 16.2 2.2 12ZM12 8.4a3.6 3.6 0 1 0 0 7.2 3.6 3.6 0 0 0 0-7.2Zm0 1.8a1.8 1.8 0 1 0 0 3.6 1.8 1.8 0 0 0 0-3.6Z" fill="currentColor" stroke="none" />`,warning:()=>u`<path fill-rule="evenodd" d="M10.45 4.05 2.55 18.1a1.8 1.8 0 0 0 1.56 2.7h15.78a1.8 1.8 0 0 0 1.56-2.7l-7.9-14.05a1.78 1.78 0 0 0-3.1 0Zm.65 4.85h1.8v5.2h-1.8V8.9Zm.9 6.65a1.1 1.1 0 1 0 0 2.2 1.1 1.1 0 0 0 0-2.2Z" fill="currentColor" stroke="none" />`},mp=new Set(Object.keys(pr)),bp=["accountBalance","activity","add","addImage","addPhotoAlternate","album","altRoute","alternateEmail","apps","archive","arrowBack","arrowCircleDown","arrowDownward","arrowDropDown","arrowForward","arrowForwardIos","arrowOutward","arrowSplit","arrowUpward","aspectRatio","assignment","attachMoney","autoAwesome","autoStories","autorenew","avatar","backgroundReplace","backspace","bell","block","bolt","book","bookmark","bookmarkSpark","brush","building","calendar","calendarMonth","cancel","canvas","cast","celebration","chatPasteGo","chatSpark2","check","checkBox","checkBoxOutlineBlank","checkCircle","checklist","checkroom","checkSmall","chevronDown","chevronLeft","chevronRight","chevronRightAlt","chevronUp","clock","close","cloud","cloudDone","cloudOff","code","codeBlocks","codeOff","codeXml","collapseAll","collapseEnd","compareArrows","compass","contacts","contrast","copy","creditCard","crop169","crop916","cropFree","cropLandscape","cropPortrait","cropSquare","darkMode","dashboard","database","delete","designServices","desktopWindows","devices","directionsCar","directionsRun","directionsTransit","directionsWalk","docs","domain","doNotDisturbOn","download","draw","edit","editPrompt","editRectangle","editSquare","encrypted","enterprise","enterpriseOff","error","event","expandAll","explore","extension","favorite","features","fileExport","filter","filterAlt","filterList","finance","financeMode","fitnessCenter","flag","flight","floatLandscape2","folder","folderOpen","formatBold","formatItalic","formatListBulleted","formatListNumbered","formatUnderlined","forward10","function","genMedia","gif2","globe","grid","grocery","group","groups","headset","health","healthAndSafety","helpOutline","hideImage","hiking","home","homeStorage","hotel","hourglassEmpty","imageEditAuto","inbox","info","inkEraser","keyboard","label","language","lassoSelect","layers","lightbulb","lightMode","link","linkOff","localCafe","localFireDepartment","localHospital","localShipping","locationOn","lock","mail","map","markChatRead","markChatUnread","matchCase","megaphone","menu","menuBook","mic","micAlert","micOff","mobile3","mobileChat","modeAuto","mood","moreHoriz","moreVert","musicAudio","musicNote2","networkNode","newReleases","note","notes","noteStack","openInBrowser","openInNew","package","palette","park","pause","pauseCircle","person","personAlert","phone","photo","photoCamera","photoLibrary","photoPrints","picture","pin","place","play","playArrow","playCircle","plug","pottedPlant","progressActivity","provisional","psychology","public","ramenDining","recordVoiceOver","redo","refresh","remove","repeat","replay","replay10","report","restaurant","rocketLaunch","route","scale","scheduleAuto","science","screenShare","screensaverAuto","screenshotRegion","search","searchActivity","selectWindow2","selfImprovement","sell","send","settings","settingsAlt","share","share2","shield","shoeCleats","shoppingBag","showChart","shuffle","sideNav","skillet","skipNext","skipPrevious","sliders","smartphone","sms","spa","spoke","sportsCricket","sportsEsports","sportsSoccer","star","stickyNote","stop","stopCircle","storefront","subdirectoryArrowRight","subtitles","subtitlesOff","sync","target","teamDashboard","terminal","terrain","timeline","travelExplore","trendingDown","trendingFlat","trendingUp","trophy","tts","undo","unfoldLess","unfoldMore","unlock","unpin","upload","users","verifiedUser","visibility","visibilityOff","voiceOverOff","voiceSelection","volumeOff","volumeUp","wallet","warning","wbSunny","webTraffic","weekend","widgets","wifiOff","work","zoomIn","zoomOut"],Pc=new Set(["arrowForward","arrowBack","backspace","chevronLeft","chevronRight","chevronRightAlt","arrowForwardIos","formatListBulleted","subdirectoryArrowRight","sideNav","send","redo","undo"]),zc=new Set(["collapseEnd"]);function Hc(s){return!Ri.has(s)&&zc.has(s)}function Nc(s){return Ri.has(s)?po.has(s):Pc.has(s)}function E(s,t="s",e,i=!1){let r=typeof t=="number"?t:Ws[t],o=Yr[typeof t=="number"?Ic(t):t],n=Ri.get(s),l=!n&&i&&Object.hasOwn(pr,s)?pr[s]:void 0,h=["lustrous-icon"];return typeof t=="string"&&Object.hasOwn(Ws,t)&&h.push(`lustrous-icon-${t}`),Nc(s)?h.push("lustrous-icon-directional"):Hc(s)&&h.push("lustrous-icon-inline-end"),l&&h.push("lustrous-icon-filled"),u`
    <svg
      class=${h.join(" ")}
      width=${r}
      height=${r}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width=${o}
      stroke-linecap="round"
      stroke-linejoin="round"
      role=${e?"img":c}
      aria-label=${e||c}
      aria-hidden=${e?c:"true"}
    >
      ${n?n.paths:l?l():Bc(s)}
    </svg>
  `}var Oi=f`
  :host([muted]) {
    color: var(--lustrous-text-muted);
  }
  :host([tone="error"]) {
    color: var(--lustrous-color-error);
  }
  :host([tone="positive"]) {
    color: var(--lustrous-color-positive);
  }
  :host([tone="warning"]) {
    color: var(--lustrous-color-warning);
  }
  :host([tone="primary"]) {
    color: var(--lustrous-color-primary);
  }
  :host([tone="tertiary"]) {
    color: var(--lustrous-color-tertiary);
  }
`,ts=class extends S{constructor(){super(...arguments),this.name="bolt",this.muted=!1,this.size="s",this.filled=!1,this.label=""}static{this.styles=[Qo,f`
      :host {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        color: inherit;
        line-height: 0;
        flex-shrink: 0;
        pointer-events: none;
      }
      svg.lustrous-icon {
        vertical-align: 0;
      }
    `,Oi]}render(){return d`${E(this.name,this.size,this.label||void 0,this.filled)}`}};Rs([a({reflect:!0})],ts.prototype,"name",void 0);Rs([a({reflect:!0})],ts.prototype,"tone",void 0);Rs([a({type:Boolean,reflect:!0})],ts.prototype,"muted",void 0);Rs([a({reflect:!0})],ts.prototype,"size",void 0);Rs([a({type:Boolean,reflect:!0})],ts.prototype,"filled",void 0);Rs([a()],ts.prototype,"label",void 0);ts=Rs([b("lustrous-icon")],ts);var es=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Re=f`
  .lustrous-chevron {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    line-height: 0;
    pointer-events: none;
    transition: transform 200ms cubic-bezier(0.2, 0, 0, 1);
  }
  .lustrous-chevron.down:not(.expanded) {
    transform: scaleY(1);
  }
  .lustrous-chevron.down.expanded {
    transform: scaleY(-1);
  }
  .lustrous-chevron.end:not(.expanded) {
    transform: rotate(-90deg);
  }
  .lustrous-chevron.end:not(.expanded):dir(rtl) {
    transform: rotate(90deg);
  }
  @media (prefers-reduced-motion: reduce) {
    .lustrous-chevron {
      transition: none;
    }
  }
`;function Nt(s,t="s",e="down",i,r=!1){return d`<span class="lustrous-chevron ${e} ${s?"expanded":""}">${E("chevronDown",t,i,r)}</span>`}var Me=class extends S{constructor(){super(...arguments),this.expanded=!1,this.direction="down",this.size="s",this.filled=!1,this.muted=!1,this.label=""}static{this.styles=[k,Re,Oi,f`
      :host {
        display: inline-flex;
        flex-shrink: 0;
        line-height: 0;
        pointer-events: none;
      }
    `]}render(){return Nt(this.expanded,this.size,this.direction,this.label||void 0,this.filled)}};es([a({type:Boolean,reflect:!0})],Me.prototype,"expanded",void 0);es([a({reflect:!0})],Me.prototype,"direction",void 0);es([a({reflect:!0})],Me.prototype,"size",void 0);es([a({type:Boolean,reflect:!0})],Me.prototype,"filled",void 0);es([a({reflect:!0})],Me.prototype,"tone",void 0);es([a({type:Boolean,reflect:!0})],Me.prototype,"muted",void 0);es([a()],Me.prototype,"label",void 0);Me=es([b("lustrous-chevron-icon")],Me);var L=s=>s??c;var he=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Oe=[k,Q,ft,Yt,f`
    :host {
      display: inline-flex;
      vertical-align: middle;
    }
    .btn {
      all: unset;
      box-sizing: border-box;
      position: relative;
      isolation: isolate;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: var(--lustrous-space-s);
      width: 100%;
      min-width: 0;
      border-radius: var(--lustrous-radius-m);
      cursor: pointer;
      user-select: none;
      white-space: nowrap;
      text-decoration: none;
      transition:
        border-radius 180ms ease,
        box-shadow 180ms ease,
        background-color 180ms ease,
        border-color 180ms ease,
        color 180ms ease;
      ${y("body-medium-emphasized")}
    }
    .btn ::slotted(*) {
      min-width: 0;
    }
    .shape-pill {
      border-radius: var(--lustrous-radius-full);
    }

    .variant-primary {
      --lustrous-text-muted: color-mix(in srgb, var(--lustrous-color-on-primary) 80%, transparent);
      background-color: var(--lustrous-color-primary);
      color: var(--lustrous-color-on-primary);
    }
    .variant-primary.focus-ring:focus-visible {
      outline-color: var(--lustrous-color-on-surface);
    }
    .variant-accent {
      --lustrous-text-muted: var(--lustrous-button-accent-muted-foreground);
      background-color: var(--lustrous-button-accent-background);
      color: var(--lustrous-button-accent-foreground);
    }
    .variant-tonal {
      --lustrous-text-muted: var(--lustrous-color-on-surface-variant);
      background-color: var(--lustrous-surface-control);
      color: var(--lustrous-color-on-surface);
    }
    .variant-outline {
      --lustrous-text-muted: var(--lustrous-color-on-surface-variant);
      background-color: transparent;
      border: 1px solid var(--lustrous-color-outline);
      color: var(--lustrous-color-on-surface);
    }
    .variant-bright {
      --lustrous-text-muted: var(--lustrous-color-on-surface-variant);
      background-color: var(--lustrous-color-surface-bright);
      color: var(--lustrous-color-on-surface);
      box-shadow: var(--lustrous-elevation-level1);
    }
    .variant-on-surface {
      background-color: transparent;
      color: inherit;
    }
    .variant-on-surface-variant {
      background-color: transparent;
      color: var(--lustrous-color-on-surface-variant);
    }
    .variant-translucent {
      --lustrous-text-muted: var(--lustrous-color-on-surface-variant);
      background-color: color-mix(in srgb, var(--lustrous-color-surface) 65%, transparent);
      color: var(--lustrous-color-on-surface);
      backdrop-filter: blur(32px);
    }

    .btn.selected {
      background-color: var(--lustrous-color-accent-container);
      color: var(--lustrous-color-on-accent-container);
    }

    .btn.muted:not(.disabled):not(.aria-disabled) {
      color: var(--lustrous-text-muted);
    }

    .btn:is(.disabled, .aria-disabled) {
      --lustrous-text-muted: var(--lustrous-color-state-disabled-label);
      cursor: default;
      color: var(--lustrous-color-state-disabled-label);
      box-shadow: none;
    }
    .btn.disabled {
      pointer-events: none;
    }
    .btn.aria-disabled:not(:disabled):focus-visible::after {
      background-color: var(--lustrous-color-state-focus);
      opacity: 1;
    }
    .btn:is(.disabled, .aria-disabled):is(.variant-primary, .variant-accent, .variant-tonal, .variant-bright, .selected) {
      background-color: var(--lustrous-color-state-disabled);
    }
    .btn:is(.disabled, .aria-disabled).variant-outline {
      border-color: var(--lustrous-color-state-disabled);
    }

    @media (forced-colors: active) {
      .variant-primary.focus-ring:focus-visible {
        outline-color: Highlight;
      }
      .btn::before {
        content: "";
        position: absolute;
        inset: 0;
        border: 1px solid currentColor;
        border-radius: inherit;
        pointer-events: none;
      }
      .btn.selected {
        background-color: Highlight;
        color: HighlightText;
        forced-color-adjust: none;
      }
      .btn.selected::before {
        border-color: Highlight;
      }
      .btn:is(.disabled, .aria-disabled),
      .btn:is(.disabled, .aria-disabled).selected {
        background-color: Canvas;
        color: GrayText;
      }
      .btn:is(.disabled, .aria-disabled)::before {
        border-color: GrayText;
      }
    }
  `,Re],ua=["aria-label","aria-expanded","aria-haspopup","aria-disabled"],dt=class extends S{constructor(){super(...arguments),this.disabled=!1,this.type="button",this.ariaDescription=null,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.formAssociated=!0}static{this.shadowRootOptions={...S.shadowRootOptions,delegatesFocus:!0}}static get observedAttributes(){return[...super.observedAttributes,...ua]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),ua.includes(t)&&this.requestUpdate()}get label(){return this.getAttribute("aria-label")}get isAriaDisabled(){return this.getAttribute("aria-disabled")==="true"}get isVisuallyDisabled(){return this.disabled||this.isAriaDisabled}get form(){return this.internals?.form??null}activate(t){let e=this.form;!e||this.href||(this.type==="submit"?(this.name&&this.internals?.setFormValue(this.value??""),e.requestSubmit()):this.type==="reset"&&e.reset())}handleClick(t){if(this.disabled){t.preventDefault(),t.stopImmediatePropagation();return}if(this.isAriaDisabled){t.preventDefault();return}this.activate(t)}buttonAriaPressed(){}buttonAriaDescribedBy(){}renderControl(t,e){let i=this.disabled?"disabled":this.isAriaDisabled?"aria-disabled":"",r=`btn focus-ring state-layer ${t} ${i}`,o=(this.ariaDescription??this.getAttribute("aria-description"))?.trim()||"",n=o?d`<span id="btn-desc" class="sr-only">${o}</span>`:c,l=[this.buttonAriaDescribedBy()?.trim(),o?"btn-desc":void 0].filter(Boolean),h=l.length?l.join(" "):c;return this.href?d`<a
          part="button"
          class=${r}
          href=${L(this.disabled?void 0:this.href)}
          target=${L(this.target)}
          rel=${L(this.rel??(this.target==="_blank"?"noopener noreferrer":void 0))}
          download=${L(this.download)}
          role=${this.disabled?"link":c}
          aria-disabled=${this.disabled||this.isAriaDisabled?"true":this.getAttribute("aria-disabled")??c}
          aria-label=${this.label||c}
          aria-describedby=${h}
          tabindex=${this.disabled?"-1":c}
          @click=${this.handleClick}
          >${e}</a
        >${n}`:d`<button
        part="button"
        class=${r}
        type="button"
        ?disabled=${this.disabled}
        aria-disabled=${this.disabled?this.isAriaDisabled?"true":c:this.getAttribute("aria-disabled")??c}
        aria-label=${this.label||c}
        aria-describedby=${h}
        aria-pressed=${L(this.buttonAriaPressed())}
        aria-expanded=${L(this.expanded!==void 0?String(this.expanded):this.getAttribute("aria-expanded")??void 0)}
        aria-haspopup=${L(this.getAttribute("aria-haspopup")??void 0)}
        @click=${this.handleClick}
      >
        ${e}</button
      >${n}`}};he([a({type:Boolean,reflect:!0})],dt.prototype,"disabled",void 0);he([a({reflect:!0})],dt.prototype,"type",void 0);he([a({reflect:!0})],dt.prototype,"name",void 0);he([a({reflect:!0})],dt.prototype,"value",void 0);he([a({reflect:!0})],dt.prototype,"href",void 0);he([a({reflect:!0})],dt.prototype,"target",void 0);he([a({reflect:!0})],dt.prototype,"rel",void 0);he([a({reflect:!0})],dt.prototype,"download",void 0);he([a({reflect:!0,converter:{fromAttribute:s=>s===null?void 0:s!=="false",toAttribute:s=>s===void 0?null:s?"":"false"}})],dt.prototype,"expanded",void 0);he([a({attribute:"aria-description",reflect:!0})],dt.prototype,"ariaDescription",void 0);var ss=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},ne=class extends dt{constructor(){super(...arguments),this.variant="accent",this.size="m",this.shape="rounded",this.collapsedDirection="down",this.muted=!1}static{this.styles=[...Oe,f`
      .size-m {
        height: var(--lustrous-button-size-m);
        padding-inline: var(--lustrous-space-l);
      }
      .size-s {
        height: var(--lustrous-button-size-s);
        padding-inline: var(--lustrous-space-m);
      }
      .size-xs {
        height: var(--lustrous-button-size-xs);
        padding-inline: var(--lustrous-space-s);
        gap: var(--lustrous-space-xs);
        ${y("body-small-emphasized")}
      }
      .size-m.has-icon {
        padding-inline: var(--lustrous-space-m) var(--lustrous-space-l);
      }
      .size-s.has-icon {
        padding-inline: var(--lustrous-space-s) var(--lustrous-space-m);
      }
      .size-xs.has-icon {
        padding-inline: var(--lustrous-space-xs) var(--lustrous-space-s);
      }
      .size-m.has-trailing {
        padding-inline: var(--lustrous-space-l) var(--lustrous-space-m);
      }
      .size-s.has-trailing {
        padding-inline: var(--lustrous-space-m) var(--lustrous-space-s);
      }
      .size-xs.has-trailing {
        padding-inline: var(--lustrous-space-s) var(--lustrous-space-xs);
      }
      .size-m.has-icon.has-trailing {
        padding-inline: var(--lustrous-space-m);
      }
      .size-s.has-icon.has-trailing {
        padding-inline: var(--lustrous-space-s);
      }
      .size-xs.has-icon.has-trailing {
        padding-inline: var(--lustrous-space-xs);
      }
      @media (max-width: 768px) {
        .size-s {
          min-width: var(--_lustrous-compact-s-min-target, 44px);
          min-height: var(--_lustrous-compact-s-min-target, 44px);
        }
      }
    `]}stateClasses(){return""}render(){let t=this.size==="xs"?"xs":"s",e=[`variant-${this.variant}`,`size-${this.size}`,`shape-${this.shape}`,this.icon?"has-icon":"",this.trailingIcon||this.expanded!==void 0?"has-trailing":"",this.muted?"muted":"",this.stateClasses()].join(" ");return this.renderControl(e,d`
        ${this.icon?E(this.icon,t):c}
        <slot></slot>
        ${this.expanded!==void 0?Nt(this.expanded,t,this.collapsedDirection):this.trailingIcon?E(this.trailingIcon,t):c}
      `)}};ss([a({reflect:!0})],ne.prototype,"variant",void 0);ss([a({reflect:!0})],ne.prototype,"size",void 0);ss([a({reflect:!0})],ne.prototype,"shape",void 0);ss([a({reflect:!0})],ne.prototype,"icon",void 0);ss([a({reflect:!0,attribute:"trailing-icon"})],ne.prototype,"trailingIcon",void 0);ss([a({reflect:!0,attribute:"collapsed-direction"})],ne.prototype,"collapsedDirection",void 0);ss([a({type:Boolean,reflect:!0})],ne.prototype,"muted",void 0);ne=ss([b("lustrous-button")],ne);function pa(s){return s==="none"?{side:"none",align:"none"}:!s||s==="flip"?{side:"flip",align:"shift"}:{side:s.side??"flip",align:s.align??"shift"}}var fo={top:"bottom",bottom:"top",left:"right",right:"left"};function Fc(s,t,e,i,r={}){let{offset:o=6,padding:n=8,originPadding:l=5}=r,h,p=r.side??"bottom";p==="inline-start"?h=i?"right":"left":p==="inline-end"?h=i?"left":"right":h=p;let m=pa(r.collisionAvoidance),g=vt=>vt==="top"?s.top-o-t.height>=n:vt==="bottom"?s.bottom+o+t.height<=e.height-n:vt==="left"?s.left-o-t.width>=n:s.right+o+t.width<=e.width-n;m.side==="flip"&&!g(h)&&g(fo[h])&&(h=fo[h]);let v=r.align??"center",$=typeof r.alignOffset=="function"?r.alignOffset({side:h,anchor:s}):r.alignOffset??0,C,T;if(h==="top"||h==="bottom"){T=h==="top"?s.top-o-t.height:s.bottom+o;let vt=i?s.right-t.width:s.left,ke=i?s.left:s.right-t.width;C=v==="center"?s.left+(s.width-t.width)/2:v==="start"?vt:ke,C+=i?-$:$}else C=h==="left"?s.left-o-t.width:s.right+o,T=v==="center"?s.top+(s.height-t.height)/2:v==="start"?s.top:s.bottom-t.height,T+=$;let D=T,_=h==="left"||h==="right",q=_?m.side!=="none":m.align!=="none",lt=_?m.align!=="none":m.side!=="none";return q&&(C=Math.min(Math.max(C,n),Math.max(n,e.width-t.width-n))),lt&&(T=Math.min(Math.max(T,n),Math.max(n,e.height-t.height-n))),C=Math.round(C),T=Math.round(T),{x:C,y:T,side:h,origin:jc(s,t,{x:C,y:T,side:h},o,l,Math.abs(T-D))}}var ha=(s,t,e)=>Math.min(Math.max(s,t),Math.max(t,e));function jc(s,t,e,i,r,o){let n=p=>`${Math.round(p*100)/100}px`,l=ha(s.left+s.width/2-e.x,r,t.width-r),h=ha(s.top+s.height/2-e.y,r,t.height-r);return e.side==="top"||e.side==="bottom"?o>i?`${n(l)} ${n(s.top+s.height/2-e.y)}`:e.side==="bottom"?`${n(l)} ${n(-i)}`:`${n(l)} calc(100% + ${i}px)`:e.side==="right"?`${n(-i)} ${n(h)}`:`calc(100% + ${i}px) ${n(h)}`}function pe(s,t,e,i){let r=()=>{let l=getComputedStyle(s).direction==="rtl",h=s.getBoundingClientRect(),p=e(),{offset:m=6,padding:g=8}=p,v={width:document.documentElement.clientWidth,height:document.documentElement.clientHeight};t.style.removeProperty("--_lustrous-available-height"),t.style.removeProperty("--_lustrous-available-width");let $=t.offsetWidth,C=t.offsetHeight,T=p.side??"bottom",D=T==="inline-start"?l?"right":"left":T==="inline-end"?l?"left":"right":T,_=At=>At==="bottom"?v.height-g-(h.bottom+m):At==="top"?h.top-m-g:v.height-g*2,q=At=>At==="right"?v.width-g-(h.right+m):At==="left"?h.left-m-g:v.width-g*2,lt=pa(p.collisionAvoidance),vt=D;if(lt.side==="flip")if(D==="top"||D==="bottom"){let At=fo[D],Ve=_(D),vs=_(At);C>Ve&&(C<=vs||vs>Ve)&&(vt=At)}else{let At=fo[D],Ve=q(D),vs=q(At);$>Ve&&($<=vs||vs>Ve)&&(vt=At)}t.style.setProperty("--_lustrous-available-height",`${Math.max(0,Math.floor(_(vt)))}px`),t.style.setProperty("--_lustrous-available-width",`${Math.max(0,Math.floor(q(vt)))}px`);let ke=t.offsetWidth||$,Us=t.offsetHeight||C,{x:Vs,y:je,side:Ue,origin:Fi}=Fc(h,{width:ke,height:Us},v,l,D==="top"||D==="bottom"?{...p,side:vt}:p);t.style.left=`${Vs}px`,t.style.top=`${je}px`,t.dataset.side=Ue,t.dataset.align=p.align??"center",t.dataset.dir=l?"rtl":"ltr",t.style.setProperty("--_lustrous-transform-origin",Fi),i?.({x:Vs,y:je,side:Ue,anchor:h,rtl:l})},o=!0;r();for(let l=s;l;l=l.parentNode??l.host??null)if(l instanceof Element)for(let h of l.getAnimations?.()??[])h.finished.then(()=>o&&r(),()=>{});let n=new ResizeObserver(r);return n.observe(t),n.observe(s),window.addEventListener("scroll",r,{capture:!0,passive:!0}),window.addEventListener("resize",r),()=>{o=!1,n.disconnect(),window.removeEventListener("scroll",r,{capture:!0}),window.removeEventListener("resize",r)}}var ei=`
  [popover] {
    position: fixed;
    inset: auto;
    margin: 0;
    padding: 0;
    border: 0;
    overflow: visible;
    color: inherit;
    background: none;
  }
  /* Author display rules (e.g. .panel { display: flex }) beat the UA closed-popover rule,
     so restate it explicitly so closed popovers are never painted. */
  [popover]:not(:popover-open) {
    display: none;
  }
`,mo=["button:not([disabled]):not([tabindex='-1'])","[href]:not([tabindex='-1'])","input:not([disabled]):not([tabindex='-1'])","select:not([disabled]):not([tabindex='-1'])","textarea:not([disabled]):not([tabindex='-1'])","[tabindex]:not([tabindex='-1']):not([disabled])","lustrous-button:not([disabled]):not([tabindex='-1'])","lustrous-split-button:not([disabled]):not([tabindex='-1'])","lustrous-icon-button:not([disabled]):not([tabindex='-1'])","lustrous-sidebar-icon-button:not([disabled]):not([tabindex='-1'])","lustrous-text-input:not([disabled]):not([tabindex='-1'])","lustrous-text-area:not([disabled]):not([tabindex='-1'])","lustrous-search-bar:not([disabled]):not([tabindex='-1'])","lustrous-select:not([disabled]):not([tabindex='-1'])","lustrous-checkbox:not([disabled]):not([tabindex='-1'])","lustrous-radio:not([disabled]):not([tabindex='-1'])","lustrous-switch:not([disabled]):not([decorative]):not([tabindex='-1'])","lustrous-pressable:not([disabled]):not([tabindex='-1'])","lustrous-togglable-button:not([disabled]):not([tabindex='-1'])","lustrous-togglable-icon-button:not([disabled]):not([tabindex='-1'])","lustrous-segmented-control:not([disabled]):not([tabindex='-1'])","lustrous-link:not([disabled]):not([tabindex='-1'])"].join(", ");function si(s){for(let t of s){if(t.matches(mo))return t;let e=t.querySelector(mo);if(e)return e}}function bo(s){let t=[];for(let e of s){if(e.matches(mo)){t.push(e);continue}t.push(...e.querySelectorAll(mo))}return t}function G(s,t){for(let e=t;e;e=e.parentNode??e.host??null)if(e===s)return!0;return!1}var _i=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},ii=class extends S{constructor(){super(...arguments),this.tone="default",this.variant="default",this.size="default"}static{this.styles=[k,f`
      :host {
        display: inline-flex;
      }
      .pill {
        box-sizing: border-box;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        gap: var(--lustrous-space-xs);
        height: 24px;
        padding: 0 var(--lustrous-space-s);
        border-radius: var(--lustrous-radius-full);
        white-space: nowrap;
        ${y("body-small-emphasized")}
      }
      .tone-default {
        background: var(--lustrous-color-surface-container-high);
        color: var(--lustrous-color-on-surface);
      }
      .tone-default.variant-inverse {
        background-color: var(--lustrous-color-on-surface);
        color: var(--lustrous-color-surface);
        --lustrous-text-muted: color-mix(in srgb, var(--lustrous-color-surface) 72%, var(--lustrous-color-on-surface));
      }
      .pill.size-compact {
        height: auto;
        min-height: 12px;
        padding-block: 2px;
        padding-inline: var(--lustrous-space-xs);
        box-sizing: border-box;
        font-family: var(--lustrous-font-body);
        font-size: 8px;
        font-weight: 700;
        font-variation-settings: "wdth" 100, "slnt" 0, "ROND" 0, "wght" 700;
        letter-spacing: 0.03em;
        line-height: 1;
        text-transform: uppercase;
      }
      .compact-label {
        display: block;
        text-box-trim: trim-both;
        text-box-edge: cap alphabetic;
      }
      .tone-accent {
        background: var(--lustrous-color-accent-container);
        color: var(--lustrous-color-on-accent-container);
      }
      .tone-positive {
        background: var(--lustrous-color-positive-container);
        color: var(--lustrous-color-on-positive-container);
      }
      .tone-warning {
        background: var(--lustrous-color-warning-container);
        color: var(--lustrous-color-on-warning-container);
      }
      .tone-error {
        background: var(--lustrous-color-error-container);
        color: var(--lustrous-color-on-error-container);
      }
      .tone-cobalt {
        background: var(--lustrous-color-category-cobalt);
        color: var(--lustrous-color-on-category-cobalt);
      }
      .tone-emerald {
        background: var(--lustrous-color-category-emerald);
        color: var(--lustrous-color-on-category-emerald);
      }
      .tone-amber {
        background: var(--lustrous-color-category-amber);
        color: var(--lustrous-color-on-category-amber);
      }
      .tone-rose {
        background: var(--lustrous-color-category-rose);
        color: var(--lustrous-color-on-category-rose);
      }
      .tone-violet {
        background: var(--lustrous-color-category-violet);
        color: var(--lustrous-color-on-category-violet);
      }
      .tone-teal {
        background: var(--lustrous-color-category-teal);
        color: var(--lustrous-color-on-category-teal);
      }
      @media (forced-colors: active) {
        .pill {
          outline: 1px solid currentColor;
          outline-offset: -1px;
        }
      }
    `]}render(){let t=this.size==="compact";return d`
      <span part="badge" class="pill tone-${this.tone} variant-${this.variant} size-${this.size}">
        ${this.icon?E(this.icon,t?10:13):c}
        ${t?d`<span class="compact-label"><slot></slot></span>`:d`<slot></slot>`}
      </span>
    `}};_i([a({reflect:!0})],ii.prototype,"tone",void 0);_i([a({reflect:!0})],ii.prototype,"variant",void 0);_i([a({reflect:!0})],ii.prototype,"size",void 0);_i([a({reflect:!0})],ii.prototype,"icon",void 0);ii=_i([b("lustrous-badge")],ii);var is=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Uc=0,$t=class extends S{constructor(){super(...arguments),this.checked=!1,this.disabled=!1,this.required=!1,this.value="on",this.supportingText="",this.formDisabled=!1,this.hasLabel=!1,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0,this.uid=`lustrous-chk-${++Uc}`,this.onHostClick=t=>{t.composedPath()[0]===this&&!this.isDisabled&&this.toggleFromUser()}}static{this.formAssociated=!0}static{this.shadowRootOptions={...S.shadowRootOptions,delegatesFocus:!0}}get isDisabled(){return this.disabled||this.formDisabled}static get observedAttributes(){return[...super.observedAttributes,"aria-label"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),t==="aria-label"&&this.requestUpdate()}connectedCallback(){super.connectedCallback(),this.defaultChecked??=this.hasAttribute("checked"),this.hasLabel=[...this.childNodes].some(t=>t.nodeType===1||t.nodeType===3&&t.textContent.trim()!==""),this.addEventListener("click",this.onHostClick)}disconnectedCallback(){super.disconnectedCallback(),this.removeEventListener("click",this.onHostClick)}get label(){return this.getAttribute("aria-label")}onSlotChange(t){let e=t.target;this.hasLabel=e.assignedNodes({flatten:!0}).some(i=>i.nodeType===1||i.nodeType===3&&i.textContent.trim()!=="")}toggleFromUser(){this.checked=!this.checked,this.afterUserChange()}afterUserChange(){this.dispatchEvent(new Event("input",{bubbles:!0,composed:!0})),this.dispatchEvent(new Event("change",{bubbles:!0})),this.dispatchEvent(new CustomEvent("lustrous-change",{detail:{checked:this.checked},bubbles:!0,composed:!0}))}get validationAnchor(){}updated(t){super.updated(t),(t.has("checked")||t.has("value")||t.has("required")||t.has("disabled"))&&(this.internals?.setFormValue(this.checked?this.value:null),this.required&&!this.checked?this.internals?.setValidity({valueMissing:!0},"Please check this box if you want to proceed.",this.validationAnchor):this.internals?.setValidity({}))}formResetCallback(){this.checked=this.defaultChecked??!1}formStateRestoreCallback(t){this.checked=t===this.value}formDisabledCallback(t){this.formDisabled=t}get form(){return this.internals?.form??null}get validity(){return this.internals?.validity}get validationMessage(){return this.internals?.validationMessage??""}checkValidity(){return this.internals?.checkValidity()??!0}reportValidity(){return this.internals?.reportValidity()??!0}};is([a({type:Boolean,reflect:!0})],$t.prototype,"checked",void 0);is([a({type:Boolean,reflect:!0})],$t.prototype,"disabled",void 0);is([a({type:Boolean,reflect:!0})],$t.prototype,"required",void 0);is([a({reflect:!0})],$t.prototype,"name",void 0);is([a({reflect:!0})],$t.prototype,"value",void 0);is([a({attribute:"supporting-text"})],$t.prototype,"supportingText",void 0);is([x()],$t.prototype,"formDisabled",void 0);is([x()],$t.prototype,"hasLabel",void 0);var oi=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},fr,Os=class extends $t{constructor(){super(...arguments),this.decorative=!1,this.size="m",this.arrivedWithShadowRoot=!!this.shadowRoot,this.hostFormDisabled=!1}static{fr=this}static{this.styles=[k,f`
      :host {
        display: inline-flex;
        vertical-align: middle;
        -webkit-tap-highlight-color: transparent;
      }
      :host([decorative]) {
        pointer-events: none;
      }
      :host([data-has-label]) {
        display: flex;
      }
      .row {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--lustrous-space-l);
        width: 100%;
        min-height: 44px;
      }
      .text {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-width: 0;
        cursor: pointer;
        color: var(--lustrous-color-on-surface);
        ${y("body-medium")}
      }
      .supporting {
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }

      .track {
        all: unset;
        box-sizing: border-box;
        position: relative;
        display: inline-flex;
        flex-shrink: 0;
        width: var(--_w);
        height: var(--_h);
        border: 2px solid var(--lustrous-color-outline);
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-surface-dim);
        color: var(--lustrous-color-on-surface);
        cursor: pointer;
        transition:
          background-color 180ms cubic-bezier(0.2, 0, 0, 1),
          border-color 180ms cubic-bezier(0.2, 0, 0, 1);
      }
      /* Enforce minimum 44×44px interactive touch target across all sizes. */
      .track::after {
        content: "";
        position: absolute;
        top: 50%;
        left: 50%;
        width: 100%;
        height: 100%;
        min-width: 44px;
        min-height: 44px;
        transform: translate(-50%, -50%);
      }
      .track.decorative {
        cursor: inherit;
        pointer-events: none;
      }
      .track.decorative::after {
        content: none;
      }
      .size-m {
        --_w: 52px;
        --_h: 32px;
        --_layer: 40px;
        --_shift: 20px;
        --_thumb: 16px;
        --_thumb-on: 24px;
      }
      .size-s {
        --_w: 32px;
        --_h: 20px;
        --_layer: 28px;
        --_shift: 12px;
        --_thumb: 12px;
        --_thumb-on: 16px;
      }
      .track.checked {
        border-color: transparent;
        background-color: var(--lustrous-color-accent);
      }

      .layer {
        position: absolute;
        top: 50%;
        inset-inline-start: -6px;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        width: var(--_layer);
        height: var(--_layer);
        border-radius: var(--lustrous-radius-full);
        transform: translateY(-50%) translateX(0);
        transition:
          transform 180ms cubic-bezier(0.2, 0, 0, 1),
          background-color 150ms ease;
        pointer-events: none;
      }
      .track.checked .layer {
        transform: translateY(-50%) translateX(var(--_shift));
      }
      .track.checked:dir(rtl) .layer {
        transform: translateY(-50%) translateX(calc(-1 * var(--_shift)));
      }
      .track:not(.decorative):not(.disabled):focus-visible:not(:hover):not(:active) .layer {
        background-color: var(--lustrous-color-state-focus);
      }
      .track:not(.decorative):not(.disabled):hover .layer {
        background-color: var(--lustrous-color-state-hover);
      }
      .track:not(.decorative):not(.disabled):active .layer {
        background-color: var(--lustrous-color-state-pressed);
      }

      .thumb {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        overflow: hidden;
        width: var(--_thumb);
        height: var(--_thumb);
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-on-surface-variant);
        color: var(--lustrous-color-surface);
        transition:
          width 180ms cubic-bezier(0.2, 0, 0, 1),
          height 180ms cubic-bezier(0.2, 0, 0, 1),
          background-color 180ms cubic-bezier(0.2, 0, 0, 1),
          color 180ms cubic-bezier(0.2, 0, 0, 1);
      }
      .thumb.large {
        width: var(--_thumb-on);
        height: var(--_thumb-on);
      }
      .track.checked .thumb {
        background-color: var(--lustrous-color-on-accent);
        color: var(--lustrous-color-accent);
      }

      /* Focus ring: ring width + offset, plus 2px compensation for the track border. */
      .track::before {
        content: "";
        position: absolute;
        inset: calc(-1 * (var(--lustrous-focus-ring-width) + var(--lustrous-focus-ring-offset)) - 2px);
        border: var(--lustrous-focus-ring-width) solid var(--lustrous-color-on-surface);
        border-radius: inherit;
        opacity: 0;
        pointer-events: none;
        transition: opacity 150ms ease-in-out;
      }
      .track:focus-visible::before {
        opacity: 1;
      }

      .track.disabled {
        cursor: default;
        border-color: var(--lustrous-color-state-disabled);
        background-color: transparent;
      }
      .track.disabled .layer {
        background-color: transparent;
      }
      .track.disabled .thumb {
        background-color: var(--lustrous-color-state-disabled-label);
        color: var(--lustrous-color-surface);
      }
      .track.disabled.checked {
        border-color: transparent;
        background-color: var(--lustrous-color-state-disabled);
      }
      .track.disabled.checked .thumb {
        background-color: var(--lustrous-color-surface);
        color: var(--lustrous-color-state-disabled-label);
      }
      .is-disabled .text,
      .is-disabled .supporting {
        cursor: default;
        color: var(--lustrous-color-state-disabled-label);
      }

      @media (forced-colors: active) {
        .track {
          border-color: ButtonText;
          background-color: Canvas;
        }
        .track.checked {
          border-color: Highlight;
          background-color: Canvas;
        }
        .thumb {
          border: 1px solid ButtonText;
          background-color: ButtonText;
          color: Canvas;
          forced-color-adjust: none;
        }
        .track.checked .thumb {
          border-color: Highlight;
          background-color: Highlight;
          color: HighlightText;
        }
        .track.disabled,
        .track.disabled.checked {
          border-color: GrayText;
          background-color: Canvas;
        }
        .track.disabled .thumb,
        .track.disabled.checked .thumb {
          border-color: GrayText;
          background-color: GrayText;
          color: Canvas;
        }
        .track::before {
          border-color: Highlight;
        }
        .is-disabled .text,
        .is-disabled .supporting {
          color: GrayText;
        }
      }
    `]}static hasUnassignedLightDomLabel(t){for(let e of t)if(e.nodeType===1){if(!e.getAttribute?.("slot"))return!0}else if(e.nodeType===3&&(e.textContent?.trim()??"")!=="")return!0;return!1}get validationAnchor(){return this.track??void 0}onSlotChange(t){let e=t.currentTarget;!this.isConnected||!e?.isConnected||e.getRootNode()!==this.renderRoot||super.onSlotChange(t)}formResetCallback(){this.decorative||super.formResetCallback()}formStateRestoreCallback(t,e){this.decorative||super.formStateRestoreCallback(t)}formDisabledCallback(t){this.hostFormDisabled=t,super.formDisabledCallback(this.decorative?!1:t)}toggleFromUser(){this.decorative||super.toggleFromUser()}willUpdate(t){super.willUpdate(t),!!1&&t.has("decorative")&&(super.formDisabledCallback(this.decorative?!1:this.hostFormDisabled),this.isConnected&&!this.decorative&&!this.hasAttribute("defer-hydration")&&(this.hasUpdated||!this.arrivedWithShadowRoot)&&this.childNodes&&typeof this.childNodes[Symbol.iterator]=="function"&&(this.hasLabel=fr.hasUnassignedLightDomLabel(this.childNodes))),this.toggleAttribute("data-has-label",!this.decorative&&this.hasLabel),this.toggleAttribute("data-disabled",this.isDisabled)}updated(t){if(this.toggleAttribute("data-has-label",!this.decorative&&this.hasLabel),this.toggleAttribute("data-disabled",this.isDisabled),this.decorative){this.internals?.setFormValue(null),this.internals?.setValidity({});return}if(!!1&&this.isConnected&&!this.hasAttribute("defer-hydration")&&(t.has("decorative")||t.get("decorative")===!0)&&(this.hasUpdated||!this.arrivedWithShadowRoot)){let e=this.renderRoot.querySelector("slot:not([name])");if(e&&e.isConnected&&e.getRootNode()===this.renderRoot&&typeof e.assignedNodes=="function"){let i=e.assignedNodes({flatten:!0}).some(r=>r.nodeType===1||r.nodeType===3&&(r.textContent?.trim()??"")!=="");i!==this.hasLabel&&(this.hasLabel=i),this.toggleAttribute("data-has-label",this.hasLabel)}}if(t.has("decorative")){this.internals?.setFormValue(this.checked?this.value:null),this.required&&!this.checked?this.internals?.setValidity({valueMissing:!0},"Please check this box if you want to proceed.",this.validationAnchor):this.internals?.setValidity({});return}super.updated(t)}onTrackClick(){!this.decorative&&!this.isDisabled&&this.toggleFromUser()}onLabelClick(){this.decorative||this.isDisabled||(this.track.focus(),this.toggleFromUser())}render(){let t=this.size==="m",e=t?this.checked?this.icon:this.offIcon:void 0,i=this.checked||t&&!!this.offIcon,r=["track",this.decorative?"decorative":"",`size-${this.size}`,this.checked?"checked":"",this.isDisabled?"disabled":""].filter(Boolean).join(" "),o=d`<span class="layer">
      <span part="thumb" class="thumb ${i?"large":""}">${e?E(e,"xs"):c}</span>
    </span>`;if(this.decorative)return d`<span part="track" class=${r} aria-hidden="true">${o}</span>`;let n=`${this.uid}-label`,l=`${this.uid}-desc`;return d`<div
      class="${this.hasLabel?"row":""} ${this.isDisabled?"is-disabled":""}"
      role=${this.hasLabel&&this.isDisabled?"group":c}
      aria-disabled=${this.hasLabel&&this.isDisabled?"true":c}
    >
      <span part="label" class="text" ?hidden=${!this.hasLabel} @click=${this.onLabelClick}>
        <span id=${n}><slot @slotchange=${this.onSlotChange}></slot></span>
        ${this.supportingText?d`<span class="supporting" id=${l}>${this.supportingText}</span>`:c}
      </span>
      <button
        part="track"
        class=${r}
        type="button"
        role="switch"
        aria-checked=${this.checked?"true":"false"}
        aria-label=${this.label||c}
        aria-labelledby=${!this.label&&this.hasLabel?n:c}
        aria-describedby=${this.supportingText?l:c}
        ?disabled=${this.isDisabled}
        @click=${this.onTrackClick}
      >
        ${o}
      </button>
    </div>`}};oi([a({type:Boolean,reflect:!0})],Os.prototype,"decorative",void 0);oi([a({reflect:!0})],Os.prototype,"size",void 0);oi([a({reflect:!0})],Os.prototype,"icon",void 0);oi([a({reflect:!0,attribute:"off-icon"})],Os.prototype,"offIcon",void 0);oi([I("button")],Os.prototype,"track",void 0);Os=fr=oi([b("lustrous-switch")],Os);var Jt=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Vc=0,Ft=class extends S{constructor(){super(...arguments),this.content="",this.side="top",this.align="center",this.offset=6,this.delay=0,this.disabled=!1,this.onlyWhenTruncated=!1,this.open=!1,this.bubbleId=`lustrous-tooltip-${++Vc}`,this.onEnter=()=>{!this.enabled||!this.isTruncated()||(clearTimeout(this.timer),this.timer=setTimeout(()=>{this.enabled&&this.isTruncated()&&(this.open=!0)},this.delay))},this.onFocusIn=t=>{let e=t.composedPath()[0];this.enabled&&e?.matches?.(":focus-visible")&&this.isTruncated()&&(this.open=!0)},this.onLeave=()=>{clearTimeout(this.timer),this.open=!1},this.onKeydown=t=>{t.key==="Escape"&&this.open&&(this.open=!1)}}static{this.styles=[k,f`
      :host {
        display: inline-block;
        text-align: inherit;
      }
      ::slotted([slot="bubble"]) {
        position: fixed;
        inset: auto;
        margin: 0;
        border: 0;
        box-sizing: border-box;
        min-width: 40px;
        min-height: 26px;
        max-width: var(--lustrous-tooltip-max-width);
        max-height: 40vh;
        overflow: hidden;
        padding: var(--lustrous-space-xs) var(--lustrous-space-m);
        border-radius: var(--lustrous-radius-s);
        background-color: var(--lustrous-color-on-surface);
        color: var(--lustrous-color-surface);
        text-align: center;
        overflow-wrap: anywhere;
        pointer-events: none;
        user-select: none;
        z-index: var(--lustrous-z-tooltip);
        transform-origin: var(--_lustrous-transform-origin, center);
        box-shadow: var(--lustrous-elevation-level1);
        ${y("body-small")}
      }
      ::slotted([slot="bubble"]:not(:popover-open)) {
        display: none;
      }
      @media (forced-colors: active) {
        ::slotted([slot="bubble"]) {
          border: 1px solid CanvasText;
        }
      }
    `]}connectedCallback(){super.connectedCallback(),this.bubble||(this.bubble=document.createElement("div"),this.bubble.slot="bubble",this.bubble.id=this.bubbleId,this.bubble.setAttribute("role","tooltip"),this.bubble.setAttribute("popover","manual")),this.bubble.isConnected||this.append(this.bubble),this.addEventListener("pointerenter",this.onEnter),this.addEventListener("pointerleave",this.onLeave),this.addEventListener("focusin",this.onFocusIn),this.addEventListener("focusout",this.onLeave),document.addEventListener("keydown",this.onKeydown),this.trigger&&this.requestUpdate()}disconnectedCallback(){super.disconnectedCallback(),this.removeEventListener("pointerenter",this.onEnter),this.removeEventListener("pointerleave",this.onLeave),this.removeEventListener("focusin",this.onFocusIn),this.removeEventListener("focusout",this.onLeave),document.removeEventListener("keydown",this.onKeydown),clearTimeout(this.timer),this.cleanupPosition?.(),this.trigger&&this.setDescribedByToken(this.trigger,!1)}setDescribedByToken(t,e){let i=(t.getAttribute("aria-describedby")??"").trim().split(/\s+/).filter(Boolean);if(!e&&!i.includes(this.bubbleId))return;let r=[];for(let n of i)r.includes(n)||r.push(n);let o=e?r.includes(this.bubbleId)?r:[...r,this.bubbleId]:r.filter(n=>n!==this.bubbleId);if(o.length===0)t.removeAttribute("aria-describedby");else{let n=o.join(" ");t.getAttribute("aria-describedby")!==n&&t.setAttribute("aria-describedby",n)}}get enabled(){return!this.disabled&&this.descriptionText.trim()!==""}get descriptionText(){return this.content}fillBubble(t){if(!this.content){Ai(c,t);return}let e=Zt(oe(this.content));Ai(d`<bdi dir=${e}>${Le(this.content,e)}</bdi>`,t)}onPlaced(t,e){}isTruncated(){if(!this.onlyWhenTruncated&&!this.truncationTarget)return!0;let t=this.truncationTarget??(this.onlyWhenTruncated instanceof Element?this.onlyWhenTruncated:this.trigger);return t?t.scrollWidth>t.clientWidth||t.scrollHeight>t.clientHeight:!1}onSlotChange(t){let e=t.currentTarget;if(!this.isConnected||!e?.isConnected||e.getRootNode()!==this.renderRoot)return;let i=e.assignedElements()[0];this.trigger&&this.trigger!==i&&this.setDescribedByToken(this.trigger,!1),this.trigger=i}updated(t){super.updated(t);let e=this.bubble;this.fillBubble(e);let i=this.trigger;if(i){let r=!!(this.onlyWhenTruncated||this.truncationTarget)||i.getAttribute("aria-label")?.trim()===this.descriptionText.trim()||i.textContent?.trim()===this.descriptionText.trim();this.setDescribedByToken(i,this.enabled&&!r&&!i.localName.includes("-"))}if(t.has("open")||t.has("content")||t.has("disabled")||t.has("anchor")||t.has("side")){let r=this.open&&this.enabled,o=this.anchor??i??this;r&&!e.matches(":popover-open")?(e.showPopover?.(),this.cleanupPosition?.(),this.cleanupPosition=pe(o,e,()=>({side:this.side,align:this.align,offset:this.offset}),n=>this.onPlaced(e,n)),zn(e)):r&&(t.has("anchor")||t.has("side"))?(this.cleanupPosition?.(),this.cleanupPosition=pe(o,e,()=>({side:this.side,align:this.align,offset:this.offset}),n=>this.onPlaced(e,n))):!r&&e.matches(":popover-open")&&(this.cleanupPosition?.(),e.hidePopover?.()),t.has("open")&&t.get("open")!==void 0&&this.dispatchEvent(new CustomEvent("lustrous-toggle",{detail:{open:this.open},bubbles:!0,composed:!0}))}}render(){return d`<slot @slotchange=${this.onSlotChange}></slot><slot name="bubble"></slot>`}};Jt([a()],Ft.prototype,"content",void 0);Jt([a({reflect:!0})],Ft.prototype,"side",void 0);Jt([a({reflect:!0})],Ft.prototype,"align",void 0);Jt([a({type:Number})],Ft.prototype,"offset",void 0);Jt([a({type:Number})],Ft.prototype,"delay",void 0);Jt([a({type:Boolean,reflect:!0})],Ft.prototype,"disabled",void 0);Jt([a({reflect:!0,attribute:"only-when-truncated",converter:{fromAttribute:s=>s!==null&&s!=="false",toAttribute:s=>s?"":null}})],Ft.prototype,"onlyWhenTruncated",void 0);Jt([a({attribute:!1})],Ft.prototype,"truncationTarget",void 0);Jt([a({attribute:!1})],Ft.prototype,"anchor",void 0);Jt([a({type:Boolean,reflect:!0})],Ft.prototype,"open",void 0);Jt([x()],Ft.prototype,"trigger",void 0);Ft=Jt([b("lustrous-tooltip")],Ft);var U=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},br,mr="lustrous-menu-opened",qc=/^-?\d+$/,fa='[role="menuitem"], [role="menuitemcheckbox"], [role="menuitemradio"]',Kc=["a[href]","button:not([disabled])",'input:not([disabled]):not([type="hidden"])',"select:not([disabled])","textarea:not([disabled])","summary",'[tabindex]:not([tabindex="-1"])','[contenteditable]:not([contenteditable="false"])'].join(", "),Wc=["hidden","class","style"],Gc=["alignOffset","side","align","offset","minWidth","width","maxHeight","collisionAvoidance","anchor","density","inheritedDensity"];function Ii(s){return s instanceof Element&&s.assignedSlot?s.assignedSlot:s.parentNode?s.parentNode:s instanceof ShadowRoot?s.host:null}function ri(s,t){if(t===s||G(s,t))return!0;for(let e=t;e;e=Ii(e))if(e===s)return!0;return!1}function ma(s,t,e){let i=s.ownerDocument;for(let r=s;r&&r!==i;r=Ii(r))if(r instanceof Element){let o=r.getAttribute(t);if(o!==null&&e.includes(o))return o}}function gr(s){if(!s||!s.isConnected)return!0;let t=s.ownerDocument;for(let e=s;e&&e!==t;e=Ii(e))if(e instanceof HTMLElement&&(e.hidden||getComputedStyle(e).display==="none"))return!0;return!1}function _s(s){if(!(s instanceof HTMLElement)||!s.isConnected||s.hasAttribute("disabled")||s.getAttribute("aria-disabled")==="true"||s.getAttribute("contenteditable")==="false")return null;let t=s.getAttribute("tabindex")?.trim()??"";return s.tabIndex>=0||qc.test(t)||s.hasAttribute("contenteditable")||s.shadowRoot?.delegatesFocus?s:null}function Yc(s){let t=s.parentElement?.closest("details")??null;for(;t;){if(!t.open){let e=s.closest("summary");if(!e||e.parentElement!==t)return!0}t=t.parentElement?.closest("details")??null}return!1}function va(s,t){let e=s.ownerDocument;for(let i=s;i&&i!==e;i=Ii(i))if(i instanceof Element&&(i.hasAttribute("inert")||i.getAttribute("aria-hidden")==="true"&&(!t||!G(i,t))))return!0;return!1}function Zc(s){let t=s.getRootNode();for(;t instanceof ShadowRoot;){let e=t.host;if(e instanceof HTMLElement&&t.delegatesFocus&&(e.getAttribute("tabindex")==="-1"||e.hasAttribute("disabled")))return!0;t=e.getRootNode()}return!1}function vr(s,t=null){return!s.matches(Kc)||s.tabIndex<0||s.matches(":disabled")||Zc(s)||va(s,t)||Yc(s)||gr(s)?!1:getComputedStyle(s).visibility!=="hidden"}function ni(s,t,e){if(!t.includes(s)){if(s instanceof HTMLElement){if(s.hidden||s.hasAttribute("inert"))return;if(e.push(s),s.shadowRoot){ni(s.shadowRoot,t,e);return}}if(s instanceof HTMLSlotElement){let i=s.assignedNodes({flatten:!0});if(i.length>0){for(let r of i)ni(r,t,e);return}}for(let i=s.firstChild;i;i=i.nextSibling)ni(i,t,e)}}function Xc(s,t){if(!s||!(t instanceof HTMLElement)||!G(s,t))return!1;let e=[];ni(s,[],e);let i=e.indexOf(t);if(i===-1)return!1;let r=t===s||t.matches(fa);for(let o=i+1;o<e.length;o++){let n=e[o];if(!(r&&n.matches(fa))&&vr(n))return!0}return!1}function ba(s){if(!s||!s.isConnected||gr(s)||va(s,null))return[];let t=[];ni(s,[],t);let e=[];for(let i of t)i!==s&&vr(i)&&e.push(i);return e}function ga(s,t){let e=Array.isArray(t)?t:[t],i=s.ownerDocument,r=i?.body??i?.documentElement??s.getRootNode(),o=[];ni(r,e,o);let n=o.indexOf(s);if(n===-1)return null;for(let l=n+1;l<o.length;l++){let h=o[l];if(!(h===s||G(s,h))&&!e.some(p=>p&&G(p,h))&&vr(h,s))return h}return null}var Ot=(s,t="var(--lustrous-color-on-surface)",e="var(--lustrous-color-on-surface-variant)")=>`background-color: ${s}; color: ${t}; --lustrous-text-muted: ${e};`,Di=s=>Ot(`var(--lustrous-color-${s}-container)`,`var(--lustrous-color-on-${s}-container)`,`var(--lustrous-color-on-${s}-container)`),Jc={code:Ot("var(--lustrous-color-code-background)","var(--lustrous-color-code-primary-text)","var(--lustrous-color-code-grey-text)"),surface:Ot("var(--lustrous-color-surface)"),"surface-accent":Ot("var(--lustrous-color-surface-accent)"),"surface-bright":Ot("var(--lustrous-color-surface-bright)"),"surface-dim":Ot("var(--lustrous-color-surface-dim)"),"surface-inverted":Ot("var(--lustrous-color-on-surface)","var(--lustrous-color-surface)","color-mix(in srgb, var(--lustrous-color-surface) 74%, var(--lustrous-color-on-surface))"),"surface-container":Ot("var(--lustrous-color-surface-container)"),"surface-container-low":Ot("var(--lustrous-color-surface-container-low)"),"surface-container-high":Ot("var(--lustrous-color-surface-container-high)"),"surface-container-highest":Ot("var(--lustrous-color-surface-container-highest)"),"primary-container":Di("primary"),"accent-container":Ot("var(--lustrous-color-accent-container)","var(--lustrous-color-on-accent-container)"),"tertiary-container":Di("tertiary"),"positive-container":Di("positive"),"warning-container":Di("warning"),"error-container":Di("error"),"on-surface-low":Ot("var(--lustrous-color-on-surface-low)"),"user-bubble":Ot("var(--lustrous-color-user-bubble)","var(--lustrous-color-on-surface)","color-mix(in srgb, var(--lustrous-color-on-surface) 72%, transparent)")},j=class extends S{constructor(){super(...arguments),this.items=[],this.open=!1,this.side="bottom",this.align="start",this.offset=4,this.alignOffset=0,this.collisionAvoidance="flip",this.returnFocusOnEscape=!1,this.companionElement=null,this.initialFocusTarget="popup",this.label="",this.openOnHover=!1,this.hoverOpenDelay=100,this.hoverCloseDelay=0,this.openedByHover=!1,this.hoverAbsorbClick=!1,this.hoverAbsorbClickOnDismiss=!1,this.hoverDismissedAt=Number.NEGATIVE_INFINITY,this.arrivedWithShadowRoot=!!this.shadowRoot,this.inheritedDensity="responsive",this.inheritedSurface="default",this.openSubs=new Set,this.mobileSubPath=null,this.itemTipOpen=!1,this.itemTipContent="",this.itemTipSide="inline-end",this.itemTipAnchor=null,this.mobileViewport=new se(this,"mobile"),this.shortcutScope=new Tt(this,{active:!1}),this.keyboardModality=!1,this.closedByItem=!1,this.closedByHide=!1,this.closedByForwardTab=!1,this.closedByEscape=!1,this.closedByOutsidePress=!1,this.closedByFocusOut=!1,this.activatingItem=!1,this.suppressOutsideFocusOut=!1,this.ignoredSiblingSync=!1,this.openListenersActive=!1,this.companionKeydownActive=!1,this.wasMobileOpen=!1,this.mobileSubGen=0,this.cleanups=new Map,this.dismissedAt=Number.NEGATIVE_INFINITY,this.focusLastOnOpen=!1,this.suppressHoverUntil=Number.NEGATIVE_INFINITY,this.onDocumentPointerDown=t=>{if(!this.open)return;let e=t.composedPath();if(!(this.root&&e.includes(this.root))){for(let i of this.openSubs){let r=this.subPanel(i);if(r&&e.includes(r))return}this.trigger&&e.includes(this.trigger)||this.isInsideCompanion(t.target instanceof Node?t.target:null,t)||(this.closedByOutsidePress=!0,this.requestOpenChange(!1,"outside-press",t)||(this.closedByOutsidePress=!1,this.suppressOutsideFocusOut=!0,clearTimeout(this.suppressOutsideFocusOutTimer),this.suppressOutsideFocusOutTimer=setTimeout(()=>{this.suppressOutsideFocusOut=!1},0)))}},this.onSiblingMenuOpened=t=>{if(!this.open)return;let e=t.detail?.source;if(!(!e||e===this)){if(!this.hasTrigger||this.isDetached){this.ignoreSiblingFocusOut(e);return}this.requestOpenChange(!1,"sibling-open",t)||this.ignoreSiblingFocusOut(e)}},this.onMenuFocusOut=t=>{if(!this.open||this.activatingItem||this.closedByForwardTab||this.suppressOutsideFocusOut)return;let e=t.relatedTarget;if(e&&!this.isInsideMenuTree(e)&&!this.isInsideCompanion(e,t)&&!(this.hasTrigger&&this.trigger&&G(this.trigger,e))){if(this.ignoredSiblingMenu){let i=this.ignoredSiblingMenu,r=this.getDeepActiveElement();if(ri(i,e)||r!==null&&ri(i,r)||this.ignoredSiblingSync&&e instanceof HTMLElement&&e.shadowRoot!==null&&ri(e.shadowRoot,i))return}this.closedByFocusOut=!0,this.requestOpenChange(!1,"focus-out",t)||(this.closedByFocusOut=!1)}},this.onTriggerClick=t=>{if(this.trigger?.disabled)return;let e=t.detail===0;if(this.keyboardModality=e,clearTimeout(this.hoverTimer),this.open&&this.hoverAbsorbClick&&!e){this.hoverAbsorbClick=!1;return}if(!e&&!this.open&&performance.now()-this.hoverDismissedAt<300&&this.hoverAbsorbClickOnDismiss){this.hoverDismissedAt=Number.NEGATIVE_INFINITY,this.hoverAbsorbClickOnDismiss=!1,this.openedByHover=!0,this.hoverAbsorbClick=!1,this.requestOpenChange(!0,"trigger-press",t)||(this.openedByHover=!1);return}!e&&!this.open&&performance.now()-this.dismissedAt<300||this.requestOpenChange(!this.open,"trigger-press",t)},this.onHoverEnter=t=>{clearTimeout(this.hoverTimer),!(!this.openOnHover||this.open||this.trigger?.disabled)&&(this.hoverTimer=setTimeout(()=>{this.openedByHover=!0,this.hoverAbsorbClick=!0,this.requestOpenChange(!0,"trigger-hover",t)||(this.openedByHover=!1,this.hoverAbsorbClick=!1)},this.hoverOpenDelay))},this.onHoverLeave=t=>{clearTimeout(this.hoverTimer),!(!this.open||!this.openedByHover)&&(this.hoverTimer=setTimeout(()=>{this.requestOpenChange(!1,"trigger-hover",t)},this.hoverCloseDelay+br.HOVER_BRIDGE))},this.onPanelEnter=()=>{this.openedByHover&&clearTimeout(this.hoverTimer)},this.onTriggerKeydown=t=>{if(t.key==="ArrowDown"||t.key==="ArrowUp"){t.preventDefault(),this.keyboardModality=!0;let e=t.key==="ArrowUp";this.open?this.focusItem(this.root,e?"last":"first"):(this.focusLastOnOpen=e,this.requestOpenChange(!0,"trigger-press",t)||(this.focusLastOnOpen=!1))}},this.onDocumentKeydown=t=>{if(!(!this.open||t.key!=="Escape"||t.defaultPrevented)){if(this.openSubs.size>0){let e=[...this.openSubs].sort((i,r)=>r.split("/").length-i.split("/").length||r.length-i.length)[0];if(e){t.preventDefault(),this.closeSub(e,!1);return}}if(this.shortcutScope.canHandleEscape(t)){t.preventDefault();let e=this.getDeepActiveElement(),i=e!==null&&this.isInsideCompanion(e);this.closeAll(i,!1,"escape-key",t)}}},this.onCompanionDocumentKeydown=t=>{let e=this.companionElement;if(!this.open||!e||t.defaultPrevented||t.isComposing||t.key!=="Tab"||t.altKey||t.ctrlKey||t.metaKey)return;let i=this.getDeepActiveElement();if(!i||!ri(e,i))return;let r=ba(e),o=r.indexOf(i);if(t.shiftKey){if(o>0){t.preventDefault(),r[o-1].focus();return}o<=0&&this.focusActiveOrEdgeItem("first")&&t.preventDefault();return}if(o>=0&&o<r.length-1){t.preventDefault(),r[o+1].focus();return}let n=this.trigger??_s(this.anchor);if(n){t.preventDefault(),this.closedByForwardTab=!0;let l=()=>{let h=ga(n,[this.root,e]);h?h.focus():n.focus({preventScroll:!0})};this.requestOpenChange(!1,"focus-out",t,l)||(this.closedByForwardTab=!1);return}this.closedByFocusOut=!0,this.requestOpenChange(!1,"focus-out",t)||(t.preventDefault(),this.closedByFocusOut=!1)}}static{br=this}static{this.styles=[k,P(ei),f`
      :host {
        display: inline-block;
      }
      .menu {
        box-sizing: border-box;
        width: 240px;
        max-height: min(
          var(--_lustrous-available-height, var(--_lustrous-menu-max-height, 320px)),
          var(--_lustrous-menu-max-height, 320px)
        );
        overflow-y: auto;
        padding: var(--lustrous-space-s);
        border: 1px solid var(--lustrous-color-outline-variant);
        border-radius: var(--lustrous-radius-l);
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        box-shadow: var(--lustrous-elevation-level2);
        z-index: var(--lustrous-z-dropdown);
        scrollbar-width: thin;
        scrollbar-color: var(--lustrous-color-on-surface-low) transparent;
      }
      .menu:not(:popover-open) {
        display: none;
      }
      .menu:focus:not(:focus-visible) {
        outline: none;
      }
      :host([max-height="available"]) .menu {
        max-height: var(--_lustrous-available-height, calc(100dvh - 32px));
      }
      :host([width]:not([width="max-content"])) .menu[data-path="root"] {
        width: var(--_lustrous-menu-width, 240px);
        max-width: var(--_lustrous-available-width, calc(100vw - 32px));
      }
      :host([width="max-content"]) .menu[data-path="root"] {
        width: max-content;
        min-width: min(var(--_lustrous-menu-min-width, 240px), var(--_lustrous-available-width, calc(100vw - 32px)));
        max-width: var(--_lustrous-available-width, calc(100vw - 32px));
      }
      .menu::-webkit-scrollbar {
        width: 12px;
      }
      .menu::-webkit-scrollbar-button {
        display: none;
        width: 0;
        height: 0;
      }
      .menu::-webkit-scrollbar-thumb {
        border: 4px solid transparent;
        border-radius: var(--lustrous-radius-full);
        background-clip: padding-box;
        background-color: var(--lustrous-color-on-surface-low);
      }
      .menu::-webkit-scrollbar-track {
        margin-block: var(--lustrous-space-s);
        background-color: transparent;
      }
      .item {
        all: unset;
        box-sizing: border-box;
        position: relative;
        isolation: isolate;
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-s);
        width: 100%;
        min-height: 36px;
        padding: var(--lustrous-space-s);
        border-radius: var(--lustrous-radius-m);
        color: inherit;
        text-decoration: none;
        cursor: pointer;
        user-select: none;
        ${y("body-small")}
      }
      .item::after {
        content: "";
        position: absolute;
        inset: 0;
        z-index: -1;
        border-radius: inherit;
        background-color: var(--lustrous-color-state-hover);
        opacity: 0;
        pointer-events: none;
        transition: opacity 150ms ease-in-out;
      }
      .item:hover::after,
      .item:focus-visible::after,
      .item.sub-open::after {
        opacity: 1;
      }
      .item:active::after {
        background-color: var(--lustrous-color-state-pressed);
      }
      .item:focus-visible {
        outline: 2px solid currentColor;
        outline-offset: -2px;
      }
      .item.selected:not([data-bg]),
      .item.sub-open:not([data-bg]) {
        background-color: var(--lustrous-color-surface-dim);
      }
      .mobile-sub-header .label {
        ${y("body-small-emphasized")}
      }
      .item.destructive {
        color: var(--lustrous-color-error);
      }
      .item[aria-disabled="true"] {
        opacity: 0.38;
        cursor: default;
        pointer-events: auto;
      }
      .item[aria-disabled="true"]::after {
        opacity: 0;
      }
      .lead {
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: center;
        width: 20px;
        height: 20px;
      }
      .lead.nudge {
        width: 16px;
      }
      .trail {
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        gap: var(--lustrous-space-xs);
      }
      .text {
        display: flex;
        flex-direction: column;
        flex-grow: 1;
        justify-content: center;
        min-width: 0;
        min-height: 20px;
      }
      .label-row {
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-s);
        min-width: 0;
      }
      .label {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
      lustrous-badge {
        flex-shrink: 0;
      }
      lustrous-badge.accent::part(badge) {
        background: var(--lustrous-color-accent-container);
        color: var(--lustrous-color-on-surface);
      }
      .hover-trail {
        display: none;
        color: var(--lustrous-color-on-surface-variant);
      }
      .item:hover .hover-trail,
      .item:focus-visible .hover-trail,
      .item:focus .hover-trail {
        display: inline-flex;
      }
      /* Mobile (<=768px): 44px touch targets, 24px leading graphics, and body-large labels. */
      @media ${R(O.mobile)} {
        .item {
          min-height: 44px;
          padding-block: var(--lustrous-space-m);
        }
        .lead:not(.nudge),
        .lead:not(.nudge) svg {
          width: 24px;
          height: 24px;
        }
        .text {
          min-height: 24px;
        }
        .label {
          ${y("body-large")}
        }
        .mobile-sub-header .label {
          ${y("body-large-emphasized")}
        }
      }
      /* Compact density: placed after the mobile media query so compact overrides mobile 44px sizing. */
      .menu.compact .item {
        gap: var(--lustrous-menu-compact-content-gap);
        min-height: 32px;
        padding-block: var(--lustrous-space-xs);
        padding-inline: var(--lustrous-menu-compact-padding-inline);
        border-radius: var(--lustrous-radius-s);
      }
      .menu.compact .lead:not(.nudge),
      .menu.compact .lead:not(.nudge) svg {
        width: 20px;
        height: 20px;
      }
      .menu.compact .text {
        min-height: 20px;
      }
      .menu.compact .label-row {
        gap: var(--lustrous-menu-compact-content-gap);
      }
      .menu.compact .label {
        ${y("body-small")}
        font-size: var(--lustrous-menu-compact-label-size);
        line-height: var(--lustrous-menu-compact-label-line-height);
      }
      .menu.compact .mobile-sub-header .label {
        ${y("body-small-emphasized")}
        font-size: var(--lustrous-menu-compact-label-size);
        line-height: var(--lustrous-menu-compact-label-line-height);
      }
      .menu.compact lustrous-badge::part(badge) {
        padding-inline: var(--lustrous-menu-compact-badge-padding-inline);
      }
      /* Frosted glass platter surface: remapped on internal .menu panels (never :host) via non-cyclic platter tokens. */
      .menu.glass {
        --lustrous-color-on-surface: var(--lustrous-platter-on-surface);
        --lustrous-color-on-surface-control: var(--lustrous-platter-on-surface-control);
        --lustrous-color-on-surface-low: var(--lustrous-platter-on-surface-low);
        --lustrous-color-on-surface-variant: var(--lustrous-platter-on-surface-variant);
        --lustrous-color-outline-variant: var(--lustrous-platter-border-color);
        --lustrous-color-state-disabled: var(--lustrous-platter-state-disabled);
        --lustrous-color-state-focus: var(--lustrous-platter-state-focus);
        --lustrous-color-state-hover: var(--lustrous-platter-state-hover);
        --lustrous-color-state-pressed: var(--lustrous-platter-state-pressed);
        --lustrous-color-surface: var(--lustrous-platter-surface);
        --lustrous-color-surface-container: var(--lustrous-platter-surface-container);
        --lustrous-color-surface-container-high: var(--lustrous-platter-surface-container-high);
        --lustrous-color-surface-container-highest: var(--lustrous-platter-surface-container-highest);
        --lustrous-color-surface-container-low: var(--lustrous-platter-surface-container-low);
        --lustrous-color-surface-dim: var(--lustrous-platter-surface-dim);
        --lustrous-elevation-level1: var(--lustrous-platter-elevation-level1);
        --lustrous-elevation-level2: var(--lustrous-platter-elevation-level2);
        --lustrous-text-muted: var(--lustrous-platter-on-surface-variant);
        border: 1px solid var(--lustrous-platter-border-color);
        background-color: var(--lustrous-platter-background);
        box-shadow: var(--lustrous-platter-elevation-level2);
        backdrop-filter: var(--lustrous-platter-backdrop-filter);
      }
      .menu.glass .item.sub-open:not([data-bg]) {
        background-color: var(--lustrous-platter-submenu-open-bg);
      }
      .desc {
        color: var(--lustrous-color-on-surface-variant);
        display: -webkit-box;
        -webkit-box-orient: vertical;
        -webkit-line-clamp: 1;
        overflow: hidden;
        ${y("body-small")}
      }
      .desc.lines-2 {
        -webkit-line-clamp: 2;
      }
      .desc.lines-3 {
        -webkit-line-clamp: 3;
      }
      .desc.lines-none {
        display: block;
      }
      .shortcut {
        color: var(--lustrous-color-on-surface-variant);
        white-space: nowrap;
        ${y("body-small")}
      }
      .header {
        margin-top: var(--lustrous-space-xs);
        padding: var(--lustrous-space-xs) var(--lustrous-space-s);
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small-emphasized")}
      }
      .group:first-child .header,
      .header:first-child {
        margin-top: 0;
      }
      .divider {
        height: 1px;
        margin: var(--lustrous-space-s);
        background-color: var(--lustrous-color-outline-variant);
      }
      .sub {
        display: contents;
      }
      lustrous-switch {
        pointer-events: none;
      }
      @media (prefers-reduced-transparency: reduce) {
        .menu.glass {
          background-color: var(--lustrous-color-surface-bright);
          backdrop-filter: none;
        }
      }
      @media (forced-colors: active) {
        .menu {
          border: 1px solid CanvasText;
        }
        .menu.glass {
          border: 1px solid CanvasText;
          background-color: Canvas;
          backdrop-filter: none;
        }
        .item:focus-visible {
          outline-color: Highlight;
        }
        .menu .item[aria-disabled="true"],
        .menu .item.destructive[aria-disabled="true"] {
          opacity: 1;
          color: GrayText;
          --lustrous-text-muted: GrayText;
        }
        .item[aria-disabled="true"] .desc,
        .item[aria-disabled="true"] .shortcut {
          color: GrayText;
        }
        .hover-trail {
          color: inherit;
        }
        .divider {
          background-color: CanvasText;
        }
        .item.selected,
        .item.selected-bg {
          outline: 1px solid Highlight;
          outline-offset: -1px;
        }
      }
    `,P(Object.entries(Jc).map(([t,e])=>`.item[data-bg="${t}"] { ${e} }`).join(`
`)),P(Ge(".menu:popover-open"))]}static{this.HOVER_BRIDGE=150}get hasTrigger(){return!!this.trigger}get isDetached(){return!this.hasTrigger&&!!this.anchor}get effectiveCompact(){return(this.density??this.inheritedDensity)==="compact"}get effectiveGlass(){return(this.surface??this.inheritedSurface)==="glass"}syncInheritedContext(){!this.isConnected||(this.inheritedDensity=ma(this,"data-menu-density",["compact","responsive"])??"responsive",this.inheritedSurface=ma(this,"data-menu-surface",["glass","default"])??"default")}connectedCallback(){super.connectedCallback(),document.addEventListener("keydown",this.onDocumentKeydown),this.hasUpdated&&this.syncTriggerFromSlot(),this.arrivedWithShadowRoot||this.syncInheritedContext(),this.open&&this.root?.matches(":popover-open")&&(this.startOpenListeners(),this.startScopeObserver()),this.shortcutScope.setActive(this.open)}firstUpdated(t){super.firstUpdated(t),!!1&&this.arrivedWithShadowRoot&&this.syncInheritedContext()}disconnectedCallback(){super.disconnectedCallback(),document.removeEventListener("keydown",this.onDocumentKeydown),this.stopOpenListeners(),this.syncCompanionKeydownListener(!1),this.cancelInitialFocusFrame(),this.mobileSubGen++,clearTimeout(this.hoverTimer),this.hideItemTooltip(),this.stopScopeObserver(),this.bindTrigger(void 0);for(let t of this.cleanups.values())t();this.cleanups.clear()}willUpdate(t){super.willUpdate(t),!!1&&this.isConnected&&(this.hasUpdated||!this.arrivedWithShadowRoot)&&(!this.hasUpdated||t.has("open")&&this.open||t.has("density")||t.has("surface"))&&this.syncInheritedContext();let e=this.mobileViewport.matches&&this.open;this.wasMobileOpen&&!e&&this.mobileSubPath!==null&&(this.mobileSubPath=null),this.wasMobileOpen=e,t.has("open")&&(this.shortcutScope.setActive(this.open),this.mobileSubPath=null,this.open&&(this.closedByItem=!1,this.closedByHide=!1,this.closedByForwardTab=!1,this.closedByEscape=!1,this.closedByOutsidePress=!1,this.closedByFocusOut=!1)),t.has("maxHeight")&&F(this,"--_lustrous-menu-max-height",typeof this.maxHeight=="number"&&Number.isFinite(this.maxHeight)?`${this.maxHeight}px`:void 0),t.has("width")&&F(this,"--_lustrous-menu-width",typeof this.width=="number"&&Number.isFinite(this.width)?`${this.width}px`:void 0),t.has("minWidth")&&F(this,"--_lustrous-menu-min-width",typeof this.minWidth=="number"&&Number.isFinite(this.minWidth)&&this.minWidth>=0?`${this.minWidth}px`:void 0)}requestOpenChange(t,e,i,r){if(t===this.open)return!0;let o=new CustomEvent("lustrous-open-change",{detail:{open:t,reason:e,...i?{sourceEvent:i}:{}},bubbles:!0,composed:!0,cancelable:!0});if(!this.dispatchEvent(o))return!1;let n=!t&&this.mobileViewport.matches?this.resolveMobileState().resolvedSubmenus:[];if(this.open=t,!t){this.mobileSubPath=null;try{r?.()}finally{this.notifySubmenusOnRootClose(n)}}return!0}getDeepActiveElement(){let t=typeof document<"u"?document.activeElement:null;for(;t?.shadowRoot?.activeElement;)t=t.shadowRoot.activeElement;return t instanceof HTMLElement?t:null}isInsideMenuTree(t){if(!t)return!1;if(this.root&&G(this.root,t))return!0;for(let e of this.openSubs){let i=this.subPanel(e);if(i&&G(i,t))return!0}return!1}isInsideCompanion(t,e){let i=this.companionElement;return i?t&&ri(i,t)?!0:e&&typeof e.composedPath=="function"?e.composedPath().some(r=>r instanceof Node&&ri(i,r)):!1:!1}syncCompanionKeydownListener(t){if(typeof document>"u")return;let e=t??(!!1&&this.isConnected&&this.open&&!!this.companionElement);e&&!this.companionKeydownActive?(document.addEventListener("keydown",this.onCompanionDocumentKeydown),this.companionKeydownActive=!0):!e&&this.companionKeydownActive&&(document.removeEventListener("keydown",this.onCompanionDocumentKeydown),this.companionKeydownActive=!1)}startOpenListeners(){this.openListenersActive||typeof document>"u"||(this.openListenersActive=!0,document.addEventListener("pointerdown",this.onDocumentPointerDown,{capture:!0,passive:!0}),document.addEventListener(mr,this.onSiblingMenuOpened),this.syncCompanionKeydownListener())}stopOpenListeners(){this.openListenersActive&&typeof document<"u"&&(document.removeEventListener("pointerdown",this.onDocumentPointerDown,{capture:!0}),document.removeEventListener(mr,this.onSiblingMenuOpened)),this.openListenersActive=!1,this.syncCompanionKeydownListener(!1),this.suppressOutsideFocusOut=!1,clearTimeout(this.suppressOutsideFocusOutTimer),this.clearIgnoredSibling()}clearIgnoredSibling(){this.ignoredSiblingMenu=void 0,this.ignoredSiblingSync=!1,this.ignoredSiblingRaf!==void 0&&(cancelAnimationFrame(this.ignoredSiblingRaf),this.ignoredSiblingRaf=void 0),clearTimeout(this.ignoredSiblingTimer),this.ignoredSiblingTimer=void 0}ignoreSiblingFocusOut(t){this.clearIgnoredSibling(),this.ignoredSiblingMenu=t,this.ignoredSiblingSync=!0,queueMicrotask(()=>{this.ignoredSiblingMenu===t&&(this.ignoredSiblingSync=!1)});let e=()=>{this.ignoredSiblingTimer=setTimeout(()=>{this.ignoredSiblingMenu===t&&(this.ignoredSiblingMenu=void 0,this.ignoredSiblingSync=!1),this.ignoredSiblingTimer=void 0},0)};typeof requestAnimationFrame=="function"?this.ignoredSiblingRaf=requestAnimationFrame(()=>{this.ignoredSiblingRaf=void 0,e()}):e()}cancelInitialFocusFrame(){this.initialFocusRaf!==void 0&&(cancelAnimationFrame(this.initialFocusRaf),this.initialFocusRaf=void 0)}positionRoot(){let t=this.root;t&&(this.cleanups.get("root")?.(),this.cleanups.set("root",pe(this.anchor??this.trigger??this,t,()=>{let e=Number.isFinite(this.alignOffset)?this.alignOffset:0;return{side:this.side,align:this.align,offset:this.offset,alignOffset:this.align==="end"?-e:e,collisionAvoidance:this.collisionAvoidance}})))}isScopeHidden(){return this.isConnected?gr(this.anchor??this.trigger??this):!0}startScopeObserver(){if(this.stopScopeObserver(),typeof MutationObserver>"u"||typeof document>"u")return;let t=()=>{this.open&&this.isScopeHidden()&&this.requestOpenChange(!1,"anchor-hidden")};this.scopeObserver=new MutationObserver(t);let e=new Map,i=(o,n)=>{let l=e.get(o)??{attributes:!1,childList:!1};l[n]=!0,e.set(o,l)},r=this.anchor??this.trigger??this;for(let o=r;o&&o!==document;o=Ii(o))o instanceof HTMLElement&&i(o,"attributes"),o.parentNode&&i(o.parentNode,"childList");for(let[o,n]of e)this.scopeObserver.observe(o,{...n.attributes?{attributes:!0,attributeFilter:Wc}:{},...n.childList?{childList:!0}:{}})}stopScopeObserver(){this.scopeObserver?.disconnect(),this.scopeObserver=void 0}show(){this.requestOpenChange(!0,"imperative")}hide(){let t=this.closedByHide;this.closedByHide=!0,this.requestOpenChange(!1,"imperative")||(this.closedByHide=t)}validReturnFocusTarget(){let t=_s(this.returnFocus instanceof Element?this.returnFocus:null);return!t||typeof document<"u"&&t===document.body?null:t}resolveLiveSlot(t,e){let i=t.currentTarget,r=i?.isConnected&&i.getRootNode()===this.renderRoot?i:this.renderRoot.querySelector(e);return r?.isConnected&&r.getRootNode()===this.renderRoot?r:null}bindTrigger(t){t!==this.trigger&&(this.trigger?.removeEventListener("click",this.onTriggerClick),this.trigger?.removeEventListener("keydown",this.onTriggerKeydown),this.trigger?.removeEventListener("pointerenter",this.onHoverEnter),this.trigger?.removeEventListener("pointerleave",this.onHoverLeave),this.trigger=t,t?.addEventListener("click",this.onTriggerClick),t?.addEventListener("keydown",this.onTriggerKeydown),t?.addEventListener("pointerenter",this.onHoverEnter),t?.addEventListener("pointerleave",this.onHoverLeave),this.syncTriggerAria())}syncTriggerFromSlot(){if(!this.isConnected)return;let t=this.renderRoot.querySelector('slot[name="trigger"]');!t?.isConnected||t.getRootNode()!==this.renderRoot||this.bindTrigger(t.assignedElements()[0])}onTriggerSlotChange(t){if(!this.isConnected)return;let e=this.resolveLiveSlot(t,'slot[name="trigger"]');e&&this.bindTrigger(e.assignedElements()[0])}syncTriggerAria(){this.trigger&&(this.trigger.setAttribute("aria-haspopup","menu"),this.trigger.setAttribute("aria-expanded",this.open?"true":"false"))}showItemTooltip(t,e,i=!1){if(t.tooltip){if(i&&!this.keyboardModality)return;this.itemTipAnchor=e,this.itemTipContent=t.tooltip,this.itemTipSide="inline-end",this.itemTipOpen=!0;return}if(i||this.mobileViewport.matches&&!this.effectiveCompact)return;let r=e.querySelector(".label");r&&(r.scrollWidth>r.clientWidth||r.scrollHeight>r.clientHeight)?(this.itemTipAnchor=e,this.itemTipContent=t.label,this.itemTipSide="top",this.itemTipOpen=!0):this.hideItemTooltip()}hideItemTooltip(){this.itemTipOpen=!1,this.itemTipAnchor=null,this.itemTip&&(this.itemTip.open=!1,this.itemTip.querySelector("[popover]")?.hidePopover?.())}enabledItems(t){return[...t.querySelectorAll(".item")].filter(e=>e.closest(".menu")===t&&e.getAttribute("aria-disabled")!=="true")}setRovingTabindex(t,e){for(let i of this.enabledItems(t))i.tabIndex=i===e?0:-1}focusItem(t,e,i,r=!1){let o=this.enabledItems(t);if(!o.length)return!1;let n=i?o.indexOf(i):-1,l=e==="first"?0:e==="last"?o.length-1:e==="next"?(n+1)%o.length:(n-1+o.length)%o.length,h=o[l];return this.setRovingTabindex(t,h),h.focus({preventScroll:r}),!0}applyInitialFocus(t){if(this.cancelInitialFocusFrame(),this.isDetached){let e=this.initialFocusTarget;e==="first"||e==="last"?this.focusItem(t,e,void 0,!0)||t.focus({preventScroll:!0}):t.focus({preventScroll:!0}),typeof requestAnimationFrame=="function"&&(this.initialFocusRaf=requestAnimationFrame(()=>{if(this.initialFocusRaf=void 0,!this.open||!this.isConnected||!this.isDetached||this.root!==t)return;let r=this.shadowRoot?.activeElement??null,o=this.getDeepActiveElement(),n=_s(this.anchor),l=o===n||n!==null&&o!==null&&G(n,o)||o===document.body||o===null;e==="popup"?r===null&&l&&t.focus({preventScroll:!0}):(r===t||r===null&&l)&&this.focusItem(t,e,void 0,!0)}));return}this.openedByHover||this.focusItem(t,this.focusLastOnOpen?"last":"first")}menuOf(t){return t.closest(".menu")}focusActiveOrEdgeItem(t){if(!this.root)return!1;let e=this.enabledItems(this.root).find(i=>i.tabIndex===0);return e?(e.focus({preventScroll:!0}),!0):this.focusItem(this.root,t,void 0,!0)}focusFirstCompanionControl(){let t=ba(this.companionElement)[0];return t?(t.focus({preventScroll:!0}),!0):!1}closeAll(t,e=!1,i=e?"item-press":"imperative",r){let o=this.closedByItem,n=this.closedByEscape;this.closedByItem=e,this.closedByEscape=i==="escape-key";let l=()=>{if(e||this.returnFocusOnEscape&&i==="escape-key"){let h=this.validReturnFocusTarget();if(h){h.focus({preventScroll:!0});return}}if(t){if(this.trigger)this.trigger.focus();else if(this.isDetached&&this.returnFocus!==!1){let h=this.getDeepActiveElement();(!e||h===null||typeof document<"u"&&h===document.body||this.isInsideMenuTree(h))&&(this.validReturnFocusTarget()??_s(this.anchor))?.focus({preventScroll:!0})}}};return this.requestOpenChange(!1,i,r,l)?!0:(this.closedByItem=o,this.closedByEscape=n,!1)}findDesktopSubmenuByPath(t,e){let i=e.split("/"),r=t,o=null;for(let n of i){let l=n.split("."),h,p=r;for(let m=0;m<l.length;m++){let g=Number(l[m]);if(!Number.isInteger(g)||g<0||g>=p.length)return null;if(h=p[g],m<l.length-1){if(!h||h.type!=="section")return null;p=h.items}}if(!h||h.type!=="submenu")return null;o=h,r=h.items}return o}emitSubmenuOpenChange(t,e){let i,r=!1,o=n=>{r||(i=n,r=!0)};for(let n of t){try{n.onOpenChange?.(e)}catch(l){o(l)}try{let l=new CustomEvent("lustrous-submenu-open-change",{detail:{...n.id!==void 0?{id:n.id}:{},label:n.label,open:e},bubbles:!0,composed:!0});this.dispatchEvent(l)}catch(l){o(l)}}if(r)throw i}notifySubmenusOnRootClose(t){let e,i=!1;try{this.closeAllDesktopSubs(!0)}catch(r){e=r,i=!0}if(t.length>0)try{this.emitSubmenuOpenChange([...t].reverse(),!1)}catch(r){i||(e=r,i=!0)}if(i)throw e}getDefaultOpenMobilePath(t,e=""){for(let i=0;i<t.length;i++){let r=t[i],o=`${e}${i}`;if(r.type==="submenu"&&r.defaultOpen&&!r.disabled)return[r.id??o,...this.getDefaultOpenMobilePath(r.items)];if(r.type==="section"){let n=r.id??o,l=this.getDefaultOpenMobilePath(r.items,`${n}/`);if(l.length>0)return l}}return[]}findMobileSubmenuByKey(t,e,i=""){for(let r=0;r<t.length;r++){let o=t[r],n=`${i}${r}`;if(o.type==="submenu"){if((o.id??n)===e)return o}else if(o.type==="section"){let l=o.id??n,h=this.findMobileSubmenuByKey(o.items,e,`${l}/`);if(h)return h}}return null}resolveMobileState(){if(!this.mobileViewport.matches||!this.open)return{activeSubmenu:null,resolvedPath:[],resolvedSubmenus:[],displayedItems:this.items};let t=this.mobileSubPath??this.getDefaultOpenMobilePath(this.items),e=this.items,i=null,r=[],o=[];for(let n of t){let l=this.findMobileSubmenuByKey(e,n);if(!l||l.disabled)break;i=l,r.push(n),o.push(l),e=l.items}return{activeSubmenu:i,resolvedPath:r,resolvedSubmenus:o,displayedItems:e}}openMobileSub(t,e){if(!this.open||!this.mobileViewport.matches)return;let{resolvedPath:i,displayedItems:r}=this.resolveMobileState();if(e!==void 0&&i.length!==e)return;let o=this.findMobileSubmenuByKey(r,t);if(!o||o.disabled)return;let n=++this.mobileSubGen;this.hideItemTooltip(),this.suppressHoverUntil=performance.now()+100,this.mobileSubPath=[...i,t],this.updateComplete.then(()=>{if(!this.open||!this.isConnected||n!==this.mobileSubGen)return;let l=this.root?.querySelector(".mobile-sub-header");l?.isConnected&&(this.setRovingTabindex(this.root,l),l.focus())}),this.emitSubmenuOpenChange([o],!0)}popMobileSub(t){if(!this.open||!this.mobileViewport.matches)return;let{resolvedPath:e,resolvedSubmenus:i}=this.resolveMobileState();if(e.length===0||t!==void 0&&e.length!==t)return;let r=e[e.length-1],o=i[i.length-1],n=++this.mobileSubGen;this.hideItemTooltip(),this.suppressHoverUntil=performance.now()+100,this.mobileSubPath=e.slice(0,-1),this.updateComplete.then(()=>{if(!this.open||!this.isConnected||n!==this.mobileSubGen)return;let l=this.root?.querySelector(`.item[data-mobile-sub="${CSS.escape(r)}"]`);l?.isConnected&&(this.setRovingTabindex(this.root,l),l.focus())}),o&&this.emitSubmenuOpenChange([o],!1)}onMenuKeydown(t){let e=t.composedPath().find(h=>h instanceof HTMLElement&&h.classList?.contains("item")),i=t.currentTarget;if(e&&this.menuOf(e)!==i)return;this.keyboardModality=!0,this.suppressOutsideFocusOut=!1,t.stopPropagation();let r=getComputedStyle(this).direction==="rtl",o=r?"ArrowLeft":"ArrowRight",n=r?"ArrowRight":"ArrowLeft",l=i.dataset.path!=="root";switch(t.key){case"ArrowDown":t.preventDefault(),this.focusItem(i,e?"next":"first",e);return;case"ArrowUp":t.preventDefault(),this.focusItem(i,e?"prev":"last",e);return;case"Home":t.preventDefault(),this.focusItem(i,"first");return;case"End":t.preventDefault(),this.focusItem(i,"last");return;case"Enter":case" ":e&&(t.preventDefault(),e.click());return;case"Escape":if(!l&&!this.shortcutScope.canHandleEscape(t))return;t.preventDefault(),l?this.closeSub(i.dataset.path,!0):this.closeAll(!0,!1,"escape-key",t);return;case"Tab":{let p=this.getDeepActiveElement()??(t.target instanceof Node?t.target:null),m=!t.defaultPrevented&&!t.shiftKey&&!t.altKey&&!t.ctrlKey&&!t.metaKey&&!t.isComposing,g=!this.root||!p||G(this.root,p)&&!Xc(this.root,p);if(m&&g){if(this.focusFirstCompanionControl()){t.preventDefault();return}if(this.isDetached){let v=_s(this.anchor);if(v){t.preventDefault(),this.closedByForwardTab=!0;let $=()=>{let C=ga(v,[this.root,this.companionElement]);C?C.focus():v.focus({preventScroll:!0})};this.requestOpenChange(!1,"focus-out",t,$)||(this.closedByForwardTab=!1);return}}}this.closedByFocusOut=!0,this.closeAll(!1,!1,"focus-out",t)||(t.preventDefault(),this.closedByFocusOut=!1);return}default:if(t.key===o&&e?.dataset.mobileSub){t.preventDefault();let h=e.dataset.mobileDepth!==void 0?Number(e.dataset.mobileDepth):void 0;this.openMobileSub(e.dataset.mobileSub,h)}else if(t.key===o&&e?.dataset.sub)t.preventDefault(),this.openSub(e.dataset.sub,e,!0);else if(t.key===n&&!l&&this.resolveMobileState().activeSubmenu)t.preventDefault(),this.popMobileSub();else if(t.key===n&&l)t.preventDefault(),this.closeSub(i.dataset.path,!0);else if(t.key.length===1&&/\S/.test(t.key)){let h=this.enabledItems(i),p=e?h.indexOf(e)+1:0,m=t.key.toLowerCase(),g=[...h.slice(p),...h.slice(0,p)].find(v=>v.textContent.trim().toLowerCase().startsWith(m));g&&(this.setRovingTabindex(i,g),g.focus())}}}subPanel(t){return this.renderRoot.querySelector(`.menu[data-path="${t}"]`)}openSub(t,e,i,r=!0){let o=this.openSubs.has(t),n=[...this.openSubs].filter(v=>v!==t&&!t.startsWith(`${v}/`)).sort((v,$)=>$.split("/").length-v.split("/").length||$.length-v.length),l=[];for(let v of n){let $=this.subPanel(v);if(this.cleanups.get(v)?.(),this.cleanups.delete(v),$?.matches(":popover-open")&&$.hidePopover?.(),r){let C=this.findDesktopSubmenuByPath(this.items,v);C&&l.push(C)}}let h=new Set([...this.openSubs].filter(v=>!n.includes(v))),p=this.subPanel(t);if(!p){this.openSubs=h,r&&l.length>0&&this.emitSubmenuOpenChange(l,!1);return}if(p.matches(":popover-open")||(p.showPopover?.(),this.cleanups.get(t)?.(),this.cleanups.set(t,pe(e,p,()=>({side:"inline-end",align:"start",offset:0,alignOffset:-8})))),h.add(t),this.openSubs=h,i&&this.focusItem(p,"first"),!r)return;let m,g=!1;if(l.length>0)try{this.emitSubmenuOpenChange(l,!1)}catch(v){m=v,g=!0}if(!o){let v=this.findDesktopSubmenuByPath(this.items,t);if(v)try{this.emitSubmenuOpenChange([v],!0)}catch($){g||(m=$,g=!0)}}if(g)throw m}closeSub(t,e,i=!0){let r=[...this.openSubs].filter(l=>l===t||l.startsWith(`${t}/`)).sort((l,h)=>h.split("/").length-l.split("/").length||h.length-l.length);if(r.length===0){let l=this.subPanel(t);this.cleanups.get(t)?.(),this.cleanups.delete(t),l?.matches(":popover-open")&&l.hidePopover?.(),e&&this.renderRoot.querySelector(`.item[data-sub="${t}"]`)?.focus();return}let o=[];for(let l of r){let h=this.subPanel(l);if(this.cleanups.get(l)?.(),this.cleanups.delete(l),h?.matches(":popover-open")&&h.hidePopover?.(),i){let p=this.findDesktopSubmenuByPath(this.items,l);p&&o.push(p)}}let n=new Set(r);this.openSubs=new Set([...this.openSubs].filter(l=>!n.has(l))),e&&this.renderRoot.querySelector(`.item[data-sub="${t}"]`)?.focus(),i&&o.length>0&&this.emitSubmenuOpenChange(o,!1)}closeAllDesktopSubs(t){let e=[...this.openSubs].sort((r,o)=>o.split("/").length-r.split("/").length||o.length-r.length);if(e.length===0)return;let i=[];for(let r of e){let o=this.subPanel(r);if(this.cleanups.get(r)?.(),this.cleanups.delete(r),o?.matches(":popover-open")&&o.hidePopover?.(),t){let n=this.findDesktopSubmenuByPath(this.items,r);n&&i.push(n)}}this.openSubs=new Set,t&&i.length>0&&this.emitSubmenuOpenChange(i,!1)}onPanelBeforeToggle(t){t.target.dataset.path!=="root"||t.newState!=="closed"||!this.open||(this.dismissedAt=performance.now(),this.openedByHover?(this.hoverDismissedAt=this.dismissedAt,this.hoverAbsorbClickOnDismiss=this.hoverAbsorbClick):this.hoverAbsorbClickOnDismiss=!1,this.open=!1)}onPanelToggle(t){let i=t.target.dataset.path;if(i==="root"){let r=t.newState==="open";r!==this.open&&(r||(this.dismissedAt=performance.now(),this.openedByHover?(this.hoverDismissedAt=this.dismissedAt,this.hoverAbsorbClickOnDismiss=this.hoverAbsorbClick):this.hoverAbsorbClickOnDismiss=!1),this.open=r)}else t.newState==="closed"&&this.openSubs.has(i)&&this.closeSub(i,!1)}activate(t,e,i,r){if(t.disabled){i.preventDefault();return}let o,n=!0,l=this.activatingItem;this.activatingItem=!0;try{switch(t.type){case"submenu":if(r.dataset.mobileSub){let h=r.dataset.mobileDepth!==void 0?Number(r.dataset.mobileDepth):void 0;this.openMobileSub(r.dataset.mobileSub,h);return}this.openSubs.has(e)?this.closeSub(e,!1):this.openSub(e,r,i.detail===0);return;case"action":t.onClick?.(i),n=t.closeOnClick??!0;break;case"link":t.onClick?.(i),n=t.closeOnClick??!0;break;case"selection":o=!t.selected,t.onSelect?.(o,t.id),n=t.selectionType==="single";break;case"toggle":o=!t.checked,t.onChange?.(o,t.id),n=t.closeOnClick??!1;break}this.dispatchEvent(new CustomEvent("lustrous-select",{detail:{item:t,id:t.id,value:o},bubbles:!0,composed:!0}))}finally{this.activatingItem=l}n&&this.closeAll(i.detail===0,!0,"item-press",i)}onItemHover(t,e,i){if(performance.now()<this.suppressHoverUntil||(this.keyboardModality=!1,this.showItemTooltip(t,i,!1),t.disabled)||(this.setRovingTabindex(this.menuOf(i),i),i.focus({preventScroll:!0}),this.mobileViewport.matches))return;let r=e.split("/").slice(0,-1).join("/");for(let o of[...this.openSubs])o.split("/").slice(0,-1).join("/")===r&&o!==e&&this.closeSub(o,!1);t.type==="submenu"&&this.openSub(e,i,!1)}onItemLeave(){this.hideItemTooltip()}onItemFocus(t,e){this.showItemTooltip(t,e,!0)}onItemBlur(t){t.matches(":hover")||this.hideItemTooltip()}renderContent(t,e,i,r=!1){let o=t.descriptionMaxLines??1,n=d`<span class="label">${t.label}</span>`,l=r||!!t.reserveLeadingSpace,h=e&&e!==c?d`<span class="lead ${l?"nudge":""}">${e}</span>`:l?d`<span class="lead nudge"></span>`:c;return d`${h}
      <span class="text"
        >${t.badge?d`<span class="label-row"
              >${n}<lustrous-badge class=${L(t.badgeTone==="accent"?"accent":void 0)}
                >${t.badge}</lustrous-badge
              ></span
            >`:n}${t.description?d`<span class="desc lines-${o}">${t.description}</span>`:c}</span
      >
      ${i&&i!==c?d`<span class="trail">${i}</span>`:c}`}renderItem(t,e,i,r=e,o=0){if(t.type==="divider")return d`<div class="divider" role="separator"></div>`;if(t.type==="header")return c;if(t.type==="section"){let C=`s-${e.replaceAll("/","-").replaceAll(".","_")}`,T=t.id??r;return d`<div class="group" role="group" aria-labelledby=${t.label?C:c}>
        ${t.label?d`<div class="header" id=${C} role="presentation">${t.label}</div>`:c}
        ${this.renderItems(t.items,e,".",i,`${T}/`,o)}
      </div>`}let n=!t.disabled&&!i.assigned?(i.assigned=!0,"0"):"-1",l=t.background&&t.background!=="none"?t.background:void 0,h=t.icon?E(t.icon,"s"):c,p=t.trailingIcon?t.trailingIconVisibility==="interaction"?d`<span class="hover-trail">${E(t.trailingIcon,"s")}</span>`:E(t.trailingIcon,"s"):c,m="shortcut"in t&&t.shortcut?d`<span class="shortcut">${t.shortcut}</span>`:c,g=t.trailingContent??c,v=m!==c||p!==c||g!==c?d`${m}${p}${g}`:c,$=(C,T,D,_={})=>d`<div
      part="item"
      class="item ${T}"
      data-bg=${L(l)}
      role=${C}
      tabindex=${n}
      aria-label=${L(t.ariaLabel)}
      aria-haspopup=${L(_.hasPopup)}
      aria-disabled=${t.disabled?"true":c}
      aria-checked=${L(_.checked)}
      @click=${q=>this.activate(t,e,q,q.currentTarget)}
      @pointerenter=${q=>this.onItemHover(t,e,q.currentTarget)}
      @pointerleave=${()=>this.onItemLeave()}
      @focusin=${q=>this.onItemFocus(t,q.currentTarget)}
      @focusout=${q=>this.onItemBlur(q.currentTarget)}
    >
      ${D}
    </div>`;switch(t.type){case"action":return $("menuitem",t.destructive?"destructive":"",this.renderContent(t,h,v),{hasPopup:t.ariaHasPopup});case"link":{let C=!t.disabled&&(t.active!==void 0?t.active:t.ariaCurrent==="page"),T=C?t.ariaCurrent??"page":void 0;return d`<a
          part="item"
          class="item ${C?l?"selected-bg":"selected":""}"
          data-bg=${L(l)}
          role="menuitem"
          tabindex=${n}
          href=${L(t.disabled?void 0:t.href)}
          target=${L(t.target)}
          rel=${L(t.rel??(t.target==="_blank"?"noopener noreferrer":void 0))}
          aria-label=${L(t.ariaLabel)}
          aria-disabled=${t.disabled?"true":c}
          aria-current=${L(T)}
          @click=${D=>this.activate(t,e,D,D.currentTarget)}
          @pointerenter=${D=>this.onItemHover(t,e,D.currentTarget)}
          @pointerleave=${()=>this.onItemLeave()}
          @focusin=${D=>this.onItemFocus(t,D.currentTarget)}
          @focusout=${D=>this.onItemBlur(D.currentTarget)}
          >${this.renderContent(t,h,v)}</a
        >`}case"selection":{let C=E("checkSmall","s"),T=t.selectionType==="multi",D=t.icon?this.renderContent(t,h,t.selected?C:v):this.renderContent(t,t.selected?C:c,v,!0);return $(T?"menuitemcheckbox":"menuitemradio",t.selected&&l?"selected-bg":"",D,{checked:t.selected?"true":"false"})}case"toggle":{let C=t.partial?"mixed":t.checked?"true":"false",T=t.checked&&l?"selected-bg":"";if(t.control==="checkbox"){let q=t.partial?E("remove","s"):t.checked?E("check","s"):c,lt=v!==c?d`${v}${q}`:q;return $("menuitemcheckbox",T,this.renderContent(t,h,lt),{checked:C})}let D=d`<lustrous-switch
          size="s"
          ?checked=${t.checked}
          ?disabled=${t.disabled}
          decorative
        ></lustrous-switch>`,_=v!==c?d`${v}${D}`:D;return $("menuitemcheckbox",T,this.renderContent(t,h,_),{checked:C})}case"submenu":{if(this.mobileViewport.matches){let T=t.id??r;return d`<div
            part="item"
            class="item"
            data-bg=${L(l)}
            data-mobile-sub=${T}
            data-mobile-depth=${o}
            role="menuitem"
            tabindex=${n}
            aria-label=${L(t.ariaLabel)}
            aria-haspopup="menu"
            aria-expanded="false"
            aria-disabled=${t.disabled?"true":c}
            @click=${D=>this.activate(t,e,D,D.currentTarget)}
            @pointerenter=${D=>this.onItemHover(t,e,D.currentTarget)}
            @pointerleave=${()=>this.onItemLeave()}
            @focusin=${D=>this.onItemFocus(t,D.currentTarget)}
            @focusout=${D=>this.onItemBlur(D.currentTarget)}
          >
            ${this.renderContent(t,h,d`${v}${E("chevronRight","s")}`)}
          </div>`}let C=this.openSubs.has(e);return d`<div class="sub" role="none">
          <div
            part="item"
            class="item ${C?"sub-open":""}"
            data-bg=${L(l)}
            role="menuitem"
            tabindex=${n}
            data-sub=${e}
            data-default-open=${t.defaultOpen&&!t.disabled?"":c}
            aria-label=${L(t.ariaLabel)}
            aria-haspopup="menu"
            aria-expanded=${C?"true":"false"}
            aria-disabled=${t.disabled?"true":c}
            @click=${T=>this.activate(t,e,T,T.currentTarget)}
            @pointerenter=${T=>this.onItemHover(t,e,T.currentTarget)}
            @pointerleave=${()=>this.onItemLeave()}
            @focusin=${T=>this.onItemFocus(t,T.currentTarget)}
            @focusout=${T=>this.onItemBlur(T.currentTarget)}
          >
            ${this.renderContent(t,h,d`${v}${E("chevronRight","s")}`)}
          </div>
          ${this.renderList(t.items,e,t.label)}
        </div>`}}}renderItems(t,e,i,r,o="",n=0){let l=[],h,p=()=>{h&&(l.push(d`<div class="group" role="group" aria-labelledby=${h.id}>
        <div class="header" id=${h.id} role="presentation">${h.header.label}</div>
        ${h.items}
      </div>`),h=void 0)};return t.forEach((m,g)=>{let v=e==="root"?`${g}`:`${e}${i}${g}`,$=`${o}${g}`;if(m.type==="header"){p(),h={header:m,id:`h-${v.replaceAll("/","-").replaceAll(".","_")}`,items:[]};return}(m.type==="divider"||m.type==="section")&&p();let C=this.renderItem(m,v,r,$,n);C!==c&&(h?h.items.push(C):l.push(C))}),p(),l}renderList(t,e,i){let r=e==="root",o=r?this.resolveMobileState():null,n=o?o.displayedItems:t,l=o?o.resolvedPath.length:0,h={assigned:!1},p=o?.activeSubmenu?(()=>{let v=h.assigned?"-1":(h.assigned=!0,"0");return d`<div
              part="item back-button"
              class="item mobile-sub-header"
              role="menuitem"
              tabindex=${v}
              @click=${()=>this.popMobileSub(l)}
              @pointerenter=${$=>{if(performance.now()<this.suppressHoverUntil)return;this.keyboardModality=!1;let C=$.currentTarget;this.setRovingTabindex(this.menuOf(C),C),C.focus({preventScroll:!0})}}
            >
              <span class="lead">${E("arrowBack","s",Wt().backToMainMenu)}</span>
              <span class="text"><span class="label">${o.activeSubmenu.label}</span></span>
            </div>
            <div class="divider" role="separator"></div>`})():c,m=this.renderItems(n,e,"/",h,"",l),g=`menu${this.effectiveCompact?" compact":""}${this.effectiveGlass?" glass":""}`;return d`<div
      part="menu"
      class=${g}
      role="menu"
      tabindex=${h.assigned?"-1":"0"}
      data-path=${e}
      data-lustrous-shortcut-scope=""
      popover="manual"
      aria-label=${i||c}
      @keydown=${this.onMenuKeydown}
      @focusout=${r?this.onMenuFocusOut:c}
      @beforetoggle=${this.onPanelBeforeToggle}
      @toggle=${this.onPanelToggle}
      @pointerenter=${r?this.onPanelEnter:c}
      @pointerleave=${r?this.onHoverLeave:c}
    >
      ${p}
      ${m}
    </div>`}updated(t){super.updated(t),this.syncTriggerFromSlot();let e=this.root;if(!t.has("open")){this.open&&e?.matches(":popover-open")&&(Gc.some(r=>t.has(r))&&this.positionRoot(),t.has("anchor")&&this.startScopeObserver(),t.has("companionElement")&&this.syncCompanionKeydownListener(),this.mobileViewport.matches&&this.openSubs.size>0&&this.closeAllDesktopSubs(!1));return}if(this.open&&this.isScopeHidden()&&(this.requestOpenChange(!1,"anchor-hidden"),!this.open))return;this.syncTriggerAria();let i=t.get("open")===!0;if(this.open&&e&&!e.matches(":popover-open")){if(!this.isConnected||!e.isConnected||(e.showPopover?.(),this.positionRoot(),this.startScopeObserver(),this.startOpenListeners(),document.dispatchEvent(new CustomEvent(mr,{detail:{source:this}})),!this.open||!this.isConnected))return;this.applyInitialFocus(e),this.focusLastOnOpen=!1;for(let r of e.querySelectorAll(".item[data-sub][data-default-open]"))r.dataset.sub&&this.openSub(r.dataset.sub,r,!1,!1)}else if(!this.open){this.mobileSubGen++,this.cancelInitialFocusFrame(),this.openedByHover=!1,this.hoverAbsorbClick=!1,clearTimeout(this.hoverTimer),this.hideItemTooltip(),this.stopScopeObserver(),this.stopOpenListeners(),this.closeAllDesktopSubs(!1),this.cleanups.get("root")?.(),this.cleanups.delete("root");let r=this.isDetached,o=this.getDeepActiveElement(),n=o!==null&&this.isInsideCompanion(o),l=this.renderRoot.querySelector(".menu:focus-within")!==null||n,h=r&&typeof document<"u"&&(document.activeElement===document.body||document.activeElement===null),p=this.closedByItem,m=this.closedByHide,g=this.closedByForwardTab,v=this.closedByEscape,$=this.closedByOutsidePress,C=this.closedByFocusOut;if(this.closedByItem=!1,this.closedByHide=!1,this.closedByForwardTab=!1,this.closedByEscape=!1,this.closedByOutsidePress=!1,this.closedByFocusOut=!1,e?.matches(":popover-open")&&e.hidePopover?.(),i&&!g)if(p||m||this.returnFocusOnEscape&&v){let T=this.validReturnFocusTarget();T?T.focus({preventScroll:!0}):this.trigger&&l&&this.returnFocus!==!1?this.trigger.focus():(m||v)&&r&&this.returnFocus!==!1&&(l||h)&&_s(this.anchor)?.focus({preventScroll:!0})}else r&&!$&&!C&&(l||h)?this.returnFocus!==!1&&(this.validReturnFocusTarget()??_s(this.anchor))?.focus({preventScroll:!0}):l&&!$&&!C&&this.returnFocus!==!1&&this.trigger?.focus()}t.get("open")!==void 0&&this.dispatchEvent(new CustomEvent("lustrous-toggle",{detail:{open:this.open},bubbles:!0,composed:!0}))}render(){let t=this.label||this.trigger?.getAttribute("aria-label")||this.trigger?.textContent?.trim()||"Menu";return d`<slot name="trigger" @slotchange=${this.onTriggerSlotChange}></slot>${this.renderList(this.items,"root",t)}<lustrous-tooltip
        class="item-tip"
        content=${this.itemTipContent}
        side=${this.itemTipSide}
        .anchor=${this.itemTipAnchor}
        .open=${this.itemTipOpen}
        @lustrous-toggle=${e=>e.stopPropagation()}
      ></lustrous-tooltip>`}};U([a({attribute:!1})],j.prototype,"items",void 0);U([a({type:Boolean,reflect:!0})],j.prototype,"open",void 0);U([a({reflect:!0})],j.prototype,"side",void 0);U([a({reflect:!0})],j.prototype,"align",void 0);U([a({type:Number})],j.prototype,"offset",void 0);U([a({type:Number,reflect:!0,attribute:"align-offset"})],j.prototype,"alignOffset",void 0);U([a({attribute:"collision-avoidance",converter:{fromAttribute:s=>s==="none"?"none":"flip"}})],j.prototype,"collisionAvoidance",void 0);U([a({reflect:!0})],j.prototype,"density",void 0);U([a({reflect:!0})],j.prototype,"surface",void 0);U([a({reflect:!0,attribute:"max-height",converter:{fromAttribute:s=>s===null||s===""?void 0:s==="available"?"available":Number(s),toAttribute:s=>s==null?null:String(s)}})],j.prototype,"maxHeight",void 0);U([a({reflect:!0,converter:{fromAttribute:s=>s===null||s===""?void 0:s==="max-content"?"max-content":Number(s),toAttribute:s=>s==null?null:String(s)}})],j.prototype,"width",void 0);U([a({type:Number,reflect:!0,attribute:"min-width"})],j.prototype,"minWidth",void 0);U([a({attribute:!1})],j.prototype,"anchor",void 0);U([a({attribute:!1})],j.prototype,"returnFocus",void 0);U([a({type:Boolean,reflect:!0,attribute:"return-focus-on-escape"})],j.prototype,"returnFocusOnEscape",void 0);U([a({attribute:!1})],j.prototype,"companionElement",void 0);U([a({reflect:!0,attribute:"initial-focus-target"})],j.prototype,"initialFocusTarget",void 0);U([a()],j.prototype,"label",void 0);U([a({type:Boolean,reflect:!0,attribute:"open-on-hover"})],j.prototype,"openOnHover",void 0);U([a({type:Number,attribute:"hover-open-delay"})],j.prototype,"hoverOpenDelay",void 0);U([a({type:Number,attribute:"hover-close-delay"})],j.prototype,"hoverCloseDelay",void 0);U([I(".menu[data-path='root']")],j.prototype,"root",void 0);U([I("lustrous-tooltip.item-tip")],j.prototype,"itemTip",void 0);U([x()],j.prototype,"inheritedDensity",void 0);U([x()],j.prototype,"inheritedSurface",void 0);U([x()],j.prototype,"openSubs",void 0);U([x()],j.prototype,"mobileSubPath",void 0);U([x()],j.prototype,"itemTipOpen",void 0);U([x()],j.prototype,"itemTipContent",void 0);U([x()],j.prototype,"itemTipSide",void 0);U([x()],j.prototype,"itemTipAnchor",void 0);j=br=U([b("lustrous-menu")],j);var jt=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},os,ya=0;function go(s,t){for(let e of s){if(e instanceof HTMLSlotElement){let r=go(e.assignedElements({flatten:!0}),t);if(r)return r;continue}if(t(e))return e;let i=go(e.children,t);if(i)return i}}var st=class extends S{constructor(){super(...arguments),this.open=!1,this.label="",this.fullScreen=!1,this.dialogRole="dialog",this.scrim="default",this.scrimBlur=!1,this.keepMounted=!1,this.exiting=!1,this.shortcutScope=new Tt(this,{active:!1,ignoreScopeRegistrations:!this.constructor.managesShortcutScope}),this.returnTo=null,this.pointerDownOnScrim=!1,this.locked=!1,this.transitionGen=0,this.expectedNativeCloses=0,this.lastEscapeEvent=null,this.suppressWhileExiting=t=>{this.exiting&&(t.type==="keydown"&&t.key==="Escape"||(t.preventDefault(),t.stopPropagation()))},this.onInnerFocusIn=t=>{let e=t.composedPath()[0];e instanceof HTMLElement&&e!==this.dialog&&(this.lastInnerFocus=e)},this.onDocumentKeydownCapture=t=>{t.key==="Escape"?(this.clearLastEscapeEvent(),this.lastEscapeEvent=t):this.lastEscapeEvent&&this.clearLastEscapeEvent()},this.onDocumentKeyupCapture=t=>{t.key==="Escape"&&this.lastEscapeEvent&&(this.clearEscapeTimer!==void 0&&clearTimeout(this.clearEscapeTimer),this.clearEscapeTimer=setTimeout(()=>{this.clearEscapeTimer=void 0,this.lastEscapeEvent=null},0))},this.onDocumentEscapeKeydown=t=>{!this.open||this.exiting||t.key!=="Escape"||t.defaultPrevented||this.shortcutScope.canHandleEscape(t)&&(t.isTrusted||(t.preventDefault(),this.requestClose("escape")))},this.onDefaultSlotChange=t=>{let e=t.currentTarget;!this.isConnected||!e?.isConnected||e.getRootNode()!==this.renderRoot||Xt(e.assignedElements({flatten:!0}))},this.onTriggerClick=()=>{this.trigger?.disabled||(this.open=!0)}}static{os=this}static{this.styles=[k,f`
      :host {
        display: contents;
      }
      dialog {
        position: fixed;
        inset: 0;
        width: 100%;
        height: 100%;
        max-width: none;
        max-height: none;
        margin: 0;
        padding: 0;
        border: 0;
        background: transparent;
        color: var(--lustrous-color-on-surface);
        overflow: hidden;
        outline: none;
      }
      dialog:not([open]),
      dialog[hidden] {
        display: none;
      }
      dialog::backdrop {
        background-color: var(--lustrous-color-scrim);
      }
      :host([scrim="immersive"]) dialog::backdrop {
        background-color: var(--lustrous-color-scrim-immersive);
      }
      :host([scrim-blur]) dialog::backdrop {
        backdrop-filter: blur(4px);
      }
      @media (prefers-reduced-transparency: reduce) {
        :host([scrim-blur]) dialog::backdrop {
          backdrop-filter: none;
        }
      }
      dialog[open] {
        display: block;
      }
      dialog[open]::backdrop {
        animation-name: lustrous-modal-fade-in;
        animation-duration: var(--lustrous-duration-short150);
        animation-timing-function: var(--lustrous-easing-linear);
        animation-fill-mode: backwards;
        transition-property: none;
      }
      dialog[data-ending-style]::backdrop {
        animation-name: lustrous-modal-fade-out;
        animation-duration: var(--lustrous-duration-short100);
        animation-timing-function: var(--lustrous-easing-linear);
        animation-fill-mode: forwards;
        transition-property: none;
      }
      .viewport {
        box-sizing: border-box;
        display: flex;
        align-items: center;
        justify-content: center;
        width: 100%;
        height: 100%;
        padding: var(--lustrous-space-m);
        pointer-events: none;
      }
      /* Declared before spacingRules("padding", ".viewport") so an explicit padding attribute overrides 0. */
      :host([full-screen]) .viewport {
        padding: 0;
      }
      dialog[open] .viewport {
        transform-origin: center;
        animation-name: lustrous-modal-scale-in;
        animation-duration: var(--lustrous-duration-short150);
        animation-timing-function: var(--lustrous-easing-standard);
        animation-fill-mode: backwards;
      }
      dialog[data-ending-style] .viewport {
        transform-origin: center;
        animation-name: lustrous-modal-scale-out;
        animation-duration: var(--lustrous-duration-short100);
        animation-timing-function: var(--lustrous-easing-standard-neutral);
        animation-fill-mode: forwards;
      }
      :host([full-screen]) dialog[open] .viewport {
        animation-name: lustrous-modal-fade-in;
        animation-duration: var(--lustrous-duration-short150);
        animation-timing-function: var(--lustrous-easing-linear);
        animation-fill-mode: backwards;
      }
      :host([full-screen]) dialog[data-ending-style] .viewport {
        animation-name: lustrous-modal-fade-out;
        animation-duration: var(--lustrous-duration-short100);
        animation-timing-function: var(--lustrous-easing-linear);
        animation-fill-mode: forwards;
      }
      ::slotted(:not([slot])) {
        pointer-events: auto;
      }
      dialog[data-ending-style],
      dialog[data-ending-style] .viewport,
      dialog[data-ending-style] ::slotted(:not([slot])) {
        pointer-events: none;
      }
      @keyframes lustrous-modal-fade-in {
        from {
          opacity: 0;
        }
        to {
          opacity: 1;
        }
      }
      @keyframes lustrous-modal-fade-out {
        from {
          opacity: 1;
        }
        to {
          opacity: 0;
        }
      }
      @keyframes lustrous-modal-scale-in {
        from {
          opacity: 0;
          transform: scale(0.95);
        }
        to {
          opacity: 1;
          transform: scale(1);
        }
      }
      @keyframes lustrous-modal-scale-out {
        from {
          opacity: 1;
          transform: scale(1);
        }
        to {
          opacity: 0;
          transform: scale(0.95);
        }
      }
      @media (prefers-reduced-motion: reduce) {
        dialog[open]::backdrop,
        dialog[data-ending-style]::backdrop,
        dialog[open] .viewport,
        dialog[data-ending-style] .viewport,
        :host([full-screen]) dialog[open] .viewport,
        :host([full-screen]) dialog[data-ending-style] .viewport {
          animation-name: none;
        }
      }
    `,P(Gt("padding",".viewport"))]}get finalFocus(){return this.returnFocus}set finalFocus(t){let e=this.returnFocus;this.returnFocus=t,this.requestUpdate("finalFocus",e)}static{this.managesShortcutScope=!0}show(){this.open=!0}hide(){this.open=!1}getEnterDurationMs(){return bt()?0:150}getExitDurationMs(){return bt()?0:100}onCloseComplete(){}clearTransitionTimer(){this.transitionTimer!==void 0&&(clearTimeout(this.transitionTimer),this.transitionTimer=void 0)}dispatchOpenChangeComplete(t){this.dispatchEvent(new CustomEvent("lustrous-open-change-complete",{detail:{open:t},bubbles:!0,composed:!0}))}connectedCallback(){super.connectedCallback(),document.addEventListener("keydown",this.onDocumentKeydownCapture,!0),document.addEventListener("keyup",this.onDocumentKeyupCapture,!0),document.addEventListener("keydown",this.onDocumentEscapeKeydown),this.addEventListener("focusin",this.onInnerFocusIn),this.addEventListener("click",this.suppressWhileExiting,!0),this.addEventListener("submit",this.suppressWhileExiting,!0),this.addEventListener("keydown",this.suppressWhileExiting,!0),this.shortcutScope.setActive(this.constructor.managesShortcutScope&&this.open),this.open&&this.dialog&&!this.dialog.open&&this.requestUpdate("open",void 0)}disconnectedCallback(){super.disconnectedCallback(),document.removeEventListener("keydown",this.onDocumentKeydownCapture,!0),document.removeEventListener("keyup",this.onDocumentKeyupCapture,!0),document.removeEventListener("keydown",this.onDocumentEscapeKeydown),this.removeEventListener("focusin",this.onInnerFocusIn),this.removeEventListener("click",this.suppressWhileExiting,!0),this.removeEventListener("submit",this.suppressWhileExiting,!0),this.removeEventListener("keydown",this.suppressWhileExiting,!0),this.clearLastEscapeEvent(),this.clearTransitionTimer(),this.transitionGen+=1,this.exiting=!1,this.expectedNativeCloses=0,this.pointerDownOnScrim=!1,this.dialog?.removeAttribute("data-ending-style"),this.dialog?.open&&this.dialog.removeAttribute("open"),this.unlockScroll()}static deepActive(){let t=document.activeElement;for(;t?.shadowRoot?.activeElement;)t=t.shadowRoot.activeElement;return t instanceof HTMLElement?t:null}lockScroll(){this.locked||(this.locked=!0,ya++===0&&document.documentElement.style.setProperty("overflow","hidden"))}unlockScroll(){this.locked&&(this.locked=!1,--ya===0&&document.documentElement.style.removeProperty("overflow"))}restoreFocus(t){let e=os.deepActive(),i=t||!e||e===document.body||G(this,e),r=p=>p instanceof HTMLElement&&p.isConnected&&p!==document.body,o=this.returnFocus,n=this.returnTo;if(this.returnTo=null,!i)return;let l=e&&e!==document.body&&(e===n||this.trigger!==void 0&&G(this.trigger,e))?e:null;if(typeof o=="function"){l&&l.blur();let p=o();if(p===!1||p===void 0)return;let m=r(p)?p:[n,this.trigger].find(r);m&&os.deepActive()!==m&&m.focus({preventScroll:!0});return}if(o===!1){l&&os.deepActive()===l&&l.blur();return}let h=r(o)?o:[n,this.trigger].find(r);h&&os.deepActive()!==h&&h.focus({preventScroll:!0})}finishClose(t,e){if(t!==this.transitionGen)return;let i=this.dialog,r=os.deepActive(),o=!i?.open&&r!==null&&(r===this.returnTo||this.trigger!==void 0&&G(this.trigger,r)),n=!r||r===document.body||G(this,r)||o;this.exiting=!1,i?.removeAttribute("data-ending-style"),i?.open&&(this.expectedNativeCloses+=1,i.close()),this.unlockScroll();try{this.restoreFocus(n)}finally{this.onCloseComplete(),e&&this.isConnected&&this.dispatchOpenChangeComplete(!1)}}requestClose(t){if(!this.open||this.exiting)return;let e=new CustomEvent("lustrous-close-request",{detail:{reason:t},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(e)&&(this.open=!1)}clearLastEscapeEvent(){this.clearEscapeTimer!==void 0&&(clearTimeout(this.clearEscapeTimer),this.clearEscapeTimer=void 0),this.lastEscapeEvent=null}isEscapeDefaultPrevented(){return!!this.lastEscapeEvent?.defaultPrevented}onCancel(t){t.preventDefault();let e=this.isEscapeDefaultPrevented();this.clearLastEscapeEvent(),!(!this.open||this.exiting||e||!this.shortcutScope.canHandleEscape(t))&&this.requestClose("escape")}onNativeClose(){if(this.expectedNativeCloses>0){this.expectedNativeCloses-=1;return}if(this.dialog?.open)return;if(this.exiting){if(!this.dialog.open){this.clearTransitionTimer();let o=++this.transitionGen;this.finishClose(o,!0)}return}if(!this.open||!this.isConnected)return;let t=this.lastInnerFocus,e=()=>{this.dialog.showModal(),t?.isConnected&&t.focus({preventScroll:!0})},i=this.isEscapeDefaultPrevented();if(this.clearLastEscapeEvent(),i||!this.shortcutScope.canHandleEscape()){e();return}let r=new CustomEvent("lustrous-close-request",{detail:{reason:"escape"},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(r)?this.open=!1:e()}onPointerDown(t){this.exiting||(this.pointerDownOnScrim=t.target===this.dialog||t.target.classList?.contains("viewport"))}onClick(t){(t.target===this.dialog||t.target.classList?.contains("viewport"))&&this.pointerDownOnScrim&&this.requestClose("scrim"),this.pointerDownOnScrim=!1}onTriggerSlotChange(t){let i=t.currentTarget?.assignedElements({flatten:!0})[0];i!==this.trigger&&(this.trigger?.removeEventListener("click",this.onTriggerClick),this.trigger=i,i?.addEventListener("click",this.onTriggerClick),i?.setAttribute("aria-haspopup","dialog"))}willUpdate(t){super.willUpdate(t),t.has("open")&&this.shortcutScope.setActive(this.constructor.managesShortcutScope&&this.open)}updated(t){if(super.updated(t),!t.has("open"))return;let e=this.dialog,i,r,o,n=!1;if(this.open&&(!e.open||this.exiting)){let l=this.exiting;this.clearTransitionTimer();let h=++this.transitionGen;this.exiting=!1,this.pointerDownOnScrim=!1,e.removeAttribute("data-ending-style"),!l&&!e.open&&(this.returnTo=os.deepActive()),e.open||e.showModal(),this.lockScroll();let m=this.renderRoot.querySelector("slot:not([name])")?.assignedElements({flatten:!0})??[],g=go(m,T=>T.hasAttribute("autofocus")),v=typeof this.initialFocus=="function"?this.initialFocus():this.initialFocus,C=(v?.isConnected?v:void 0)??g??go(m,T=>!T.hasAttribute("disabled")&&si([T])===T);C?C.focus({preventScroll:!0}):e.focus({preventScroll:!0}),r=h}else if(!this.open&&(e.open||this.exiting||this.locked)&&!this.exiting){this.clearTransitionTimer();let l=++this.transitionGen;this.pointerDownOnScrim=!1;let h=e.open?this.getExitDurationMs():0;if(h<=0){i=!1;try{this.finishClose(l,!1)}catch(p){o=p,n=!0}}else this.exiting=!0,e.setAttribute("data-ending-style",""),this.transitionTimer=setTimeout(()=>{this.transitionTimer=void 0,this.finishClose(l,!0)},h)}if(t.get("open")!==void 0&&this.dispatchEvent(new CustomEvent("lustrous-toggle",{detail:{open:this.open},bubbles:!0,composed:!0})),r!==void 0){let l=r,h=this.getEnterDurationMs();h<=0?l===this.transitionGen&&this.open&&this.isConnected&&this.dispatchOpenChangeComplete(!0):this.transitionTimer=setTimeout(()=>{this.transitionTimer=void 0,l===this.transitionGen&&this.open&&this.isConnected&&this.dispatchOpenChangeComplete(!0)},h)}else i===!1&&this.isConnected&&this.dispatchOpenChangeComplete(!1);if(n)throw o}render(){return d`<slot name="trigger" @slotchange=${this.onTriggerSlotChange}></slot>
      <dialog
        part="dialog"
        role=${this.dialogRole}
        tabindex="-1"
        aria-modal=${this.open?"true":c}
        data-lustrous-shortcut-scope=""
        data-lustrous-prose-direction-reset=""
        aria-label=${this.label||c}
        @cancel=${this.onCancel}
        @close=${this.onNativeClose}
        @pointerdown=${this.onPointerDown}
        @click=${this.onClick}
      >
        <div part="viewport" class="viewport"><slot @slotchange=${this.onDefaultSlotChange}></slot></div>
      </dialog>`}};jt([a({type:Boolean,reflect:!0})],st.prototype,"open",void 0);jt([a()],st.prototype,"label",void 0);jt([a({reflect:!0})],st.prototype,"padding",void 0);jt([a({type:Boolean,reflect:!0,attribute:"full-screen"})],st.prototype,"fullScreen",void 0);jt([a({reflect:!0,attribute:"dialog-role"})],st.prototype,"dialogRole",void 0);jt([a({reflect:!0})],st.prototype,"scrim",void 0);jt([a({type:Boolean,reflect:!0,attribute:"scrim-blur"})],st.prototype,"scrimBlur",void 0);jt([a({type:Boolean,reflect:!0,attribute:"keep-mounted"})],st.prototype,"keepMounted",void 0);jt([a({attribute:!1})],st.prototype,"returnFocus",void 0);jt([a({attribute:!1})],st.prototype,"finalFocus",null);jt([a({attribute:!1})],st.prototype,"initialFocus",void 0);jt([I("dialog")],st.prototype,"dialog",void 0);st=os=jt([b("lustrous-modal")],st);var fe=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Qc=.5,xa=80,ae=class extends st{static{this.styles=[...[st.styles].flat(),f`
      .viewport {
        align-items: flex-end;
        padding: 0;
      }
      dialog[open] .viewport,
      dialog[data-ending-style] .viewport,
      :host([full-screen]) dialog[open] .viewport,
      :host([full-screen]) dialog[data-ending-style] .viewport {
        animation: none;
      }
      .sheet {
        pointer-events: auto;
        box-sizing: border-box;
        display: flex;
        flex-direction: column;
        width: 100%;
        max-width: 640px;
        max-height: calc(100dvh - 72px);
        padding-bottom: env(safe-area-inset-bottom, 16px);
        border-radius: var(--lustrous-radius-2xl) var(--lustrous-radius-2xl) 0 0;
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        box-shadow: var(--lustrous-elevation-level2);
        transform: translateY(var(--_lustrous-sheet-y, 0px));
        transition: transform var(--lustrous-duration-medium300) var(--lustrous-easing-standard);
        will-change: transform;
      }
      dialog[open] .sheet.entering {
        animation: lustrous-sheet-up var(--lustrous-duration-medium300) var(--lustrous-easing-standard);
      }
      dialog[data-ending-style] .sheet {
        transform: translateY(100%);
        transition: transform var(--lustrous-duration-medium300) var(--lustrous-easing-standard-neutral);
        pointer-events: none;
      }
      .sheet.dragging {
        transition: none;
      }
      /* Leave resting vertical overflow visible so upward-opening footer popups
         are not clipped on short sheets; .content clips the scrollable body. */
      .sheet-scroll {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-height: 0;
        width: 100%;
        overscroll-behavior-y: contain;
      }
      .content {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-height: 0;
        width: 100%;
        overflow: hidden;
        overscroll-behavior-y: contain;
      }
      .handle {
        display: flex;
        flex-shrink: 0;
        justify-content: center;
        padding: var(--lustrous-space-m) 0 var(--lustrous-space-xs);
        touch-action: none;
        cursor: grab;
      }
      .handle span {
        width: 36px;
        height: 4px;
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-on-surface-variant);
      }
      .header,
      .footer {
        display: flex;
        flex-direction: column;
        flex-shrink: 0;
        width: 100%;
        padding: 0 var(--lustrous-space-l);
      }
      .header {
        padding-bottom: var(--lustrous-space-s);
      }
      .footer {
        padding-top: var(--lustrous-space-m);
        padding-bottom: var(--lustrous-space-l);
      }
      .header[hidden],
      .footer[hidden] {
        display: none;
      }
      .body {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-height: 0;
        width: 100%;
        overscroll-behavior-y: contain;
      }
      .body-custom {
        position: relative;
        overflow: hidden;
        padding: 0 var(--lustrous-space-l) var(--lustrous-space-l);
      }
      @media (max-height: 480px) {
        .sheet {
          max-height: calc(100dvh - 8px);
        }
      }
      @media (max-height: 400px) {
        .sheet-scroll.short-scroll {
          overflow-y: auto;
        }
        .content.short-scroll,
        .body.short-scroll {
          flex-shrink: 0;
        }
      }
      @keyframes lustrous-sheet-up {
        from {
          transform: translateY(100%);
        }
      }
      @media (prefers-reduced-motion: reduce) {
        .sheet,
        dialog[data-ending-style] .sheet {
          transition: none;
        }
        dialog[open] .sheet.entering {
          animation: none;
        }
      }
      @media (forced-colors: active) {
        .sheet {
          border: 1px solid CanvasText;
          border-bottom: 0;
        }
        .handle span {
          background-color: ButtonText;
        }
      }
    `]}constructor(){super(),this.expanded=!1,this.defaultSnapPoint=.5,this.scrollable=!0,this.bodyScrim="both",this.entering=!1,this.dragging=!1,this.hasHeader=!1,this.hasFooter=!1,this.dragStartY=0,this.dragBaseY=0,this.dragDy=0,this.onHeaderSlotChange=t=>{let e=t.currentTarget;if(!this.isConnected||!e?.isConnected||e.getRootNode()!==this.renderRoot)return;let i=e.assignedElements({flatten:!0});this.hasHeader=i.length>0,Xt(i)},this.onFooterSlotChange=t=>{let e=t.currentTarget;if(!this.isConnected||!e?.isConnected||e.getRootNode()!==this.renderRoot)return;let i=e.assignedElements({flatten:!0});this.hasFooter=i.length>0,Xt(i)},this.label||(this.label="Bottom sheet")}getEnterDurationMs(){return bt()?0:300}getExitDurationMs(){return bt()?0:300}onCloseComplete(){super.onCloseComplete(),this.open||(this.expanded=this.defaultSnapPoint===1)}clearEnterTimer(){this.enterTimer!==void 0&&(clearTimeout(this.enterTimer),this.enterTimer=void 0)}connectedCallback(){super.connectedCallback(),this.hasHeader=!!this.querySelector?.(":scope > [slot=header]"),this.hasFooter=!!this.querySelector?.(":scope > [slot=footer]")}disconnectedCallback(){this.clearEnterTimer(),this.entering=!1,this.dragging=!1,!this.open&&this.exiting&&(this.expanded=this.defaultSnapPoint===1),super.disconnectedCallback(),this.ro?.disconnect()}peekOffset(){let t=this.sheet?.offsetHeight??0;return Math.max(0,t-window.innerHeight*Qc)}restingY(){return this.expanded?0:this.peekOffset()}applyY(t){this.sheet?.style.setProperty("--_lustrous-sheet-y",`${Math.max(0,t)}px`)}willUpdate(t){super.willUpdate(t),t.has("open")&&this.open&&(this.entering=!0,this.defaultSnapPoint===1&&(this.expanded=!0)),t.has("open")&&!this.open&&t.get("open")&&(this.entering=!1,this.dragging=!1)}updated(t){let e=t.has("open")&&this.open;super.updated(t),e&&(this.clearEnterTimer(),this.ro??=new ResizeObserver(()=>{this.dragging||this.applyY(this.restingY())}),this.ro.observe(this.sheet),this.applyY(this.restingY()),this.enterTimer=setTimeout(()=>{this.enterTimer=void 0,this.entering=!1},320)),t.has("expanded")&&this.open&&!e&&this.applyY(this.restingY()),t.has("open")&&!this.open&&(this.clearEnterTimer(),this.ro?.disconnect())}onPointerDownHandle(t){if(!(t.button!==0||!this.open||this.exiting)){this.dragging=!0,this.dragStartY=t.clientY,this.dragBaseY=this.restingY(),this.dragDy=0;try{t.currentTarget.setPointerCapture(t.pointerId)}catch{}}}onPointerMoveHandle(t){this.dragging&&(this.dragDy=t.clientY-this.dragStartY,this.applyY(this.dragBaseY+this.dragDy))}onPointerUpHandle(){if(!this.dragging)return;this.dragging=!1;let t=this.dragDy;if(t<-xa/2)this.expanded=!0;else if(t>xa)if(this.expanded&&this.peekOffset()>0)this.expanded=!1;else{this.swipeClose();return}this.applyY(this.restingY())}swipeClose(){if(!this.open||this.exiting)return;let t=new CustomEvent("lustrous-close-request",{detail:{reason:"swipe"},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(t)?this.open=!1:this.applyY(this.restingY())}render(){let t=["sheet",this.expanded?"expanded":"",this.entering?"entering":"",this.dragging?"dragging":""].filter(Boolean).join(" "),e=this.scrollable&&this.expanded?"short-scroll":"";return d`<slot name="trigger" @slotchange=${this.onTriggerSlotChange}></slot>
      <dialog
        part="dialog"
        role=${this.dialogRole}
        tabindex="-1"
        aria-modal=${this.open?"true":c}
        data-lustrous-shortcut-scope=""
        data-lustrous-prose-direction-reset=""
        aria-label=${this.label||c}
        @cancel=${this.onCancel}
        @close=${this.onNativeClose}
        @pointerdown=${this.onPointerDown}
        @click=${this.onClick}
      >
        <div part="viewport" class="viewport">
          <div part="sheet" class=${t}>
            <div
              part="handle"
              class="handle"
              aria-hidden="true"
              @pointerdown=${this.onPointerDownHandle}
              @pointermove=${this.onPointerMoveHandle}
              @pointerup=${this.onPointerUpHandle}
              @pointercancel=${this.onPointerUpHandle}
            >
              <span></span>
            </div>
            <div class="sheet-scroll ${e}">
              <div part="header" class="header" ?hidden=${!this.hasHeader}>
                <slot name="header" @slotchange=${this.onHeaderSlotChange}></slot>
              </div>
              <div class="content ${e}">
                ${this.scrollable?d`<lustrous-scrollable-box
                      part="body"
                      class="body ${e}"
                      scrim=${this.bodyScrim}
                      overflow-y=${this.expanded?"auto":"hidden"}
                      overflow-x="hidden"
                      padding-inline="l"
                      padding-bottom=${this.hasFooter?"none":"l"}
                      ><slot @slotchange=${this.onDefaultSlotChange}></slot
                    ></lustrous-scrollable-box>`:d`<div part="body" class="body body-custom">
                      <slot @slotchange=${this.onDefaultSlotChange}></slot>
                    </div>`}
              </div>
              <div part="footer" class="footer" ?hidden=${!this.hasFooter}>
                <slot name="footer" @slotchange=${this.onFooterSlotChange}></slot>
              </div>
            </div>
          </div>
        </div>
      </dialog>`}};fe([a({type:Boolean,reflect:!0})],ae.prototype,"expanded",void 0);fe([a({type:Number,reflect:!0,attribute:"default-snap-point"})],ae.prototype,"defaultSnapPoint",void 0);fe([a({reflect:!0,converter:{fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"}})],ae.prototype,"scrollable",void 0);fe([a({reflect:!0,attribute:"body-scrim"})],ae.prototype,"bodyScrim",void 0);fe([I(".sheet")],ae.prototype,"sheet",void 0);fe([x()],ae.prototype,"entering",void 0);fe([x()],ae.prototype,"dragging",void 0);fe([x()],ae.prototype,"hasHeader",void 0);fe([x()],ae.prototype,"hasFooter",void 0);ae=fe([b("lustrous-bottom-sheet")],ae);var wa=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},yr=class extends S{constructor(){super(...arguments),this.label=null}static{this.styles=[k,f`
      :host {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        width: 20px;
        height: 20px;
        pointer-events: none;
      }
      .dot {
        width: 8px;
        height: 8px;
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-accent-fixed);
      }
      @media (forced-colors: active) {
        .dot {
          background-color: Highlight;
          forced-color-adjust: none;
        }
      }
    `]}connectedCallback(){super.connectedCallback(),this.syncA11y()}updated(){this.syncA11y()}syncA11y(){!!this.label||this.hasAttribute("aria-labelledby")?(this.removeAttribute("aria-hidden"),this.hasAttribute("role")||this.setAttribute("role","img")):(this.getAttribute("role")==="img"&&this.removeAttribute("role"),this.setAttribute("aria-hidden","true"))}render(){return d`<span part="dot" class="dot"></span>`}};wa([a({attribute:"aria-label"})],yr.prototype,"label",void 0);yr=wa([b("lustrous-badge-indicator")],yr);var rs=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Sa={m:"m",s:"s",xs:"xs"},le=class extends dt{constructor(){super(...arguments),this.icon="bolt",this.collapsedDirection="down",this.variant="on-surface",this.size="m",this.iconFilled=!1,this.muted=!1,this.badge=!1}static{this.styles=[...Oe,f`
      :host {
        flex-shrink: 0;
      }
      .btn {
        padding: 0;
        gap: 0;
        border-radius: var(--lustrous-radius-full);
      }
      .size-m {
        width: var(--lustrous-icon-button-size-m);
        height: var(--lustrous-icon-button-size-m);
      }
      .size-s {
        width: var(--lustrous-icon-button-size-s);
        height: var(--lustrous-icon-button-size-s);
      }
      .size-xs {
        width: var(--lustrous-icon-button-size-xs);
        height: var(--lustrous-icon-button-size-xs);
      }
      .badge {
        position: absolute;
        z-index: 1;
        top: var(--_badge-offset);
        inset-inline-end: var(--_badge-offset);
      }
      .size-m .badge {
        --_badge-offset: 0px;
      }
      .size-s .badge {
        --_badge-offset: -4px;
      }
      .size-xs .badge {
        --_badge-offset: -6px;
      }
      @media (max-width: 768px) {
        .size-s {
          min-width: var(--_lustrous-compact-s-min-target, 44px);
          min-height: var(--_lustrous-compact-s-min-target, 44px);
        }
      }
    `]}stateClasses(){return""}firstUpdated(t){super.firstUpdated(t),this.label||console.warn("<lustrous-icon-button> requires an aria-label attribute.",this)}render(){return this.renderControl(`variant-${this.variant} size-${this.size} ${this.muted?"muted":""} ${this.stateClasses()}`,d`${this.expanded!==void 0?Nt(this.expanded,Sa[this.size],this.collapsedDirection):E(this.icon,Sa[this.size],void 0,this.iconFilled)}${this.badge?d`<lustrous-badge-indicator class="badge" part="badge"></lustrous-badge-indicator>`:c}`)}};rs([a({reflect:!0})],le.prototype,"icon",void 0);rs([a({reflect:!0,attribute:"collapsed-direction"})],le.prototype,"collapsedDirection",void 0);rs([a({reflect:!0})],le.prototype,"variant",void 0);rs([a({reflect:!0})],le.prototype,"size",void 0);rs([a({type:Boolean,reflect:!0,attribute:"icon-filled"})],le.prototype,"iconFilled",void 0);rs([a({type:Boolean,reflect:!0})],le.prototype,"muted",void 0);rs([a({type:Boolean,reflect:!0})],le.prototype,"badge",void 0);le=rs([b("lustrous-icon-button")],le);var tt=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},vo,td=u`<svg class="arrow center" aria-hidden="true" width="26" height="12" viewBox="0 0 26 12"><path d="M10.8293 1.28394L6.00979 9.43927C5.06779 11.0333 3.38046 12 1.56075 12L0 12L26 12L24.7838 12C23.0035 12 21.3469 11.0747 20.3931 9.53563L15.2492 1.23576C14.2151 -0.432753 11.8285 -0.406738 10.8293 1.28394Z"/></svg>`,ed=u`<svg class="arrow corner" aria-hidden="true" width="21" height="12" viewBox="0 0 21 12"><path d="M0 2.80146L0 11.9997L21 12L20.4391 11.9997C17.5718 11.9997 14.8137 10.3228 12.733 8.35286L4.72653 0.772565C2.94228 -0.91671 0 0.346291 0 2.80146Z"/></svg>`,sd=u`<svg class="arrow wall" aria-hidden="true" width="12" height="21" viewBox="0 0 12 21"><path d="M0 0 H12 V21 C12 18 10 14 7 11 C4 8 2 5 0 0 Z"/></svg>`,id=0,yo="[data-lustrous-snackbar-viewport]";function xo(s){if(s.querySelector(yo)!==null||s.querySelector("lustrous-snackbar")!==null)return!0;for(let t of s.querySelectorAll("*"))if(t.shadowRoot&&xo(t.shadowRoot))return!0;return!1}function od(s){if(s.matches(yo)||s.localName==="lustrous-snackbar"||s.querySelector(yo)!==null||s.querySelector("lustrous-snackbar")!==null||s.shadowRoot&&xo(s.shadowRoot))return!0;for(let t of s.querySelectorAll("*"))if(t.shadowRoot&&xo(t.shadowRoot))return!0;return!1}var X=class extends S{constructor(){super(...arguments),this.open=!1,this.arrow=!0,this.heading="",this.content="",this.label="",this.side="bottom",this.align="center",this.alignOffset=0,this.primaryAction="",this.secondaryAction="",this.openOnHover=!1,this.delay=300,this.closeDelay=0,this.closeLabel="",this.interactive=!0,this.mobileDrawer=!1,this.disabled=!1,this.hasContentSlot=!1,this.modalLockedElements=[],this.panelId=`lustrous-popover-${++id}`,this.dismissedAt=Number.NEGATIVE_INFINITY,this.openedByHover=!1,this.focusWasInside=!1,this.wasMobileDrawer=!1,this.viewport=new so(this),this.shortcutScope=new Tt(this,{active:!1}),this.onDocPointerDown=t=>{let e=t.composedPath();e.includes(this.panel)||this.trigger&&e.includes(this.trigger)||(this.dismissedAt=performance.now(),this.open=!1)},this.onDocKeyDown=t=>{if(t.key!=="Escape"||!this.open||t.defaultPrevented||!this.shortcutScope.canHandleEscape(t))return;t.preventDefault(),t.stopPropagation(),this.dismissedAt=performance.now();let e=this.focusInPanel()||this.isModal;this.open=!1,e&&this.interactive&&this.trigger?.focus()},this.onTriggerClick=()=>{if(!(this.trigger?.disabled||this.blocked)&&(clearTimeout(this.hoverTimer),!(!this.open&&performance.now()-this.dismissedAt<300))){if(this.open&&this.openedByHover){this.openedByHover=!1;return}this.toggle()}},this.onEnter=()=>{if(!this.openOnHover||!this.usePopoverPanel||this.blocked||(clearTimeout(this.hoverTimer),this.open))return;let t=()=>{this.openedByHover=!0,this.open=!0};this.delay>0?this.hoverTimer=setTimeout(t,this.delay):t()},this.onLeave=()=>{!this.openOnHover||!this.usePopoverPanel||(clearTimeout(this.hoverTimer),!(!this.open||!this.openedByHover)&&(this.hoverTimer=setTimeout(()=>{this.open=!1},this.closeDelay+vo.HOVER_BRIDGE)))}}static{vo=this}static{this.styles=[k,P(ei),f`
      :host {
        display: inline-block;
        text-align: inherit;
      }
      .trigger-wrap {
        display: contents;
      }
      .panel {
        box-sizing: border-box;
        display: flex;
        flex-direction: column;
        max-width: min(320px, calc(100vw - 32px));
        max-height: var(--_lustrous-popover-max-height, calc(100vh - 32px));
        overflow: visible;
        padding: 0;
        border-radius: var(--lustrous-radius-xl);
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        filter: drop-shadow(0 4px 20px var(--lustrous-color-elevation2));
        text-align: start;
        overflow-wrap: break-word;
        outline: none;
        z-index: var(--lustrous-z-dropdown);
      }
      .panel:not(:popover-open) {
        display: none;
      }
      .panel.non-interactive {
        pointer-events: none;
      }
      :host([arrow="false"]) .panel {
        border: 1px solid var(--lustrous-color-outline-variant);
        border-radius: var(--lustrous-radius-l);
        box-shadow: var(--lustrous-elevation-level2);
        filter: none;
      }
      :host([elevation="1"][arrow="false"]) .panel {
        box-shadow: var(--lustrous-elevation-level1);
      }
      :host([size]) .panel {
        max-width: calc(100vw - 32px);
      }
      :host([size="s"]) .panel {
        width: 256px;
      }
      :host([size="m"]) .panel {
        width: 320px;
      }
      :host([size="l"]) .panel {
        width: 400px;
      }
      .panel[data-corner="top-left"] {
        border-top-left-radius: 0;
      }
      .panel[data-corner="top-right"] {
        border-top-right-radius: 0;
      }
      .panel[data-corner="bottom-left"] {
        border-bottom-left-radius: 0;
      }
      .panel[data-corner="bottom-right"] {
        border-bottom-right-radius: 0;
      }
      .scroll {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-s);
        flex: 1 1 auto;
        min-height: 0;
        overflow: auto;
        padding: var(--lustrous-space-l);
        border-radius: inherit;
      }
      :host([padding]) .scroll {
        padding: var(--_lustrous-popover-padding);
      }
      .header {
        display: flex;
        align-items: flex-start;
        justify-content: space-between;
        gap: var(--lustrous-space-s);
      }
      .spacer {
        flex: 1 1 auto;
      }
      .close-btn {
        margin-top: -2px;
        margin-inline-end: -4px;
      }
      .heading {
        min-width: 0;
        ${y("body-large-emphasized")}
      }
      .body {
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-medium")}
      }
      .actions {
        display: flex;
        justify-content: flex-end;
        flex-wrap: wrap;
        gap: var(--lustrous-space-s);
        padding-top: var(--lustrous-space-xs);
      }
      .arrow {
        position: absolute;
        display: block;
        pointer-events: none;
      }
      .arrow path {
        fill: var(--lustrous-color-surface-bright);
      }
      .panel[data-side="bottom"] .arrow {
        top: -11px;
      }
      .panel[data-side="top"] .arrow {
        bottom: -11px;
      }
      .panel[data-side="right"] .arrow {
        left: -11px;
      }
      .panel[data-side="left"] .arrow {
        right: -11px;
      }
      .arrow.center {
        left: var(--_lustrous-arrow, 50%);
      }
      .panel[data-corner$="left"] .arrow.corner {
        left: 0;
      }
      .panel[data-corner$="right"] .arrow.corner {
        right: 0;
      }
      .arrow.wall {
        top: var(--_lustrous-arrow, 0);
      }
      .panel[data-corner^="bottom"] .arrow.wall {
        top: auto;
        bottom: 0;
      }
      .panel[data-side="top"] .arrow.center {
        transform: scaleY(-1);
      }
      .panel[data-side="top"][data-corner="bottom-left"] .arrow.corner {
        transform: scaleY(-1);
      }
      .panel[data-side="top"][data-corner="bottom-right"] .arrow.corner {
        transform: scale(-1, -1);
      }
      .panel[data-side="bottom"][data-corner="top-right"] .arrow.corner {
        transform: scaleX(-1);
      }
      .panel[data-side="left"] .arrow.wall {
        transform: scaleX(-1);
      }
      .panel[data-side="left"][data-corner^="bottom"] .arrow.wall {
        transform: scale(-1, -1);
      }
      .panel[data-side="right"][data-corner^="bottom"] .arrow.wall {
        transform: scaleY(-1);
      }
      @media (forced-colors: active) {
        .panel {
          border: 1px solid CanvasText;
          filter: none;
        }
        .arrow {
          display: none;
        }
      }
    `,P(Ge(".panel:popover-open"))]}static{this.HOVER_BRIDGE=150}show(){this.open=!0}hide(){this.open=!1}toggle(){this.open=!this.open}connectedCallback(){super.connectedCallback(),this.hasContentSlot=!!this.querySelector('[slot="content"]'),this.shortcutScope.setActive(this.open)}disconnectedCallback(){super.disconnectedCallback(),this.cleanupPosition?.(),this.cleanupPosition=void 0,this.lastPopoverMode=void 0,clearTimeout(this.hoverTimer),this.removeManualDismiss(),this.releaseModalLock()}get isMobileDrawer(){return this.mobileDrawer&&this.viewport.isMobile}get usePopoverPanel(){return!this.isMobileDrawer}get isModal(){return this.interactive&&!this.openOnHover&&!!this.closeLabel}get blocked(){let t=!this.heading.trim()&&!this.content.trim()&&!this.hasContentSlot&&!this.primaryAction&&!this.secondaryAction;return this.disabled||t}get moveFocusOnOpen(){return this.interactive&&!this.openOnHover&&!this.openedByHover}get popoverMode(){return this.openOnHover||this.isModal||!this.interactive?"manual":"auto"}get resolvedOffset(){return this.offset??(this.arrow?15:6)}get triggerName(){let t=this.trigger;return t?.getAttribute("aria-label")?.trim()||t?.textContent?.trim()||""}static deepActive(){let t=document.activeElement;for(;t?.shadowRoot?.activeElement;)t=t.shadowRoot.activeElement;return t}syncModalLock(){this.open&&this.isModal&&this.interactive&&this.usePopoverPanel&&this.panel?.matches(":popover-open")?this.applyModalLock():this.releaseModalLock()}lockSubtreeExceptSnackbar(t){if(!(t.matches(yo)||t.localName==="lustrous-snackbar")){if(od(t)){for(let e of t.children)e instanceof HTMLElement&&e.localName!=="script"&&e.localName!=="style"&&e.localName!=="template"&&this.lockSubtreeExceptSnackbar(e);if(t.shadowRoot&&xo(t.shadowRoot))for(let e of t.shadowRoot.children)e instanceof HTMLElement&&e.localName!=="script"&&e.localName!=="style"&&e.localName!=="template"&&this.lockSubtreeExceptSnackbar(e);return}this.modalLockedElements.push({el:t,prevInert:t.inert,prevAriaHidden:t.getAttribute("aria-hidden")}),t.inert=!0,t.setAttribute("aria-hidden","true")}}applyModalLock(){if(this.modalLockedElements.length>0||!this.panel)return;let t=this.panel;for(;t&&t!==document.body&&t!==document.documentElement;){let e=t.parentNode;if(e){for(let i of e.childNodes)i!==t&&i instanceof HTMLElement&&i.localName!=="script"&&i.localName!=="style"&&i.localName!=="template"&&this.lockSubtreeExceptSnackbar(i);t=e}else if(t instanceof ShadowRoot)t=t.host;else break}}releaseModalLock(){for(let{el:t,prevInert:e,prevAriaHidden:i}of this.modalLockedElements)t.inert=e,i===null?t.removeAttribute("aria-hidden"):t.setAttribute("aria-hidden",i);this.modalLockedElements=[]}get contentSlot(){return this.renderRoot.querySelector('slot[name="content"]')}onPanelKeyDown(t){if(!this.isModal||!this.interactive||t.key!=="Tab")return;let e=this.contentSlot?.assignedElements({flatten:!0})??[],i=this.panel.querySelectorAll("[part=actions]"),r=this.panel.querySelectorAll("[part=close-button]"),o=[...bo(r),...bo(e),...bo(i)];if(o.length===0){t.preventDefault(),this.panel.focus({preventScroll:!0});return}let n=o[0],l=o[o.length-1],h=vo.deepActive(),p=o.some(m=>G(m,h));t.shiftKey?(!p||G(n,h))&&(t.preventDefault(),l.focus()):(!p||G(l,h))&&(t.preventDefault(),n.focus())}focusInPanel(){let t=document.activeElement;if(t&&this.contains(t)&&!this.trigger?.contains(t))return!0;let e=this.shadowRoot?.activeElement;return!!e&&!!this.panel?.contains(e)}addManualDismiss(){document.addEventListener("pointerdown",this.onDocPointerDown,!0),document.addEventListener("keydown",this.onDocKeyDown,!0)}removeManualDismiss(){document.removeEventListener("pointerdown",this.onDocPointerDown,!0),document.removeEventListener("keydown",this.onDocKeyDown,!0)}resolveAssignedTrigger(){let t=this.renderRoot.querySelector('slot[name="trigger"]')?.assignedElements({flatten:!0})[0];return t||this.renderRoot.querySelector("slot:not([name])")?.assignedElements({flatten:!0})[0]}onTriggerSlotChange(){let t=this.resolveAssignedTrigger();t!==this.trigger&&(this.trigger?.removeEventListener("click",this.onTriggerClick),this.trigger=t,t?.addEventListener("click",this.onTriggerClick),this.syncTriggerAria(),this.requestUpdate())}onContentSlotChange(t){let e=t.target.assignedNodes({flatten:!0});this.hasContentSlot=e.some(i=>i.nodeType===1||!!i.textContent?.trim())}syncTriggerAria(){this.trigger&&(this.interactive&&!this.openOnHover&&!this.isMobileDrawer?this.trigger.setAttribute("aria-haspopup","dialog"):this.trigger.removeAttribute("aria-haspopup"),this.trigger.setAttribute("aria-expanded",this.open?"true":"false"))}onPanelBeforeToggle(t){t.newState==="closed"&&(this.focusWasInside=this.focusInPanel())}onPanelToggle(t){let e=t.newState==="open";!e&&this.panel?.matches(":popover-open")||e!==this.open&&(e||(this.dismissedAt=performance.now()),this.open=e)}onAction(t){let e=new CustomEvent("lustrous-action",{detail:{action:t},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(e)&&(this.open=!1)}onDrawerToggle(t){t.target===t.currentTarget&&(t.stopPropagation(),t.detail.open!==this.open&&(t.detail.open||(this.dismissedAt=performance.now()),this.open=t.detail.open))}resolvedAlignOffset(){let t=this.alignOffset;return!this.arrow||this.align==="center"?t:({side:e,anchor:i})=>{let r=(e==="top"||e==="bottom"?i.width:i.height)/2;return(this.align==="start"?r:-r)+t}}resolvedOriginPadding(){if(this.arrow)return this.align==="center"?void 0:0}onPlaced(t){let e=this.panel;if(e.dataset.side=t.side,!this.arrow){delete e.dataset.corner,e.style.removeProperty("--_lustrous-arrow");return}let i=e.offsetWidth,r=e.offsetHeight;if(this.align==="center"){if(delete e.dataset.corner,t.side==="top"||t.side==="bottom"){let l=t.anchor.left+t.anchor.width/2-t.x-13;e.style.setProperty("--_lustrous-arrow",`${Math.round(Math.min(Math.max(l,20),i-46))}px`)}else{let l=t.anchor.top+t.anchor.height/2-t.y-10.5;e.style.setProperty("--_lustrous-arrow",`${Math.round(Math.min(Math.max(l,20),r-41))}px`)}return}e.style.removeProperty("--_lustrous-arrow");let o=!t.rtl,n=this.align==="start";if(t.side==="top"||t.side==="bottom"){let l=n===o;e.dataset.corner=`${t.side==="bottom"?"top":"bottom"}-${l?"left":"right"}`}else e.dataset.corner=`${n?"top":"bottom"}-${t.side==="right"?"left":"right"}`}startAutoPosition(t){this.cleanupPosition?.(),this.cleanupPosition=pe(this.anchor??this.trigger??this,t,()=>({side:this.side,align:this.align,offset:this.resolvedOffset,alignOffset:this.resolvedAlignOffset(),originPadding:this.resolvedOriginPadding()}),e=>this.onPlaced(e))}openPopoverPanel(){let t=this.panel;if(!t)return;let e=this.popoverMode,i=t.matches(":popover-open");if(i||(t.showPopover?.(),this.lastPopoverMode=e,e==="manual"&&this.addManualDismiss()),this.syncModalLock(),this.startAutoPosition(t),!i&&this.moveFocusOnOpen){let r=this.contentSlot?.assignedElements({flatten:!0})??[],o=t.querySelectorAll("[part=actions]"),n=t.querySelectorAll("[part=close-button]");(si(r)??si(o)??si(n)??t).focus({preventScroll:!0})}}closePopoverPanel(t=!1){this.openedByHover=!1,this.lastPopoverMode=void 0,this.removeManualDismiss(),this.releaseModalLock(),this.cleanupPosition?.(),this.cleanupPosition=void 0;let e=this.focusWasInside||this.focusInPanel();this.focusWasInside=!1,this.panel?.matches(":popover-open")&&this.panel.hidePopover?.(),t&&e&&this.interactive&&this.trigger?.focus()}willUpdate(t){if(super.willUpdate(t),t.has("open")&&this.shortcutScope.setActive(this.open),t.has("maxHeight")&&F(this,"--_lustrous-popover-max-height",this.maxHeight||void 0),t.has("padding")){let e=this.padding;F(this,"--_lustrous-popover-padding",e?e==="none"||e==="0"?"0px":`var(--lustrous-space-${e})`:void 0)}}updated(t){super.updated(t);let e=this.isMobileDrawer;e!==this.wasMobileDrawer&&(this.wasMobileDrawer=e,this.syncTriggerAria(),e?this.closePopoverPanel(!1):this.open&&!this.blocked&&this.openPopoverPanel());let i=this.panel,r=this.popoverMode;if(t.has("open")){if(this.open&&this.blocked){this.open=!1;return}this.syncTriggerAria(),this.open&&this.usePopoverPanel?this.openPopoverPanel():this.closePopoverPanel(!this.open),t.get("open")!==void 0&&this.dispatchEvent(new CustomEvent("lustrous-toggle",{detail:{open:this.open},bubbles:!0,composed:!0}));return}if(this.open&&this.isConnected&&this.usePopoverPanel&&i&&this.lastPopoverMode!==void 0&&this.lastPopoverMode!==r){if(!i.matches(":popover-open"))try{i.showPopover?.()}catch{}this.focusWasInside=!1,this.removeManualDismiss(),i.matches(":popover-open")&&(r==="manual"&&this.addManualDismiss(),this.startAutoPosition(i)),this.syncTriggerAria(),this.syncModalLock()}this.lastPopoverMode=i&&this.open&&this.usePopoverPanel?r:void 0,(t.has("closeLabel")||t.has("openOnHover")||t.has("interactive"))&&this.usePopoverPanel&&(this.syncTriggerAria(),this.syncModalLock()),this.open&&this.usePopoverPanel&&(t.has("arrow")||t.has("side")||t.has("align")||t.has("offset")||t.has("anchor"))&&this.startAutoPosition(i)}panelLabel(){return this.label?{label:this.label}:this.heading?{labelledby:`${this.panelId}-heading`}:{label:this.triggerName||"Popover"}}renderActions(){return!this.primaryAction&&!this.secondaryAction?c:d`<div part="actions" class="actions">
      ${this.secondaryAction?d`<lustrous-button size="s" variant="on-surface" @click=${()=>this.onAction("secondary")}
            >${this.secondaryAction}</lustrous-button
          >`:c}
      ${this.primaryAction?d`<lustrous-button size="s" variant="accent" @click=${()=>this.onAction("primary")}
            >${this.primaryAction}</lustrous-button
          >`:c}
    </div>`}renderBodyContent(t){let e=!!this.heading||t;return d`${e?d`<div class="header">
            ${this.heading?d`<div class="heading" id="${this.panelId}-heading">${this.heading}</div>`:d`<span class="spacer"></span>`}
            ${t?d`<lustrous-icon-button
                  part="close-button"
                  class="close-btn"
                  icon="close"
                  size="xs"
                  variant="on-surface"
                  aria-label=${this.closeLabel}
                  @click=${()=>this.hide()}
                ></lustrous-icon-button>`:c}
          </div>`:c}
      ${this.content?d`<div class="body">${this.content}</div>`:c}
      <slot name="content" @slotchange=${this.onContentSlotChange}></slot>
      ${this.renderActions()}`}renderArrow(){return this.arrow?this.side==="left"||this.side==="right"||this.side==="inline-start"||this.side==="inline-end"?d`${sd}`:d`${this.align==="center"?td:ed}`:c}render(){let{label:t,labelledby:e}=this.panelLabel(),i=this.interactive,r=this.label||this.heading||this.triggerName||"Options";return d`<span class="trigger-wrap" @pointerenter=${this.onEnter} @pointerleave=${this.onLeave}>
        <slot name="trigger" @slotchange=${this.onTriggerSlotChange}></slot>
        <slot @slotchange=${this.onTriggerSlotChange}></slot>
      </span>
      <div
        part="panel"
        class="panel ${i?"":"non-interactive"}"
        id=${this.panelId}
        popover=${this.popoverMode}
        role=${i?"dialog":c}
        tabindex=${i?"-1":c}
        ?inert=${!i}
        data-lustrous-shortcut-scope=""
        aria-hidden=${i?c:"true"}
        aria-modal=${i&&this.isModal?"true":c}
        aria-label=${i?t??c:c}
        aria-labelledby=${i?e??c:c}
        @beforetoggle=${this.onPanelBeforeToggle}
        @toggle=${this.onPanelToggle}
        @keydown=${this.onPanelKeyDown}
        @pointerenter=${this.onEnter}
        @pointerleave=${this.onLeave}
      >
        ${this.isMobileDrawer?c:d`${this.renderArrow()}<div class="scroll">${this.renderBodyContent(this.isModal)}</div>`}
      </div>
      ${this.isMobileDrawer?d`<lustrous-bottom-sheet
            .open=${this.open&&!this.blocked}
            .returnFocus=${this.trigger}
            label=${r}
            @lustrous-toggle=${this.onDrawerToggle}
          >
            ${this.renderBodyContent(!1)}
          </lustrous-bottom-sheet>`:c}`}};tt([a({type:Boolean,reflect:!0})],X.prototype,"open",void 0);tt([a({reflect:!0,converter:{fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"}})],X.prototype,"arrow",void 0);tt([a()],X.prototype,"heading",void 0);tt([a()],X.prototype,"content",void 0);tt([a()],X.prototype,"label",void 0);tt([a({reflect:!0})],X.prototype,"side",void 0);tt([a({reflect:!0})],X.prototype,"align",void 0);tt([a({type:Number})],X.prototype,"offset",void 0);tt([a({type:Number,attribute:"align-offset"})],X.prototype,"alignOffset",void 0);tt([a({reflect:!0})],X.prototype,"size",void 0);tt([a({reflect:!0})],X.prototype,"padding",void 0);tt([a({attribute:"max-height"})],X.prototype,"maxHeight",void 0);tt([a({reflect:!0})],X.prototype,"elevation",void 0);tt([a({attribute:"primary-action"})],X.prototype,"primaryAction",void 0);tt([a({attribute:"secondary-action"})],X.prototype,"secondaryAction",void 0);tt([a({reflect:!0,attribute:"open-on-hover",converter:{fromAttribute:s=>s!==null&&s!=="false",toAttribute:s=>s?"":null}})],X.prototype,"openOnHover",void 0);tt([a({type:Number})],X.prototype,"delay",void 0);tt([a({type:Number,attribute:"close-delay"})],X.prototype,"closeDelay",void 0);tt([a({attribute:"close-label"})],X.prototype,"closeLabel",void 0);tt([a({reflect:!0,converter:{fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"}})],X.prototype,"interactive",void 0);tt([a({type:Boolean,reflect:!0,attribute:"mobile-drawer"})],X.prototype,"mobileDrawer",void 0);tt([a({type:Boolean,reflect:!0})],X.prototype,"disabled",void 0);tt([a({attribute:!1})],X.prototype,"anchor",void 0);tt([I(".panel")],X.prototype,"panel",void 0);tt([x()],X.prototype,"hasContentSlot",void 0);X=vo=tt([b("lustrous-popover")],X);var ns=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},_e=class extends S{constructor(){super(...arguments),this.actions=[],this.disabled=!1,this.size="m",this.variant="tonal",this.shape="rounded",this.caretAriaLabel=""}static{this.styles=[...Oe,f`
      :host {
        display: inline-flex;
        align-items: center;
        border-radius: var(--lustrous-radius-m);
        flex-shrink: 0;
        vertical-align: middle;
      }
      :host([shape="pill"]) {
        border-radius: var(--lustrous-radius-full);
      }
      lustrous-menu {
        display: inline-flex;
      }
      .btn {
        width: auto;
      }
      .btn:focus-visible {
        z-index: 1;
      }
      .size-m {
        height: 44px;
      }
      .size-s {
        height: 36px;
      }
      .size-xs {
        height: 28px;
        gap: var(--lustrous-space-xs);
        ${y("body-small-emphasized")}
      }
      .face {
        border-start-start-radius: var(--lustrous-radius-m);
        border-end-start-radius: var(--lustrous-radius-m);
        border-start-end-radius: var(--lustrous-radius-none);
        border-end-end-radius: var(--lustrous-radius-none);
      }
      :host([shape="pill"]) .face {
        border-start-start-radius: var(--lustrous-radius-full);
        border-end-start-radius: var(--lustrous-radius-full);
      }
      .size-m.face {
        padding-inline: var(--lustrous-space-l) var(--lustrous-space-m);
      }
      .size-s.face {
        padding-inline: var(--lustrous-space-m) var(--lustrous-space-s);
      }
      .size-xs.face {
        padding-inline: var(--lustrous-space-s) var(--lustrous-space-xs);
      }
      .caret {
        border-start-start-radius: var(--lustrous-radius-none);
        border-end-start-radius: var(--lustrous-radius-none);
        border-start-end-radius: var(--lustrous-radius-m);
        border-end-end-radius: var(--lustrous-radius-m);
        padding-inline: var(--lustrous-space-s);
      }
      :host([shape="pill"]) .caret {
        border-start-end-radius: var(--lustrous-radius-full);
        border-end-end-radius: var(--lustrous-radius-full);
      }
      .caret:not(.variant-outline) {
        border-inline-start: 1px solid color-mix(in srgb, currentColor 20%, transparent);
      }
      .caret.variant-outline {
        margin-inline-start: -1px;
      }
      .size-xs.caret {
        padding-inline: var(--lustrous-space-xs);
      }
    `]}addEventListener(t,e,i){e&&super.addEventListener(t,e,i)}emit(t,e){!t||this.disabled||t.disabled||(this.onAction?.(t,e),this.dispatchEvent(new CustomEvent("lustrous-action",{detail:{action:t,index:e},bubbles:!0,composed:!0})))}render(){let t=this.actions[0],e=t?.label??"",i=this.disabled||!t||!!t.disabled,r=this.caretAriaLabel||(e?`More options for ${e}`:"More options"),o=this.size==="xs"?"xs":"s",n=`btn focus-ring state-layer variant-${this.variant} size-${this.size}`,l=`${n} face ${i?"disabled":""}`,h=`${n} caret ${this.disabled?"disabled":""}`,p=this.actions.map((m,g)=>({type:"action",id:m.id??m.label,label:m.label,icon:g===0?"checkSmall":void 0,reserveLeadingSpace:!0,disabled:this.disabled||!!m.disabled,onClick:()=>this.emit(m,g)}));return d`
      <button
        part="face"
        class=${l}
        type="button"
        ?disabled=${i}
        @click=${()=>this.emit(t,0)}
      >
        ${e}
      </button>
      <lustrous-menu exportparts="menu, item" label=${r} .anchor=${this} .items=${p}>
        <button
          part="caret"
          slot="trigger"
          class=${h}
          type="button"
          aria-label=${r}
          ?disabled=${this.disabled}
        >
          ${E("chevronDown",o)}
        </button>
      </lustrous-menu>
    `}};ns([a({attribute:!1})],_e.prototype,"actions",void 0);ns([a({attribute:!1})],_e.prototype,"onAction",void 0);ns([a({type:Boolean,reflect:!0})],_e.prototype,"disabled",void 0);ns([a({reflect:!0})],_e.prototype,"size",void 0);ns([a({reflect:!0})],_e.prototype,"variant",void 0);ns([a({reflect:!0})],_e.prototype,"shape",void 0);ns([a({attribute:"caret-aria-label"})],_e.prototype,"caretAriaLabel",void 0);_e=ns([b("lustrous-split-button")],_e);function wo(s){let t=!s.selected,e=new CustomEvent("lustrous-change",{detail:{selected:t},bubbles:!0,composed:!0,cancelable:!0});s.dispatchEvent(e)&&(s.selected=t)}var xr=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},So=class extends ne{constructor(){super(...arguments),this.variant="tonal",this.selected=!1}stateClasses(){return this.selected?"selected":""}buttonAriaPressed(){return this.selected?"true":"false"}activate(t){super.activate(t),wo(this)}};xr([a({reflect:!0})],So.prototype,"variant",void 0);xr([a({type:Boolean,reflect:!0})],So.prototype,"selected",void 0);So=xr([b("lustrous-togglable-button")],So);var wr=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},$o=class extends le{constructor(){super(...arguments),this.selected=!1}stateClasses(){return this.selected?"selected":""}buttonAriaPressed(){return this.selected?"true":"false"}activate(t){super.activate(t),wo(this)}render(){let t=this.selected&&this.selectedIcon?this.selectedIcon:this.icon;return this.renderControl(`variant-${this.variant} size-${this.size} ${this.muted?"muted":""} ${this.stateClasses()}`,d`${this.expanded!==void 0?Nt(this.expanded,this.size,this.collapsedDirection):E(t,this.size)}${this.badge?d`<lustrous-badge-indicator class="badge" part="badge"></lustrous-badge-indicator>`:c}`)}};wr([a({type:Boolean,reflect:!0})],$o.prototype,"selected",void 0);wr([a({reflect:!0,attribute:"selected-icon"})],$o.prototype,"selectedIcon",void 0);$o=wr([b("lustrous-togglable-icon-button")],$o);var as=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},rd={fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"},_t=class extends A{constructor(){super(...arguments),this.disabled=!1,this.selected=!1,this.focusable=!0}static{this.shadowRootOptions={...A.shadowRootOptions,delegatesFocus:!0}}static{this.styles=[...wt,Q,ft,f`
      :host {
        position: relative;
        padding: 0 !important;
      }
      .inner {
        all: unset;
        box-sizing: border-box;
        position: relative;
        isolation: isolate;
        display: block;
        width: 100%;
        height: 100%;
        border-radius: inherit;
        color: inherit;
        text-align: inherit;
        text-decoration: none;
        cursor: pointer;
      }
      :host([selected]) {
        background-color: light-dark(var(--lustrous-color-surface-dim), var(--lustrous-color-surface-container-high));
      }
      :host([disabled]),
      :host([aria-disabled="true"]) {
        opacity: 0.38;
      }
      :host([disabled]) .inner {
        cursor: default;
        pointer-events: none;
      }
      :host([aria-disabled="true"]:not([disabled])) .inner {
        cursor: default;
      }
      :host([aria-disabled="true"]:not([disabled])) .inner:focus-visible::after {
        background-color: var(--lustrous-color-state-focus);
        opacity: 1;
      }
      @media (forced-colors: active) {
        :host([selected]) {
          border: 1px solid Highlight;
        }
        :host([disabled]),
        :host([aria-disabled="true"]) {
          opacity: 1;
          color: GrayText;
        }
      }
    `,P(Gt("padding",".inner"))]}static get observedAttributes(){return[...super.observedAttributes,"aria-label","aria-current","aria-disabled"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),(t==="aria-label"||t==="aria-current"||t==="aria-disabled")&&this.requestUpdate()}get isAriaDisabled(){return this.getAttribute("aria-disabled")==="true"}handleClick(t){if(this.disabled){t.preventDefault(),t.stopImmediatePropagation();return}this.isAriaDisabled&&t.preventDefault()}render(){let t=["inner","state-layer",this.focusable?"focus-ring":""].filter(Boolean).join(" "),e=this.getAttribute("aria-label")||c,i=this.getAttribute("aria-current")||c,r=this.disabled||this.isAriaDisabled?"true":this.getAttribute("aria-disabled")??c,o=this.focusable?c:"-1";return this.href?d`<a
        part="inner"
        class=${t}
        href=${L(this.disabled?void 0:this.href)}
        target=${L(this.target)}
        rel=${L(this.rel??(this.target==="_blank"?"noopener noreferrer":void 0))}
        download=${L(this.download)}
        role=${this.disabled?"link":c}
        aria-disabled=${r}
        aria-label=${e}
        aria-current=${i}
        tabindex=${this.disabled?"-1":o}
        @click=${this.handleClick}
        ><slot></slot
      ></a>`:d`<button
      part="inner"
      class=${t}
      type="button"
      ?disabled=${this.disabled}
      aria-disabled=${this.disabled?this.isAriaDisabled?"true":c:this.getAttribute("aria-disabled")??c}
      aria-label=${e}
      aria-current=${i}
      tabindex=${o}
      @click=${this.handleClick}
    >
      <slot></slot>
    </button>`}};as([a({type:Boolean,reflect:!0})],_t.prototype,"disabled",void 0);as([a({type:Boolean,reflect:!0})],_t.prototype,"selected",void 0);as([a({reflect:!0,converter:rd})],_t.prototype,"focusable",void 0);as([a({reflect:!0})],_t.prototype,"href",void 0);as([a({reflect:!0})],_t.prototype,"target",void 0);as([a({reflect:!0})],_t.prototype,"rel",void 0);as([a({reflect:!0})],_t.prototype,"download",void 0);_t=as([b("lustrous-pressable")],_t);var De=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},me=class extends S{constructor(){super(...arguments),this.variant="primary",this.underline="always",this.disabled=!1,this.external=!1}static{this.shadowRootOptions={...S.shadowRootOptions,delegatesFocus:!0}}static{this.styles=[k,f`
      :host {
        display: inline;
      }
      .link {
        all: unset;
        box-sizing: border-box;
        display: inline;
        font: inherit;
        font-variation-settings: inherit;
        color: var(--lustrous-color-primary);
        cursor: pointer;
        border-radius: var(--lustrous-radius-xs);
        text-decoration-color: var(--lustrous-link-underline-color);
        text-decoration-thickness: var(--lustrous-link-underline-thickness);
        text-underline-offset: 0.22em;
        text-underline-position: auto;
        transition: color var(--lustrous-duration-short150) var(--lustrous-easing-linear);
      }
      :host([variant="primary"]) .link {
        color: var(--lustrous-color-primary);
      }
      :host([variant="default"]) .link {
        color: var(--lustrous-color-on-surface);
      }
      :host([variant="muted"]) .link {
        color: var(--lustrous-color-on-surface-variant);
      }
      :host([variant="muted"]) .link:hover:not(.disabled) {
        color: var(--lustrous-color-on-surface);
      }

      :host([underline="always"]) .link,
      :host(:not([underline])) .link {
        text-decoration-line: underline;
      }
      :host([underline="hover"]) .link {
        text-decoration-line: none;
      }
      :host([underline="hover"]) .link:hover:not(.disabled),
      :host([underline="hover"]) .link:focus-visible {
        text-decoration-line: underline;
      }
      :host([underline="none"]) .link {
        text-decoration-line: none;
      }

      :host([disabled]) .link,
      .link.disabled {
        color: var(--lustrous-color-state-disabled-label);
        cursor: default;
        pointer-events: none;
        text-decoration-line: none;
      }

      .external-icon {
        display: inline-flex;
        margin-inline-start: 0.2em;
        vertical-align: -0.12em;
      }
      .external-icon svg.lustrous-icon {
        vertical-align: 0;
      }

      @media (forced-colors: active) {
        .link,
        :host([variant="primary"]) .link,
        :host([variant="default"]) .link,
        :host([variant="muted"]) .link,
        :host([variant="muted"]) .link:hover:not(.disabled) {
          color: LinkText;
          text-decoration-color: LinkText;
        }
        :host([disabled]) .link,
        .link.disabled {
          color: GrayText;
          text-decoration-color: GrayText;
        }
      }
    `,Q]}static get observedAttributes(){return[...super.observedAttributes,"aria-label","aria-current"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),(t==="aria-label"||t==="aria-current")&&this.requestUpdate()}handleClick(t){this.disabled&&(t.preventDefault(),t.stopImmediatePropagation())}render(){let t=["link","focus-ring",this.disabled?"disabled":""].filter(Boolean).join(" "),e=this.getAttribute("aria-label")||c,i=d`<slot></slot>${this.external?d`<span part="external-icon" class="external-icon">${E("arrowOutward",14)}</span>`:c}`;return this.href!==void 0?d`<a
        part="link"
        class=${t}
        href=${L(this.disabled?void 0:this.href)}
        target=${L(this.target)}
        rel=${L(this.rel??(this.target==="_blank"?"noopener noreferrer":void 0))}
        download=${L(this.download)}
        role=${this.disabled?"link":c}
        aria-disabled=${this.disabled?"true":c}
        aria-label=${e}
        aria-current=${this.getAttribute("aria-current")||c}
        tabindex=${this.disabled?"-1":c}
        @click=${this.handleClick}
        >${i}</a
      >`:d`<button
      part="link"
      class=${t}
      type="button"
      ?disabled=${this.disabled}
      aria-label=${e}
      @click=${this.handleClick}
    >
      ${i}
    </button>`}};De([a({reflect:!0})],me.prototype,"href",void 0);De([a({reflect:!0})],me.prototype,"target",void 0);De([a({reflect:!0})],me.prototype,"rel",void 0);De([a({reflect:!0})],me.prototype,"download",void 0);De([a({reflect:!0})],me.prototype,"variant",void 0);De([a({reflect:!0})],me.prototype,"underline",void 0);De([a({type:Boolean,reflect:!0})],me.prototype,"disabled",void 0);De([a({type:Boolean,reflect:!0})],me.prototype,"external",void 0);me=De([b("lustrous-link")],me);var Ie={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},ko=s=>(...t)=>({_$litDirective$:s,values:t}),ai=class{constructor(t){}get _$AU(){return this._$AM._$AU}_$AT(t,e,i){this._$Ct=t,this._$AM=e,this._$Ci=i}_$AS(t,e){return this.update(t,e)}update(t,e){return this.render(...e)}};var{I:nd}=pn,$a=s=>s;var Ca=s=>s.strings===void 0,ka=()=>document.createComment(""),li=(s,t,e)=>{let i=s._$AA.parentNode,r=t===void 0?s._$AB:t._$AA;if(e===void 0){let o=i.insertBefore(ka(),r),n=i.insertBefore(ka(),r);e=new nd(o,n,s,s.options)}else{let o=e._$AB.nextSibling,n=e._$AM,l=n!==s;if(l){let h;e._$AQ?.(s),e._$AM=s,e._$AP!==void 0&&(h=s._$AU)!==n._$AU&&e._$AP(h)}if(o!==r||l){let h=e._$AA;for(;h!==o;){let p=$a(h).nextSibling;$a(i).insertBefore(h,r),h=p}}}return e},ls=(s,t,e=s)=>(s._$AI(t,e),s),ad={},Co=(s,t=ad)=>s._$AH=t,Aa=s=>s._$AH,Ao=s=>{s._$AR(),s._$AA.remove()};var ci=ko(class extends ai{constructor(s){if(super(s),s.type!==Ie.PROPERTY&&s.type!==Ie.ATTRIBUTE&&s.type!==Ie.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!Ca(s))throw Error("`live` bindings can only contain a single expression")}render(s){return s}update(s,[t]){if(t===Et||t===c)return t;let e=s.element,i=s.name;if(s.type===Ie.PROPERTY){if(t===e[i])return Et}else if(s.type===Ie.BOOLEAN_ATTRIBUTE){if(!!t===e.hasAttribute(i))return Et}else if(s.type===Ie.ATTRIBUTE&&e.getAttribute(i)===t+"")return Et;return Co(s),t}});var cs=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Be=class extends S{constructor(){super(...arguments),this.variant="icon",this.size="s",this.tone="primary",this.muted=!1,this.speed="default",this.label="",this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.styles=[k,Oi,f`
      :host {
        position: relative;
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: center;
        line-height: 0;
        vertical-align: middle;
      }
      :host([muted][muted]) {
        color: var(--lustrous-text-muted);
      }
      :host([variant="ring"][variant="ring"]) {
        width: 32px;
        height: 32px;
        color: inherit;
      }
      .spin {
        display: inline-flex;
        animation: lustrous-spinner-turn 0.9s linear infinite;
      }
      :host([speed="slow"]) .spin {
        animation-duration: 1.8s;
      }
      .ring {
        position: absolute;
        inset: 0;
        border: 2px solid var(--lustrous-color-outline-variant);
        border-top-color: var(--lustrous-color-primary);
        border-radius: var(--lustrous-radius-full);
      }
      @keyframes lustrous-spinner-turn {
        from {
          transform: rotate(0deg);
        }
        to {
          transform: rotate(360deg);
        }
      }
      @media (prefers-reduced-motion: reduce) {
        .spin,
        :host([speed="slow"]) .spin {
          animation: none;
        }
      }
      @media (forced-colors: active) {
        .ring {
          border-color: GrayText;
          border-top-color: Highlight;
        }
      }
    `]}willUpdate(t){super.willUpdate(t),t.has("label")&&this.internals&&(this.internals.role=this.label?"status":null,this.internals.ariaLabel=this.label||null,this.internals.ariaHidden=this.label?null:"true")}render(){return this.variant==="ring"?d`<span part="spinner" class="ring spin"></span>${this.icon?E(this.icon,this.size):c}`:d`<span part="spinner" class="spin">${E("progressActivity",this.size)}</span>`}};cs([a({reflect:!0})],Be.prototype,"variant",void 0);cs([a({reflect:!0})],Be.prototype,"size",void 0);cs([a({reflect:!0})],Be.prototype,"tone",void 0);cs([a({type:Boolean,reflect:!0})],Be.prototype,"muted",void 0);cs([a({reflect:!0})],Be.prototype,"icon",void 0);cs([a({reflect:!0})],Be.prototype,"speed",void 0);cs([a()],Be.prototype,"label",void 0);Be=cs([b("lustrous-spinner")],Be);var V=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},ld=0,cd="linear-gradient(to right, transparent 0, black 24px, black calc(100% - 24px), transparent 100%)",Eo=(s,t)=>t?`linear-gradient(to ${s}, transparent 0, black 24px, black 100%)`:`linear-gradient(to ${s}, black 0, black calc(100% - 24px), transparent 100%)`,di=(s,t)=>`linear-gradient(to bottom, ${s}), linear-gradient(to ${t}, black 12px, transparent 12px)`,Ea="transparent 0, black 18px, black calc(100% - 18px), transparent 100%",Ta="black 0, black calc(100% - 18px), transparent 100%",La="transparent 0, black 18px, black 100%",dd=`
.control.scrim-x-both { mask-image: ${cd}; }
.control.scrim-x-end { mask-image: ${Eo("right",!1)}; }
.control.scrim-x-end:dir(rtl) { mask-image: ${Eo("left",!1)}; }
.control.scrim-x-start { mask-image: ${Eo("right",!0)}; }
.control.scrim-x-start:dir(rtl) { mask-image: ${Eo("left",!0)}; }
.control.scrim-y-both { mask-image: ${di(Ea,"left")}; }
.control.scrim-y-both:dir(rtl) { mask-image: ${di(Ea,"right")}; }
.control.scrim-y-end { mask-image: ${di(Ta,"left")}; }
.control.scrim-y-end:dir(rtl) { mask-image: ${di(Ta,"right")}; }
.control.scrim-y-start { mask-image: ${di(La,"left")}; }
.control.scrim-y-start:dir(rtl) { mask-image: ${di(La,"right")}; }
`,N=class extends S{constructor(){super(...arguments),this.label="",this.caption="",this.value="",this.type="text",this.size="m",this.placeholder="",this.supportingText="",this.error=null,this.validationState="default",this.leadingText="",this.trailingText="",this.characterCount=!1,this.disabled=!1,this.required=!1,this.readonly=!1,this.focused=!1,this.hasTrailingSlot=!1,this.hasLeadingSlot=!1,this.hasCaptionSlot=!1,this.formDisabled=!1,this.scrim="",this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0,this.uid=`lustrous-ti-${++ld}`}static{this.formAssociated=!0}static{this.shadowRootOptions={...S.shadowRootOptions,delegatesFocus:!0}}static{this.styles=[k,f`
      :host {
        display: block;
        min-width: 0;
      }
      [hidden] {
        display: none !important;
      }
      .root {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-xs);
        width: 100%;
      }

      .header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--lustrous-space-s);
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }
      label {
        flex-grow: 1;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        color: var(--lustrous-color-on-surface);
        ${y("body-small-emphasized")}
      }
      .disabled label,
      .disabled .caption {
        color: var(--lustrous-color-state-disabled-label);
      }
      .required {
        margin-inline-start: var(--lustrous-space-xs);
        color: var(--lustrous-color-error);
      }
      .caption {
        text-align: end;
        white-space: nowrap;
      }

      .field {
        position: relative;
        display: flex;
        align-items: center;
        width: 100%;
        min-height: 44px;
        padding: 0 var(--lustrous-space-xs);
        border: 1px solid var(--lustrous-color-outline);
        border-radius: var(--lustrous-radius-m);
        background-color: var(--lustrous-color-surface);
        color: var(--lustrous-color-on-surface);
        cursor: text;
        transition:
          border-color 150ms cubic-bezier(0.2, 0, 0, 1),
          background-color 150ms cubic-bezier(0.2, 0, 0, 1);
      }
      .size-s .field {
        min-height: 36px;
      }
      .root:not(.focused):not(.error):not(.disabled):not(.readonly) .field:hover {
        border-color: var(--lustrous-color-on-surface);
      }
      .focused:not(.error):not(.disabled):not(.readonly) .field {
        border-color: var(--lustrous-color-primary);
        outline: 2px solid var(--lustrous-color-primary);
        outline-offset: -2px;
      }
      .focused.success:not(.error):not(.disabled):not(.readonly) .field {
        border-color: var(--lustrous-color-positive);
        outline: 2px solid var(--lustrous-color-positive);
        outline-offset: -2px;
      }
      .error:not(.disabled):not(.readonly) .field {
        border-color: var(--lustrous-color-error);
      }
      .focused.error:not(.disabled):not(.readonly) .field {
        border-color: var(--lustrous-color-error);
        outline: 2px solid var(--lustrous-color-error);
        outline-offset: -2px;
      }
      .readonly .field {
        border-color: var(--lustrous-color-outline-variant);
        background-color: var(--lustrous-color-surface-dim);
        cursor: default;
      }
      .disabled .field {
        border-color: var(--lustrous-color-state-disabled);
        background-color: var(--lustrous-color-surface-dim);
        color: var(--lustrous-color-state-disabled-label);
        cursor: not-allowed;
      }

      .slot {
        display: flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: center;
        width: 36px;
        height: 36px;
      }
      .size-s .slot {
        width: 28px;
        height: 28px;
      }
      .muted {
        color: var(--lustrous-color-on-surface-variant);
      }
      .disabled .slot {
        color: var(--lustrous-color-state-disabled-label);
      }
      .error:not(.disabled) .slot.trailing.muted {
        color: var(--lustrous-color-error);
      }
      .slot.success {
        color: var(--lustrous-color-positive);
      }
      .disabled .slot.success {
        color: var(--lustrous-color-state-disabled-label);
      }

      .affix {
        display: flex;
        flex-shrink: 0;
        align-items: center;
        height: 36px;
        color: var(--lustrous-color-on-surface-variant);
        white-space: nowrap;
        ${y("body-medium")}
      }
      .size-s .affix {
        height: 28px;
        ${y("body-small")}
      }
      .disabled .affix {
        color: var(--lustrous-color-state-disabled-label);
      }
      .affix.leading-text {
        padding-inline-start: var(--lustrous-space-s);
      }
      .affix.trailing-text {
        padding-inline-end: var(--lustrous-space-s);
      }
      .has-leading-icon .affix.leading-text,
      .has-trailing-slot .affix.trailing-text {
        padding-inline: 0;
      }

      .control-wrap {
        display: flex;
        flex-grow: 1;
        align-items: center;
        min-width: 0;
        height: 32px;
        padding-inline: var(--lustrous-space-s);
        ${y("body-medium")}
      }
      .size-s .control-wrap {
        height: 26px;
        ${y("body-small")}
      }
      .control {
        all: unset;
        box-sizing: border-box;
        width: 100%;
        height: 100%;
        min-width: 0;
        color: inherit;
        caret-color: var(--lustrous-color-on-surface);
      }
      .error .control {
        caret-color: var(--lustrous-color-error);
      }
      .control::placeholder {
        color: var(--lustrous-color-on-surface-variant);
        opacity: 1;
      }
      .control::-webkit-search-cancel-button {
        display: none;
      }
      .disabled .control,
      .disabled .control::placeholder {
        cursor: not-allowed;
        color: var(--lustrous-color-state-disabled-label);
      }

      .supporting {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--lustrous-space-s);
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }
      .message {
        flex-grow: 1;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
      .message.is-error {
        color: var(--lustrous-color-error);
      }
      .counter {
        flex-shrink: 0;
        margin-inline-start: auto;
        text-align: end;
        white-space: nowrap;
        font-variant-numeric: tabular-nums;
      }
      .counter.over {
        color: var(--lustrous-color-error);
      }

      @media (forced-colors: active) {
        .field,
        .readonly .field {
          border-color: ButtonBorder;
          background-color: Field;
          color: FieldText;
        }
        .root:not(.focused):not(.error):not(.disabled):not(.readonly) .field:hover,
        .focused:not(.disabled):not(.readonly) .field,
        .error:not(.disabled):not(.readonly) .field {
          border-color: Highlight;
        }
        .focused:not(.disabled):not(.readonly) .field {
          outline-color: Highlight;
        }
        .disabled .field {
          border-color: GrayText;
          color: GrayText;
        }
        .control {
          caret-color: FieldText;
        }
        .disabled .control,
        .disabled label,
        .disabled .caption {
          color: GrayText;
        }
      }
    `,R(dd),R(z("border-radius",Object.fromEntries(Object.keys(Kt).map(t=>[t,`border-radius: var(--lustrous-radius-${t});`])),".field"))]}static get observedAttributes(){return[...super.observedAttributes,"aria-label","dir"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),(t==="aria-label"||t==="dir")&&this.requestUpdate()}get isDisabled(){return this.disabled||this.formDisabled}get errorMessage(){return this.error&&this.error!=="true"&&this.error!=="false"?this.error:""}get isError(){return this.error!==null&&this.error!=="false"||this.validationState==="error"}get scrimAxis(){return"x"}connectedCallback(){super.connectedCallback(),this.hasTrailingSlot=!!this.querySelector(":scope > [slot=trailing]"),this.hasLeadingSlot=!!this.querySelector(":scope > [slot=leading]"),this.hasCaptionSlot=!!this.querySelector(":scope > [slot=caption]"),this.scrimObserver&&this.input&&this.scrimObserver.observe(this.input)}disconnectedCallback(){super.disconnectedCallback(),this.scrimObserver?.disconnect()}firstUpdated(t){super.firstUpdated(t),typeof ResizeObserver<"u"&&this.input&&(this.scrimObserver=new ResizeObserver(()=>this.updateOverflow()),this.scrimObserver.observe(this.input))}updateOverflow(){let t=this.input;if(!t)return;let e=this.scrimAxis==="y",i=e?t.scrollTop:Math.abs(t.scrollLeft),r=e?t.scrollHeight-t.clientHeight:t.scrollWidth-t.clientWidth,o=r>1&&i>1,n=r>1&&r-i>1,l=o&&n?"both":o?"start":n?"end":"";l!==this.scrim&&(this.scrim=l)}get scrimClass(){return this.scrim?`scrim-${this.scrimAxis}-${this.scrim}`:""}onInput(){this.value=this.input.value,this.updateOverflow()}onChange(){this.dispatchEvent(new Event("change",{bubbles:!0}))}onFocus(){this.focused=!0}onBlur(){this.focused=!1,this.scrimAxis==="x"&&this.input&&(this.input.scrollLeft=0),this.updateOverflow()}onFieldClick(t){if(!(this.isDisabled||!this.input)){for(let e of t.composedPath()){if(e===this.input||e===t.currentTarget)break;if(e instanceof Element&&e.matches('button, a, [role="button"], input, textarea, lustrous-button, lustrous-icon-button'))return}this.input.focus()}}syncValidity(){if(!this.internals||!this.input)return;this.internals.setFormValue(this.isDisabled?null:this.value);let t=this.input.validity;this.isDisabled||t.valid?this.internals.setValidity({}):this.internals.setValidity(t,this.input.validationMessage||"Invalid value.",this.input)}updated(t){super.updated(t),this.syncValidity(),(t.has("value")||t.has("placeholder")||t.has("size"))&&this.updateOverflow()}formResetCallback(){this.value=this.getAttribute("value")??""}formStateRestoreCallback(t){typeof t=="string"&&(this.value=t)}formDisabledCallback(t){this.formDisabled=t}get form(){return this.internals?.form??null}get validity(){return this.internals?.validity}get validationMessage(){return this.internals?.validationMessage??""}checkValidity(){return this.internals?.checkValidity()??!0}reportValidity(){return this.internals?.reportValidity()??!0}select(){this.input?.select()}get controlAriaLabel(){return!this.label&&this.getAttribute("aria-label")?this.getAttribute("aria-label"):void 0}get controlDir(){return this.getAttribute("dir")||(this.value?"auto":void 0)}renderControl(t){return d`<span class="control-wrap"
      ><input
        part="input"
        class="control ${this.scrimClass}"
        id="input"
        .value=${ci(this.value)}
        type=${this.type}
        dir=${this.controlDir??c}
        placeholder=${this.placeholder||c}
        ?disabled=${this.isDisabled}
        ?required=${this.required}
        ?readonly=${this.readonly}
        maxlength=${L(this.maxlength)}
        minlength=${L(this.minlength)}
        pattern=${L(this.pattern)}
        autocomplete=${L(this.autocomplete)}
        inputmode=${L(this.inputmode)}
        aria-label=${this.controlAriaLabel??c}
        aria-invalid=${this.isError?"true":c}
        aria-busy=${this.validationState==="validating"?"true":c}
        aria-describedby=${t?`${this.uid}-msg`:c}
        @input=${this.onInput}
        @change=${this.onChange}
        @scroll=${this.updateOverflow}
        @focus=${this.onFocus}
        @blur=${this.onBlur}
    /></span>`}rootClasses(){return""}renderTrailing(t){return this.trailingIcon?d`<span part="trailing" class="slot trailing muted" aria-hidden="true">${E(this.trailingIcon,t)}</span>`:this.validationState==="validating"?d`<span part="trailing" class="slot trailing muted" aria-hidden="true"
        ><lustrous-spinner size="xs" ?muted=${this.isDisabled}></lustrous-spinner
      ></span>`:this.validationState==="success"&&!this.isError?d`<span part="trailing" class="slot trailing success" aria-hidden="true">${E("check",t)}</span>`:c}render(){let t=this.size==="s"?"xs":"s",e=this.errorMessage||this.supportingText,i=this.characterCount?this.value.length:void 0,r=i!==void 0&&this.maxlength!==void 0&&i>this.maxlength,o=!!this.caption||this.hasCaptionSlot,n=this.hasTrailingSlot?c:this.renderTrailing(t),l=this.hasLeadingSlot||!!this.leadingIcon,h=this.hasTrailingSlot||n!==c,p=["root",`size-${this.size}`,this.focused?"focused":"",this.isError?"error":"",this.validationState==="success"?"success":"",this.isDisabled?"disabled":"",this.readonly?"readonly":"",l?"has-leading-icon":"",l||this.leadingText?"has-leading":"",h?"has-trailing-slot":"",h||this.trailingText?"has-trailing":"",this.rootClasses()].join(" ");return d`<div class=${p}>
      <div part="header" class="header" ?hidden=${!this.label&&!o}>
        ${this.label?d`<label part="label" for="input"
              >${this.label}${this.required?d`<span class="required" aria-hidden="true">*</span>`:c}</label
            >`:d`<span></span>`}
        <span part="caption" class="caption" ?hidden=${!o}
          ><slot
            name="caption"
            @slotchange=${m=>this.hasCaptionSlot=m.target.assignedElements().length>0}
            >${this.caption}</slot
          ></span
        >
      </div>
      <div part="field" class="field" @click=${this.onFieldClick}>
        <span
          part="leading"
          class="slot leading ${this.hasLeadingSlot?"":"muted"}"
          ?hidden=${!l}
          aria-hidden=${this.hasLeadingSlot?c:"true"}
          ><slot
            name="leading"
            @slotchange=${m=>this.hasLeadingSlot=m.target.assignedElements().length>0}
            >${this.leadingIcon?E(this.leadingIcon,t):c}</slot
          ></span
        >
        ${this.leadingText?d`<span class="affix leading-text">${this.leadingText}</span>`:c}
        ${this.renderControl(e)}
        ${this.trailingText?d`<span class="affix trailing-text">${this.trailingText}</span>`:c}
        ${n}
        <span class="slot trailing action" ?hidden=${!this.hasTrailingSlot}
          ><slot
            name="trailing"
            @slotchange=${m=>this.hasTrailingSlot=m.target.assignedElements().length>0}
          ></slot
        ></span>
      </div>
      ${e||i!==void 0?d`<div part="supporting" class="supporting">
            ${e?d`<span
                  id="${this.uid}-msg"
                  class="message ${this.errorMessage?"is-error":""}"
                  role=${this.errorMessage?"alert":c}
                  >${e}</span
                >`:d`<span></span>`}
            ${i!==void 0?d`<span part="counter" class="counter ${r?"over":""}"
                  >${this.maxlength!==void 0?`${i}/${this.maxlength}`:i}</span
                >`:c}
          </div>`:c}
    </div>`}};V([a()],N.prototype,"label",void 0);V([a()],N.prototype,"caption",void 0);V([a()],N.prototype,"value",void 0);V([a()],N.prototype,"type",void 0);V([a({reflect:!0})],N.prototype,"size",void 0);V([a({reflect:!0,attribute:"border-radius"})],N.prototype,"borderRadius",void 0);V([a()],N.prototype,"placeholder",void 0);V([a({attribute:"supporting-text"})],N.prototype,"supportingText",void 0);V([a()],N.prototype,"error",void 0);V([a({reflect:!0,attribute:"validation-state"})],N.prototype,"validationState",void 0);V([a({reflect:!0,attribute:"leading-icon"})],N.prototype,"leadingIcon",void 0);V([a({reflect:!0,attribute:"trailing-icon"})],N.prototype,"trailingIcon",void 0);V([a({attribute:"leading-text"})],N.prototype,"leadingText",void 0);V([a({attribute:"trailing-text"})],N.prototype,"trailingText",void 0);V([a({type:Boolean,attribute:"character-count"})],N.prototype,"characterCount",void 0);V([a({type:Boolean,reflect:!0})],N.prototype,"disabled",void 0);V([a({type:Boolean,reflect:!0})],N.prototype,"required",void 0);V([a({type:Boolean,reflect:!0})],N.prototype,"readonly",void 0);V([a({reflect:!0})],N.prototype,"name",void 0);V([a({type:Number})],N.prototype,"maxlength",void 0);V([a({type:Number})],N.prototype,"minlength",void 0);V([a()],N.prototype,"pattern",void 0);V([a()],N.prototype,"autocomplete",void 0);V([a()],N.prototype,"inputmode",void 0);V([x()],N.prototype,"focused",void 0);V([x()],N.prototype,"hasTrailingSlot",void 0);V([x()],N.prototype,"hasLeadingSlot",void 0);V([x()],N.prototype,"hasCaptionSlot",void 0);V([x()],N.prototype,"formDisabled",void 0);V([x()],N.prototype,"scrim",void 0);V([I(".control")],N.prototype,"input",void 0);N=V([b("lustrous-text-input")],N);var ui=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Ds=class extends N{constructor(){super(...arguments),this.rows=4,this.autoGrow=!0,this.resize="none",this.lastWidth=0}static{this.styles=[...N.styles,f`
      .multiline .field {
        align-items: stretch;
        min-height: 0;
        padding: 0;
        overflow: hidden;
      }
      .multiline .slot.leading {
        margin-block: var(--lustrous-space-xs);
        margin-inline: var(--lustrous-space-xs) 0;
      }
      .multiline .slot.trailing {
        margin-block: var(--lustrous-space-xs);
        margin-inline: 0 var(--lustrous-space-xs);
      }
      .multiline .affix {
        margin-block: var(--lustrous-space-xs);
      }
      .multiline .affix.leading-text {
        padding-inline-start: var(--lustrous-space-m);
      }
      .multiline .affix.trailing-text {
        padding-inline-end: var(--lustrous-space-m);
      }
      .multiline.has-leading-icon .affix.leading-text,
      .multiline.has-trailing-slot .affix.trailing-text {
        padding-inline: 0;
      }
      textarea.control {
        display: block;
        flex-grow: 1;
        width: 100%;
        height: auto;
        min-height: 42px;
        padding: var(--lustrous-space-m);
        resize: none;
        overflow-y: auto;
        white-space: pre-wrap;
        scrollbar-width: thin;
        scrollbar-color: var(--lustrous-color-outline-variant) transparent;
        ${y("body-medium")}
      }
      .size-s textarea.control {
        min-height: 34px;
        ${y("body-small")}
      }
      .has-leading textarea.control {
        padding-inline-start: var(--lustrous-space-s);
      }
      .has-trailing textarea.control {
        padding-inline-end: var(--lustrous-space-s);
      }
      textarea.control::-webkit-scrollbar {
        width: 12px;
      }
      textarea.control::-webkit-scrollbar-button {
        display: none;
        width: 0;
        height: 0;
      }
      textarea.control::-webkit-scrollbar-thumb {
        border: 4px solid transparent;
        border-radius: var(--lustrous-radius-full);
        background-clip: padding-box;
        background-color: var(--lustrous-color-outline-variant);
      }
      textarea.control::-webkit-scrollbar-track {
        margin-block: var(--lustrous-space-s);
        background-color: transparent;
      }
      .resize-vertical textarea.control {
        resize: vertical;
      }
      .resize-horizontal textarea.control {
        resize: horizontal;
      }
      .resize-both textarea.control {
        resize: both;
      }
    `]}rootClasses(){return`multiline ${!this.autoGrow&&this.resize!=="none"?`resize-${this.resize}`:""}`}get scrimAxis(){return"y"}connectedCallback(){super.connectedCallback(),typeof ResizeObserver<"u"&&!this.resizeObserver&&(this.resizeObserver=new ResizeObserver(t=>{let e=t[t.length-1]?.contentRect.width??0;e!==this.lastWidth&&(this.lastWidth=e,this.autoGrow&&requestAnimationFrame(()=>this.adjustHeight()))})),this.resizeObserver?.observe(this)}disconnectedCallback(){super.disconnectedCallback(),this.resizeObserver?.disconnect()}onInput(){super.onInput(),this.autoGrow&&this.adjustHeight(),this.updateOverflow()}updated(t){super.updated(t),(t.has("rows")||t.has("minRows")||t.has("maxRows")||t.has("autoGrow")||t.has("size")||this.autoGrow&&t.has("value"))&&(this.adjustHeight(),this.updateOverflow())}adjustHeight(){let t=this.input;if(!t?.style)return;if(!this.autoGrow){t.style.removeProperty("height"),t.style.removeProperty("overflow-y");return}let e=this.size==="s"?18:22,i=24,r=(this.minRows??this.rows)*e+i,o=this.maxRows!==void 0?this.maxRows*e+i:1/0,n=t.scrollTop;t.style.setProperty("height","0px");let l=t.scrollHeight,h=Math.min(Math.max(l,r),o);t.style.setProperty("height",`${h}px`),t.style.setProperty("overflow-y",l>o?"auto":"hidden"),t.scrollTop=n}renderControl(t){return d`<textarea
      part="input"
      class="control ${this.scrimClass}"
      id="input"
      .value=${ci(this.value)}
      rows=${this.rows}
      dir=${this.controlDir??c}
      placeholder=${this.placeholder||c}
      ?disabled=${this.isDisabled}
      ?required=${this.required}
      ?readonly=${this.readonly}
      maxlength=${L(this.maxlength)}
      minlength=${L(this.minlength)}
      autocomplete=${L(this.autocomplete)}
      aria-label=${this.controlAriaLabel??c}
      aria-invalid=${this.isError?"true":c}
      aria-busy=${this.validationState==="validating"?"true":c}
      aria-describedby=${t?`${this.uid}-msg`:c}
      @input=${this.onInput}
      @change=${this.onChange}
      @scroll=${this.updateOverflow}
      @focus=${this.onFocus}
      @blur=${this.onBlur}
    ></textarea>`}};ui([a({type:Number})],Ds.prototype,"rows",void 0);ui([a({type:Number,attribute:"min-rows"})],Ds.prototype,"minRows",void 0);ui([a({type:Number,attribute:"max-rows"})],Ds.prototype,"maxRows",void 0);ui([a({attribute:"auto-grow",converter:{fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"}})],Ds.prototype,"autoGrow",void 0);ui([a()],Ds.prototype,"resize",void 0);Ds=ui([b("lustrous-text-area")],Ds);var Ut=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Dt=class extends S{constructor(){super(...arguments),this.value="",this.placeholder="Search",this.icon="search",this.variant="floating",this.size="m",this.showClear="auto",this.clearLabel="Clear search",this.disabled=!1,this.focused=!1,this.formDisabled=!1,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.formAssociated=!0}static{this.shadowRootOptions={...S.shadowRootOptions,delegatesFocus:!0}}static{this.styles=[k,f`
      :host {
        display: block;
        min-width: 0;
      }
      .surface {
        position: relative;
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-xs);
        width: 100%;
        height: 44px;
        padding-inline: var(--lustrous-space-xs);
        border-radius: var(--lustrous-radius-full);
        color: var(--lustrous-color-on-surface);
        cursor: text;
        transition:
          border-color 150ms cubic-bezier(0.2, 0, 0, 1),
          box-shadow 150ms cubic-bezier(0.2, 0, 0, 1),
          background-color 150ms cubic-bezier(0.2, 0, 0, 1);
        ${y("body-medium")}
      }
      .size-s {
        height: 36px;
        padding-inline: 0;
        ${y("body-small")}
      }
      @media (max-width: 768px) {
        .surface {
          min-height: 44px;
        }
      }
      .floating {
        border: 1px solid var(--lustrous-color-outline);
        background-color: var(--lustrous-color-surface-bright);
        box-shadow: var(--lustrous-elevation-level1);
      }
      .outlined {
        border: 1px solid var(--lustrous-color-outline);
        background-color: var(--lustrous-color-surface);
      }
      .transparent {
        border: 1px solid transparent;
        background-color: transparent;
      }
      .surface:not(.disabled):not(.transparent):hover {
        border-color: var(--lustrous-color-on-surface);
      }
      .surface:not(.disabled):has(input:focus-visible),
      .surface.focused:not(.disabled) {
        border-color: var(--lustrous-color-primary);
        outline: 2px solid var(--lustrous-color-primary);
        outline-offset: -2px;
      }
      .lead {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        width: 36px;
        height: 36px;
        color: var(--lustrous-color-on-surface-variant);
      }
      input {
        all: unset;
        box-sizing: border-box;
        flex: 1 1 auto;
        min-width: 0;
        width: 100%;
        height: 100%;
        color: inherit;
        caret-color: var(--lustrous-color-on-surface);
      }
      input::placeholder {
        color: var(--lustrous-color-on-surface-variant);
        opacity: 1;
      }
      input::-webkit-search-cancel-button {
        display: none;
      }
      .actions {
        display: inline-flex;
        align-items: center;
        flex-shrink: 0;
      }
      .disabled {
        cursor: not-allowed;
        box-shadow: none;
      }
      .disabled.floating,
      .disabled.outlined {
        border-color: var(--lustrous-color-state-disabled);
        background-color: var(--lustrous-color-surface-dim);
      }
      .disabled input,
      .disabled input::placeholder,
      .disabled .lead {
        cursor: not-allowed;
        color: var(--lustrous-color-state-disabled-label);
      }
      @media (forced-colors: active) {
        .floating,
        .outlined {
          border-color: ButtonBorder;
          background-color: Field;
          color: FieldText;
        }
        .surface:not(.disabled):has(input:focus-visible),
        .surface.focused:not(.disabled) {
          border-color: Highlight;
          outline-color: Highlight;
        }
        .disabled.floating,
        .disabled.outlined,
        .disabled input,
        .disabled .lead {
          border-color: GrayText;
          color: GrayText;
        }
      }
    `]}static get observedAttributes(){return[...super.observedAttributes,"aria-label"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),t==="aria-label"&&this.requestUpdate()}get isDisabled(){return this.disabled||this.formDisabled}updated(){this.internals?.setFormValue(this.value)}formResetCallback(){this.value=this.getAttribute("value")??""}formStateRestoreCallback(t){typeof t=="string"&&(this.value=t)}formDisabledCallback(t){this.formDisabled=t}get form(){return this.internals?.form??null}onInput(){this.value=this.input.value}onKeydown(t){if(t.key==="Enter"){this.dispatchEvent(new CustomEvent("lustrous-search",{detail:{value:this.value},bubbles:!0,composed:!0}));return}t.key==="Escape"&&(t.preventDefault(),this.value.length>0&&!this.isDisabled?(t.stopPropagation(),this.clear()):this.input.blur())}onSurfaceClick(t){if(!(this.isDisabled||!this.input)){for(let e of t.composedPath()){if(e===this.input||e===t.currentTarget)break;if(e instanceof Element&&e.matches('button, a, [role="button"], lustrous-button, lustrous-icon-button'))return}this.input.focus()}}clear(){this.isDisabled||(this.value="",this.input&&(this.input.value=""),this.dispatchEvent(new Event("input",{bubbles:!0,composed:!0})),this.dispatchEvent(new CustomEvent("lustrous-clear",{bubbles:!0,composed:!0})),this.input?.focus())}render(){let t=this.getAttribute("aria-label")||this.placeholder||"Search",e=this.showClear!=="false"&&this.value.length>0&&!this.isDisabled,i=["surface",this.variant,`size-${this.size}`,this.focused?"focused":"",this.isDisabled?"disabled":""].join(" ");return d`<div part="surface" class=${i} @click=${this.onSurfaceClick}>
      <span class="lead" aria-hidden="true">${E(this.icon,"s")}</span>
      <input
        part="input"
        type="search"
        enterkeyhint="search"
        autocomplete="off"
        dir=${this.value?"auto":c}
        .value=${ci(this.value)}
        placeholder=${this.placeholder}
        aria-label=${t}
        ?disabled=${this.isDisabled}
        @input=${this.onInput}
        @keydown=${this.onKeydown}
        @focus=${()=>this.focused=!0}
        @blur=${()=>this.focused=!1}
      />
      <span class="actions">
        ${e?d`<lustrous-icon-button
              part="clear"
              icon="close"
              size="s"
              variant="on-surface-variant"
              aria-label=${this.clearLabel}
              @click=${r=>{r.stopPropagation(),this.clear()}}
            ></lustrous-icon-button>`:c}
        <slot name="trailing"></slot>
      </span>
    </div>`}};Ut([a()],Dt.prototype,"value",void 0);Ut([a()],Dt.prototype,"placeholder",void 0);Ut([a({reflect:!0})],Dt.prototype,"icon",void 0);Ut([a({reflect:!0})],Dt.prototype,"variant",void 0);Ut([a({reflect:!0})],Dt.prototype,"size",void 0);Ut([a({attribute:"show-clear"})],Dt.prototype,"showClear",void 0);Ut([a({attribute:"clear-label"})],Dt.prototype,"clearLabel",void 0);Ut([a({type:Boolean,reflect:!0})],Dt.prototype,"disabled",void 0);Ut([a({reflect:!0})],Dt.prototype,"name",void 0);Ut([x()],Dt.prototype,"focused",void 0);Ut([x()],Dt.prototype,"formDisabled",void 0);Ut([I("input")],Dt.prototype,"input",void 0);Dt=Ut([b("lustrous-search-bar")],Dt);var ot=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},ud=0,it=class extends S{constructor(){super(...arguments),this.label="",this.caption="",this.placeholder="Select\u2026",this.value="",this.required=!1,this.disabled=!1,this.error=null,this.supportingText="",this.validationState="default",this.size="m",this.open=!1,this.options=[],this.slottedOptions=[],this.hasCaptionSlot=!1,this.formDisabled=!1,this.activeIndex=-1,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0,this.shortcutScope=new Tt(this,{active:!1}),this.uid=`lustrous-sel-${++ud}`,this.listboxId=`${this.uid}-listbox`,this.dismissedAt=Number.NEGATIVE_INFINITY,this.focusWasInside=!1,this.shouldRestoreFocus=!1,this.typeaheadBuffer="",this.onComboboxClick=()=>{this.isDisabled||!this.open&&performance.now()-this.dismissedAt<300||(this.open?this.closeDropdown(!0):this.openWithHighlight("selected-or-first"))},this.onLabelClick=()=>{this.isDisabled||this.combobox?.focus()},this.onComboboxKeydown=t=>{if(!this.isDisabled){if(this.open){this.onOpenKeydown(t);return}switch(t.key){case"ArrowDown":t.preventDefault(),this.openWithHighlight("selected-or-first");return;case"ArrowUp":t.preventDefault(),this.openWithHighlight("selected-or-last");return;case"Home":t.preventDefault(),this.openWithHighlight("first");return;case"End":t.preventDefault(),this.openWithHighlight("last");return;case"Enter":case" ":t.preventDefault(),this.openWithHighlight("selected-or-first");return;default:t.key.length===1&&!t.ctrlKey&&!t.metaKey&&!t.altKey&&/\S/.test(t.key)&&(t.preventDefault(),this.handleTypeahead(t.key))}}},this.onOpenKeydown=t=>{switch(t.key){case"ArrowDown":t.preventDefault(),t.stopPropagation(),this.moveActive(1);return;case"ArrowUp":t.preventDefault(),t.stopPropagation(),this.moveActive(-1);return;case"Home":t.preventDefault(),t.stopPropagation();{let e=this.getEnabledIndices();e.length>0&&this.focusOptionAtIndex(e[0])}return;case"End":t.preventDefault(),t.stopPropagation();{let e=this.getEnabledIndices();e.length>0&&this.focusOptionAtIndex(e[e.length-1])}return;case"Enter":t.preventDefault(),t.stopPropagation(),this.activeIndex>=0&&this.commitSelection(this.activeIndex);return;case" ":this.typeaheadBuffer.length>0?(t.preventDefault(),t.stopPropagation(),this.handleTypeahead(" ")):(t.preventDefault(),t.stopPropagation(),this.activeIndex>=0&&this.commitSelection(this.activeIndex));return;case"Escape":if(!this.shortcutScope.canHandleEscape(t))return;t.preventDefault(),t.stopPropagation(),this.closeDropdown(!0);return;case"Tab":this.closeDropdown(!1);return;default:t.key.length===1&&!t.ctrlKey&&!t.metaKey&&!t.altKey&&(t.preventDefault(),t.stopPropagation(),this.handleTypeahead(t.key))}},this.onDocumentKeydown=t=>{!this.open||t.key!=="Escape"||t.defaultPrevented||this.shortcutScope.canHandleEscape(t)&&(t.preventDefault(),this.closeDropdown(!0))}}static{this.formAssociated=!0}static{this.shadowRootOptions={...S.shadowRootOptions,delegatesFocus:!0}}static{this.styles=[k,Re,P(ei),f`
      :host {
        display: block;
        min-width: 0;
      }
      [hidden] {
        display: none !important;
      }
      .root {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-xs);
        width: 100%;
      }

      .header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--lustrous-space-s);
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }
      label {
        flex-grow: 1;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        cursor: pointer;
        color: var(--lustrous-color-on-surface);
        ${y("body-small-emphasized")}
      }
      .disabled label,
      .disabled .caption {
        cursor: default;
        color: var(--lustrous-color-state-disabled-label);
      }
      .required {
        margin-inline-start: var(--lustrous-space-xs);
        color: var(--lustrous-color-error);
      }
      .caption {
        text-align: end;
        white-space: nowrap;
      }

      .field {
        all: unset;
        box-sizing: border-box;
        position: relative;
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-s);
        width: 100%;
        min-height: 44px;
        padding: 0 var(--lustrous-space-m);
        border: 1px solid var(--lustrous-color-outline);
        border-radius: var(--lustrous-radius-m);
        background-color: var(--lustrous-color-surface);
        color: var(--lustrous-color-on-surface);
        cursor: pointer;
        user-select: none;
        text-align: start;
        transition:
          border-color 150ms cubic-bezier(0.2, 0, 0, 1),
          background-color 150ms cubic-bezier(0.2, 0, 0, 1);
        ${y("body-medium")}
      }
      .size-s .field {
        min-height: 36px;
        padding-inline: var(--lustrous-space-s);
        ${y("body-small")}
      }
      .root:not(.open):not(.error):not(.disabled) .field:hover {
        border-color: var(--lustrous-color-on-surface);
      }
      .root:not(.error):not(.disabled) .field:focus-visible,
      .open:not(.error):not(.disabled) .field {
        border-color: var(--lustrous-color-primary);
        outline: 2px solid var(--lustrous-color-primary);
        outline-offset: -2px;
      }
      .success:not(.error):not(.disabled) .field:focus-visible,
      .open.success:not(.error):not(.disabled) .field {
        border-color: var(--lustrous-color-positive);
        outline: 2px solid var(--lustrous-color-positive);
        outline-offset: -2px;
      }
      .error:not(.disabled) .field {
        border-color: var(--lustrous-color-error);
      }
      .error:not(.disabled) .field:focus-visible,
      .open.error:not(.disabled) .field {
        border-color: var(--lustrous-color-error);
        outline: 2px solid var(--lustrous-color-error);
        outline-offset: -2px;
      }
      .disabled .field {
        border-color: var(--lustrous-color-state-disabled);
        background-color: var(--lustrous-color-surface-dim);
        color: var(--lustrous-color-state-disabled-label);
        cursor: not-allowed;
      }

      .lead-icon {
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: center;
        color: var(--lustrous-color-on-surface-variant);
      }
      .disabled .lead-icon {
        color: var(--lustrous-color-state-disabled-label);
      }
      .value {
        flex: 1 1 auto;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
      .value.placeholder {
        color: var(--lustrous-color-on-surface-variant);
      }
      .disabled .value.placeholder {
        color: var(--lustrous-color-state-disabled-label);
      }
      .trail {
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        gap: var(--lustrous-space-xs);
        color: var(--lustrous-color-on-surface-variant);
      }
      .trail .success-icon {
        display: inline-flex;
        color: var(--lustrous-color-positive);
      }
      .disabled .trail,
      .disabled .trail .success-icon {
        color: var(--lustrous-color-state-disabled-label);
      }

      .supporting {
        display: flex;
        align-items: center;
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }
      .message {
        flex-grow: 1;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
      .message.is-error {
        color: var(--lustrous-color-error);
      }

      /* Top-layer listbox popover */
      .listbox {
        box-sizing: border-box;
        min-width: var(--_lustrous-select-min-width, 180px);
        max-width: var(--_lustrous-available-width, calc(100vw - 16px));
        max-height: min(var(--_lustrous-available-height, 320px), 320px);
        overflow-y: auto;
        padding: var(--lustrous-space-xs);
        border: 1px solid var(--lustrous-color-outline-variant);
        border-radius: var(--lustrous-radius-l);
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        box-shadow: var(--lustrous-elevation-level2);
        z-index: var(--lustrous-z-dropdown);
        outline: none;
        scrollbar-width: thin;
        scrollbar-color: var(--lustrous-color-outline-variant) transparent;
      }
      .group {
        display: flex;
        flex-direction: column;
      }
      .group + .group {
        margin-top: var(--lustrous-space-xs);
        padding-top: var(--lustrous-space-xs);
        border-top: 1px solid var(--lustrous-color-outline-variant);
      }
      .group-header {
        padding: var(--lustrous-space-xs) var(--lustrous-space-s);
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small-emphasized")}
      }
      .option {
        position: relative;
        isolation: isolate;
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-s);
        width: 100%;
        min-height: 36px;
        padding: var(--lustrous-space-s);
        border-radius: var(--lustrous-radius-s);
        color: var(--lustrous-color-on-surface);
        cursor: pointer;
        user-select: none;
        outline: none;
        ${y("body-medium")}
      }
      .size-s .option {
        min-height: 32px;
        ${y("body-small")}
      }
      .option::after {
        content: "";
        position: absolute;
        inset: 0;
        z-index: -1;
        border-radius: inherit;
        background-color: var(--lustrous-color-state-hover);
        opacity: 0;
        pointer-events: none;
        transition: opacity 120ms ease;
      }
      .option:hover:not([aria-disabled="true"])::after,
      .option.active:not([aria-disabled="true"])::after,
      .option:focus-visible:not([aria-disabled="true"])::after {
        opacity: 1;
      }
      .option:active:not([aria-disabled="true"])::after {
        background-color: var(--lustrous-color-state-pressed);
        opacity: 1;
      }
      .option:focus-visible {
        outline: 2px solid var(--lustrous-color-primary);
        outline-offset: -2px;
      }
      .option[aria-selected="true"] {
        background-color: var(--lustrous-color-accent-container);
        color: var(--lustrous-color-on-accent-container);
      }
      .option[aria-disabled="true"] {
        cursor: default;
        color: var(--lustrous-color-state-disabled-label);
      }
      .opt-icon {
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: center;
        width: 20px;
        height: 20px;
      }
      .opt-text {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-width: 0;
      }
      .opt-label {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
      .opt-desc {
        color: var(--lustrous-color-on-surface-variant);
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        ${y("body-small")}
      }
      .option[aria-disabled="true"] .opt-desc {
        color: var(--lustrous-color-state-disabled-label);
      }
      .opt-check {
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: center;
        width: 20px;
        height: 20px;
        color: var(--lustrous-color-accent);
      }
      .option[aria-selected="true"] .opt-check {
        color: var(--lustrous-color-on-accent-container);
      }

      @media (forced-colors: active) {
        .field {
          border-color: ButtonBorder;
          background-color: Field;
          color: FieldText;
        }
        .root:not(.open):not(.error):not(.disabled) .field:hover,
        .field:focus-visible,
        .open:not(.disabled) .field,
        .error:not(.disabled) .field {
          border-color: Highlight;
        }
        .field:focus-visible,
        .open:not(.disabled) .field {
          outline-color: Highlight;
        }
        .disabled .field,
        .disabled label,
        .disabled .caption {
          border-color: GrayText;
          color: GrayText;
        }
        .listbox {
          border-color: CanvasText;
          background-color: Canvas;
          color: CanvasText;
        }
        .option:focus-visible,
        .option.active {
          outline: 2px solid Highlight;
          outline-offset: -2px;
        }
        .option[aria-selected="true"] {
          outline: 1px solid Highlight;
          outline-offset: -1px;
        }
        .option[aria-disabled="true"],
        .option[aria-disabled="true"] .opt-desc {
          color: GrayText;
        }
      }
    `,P(Ge(".listbox:popover-open")),R(z("border-radius",Object.fromEntries(Object.keys(Kt).map(t=>[t,`border-radius: var(--lustrous-radius-${t});`])),".field"))]}static get observedAttributes(){return[...super.observedAttributes,"aria-label"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),t==="aria-label"&&this.requestUpdate()}get isDisabled(){return this.disabled||this.formDisabled}get errorMessage(){return this.error&&this.error!=="true"&&this.error!=="false"?this.error:""}get isError(){return this.error!==null&&this.error!=="false"||this.validationState==="error"}get effectiveOptions(){return this.options.length>0?this.options:this.slottedOptions}connectedCallback(){super.connectedCallback(),this.hasCaptionSlot=!!this.querySelector(":scope > [slot=caption]"),this.parseLightDomOptions(),document.addEventListener("keydown",this.onDocumentKeydown),this.shortcutScope.setActive(this.open)}disconnectedCallback(){super.disconnectedCallback(),document.removeEventListener("keydown",this.onDocumentKeydown),this.cleanupPosition?.(),this.cleanupPosition=void 0,clearTimeout(this.typeaheadTimer)}willUpdate(t){super.willUpdate(t),t.has("open")&&this.shortcutScope.setActive(this.open)}parseLightDomOptions(){let t=[],e,i=(r,o,n=!1)=>{let l=r.hasAttribute("value")?r.getAttribute("value"):r.textContent?.trim()??"",h=r.getAttribute("label")?.trim()||r.textContent?.trim()||l,p=n||r.hasAttribute("disabled");t.push({value:l,label:h,disabled:p,group:o}),r.hasAttribute("selected")&&e===void 0&&(e=l)};for(let r of this.children){if(r.hasAttribute("slot"))continue;let o=r.localName;if(o==="option")i(r);else if(o==="optgroup"){let n=r.getAttribute("label")??void 0,l=r.hasAttribute("disabled");for(let h of r.children)h.localName==="option"&&i(h,n,l)}}this.slottedOptions=t,this.initialOptionValue===void 0&&(this.initialOptionValue=e),!this.hasAttribute("value")&&!this.value&&e!==void 0&&this.options.length===0&&(this.value=e)}show(){this.isDisabled||(this.open=!0)}hide(){this.open=!1}toggle(){this.isDisabled||(this.open=!this.open)}getEnabledIndices(){let t=[],e=this.effectiveOptions;for(let i=0;i<e.length;i+=1)e[i]?.disabled||t.push(i);return t}resolveInitialActiveIndex(t){let e=this.getEnabledIndices();if(e.length===0)return-1;if(t==="first")return e[0];if(t==="last")return e[e.length-1];let i=this.effectiveOptions.findIndex(r=>r.value===this.value&&!r.disabled);return i>=0?i:t==="selected-or-last"?e[e.length-1]:e[0]}focusOptionAtIndex(t){if(t<0)return;this.activeIndex=t;let e=this.renderRoot.querySelector(`#${this.uid}-opt-${t}`);e&&(e.focus({preventScroll:!0}),e.scrollIntoView?.({block:"nearest"}))}openWithHighlight(t){if(this.isDisabled)return;let e=this.resolveInitialActiveIndex(t);this.activeIndex=e,this.open?this.focusOptionAtIndex(e):this.open=!0}moveActive(t){let e=this.getEnabledIndices();if(e.length===0)return;let i=e.indexOf(this.activeIndex),r;i<0?r=t>0?0:e.length-1:r=(i+t+e.length)%e.length,this.focusOptionAtIndex(e[r])}handleTypeahead(t){let e=this.getEnabledIndices();if(e.length===0)return;clearTimeout(this.typeaheadTimer),this.typeaheadBuffer+=t.toLowerCase(),this.typeaheadTimer=setTimeout(()=>{this.typeaheadBuffer=""},500);let i=this.effectiveOptions,r=this.typeaheadBuffer.length>1&&[...this.typeaheadBuffer].every(m=>m===this.typeaheadBuffer[0]),o=r?this.typeaheadBuffer[0]:this.typeaheadBuffer,n=e.indexOf(this.activeIndex),l=r&&n>=0?(n+1)%e.length:Math.max(0,n),p=[...e.slice(l),...e.slice(0,l)].find(m=>i[m]?.label.toLowerCase().startsWith(o));p!==void 0&&(this.open?this.focusOptionAtIndex(p):(this.activeIndex=p,this.open=!0))}commitSelection(t){let e=this.effectiveOptions[t];if(!e||e.disabled)return;let i=e.value!==this.value;this.value=e.value,this.closeDropdown(!0),i&&(this.syncFormValueAndValidity(),this.dispatchEvent(new Event("input",{bubbles:!0,composed:!0})),this.dispatchEvent(new Event("change",{bubbles:!0})),this.dispatchEvent(new CustomEvent("lustrous-change",{detail:{value:this.value},bubbles:!0,composed:!0})))}closeDropdown(t){this.shouldRestoreFocus=t,this.open=!1}isFocusInListbox(){let t=this.shadowRoot?.activeElement;return!!t&&!!this.listbox&&this.listbox.contains(t)}onBeforeToggle(t){t.newState==="closed"&&this.open&&(this.focusWasInside=this.isFocusInListbox(),this.dismissedAt=performance.now(),this.open=!1)}onToggle(t){let e=t.newState==="open";e!==this.open&&(e||(this.dismissedAt=performance.now()),this.open=e)}syncFormValueAndValidity(){this.internals&&(this.internals.setFormValue(this.value?this.value:null),this.required&&!this.value&&!this.isDisabled?this.internals.setValidity({valueMissing:!0},"Please select an item in the list.",this.combobox??void 0):this.internals.setValidity({}))}updated(t){if(super.updated(t),this.syncFormValueAndValidity(),t.has("open")){if(this.open&&this.isDisabled){this.open=!1;return}if(this.open&&this.listbox&&this.combobox){(this.activeIndex<0||this.effectiveOptions[this.activeIndex]?.disabled)&&(this.activeIndex=this.resolveInitialActiveIndex("selected-or-first"));let e=Math.round(this.combobox.getBoundingClientRect().width);F(this,"--_lustrous-select-min-width",`${e}px`),this.listbox.matches(":popover-open")||this.listbox.showPopover?.(),this.cleanupPosition?.(),this.cleanupPosition=pe(this.combobox,this.listbox,()=>({side:"bottom",align:"start",offset:4}),({anchor:i})=>{F(this,"--_lustrous-select-min-width",`${Math.round(i.width)}px`)}),this.updateComplete.then(()=>{this.open&&this.focusOptionAtIndex(this.activeIndex)})}else if(!this.open){this.cleanupPosition?.(),this.cleanupPosition=void 0;let e=this.shouldRestoreFocus||this.focusWasInside||this.isFocusInListbox();this.shouldRestoreFocus=!1,this.focusWasInside=!1,this.listbox?.matches(":popover-open")&&this.listbox.hidePopover?.(),e&&this.combobox?.focus({preventScroll:!0})}}}formResetCallback(){this.value=this.getAttribute("value")??this.initialOptionValue??""}formStateRestoreCallback(t){typeof t=="string"&&(this.value=t)}formDisabledCallback(t){this.formDisabled=t}get form(){return this.internals?.form??null}get validity(){return this.internals?.validity}get validationMessage(){return this.internals?.validationMessage??""}checkValidity(){return this.internals?.checkValidity()??!0}reportValidity(){return this.internals?.reportValidity()??!0}renderOptionRow(t,e,i){let r=t.value===this.value&&this.value!=="",o=e===this.activeIndex;return d`<div
      part="option"
      id="${this.uid}-opt-${e}"
      class="option ${o?"active":""}"
      role="option"
      tabindex=${o&&!t.disabled?"0":"-1"}
      aria-selected=${r?"true":"false"}
      aria-disabled=${t.disabled?"true":c}
      @pointerenter=${()=>{t.disabled||(this.activeIndex=e)}}
      @click=${n=>{n.stopPropagation(),t.disabled||this.commitSelection(e)}}
    >
      ${t.icon?d`<span class="opt-icon" aria-hidden="true">${E(t.icon,i)}</span>`:c}
      <span class="opt-text">
        <span class="opt-label">${t.label}</span>
        ${t.description?d`<span class="opt-desc">${t.description}</span>`:c}
      </span>
      <span class="opt-check" aria-hidden="true">${r?E("check",i):c}</span>
    </div>`}renderOptionsList(t){let e=this.effectiveOptions;if(e.length===0)return d`<div class="option" role="option" tabindex="-1" aria-selected="false" aria-disabled="true">
        <span class="opt-text"><span class="opt-label">No options</span></span>
      </div>`;let i=[],r,o=0,n=()=>{r&&(i.push(d`<div class="group" role="group" aria-labelledby=${r.id}>
        <div class="group-header" id=${r.id} role="presentation">${r.name}</div>
        ${r.rows}
      </div>`),r=void 0)};return e.forEach((l,h)=>{let p=this.renderOptionRow(l,h,t);l.group?((!r||r.name!==l.group)&&(n(),o+=1,r={name:l.group,id:`${this.uid}-grp-${o}`,rows:[]}),r.rows.push(p)):(n(),i.push(p))}),n(),i}render(){let t=this.size==="s"?"xs":"s",e=this.effectiveOptions,i=this.value!==""?e.find(p=>p.value===this.value):void 0,r=this.errorMessage||this.supportingText,o=!!this.caption||this.hasCaptionSlot,n=`${this.uid}-label`,l=this.label?void 0:this.getAttribute("aria-label")||this.placeholder||"Select",h=["root",`size-${this.size}`,this.open?"open":"",this.isError?"error":"",this.validationState==="success"?"success":"",this.isDisabled?"disabled":""].join(" ");return d`<div class=${h}>
      <span hidden><slot @slotchange=${()=>this.parseLightDomOptions()}></slot></span>
      <div part="header" class="header" ?hidden=${!this.label&&!o}>
        ${this.label?d`<label part="label" id=${n} for="combobox" @click=${this.onLabelClick}
              >${this.label}${this.required?d`<span class="required" aria-hidden="true">*</span>`:c}</label
            >`:d`<span></span>`}
        <span part="caption" class="caption" ?hidden=${!o}
          ><slot
            name="caption"
            @slotchange=${p=>this.hasCaptionSlot=p.target.assignedElements().length>0}
            >${this.caption}</slot
          ></span
        >
      </div>
      <button
        part="field"
        id="combobox"
        class="field"
        type="button"
        role="combobox"
        aria-haspopup="listbox"
        aria-expanded=${this.open?"true":"false"}
        aria-controls=${this.listboxId}
        aria-labelledby=${this.label?n:c}
        aria-label=${l??c}
        aria-required=${this.required?"true":c}
        aria-invalid=${this.isError?"true":c}
        aria-busy=${this.validationState==="validating"?"true":c}
        aria-describedby=${r?`${this.uid}-msg`:c}
        ?disabled=${this.isDisabled}
        @click=${this.onComboboxClick}
        @keydown=${this.onComboboxKeydown}
      >
        ${i?.icon?d`<span class="lead-icon" aria-hidden="true">${E(i.icon,t)}</span>`:c}
        <span part="value" class="value ${i?"":"placeholder"}">
          ${i?i.label:this.placeholder}
        </span>
        <span class="trail" aria-hidden="true">
          ${this.validationState==="validating"?d`<lustrous-spinner size="xs" ?muted=${this.isDisabled}></lustrous-spinner>`:this.validationState==="success"&&!this.isError?d`<span class="success-icon">${E("check",t)}</span>`:c}
          ${Nt(this.open,t,"down")}
        </span>
      </button>
      <div
        part="listbox"
        id=${this.listboxId}
        class="listbox"
        popover="auto"
        role="listbox"
        tabindex="-1"
        data-lustrous-shortcut-scope=""
        aria-labelledby=${this.label?n:c}
        aria-label=${l??c}
        @beforetoggle=${this.onBeforeToggle}
        @toggle=${this.onToggle}
        @keydown=${this.onOpenKeydown}
      >
        ${this.renderOptionsList(t)}
      </div>
      ${r?d`<div part="supporting" class="supporting">
            <span
              id="${this.uid}-msg"
              class="message ${this.errorMessage?"is-error":""}"
              role=${this.errorMessage?"alert":c}
              >${r}</span
            >
          </div>`:c}
    </div>`}};ot([a()],it.prototype,"label",void 0);ot([a()],it.prototype,"caption",void 0);ot([a()],it.prototype,"placeholder",void 0);ot([a()],it.prototype,"value",void 0);ot([a({reflect:!0})],it.prototype,"name",void 0);ot([a({type:Boolean,reflect:!0})],it.prototype,"required",void 0);ot([a({type:Boolean,reflect:!0})],it.prototype,"disabled",void 0);ot([a()],it.prototype,"error",void 0);ot([a({attribute:"supporting-text"})],it.prototype,"supportingText",void 0);ot([a({reflect:!0,attribute:"validation-state"})],it.prototype,"validationState",void 0);ot([a({reflect:!0})],it.prototype,"size",void 0);ot([a({reflect:!0,attribute:"border-radius"})],it.prototype,"borderRadius",void 0);ot([a({type:Boolean,reflect:!0})],it.prototype,"open",void 0);ot([a({attribute:!1})],it.prototype,"options",void 0);ot([x()],it.prototype,"slottedOptions",void 0);ot([x()],it.prototype,"hasCaptionSlot",void 0);ot([x()],it.prototype,"formDisabled",void 0);ot([x()],it.prototype,"activeIndex",void 0);ot([I("#combobox")],it.prototype,"combobox",void 0);ot([I(".listbox")],it.prototype,"listbox",void 0);it=ot([b("lustrous-select")],it);var Sr=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},hd=u`<polyline points="5.5 12.5 10 17 18.5 7.5" />`,pd=u`<line x1="6.5" y1="12" x2="17.5" y2="12" />`,To=class extends $t{constructor(){super(...arguments),this.indeterminate=!1}static{this.styles=[k,f`
      :host {
        display: inline-flex;
        vertical-align: middle;
        -webkit-tap-highlight-color: transparent;
      }
      :host([data-has-label]) {
        display: flex;
      }
      input {
        ${R(Ls)}
        opacity: 0;
      }
      label {
        position: relative;
        isolation: isolate;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        user-select: none;
      }
      .standalone {
        width: 44px;
        height: 44px;
      }
      .standalone .target {
        position: relative;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        width: 36px;
        height: 36px;
        border-radius: var(--lustrous-radius-full);
        transition: background-color 150ms ease-in-out;
      }
      .standalone:has(input:focus-visible):not(:hover):not(:active) .target {
        background-color: var(--lustrous-color-state-focus);
      }
      .standalone:hover .target {
        background-color: var(--lustrous-color-state-hover);
      }
      .standalone:active .target {
        background-color: var(--lustrous-color-state-pressed);
      }
      .standalone:has(input:focus-visible) .target::before {
        content: "";
        position: absolute;
        inset: -4px;
        border: 2.5px solid var(--lustrous-color-on-surface);
        border-radius: inherit;
        pointer-events: none;
      }

      .row {
        justify-content: flex-start;
        gap: var(--lustrous-space-s);
        width: 100%;
        min-height: 44px;
        padding: var(--lustrous-space-s);
        border-radius: var(--lustrous-radius-m);
      }
      .row::after {
        content: "";
        position: absolute;
        inset: 0;
        z-index: -1;
        border-radius: inherit;
        background-color: var(--lustrous-color-state-hover);
        opacity: 0;
        transition: opacity 150ms ease-in-out;
        pointer-events: none;
      }
      .row:has(input:focus-visible):not(:hover):not(:active)::after {
        background-color: var(--lustrous-color-state-focus);
        opacity: 1;
      }
      .row:hover::after {
        opacity: 1;
      }
      .row:active::after {
        background-color: var(--lustrous-color-state-pressed);
        opacity: 1;
      }
      .row:has(input:focus-visible) {
        outline: 2.5px solid currentColor;
        outline-offset: 2px;
      }
      .row .target {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        width: 22px;
        height: 22px;
      }
      .text {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-width: 0;
        ${y("body-medium")}
      }
      .supporting {
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }

      .box {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        width: 20px;
        height: 20px;
        border: 1.5px solid var(--lustrous-color-outline);
        border-radius: var(--lustrous-radius-s);
        background-color: transparent;
        color: var(--lustrous-color-on-accent);
        transition:
          background-color 150ms ease,
          border-color 150ms ease;
      }
      label:hover .box,
      label:active .box,
      label:has(input:focus-visible) .box {
        border-color: var(--lustrous-color-on-surface);
      }
      .box.on {
        border-color: var(--lustrous-color-accent);
        background-color: var(--lustrous-color-accent);
      }
      .box svg {
        width: 16px;
        height: 16px;
        fill: none;
        stroke: currentColor;
        stroke-width: 2.5;
        stroke-linecap: round;
        stroke-linejoin: round;
      }

      :host([data-disabled]) label {
        cursor: default;
        pointer-events: none;
        opacity: 0.38;
      }

      @media (forced-colors: active) {
        .box {
          border-color: ButtonText;
        }
        label:hover .box,
        label:active .box,
        label:has(input:focus-visible) .box,
        .box.on {
          border-color: Highlight;
        }
        .box.on {
          forced-color-adjust: none;
          background-color: Highlight;
          color: HighlightText;
        }
        :host([data-disabled]) .box,
        :host([data-disabled]) .box.on {
          border-color: GrayText;
        }
        :host([data-disabled]) .box.on {
          background-color: GrayText;
        }
        .standalone:has(input:focus-visible) .target::before {
          border-color: Highlight;
        }
        .row:has(input:focus-visible) {
          outline-color: Highlight;
        }
      }
    `]}get validationAnchor(){return this.input??void 0}toggleFromUser(){this.indeterminate=!1,super.toggleFromUser()}onInputChange(){this.indeterminate=!1,this.checked=this.input.checked,this.afterUserChange()}willUpdate(t){super.willUpdate(t),this.toggleAttribute("data-has-label",this.hasLabel),this.toggleAttribute("data-disabled",this.isDisabled)}updated(t){super.updated(t),this.input.checked=this.checked,this.input.indeterminate=this.indeterminate}render(){let t=this.checked||this.indeterminate,e=this.supportingText?`${this.uid}-desc`:c;return d`<label class=${this.hasLabel?"row":"standalone"}>
      <input
        type="checkbox"
        .checked=${this.checked}
        ?disabled=${this.isDisabled}
        ?required=${this.required}
        aria-label=${this.label||c}
        aria-describedby=${e}
        @change=${this.onInputChange}
      />
      <span class="target">
        <span part="box" class="box ${t?"on":""}" aria-hidden="true">
          ${t?d`<svg viewBox="0 0 24 24">${this.indeterminate?pd:hd}</svg>`:c}
        </span>
      </span>
      <span part="label" class="text" ?hidden=${!this.hasLabel}>
        <slot @slotchange=${this.onSlotChange}></slot>
        ${this.supportingText?d`<span class="supporting" id="${this.uid}-desc">${this.supportingText}</span>`:c}
      </span>
    </label>`}};Sr([a({type:Boolean,reflect:!0})],To.prototype,"indeterminate",void 0);Sr([I("input")],To.prototype,"input",void 0);To=Sr([b("lustrous-checkbox")],To);var nt=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},$r,fd=0,md=0,be=class extends S{constructor(){super(...arguments),this.value="",this.checked=!1,this.disabled=!1,this.supportingText="",this.groupDisabled=!1,this.radioTabIndex=0,this.hasLabel=!1,this.uid=`lustrous-rad-${++fd}`,this.onHostClick=t=>{t.composedPath()[0]===this&&!this.isDisabled&&this.activateFromUser()}}static{this.shadowRootOptions={...S.shadowRootOptions,delegatesFocus:!0}}static{this.styles=[k,Q,ft,f`
      :host {
        display: inline-flex;
        vertical-align: middle;
        -webkit-tap-highlight-color: transparent;
      }
      :host([data-has-label]) {
        display: flex;
      }
      .radio-btn {
        all: unset;
        box-sizing: border-box;
        position: relative;
        isolation: isolate;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        user-select: none;
        color: var(--lustrous-color-on-surface);
        text-align: start;
      }
      .standalone {
        width: 44px;
        height: 44px;
        border-radius: var(--lustrous-radius-full);
      }
      .row {
        justify-content: flex-start;
        gap: var(--lustrous-space-s);
        width: 100%;
        min-height: 44px;
        padding: var(--lustrous-space-s);
        border-radius: var(--lustrous-radius-m);
      }
      .target {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        width: 22px;
        height: 22px;
      }
      .ring {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        width: 20px;
        height: 20px;
        border: 1.5px solid var(--lustrous-color-outline);
        border-radius: var(--lustrous-radius-full);
        background-color: transparent;
        transition: border-color 150ms cubic-bezier(0.2, 0, 0, 1);
      }
      .radio-btn:hover:not(.disabled) .ring,
      .radio-btn:focus-visible:not(.disabled) .ring {
        border-color: var(--lustrous-color-on-surface);
      }
      .ring.on,
      .radio-btn:hover:not(.disabled) .ring.on,
      .radio-btn:focus-visible:not(.disabled) .ring.on {
        border-width: 2px;
        border-color: var(--lustrous-color-accent);
      }
      .dot {
        width: 10px;
        height: 10px;
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-accent);
        transform: scale(0);
        transition: transform 150ms cubic-bezier(0.2, 0, 0, 1);
      }
      .ring.on .dot {
        transform: scale(1);
      }

      .text {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-width: 0;
        ${y("body-medium")}
      }
      .supporting {
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }

      .radio-btn.disabled {
        cursor: default;
        pointer-events: none;
        color: var(--lustrous-color-state-disabled-label);
      }
      .radio-btn.disabled .ring {
        border-color: var(--lustrous-color-state-disabled);
      }
      .radio-btn.disabled .dot {
        background-color: var(--lustrous-color-state-disabled-label);
      }
      .radio-btn.disabled .supporting {
        color: var(--lustrous-color-state-disabled-label);
      }

      @media (forced-colors: active) {
        .ring {
          border-color: ButtonText;
        }
        .radio-btn:hover:not(.disabled) .ring,
        .ring.on,
        .radio-btn:hover:not(.disabled) .ring.on,
        .radio-btn:focus-visible:not(.disabled) .ring.on {
          border-color: Highlight;
        }
        .dot {
          background-color: Highlight;
          forced-color-adjust: none;
        }
        .radio-btn.disabled,
        .radio-btn.disabled .supporting {
          color: GrayText;
        }
        .radio-btn.disabled .ring {
          border-color: GrayText;
        }
        .radio-btn.disabled .dot {
          background-color: GrayText;
        }
      }
    `]}static get observedAttributes(){return[...super.observedAttributes,"aria-label"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),t==="aria-label"&&this.requestUpdate()}get isDisabled(){return this.disabled||this.groupDisabled}focus(t){this.button?this.button.focus(t):super.focus(t)}connectedCallback(){super.connectedCallback(),this.hasLabel=[...this.childNodes].some(t=>t.nodeType===1||t.nodeType===3&&t.textContent.trim()!==""),this.addEventListener("click",this.onHostClick)}disconnectedCallback(){super.disconnectedCallback(),this.removeEventListener("click",this.onHostClick)}onSlotChange(t){let e=t.target;this.hasLabel=e.assignedNodes({flatten:!0}).some(i=>i.nodeType===1||i.nodeType===3&&i.textContent.trim()!=="")}activateFromUser(){if(this.isDisabled)return;let t=!!this.closest("lustrous-radio-group");this.dispatchEvent(new CustomEvent("lustrous-radio-select",{detail:{radio:this,value:this.value},bubbles:!0,composed:!0})),!t&&!this.checked&&(this.checked=!0,this.dispatchEvent(new Event("change",{bubbles:!0})),this.dispatchEvent(new CustomEvent("lustrous-change",{detail:{checked:!0,value:this.value},bubbles:!0,composed:!0})))}updated(t){super.updated(t),this.toggleAttribute("data-has-label",this.hasLabel),(t.has("disabled")||t.has("value"))&&this.dispatchEvent(new CustomEvent("lustrous-radio-sync",{bubbles:!0,composed:!0}))}render(){let t=`${this.uid}-label`,e=`${this.uid}-desc`,i=this.getAttribute("aria-label"),r=this.isDisabled;return d`<button
      part="button"
      class="radio-btn focus-ring state-layer ${this.hasLabel?"row":"standalone"} ${r?"disabled":""}"
      type="button"
      role="radio"
      tabindex=${r?-1:this.radioTabIndex}
      aria-checked=${this.checked?"true":"false"}
      aria-disabled=${r?"true":"false"}
      aria-label=${i||c}
      aria-labelledby=${!i&&this.hasLabel?t:c}
      aria-describedby=${this.supportingText?e:c}
      ?disabled=${r}
      @click=${()=>this.activateFromUser()}
    >
      <span class="target">
        <span part="ring" class="ring ${this.checked?"on":""}" aria-hidden="true">
          <span part="dot" class="dot"></span>
        </span>
      </span>
      <span part="label" class="text" ?hidden=${!this.hasLabel}>
        <span id=${t}><slot @slotchange=${this.onSlotChange}></slot></span>
        ${this.supportingText?d`<span class="supporting" id=${e}>${this.supportingText}</span>`:c}
      </span>
    </button>`}};nt([a({reflect:!0})],be.prototype,"value",void 0);nt([a({type:Boolean,reflect:!0})],be.prototype,"checked",void 0);nt([a({type:Boolean,reflect:!0})],be.prototype,"disabled",void 0);nt([a({attribute:"supporting-text"})],be.prototype,"supportingText",void 0);nt([x()],be.prototype,"groupDisabled",void 0);nt([x()],be.prototype,"radioTabIndex",void 0);nt([x()],be.prototype,"hasLabel",void 0);nt([I("button")],be.prototype,"button",void 0);be=nt([b("lustrous-radio")],be);var Qt=class extends S{constructor(){super(...arguments),this.label="",this.value="",this.orientation="vertical",this.required=!1,this.disabled=!1,this.error=null,this.supportingText="",this.formDisabled=!1,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0,this.uid=`lustrous-rg-${++md}`,this.onRadioSelect=t=>{t.detail.radio.closest("lustrous-radio-group")===this&&(t.stopPropagation(),!(t.detail.radio.isDisabled||this.isDisabled)&&this.selectFromUser(t.detail.value,t.detail.radio))},this.onRadioSync=t=>{t.target?.closest("lustrous-radio-group")===this&&(t.stopPropagation(),this.syncRadiosAndValidity())},this.onKeydown=t=>{if(this.isDisabled)return;let e=this.getRadios().filter(p=>!p.disabled);if(e.length===0)return;let i=getComputedStyle(this).direction==="rtl",r=i?"ArrowLeft":"ArrowRight",o=i?"ArrowRight":"ArrowLeft",n=$r.deepActive(),l=e.findIndex(p=>G(p,n));l<0&&(l=e.findIndex(p=>p.checked));let h=-1;if(t.key==="ArrowDown"||t.key===r?h=l<0?0:(l+1)%e.length:t.key==="ArrowUp"||t.key===o?h=l<0?e.length-1:(l-1+e.length)%e.length:t.key==="Home"?h=0:t.key==="End"&&(h=e.length-1),h>=0){t.preventDefault();let p=e[h];this.selectFromUser(p.value,p)}}}static{$r=this}static{this.formAssociated=!0}static{this.styles=[k,f`
      :host {
        display: block;
        min-width: 0;
      }
      .group {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-xs);
        width: 100%;
      }
      .group-label {
        color: var(--lustrous-color-on-surface);
        ${y("body-small-emphasized")}
      }
      .disabled .group-label {
        color: var(--lustrous-color-state-disabled-label);
      }
      .required {
        margin-inline-start: var(--lustrous-space-xs);
        color: var(--lustrous-color-error);
      }
      .items {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-xs);
      }
      .orientation-horizontal .items {
        flex-direction: row;
        flex-wrap: wrap;
        align-items: flex-start;
        gap: var(--lustrous-space-s);
      }
      .supporting {
        display: flex;
        align-items: center;
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }
      .message {
        flex-grow: 1;
        min-width: 0;
      }
      .message.is-error {
        color: var(--lustrous-color-error);
      }
      @media (forced-colors: active) {
        .disabled .group-label {
          color: GrayText;
        }
      }
    `]}static get observedAttributes(){return[...super.observedAttributes,"aria-label"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),t==="aria-label"&&this.requestUpdate()}get isDisabled(){return this.disabled||this.formDisabled}get errorMessage(){return this.error&&this.error!=="true"&&this.error!=="false"?this.error:""}get isError(){return this.error!==null&&this.error!=="false"}getRadios(){return[...this.querySelectorAll("lustrous-radio")].filter(t=>t.closest("lustrous-radio-group")===this)}connectedCallback(){if(super.connectedCallback(),this.defaultValue===void 0){let t=this.getAttribute("value");if(t!==null)this.defaultValue=t;else{let e=this.getRadios().find(i=>i.hasAttribute("checked")||i.checked);this.defaultValue=e?e.value:"",!this.value&&this.defaultValue&&(this.value=this.defaultValue)}}this.syncRadiosAndValidity()}static deepActive(){let t=document.activeElement;for(;t?.shadowRoot?.activeElement;)t=t.shadowRoot.activeElement;return t}syncRadiosAndValidity(){let t=this.getRadios(),e=this.isDisabled;for(let o of t)o.groupDisabled=e,o.checked=this.value!==""&&o.value===this.value;let i=t.filter(o=>!o.disabled&&!e),r=i.find(o=>o.checked)??i[0];for(let o of t)o.radioTabIndex=o===r?0:-1;if(this.internals)if(this.internals.setFormValue(this.value?this.value:null),this.required&&!this.value&&!e){let o=i[0]??t[0]??this.groupEl;this.internals.setValidity({valueMissing:!0},"Please select one of these options.",o)}else this.internals.setValidity({})}selectFromUser(t,e){if(this.isDisabled)return;let i=t!==this.value;this.value=t,this.syncRadiosAndValidity(),e?.focus(),i&&(this.dispatchEvent(new Event("input",{bubbles:!0,composed:!0})),this.dispatchEvent(new Event("change",{bubbles:!0})),this.dispatchEvent(new CustomEvent("lustrous-change",{detail:{value:this.value},bubbles:!0,composed:!0})))}onSlotChange(){if(this.defaultValue===""&&!this.hasAttribute("value")&&!this.value){let t=this.getRadios().find(e=>e.hasAttribute("checked")||e.checked);t&&(this.defaultValue=t.value,this.value=t.value)}this.syncRadiosAndValidity()}updated(){this.syncRadiosAndValidity()}formResetCallback(){this.value=this.defaultValue??"",this.syncRadiosAndValidity()}formStateRestoreCallback(t){typeof t=="string"&&(this.value=t,this.syncRadiosAndValidity())}formDisabledCallback(t){this.formDisabled=t}get form(){return this.internals?.form??null}get validity(){return this.internals?.validity}get validationMessage(){return this.internals?.validationMessage??""}checkValidity(){return this.internals?.checkValidity()??!0}reportValidity(){return this.internals?.reportValidity()??!0}render(){let t=`${this.uid}-label`,e=`${this.uid}-msg`,i=this.errorMessage||this.supportingText,r=this.label?void 0:this.getAttribute("aria-label")||void 0;return d`<div
      part="radiogroup"
      class="group orientation-${this.orientation} ${this.isDisabled?"disabled":""}"
      role="radiogroup"
      aria-disabled=${this.isDisabled?"true":c}
      aria-labelledby=${this.label?t:c}
      aria-label=${r??c}
      aria-required=${this.required?"true":c}
      aria-invalid=${this.isError?"true":c}
      aria-describedby=${i?e:c}
      @keydown=${this.onKeydown}
      @lustrous-radio-select=${this.onRadioSelect}
      @lustrous-radio-sync=${this.onRadioSync}
    >
      ${this.label?d`<div part="label" class="group-label" id=${t}>
            ${this.label}${this.required?d`<span class="required" aria-hidden="true">*</span>`:c}
          </div>`:c}
      <div part="items" class="items">
        <slot @slotchange=${this.onSlotChange}></slot>
      </div>
      ${i?d`<div part="supporting" class="supporting">
            <span
              id=${e}
              class="message ${this.errorMessage?"is-error":""}"
              role=${this.errorMessage?"alert":c}
              >${i}</span
            >
          </div>`:c}
    </div>`}};nt([a()],Qt.prototype,"label",void 0);nt([a({reflect:!0})],Qt.prototype,"name",void 0);nt([a({reflect:!0})],Qt.prototype,"value",void 0);nt([a({reflect:!0})],Qt.prototype,"orientation",void 0);nt([a({type:Boolean,reflect:!0})],Qt.prototype,"required",void 0);nt([a({type:Boolean,reflect:!0})],Qt.prototype,"disabled",void 0);nt([a()],Qt.prototype,"error",void 0);nt([a({attribute:"supporting-text"})],Qt.prototype,"supportingText",void 0);nt([x()],Qt.prototype,"formDisabled",void 0);nt([I("[part=radiogroup]")],Qt.prototype,"groupEl",void 0);Qt=$r=nt([b("lustrous-radio-group")],Qt);var Y=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},K=class extends S{constructor(){super(...arguments),this.heading="",this.label="",this.size="m",this.primaryAction="",this.secondaryAction="",this.primaryDisabled=!1,this.secondaryDisabled=!1,this.primaryAriaDisabled=!1,this.secondaryAriaDisabled=!1,this.dismissible=!1,this.closeLabel="",this.closeDisabled=!1,this.dialogRole="dialog",this.modal=!1,this.mobileDrawer=!1,this.scrimBlur=!1,this.focusHeading=!1,this.open=!1,this.mobile=new se(this,O.mobile),this.arrivedWithShadowRoot=!!this.shadowRoot,this.hasCustomActions=!1,this.hasHeaderBanner=!1,this.hasHeadingSlot=!1,this.slottedHeadingText="",this.onHeaderBannerSlotChange=t=>{let e=t.currentTarget;!this.isConnected||!e?.isConnected||e.getRootNode()!==this.renderRoot||this.syncHeaderBannerSlot(e)},this.onHeadingSlotChange=t=>{let e=t.currentTarget;!this.isConnected||!e?.isConnected||e.getRootNode()!==this.renderRoot||this.syncHeadingSlot(e)},this.onDefaultSlotChange=t=>{let e=t.currentTarget;!this.isConnected||!e?.isConnected||e.getRootNode()!==this.renderRoot||Xt(e.assignedElements({flatten:!0}))}}static{this.styles=[k,f`
      :host {
        display: block;
      }
      :host([modal]) {
        display: contents;
      }
      .card {
        box-sizing: border-box;
        display: flex;
        flex-direction: column;
        width: 420px;
        max-width: calc(100vw - 32px);
        max-height: calc(100dvh - 64px);
        overflow: hidden;
        border: 1px solid var(--lustrous-color-outline-variant);
        border-radius: var(--lustrous-radius-2xl);
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        box-shadow: var(--lustrous-elevation-level2);
        outline: none;
      }
      :host([size="s"]) .card {
        width: 320px;
      }
      :host([size="l"]) .card {
        width: 560px;
      }
      .scroller {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-height: 0;
        overflow-y: auto;
      }
      .scroller,
      .body {
        scrollbar-width: thin;
        scrollbar-color: var(--lustrous-color-surface-container-highest) transparent;
      }
      .header-stack {
        display: flex;
        flex-direction: column;
        align-items: stretch;
        gap: var(--lustrous-space-m);
        flex-shrink: 0;
        width: 100%;
        padding: var(--lustrous-space-2xl) var(--lustrous-space-2xl) var(--lustrous-space-m);
      }
      .header-banner {
        display: block;
        width: 100%;
      }
      .heading {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--lustrous-space-m);
        flex-shrink: 0;
        padding: var(--lustrous-space-2xl) var(--lustrous-space-2xl) var(--lustrous-space-m);
      }
      .header-stack .heading {
        padding: 0;
        width: 100%;
      }
      .heading.close-only {
        justify-content: flex-end;
      }
      .heading-scope {
        display: block;
        flex-grow: 1;
        min-width: 0;
      }
      h2 {
        margin: 0;
        flex-grow: 1;
        min-width: 0;
        outline: none;
        ${y("headline-small")}
      }
      slot[hidden] {
        display: none;
      }
      .drawer-content {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-l);
      }
      .drawer-content .header-stack,
      .drawer-content .heading {
        padding: 0;
      }
      .drawer-content .body {
        overflow: visible;
        padding: 0;
      }
      .drawer-content .actions {
        padding: 0;
      }
      .body {
        min-height: 0;
        overflow-y: auto;
        padding: 0 var(--lustrous-space-2xl);
        ${y("body-medium")}
      }
      .card.no-header .body {
        padding-top: var(--lustrous-space-2xl);
      }
      .no-actions .body {
        padding-bottom: var(--lustrous-space-2xl);
      }
      @media (max-height: 400px) {
        .body {
          flex-shrink: 0;
        }
      }
      .actions {
        display: flex;
        flex-shrink: 0;
        flex-wrap: wrap;
        justify-content: flex-end;
        gap: var(--lustrous-space-s);
        padding: var(--lustrous-space-l) var(--lustrous-space-2xl) var(--lustrous-space-2xl);
      }
      .actions[hidden] {
        display: none;
      }
      @media (forced-colors: active) {
        .card {
          border: 1px solid CanvasText;
        }
        .scroller,
        .body {
          scrollbar-color: auto;
        }
      }
    `]}get finalFocus(){return this.returnFocus}set finalFocus(t){let e=this.returnFocus;this.returnFocus=t,this.requestUpdate("finalFocus",e)}static get observedAttributes(){return[...super.observedAttributes,"aria-label"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),t==="aria-label"&&e!==i&&this.requestUpdate()}get headingElement(){return this.headingEl??null}syncHeaderBannerSlot(t){if(t){let e=t.assignedElements({flatten:!0});this.hasHeaderBanner=e.length>0,Xt(e)}else typeof this.querySelectorAll=="function"?this.hasHeaderBanner=this.querySelectorAll(':scope > [slot="header-banner"]').length>0:this.hasHeaderBanner=!1}syncHeadingSlot(t){if(t){let e=t.assignedElements({flatten:!0});this.hasHeadingSlot=e.length>0,this.slottedHeadingText=e.map(i=>i.textContent?.trim()??"").filter(Boolean).join(" "),Xt(e)}else if(typeof this.querySelectorAll=="function"){let e=[...this.querySelectorAll(':scope > [slot="heading"]')];this.hasHeadingSlot=e.length>0,this.slottedHeadingText=e.map(i=>i.textContent?.trim()??"").filter(Boolean).join(" ")}else this.hasHeadingSlot=!1,this.slottedHeadingText=""}connectedCallback(){super.connectedCallback(),this.hasCustomActions=typeof this.querySelector=="function"&&!!this.querySelector(":scope > [slot=actions]"),this.hasUpdated&&(this.syncHeaderBannerSlot(this.renderRoot.querySelector('slot[name="header-banner"]')),this.syncHeadingSlot(this.renderRoot.querySelector('slot[name="heading"]')))}willUpdate(t){super.willUpdate(t),!!1&&!this.hasUpdated&&!this.arrivedWithShadowRoot&&this.isConnected&&(this.syncHeaderBannerSlot(),this.syncHeadingSlot())}firstUpdated(t){if(super.firstUpdated(t),this.isConnected&&!this.arrivedWithShadowRoot){this.syncHeaderBannerSlot(this.renderRoot.querySelector('slot[name="header-banner"]')),this.syncHeadingSlot(this.renderRoot.querySelector('slot[name="heading"]'));let e=this.renderRoot.querySelector("slot:not([name])");e&&Xt(e.assignedElements({flatten:!0}))}}show(){this.open=!0}hide(){this.open=!1}onAction(t){let e=t==="primary"?this.primaryAriaDisabled:this.secondaryAriaDisabled,i=new CustomEvent("lustrous-action",{detail:{action:t},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(i)&&this.modal&&!e&&(this.open=!1)}onCloseClick(t){this.onClose?.(t);let e=new CustomEvent("lustrous-close-request",{detail:{reason:"dismiss"},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(e)&&this.modal&&(this.open=!1)}onModalToggle(t){t.target===t.currentTarget&&(t.stopPropagation(),this.open!==t.detail.open&&(this.open=t.detail.open))}onModalOpenChangeComplete(t){t.target===t.currentTarget&&(t.stopPropagation(),this.dispatchEvent(new CustomEvent("lustrous-open-change-complete",{detail:{open:t.detail.open},bubbles:!0,composed:!0})))}updated(t){super.updated(t),this.modal&&t.has("open")&&t.get("open")!==void 0&&this.dispatchEvent(new CustomEvent("lustrous-toggle",{detail:{open:this.open},bubbles:!0,composed:!0}))}renderHeadingRow(t,e,i){return d`<div class="heading ${e&&!t?"close-only":""}">
      ${t?d`<lustrous-prose-direction-scope class="heading-scope"
            ><h2
              part="heading"
              id="heading"
              tabindex=${i?"-1":c}
              ?autofocus=${this.focusHeading&&!this.initialFocus}
            >${this.heading}<slot name="heading" @slotchange=${this.onHeadingSlotChange}></slot></h2></lustrous-prose-direction-scope>`:d`<slot name="heading" hidden @slotchange=${this.onHeadingSlotChange}></slot>`}
      ${e?d`<lustrous-icon-button
            part="close-button"
            icon="close"
            size="s"
            variant="on-surface"
            ?disabled=${this.closeDisabled}
            aria-label=${this.closeLabel||Wt().close}
            @click=${this.onCloseClick}
          ></lustrous-icon-button>`:c}
    </div>`}renderDialogInner(){let e=!!(this.primaryAction||this.secondaryAction)||this.hasCustomActions,i=this.hasHeaderBanner,r=!!(this.heading||this.hasHeadingSlot),o=this.dismissible||!!this.onClose,n=r||o,l=this.focusHeading||!!(this.initialFocus&&this.headingEl&&this.initialFocus===this.headingEl);return d`${i?d`<div class="header-stack">
            <div part="header-banner" class="header-banner">
              <slot name="header-banner" @slotchange=${this.onHeaderBannerSlotChange}></slot>
            </div>
            ${n?this.renderHeadingRow(r,o,l):d`<slot name="heading" hidden @slotchange=${this.onHeadingSlotChange}></slot>`}
          </div>`:d`<slot name="header-banner" hidden @slotchange=${this.onHeaderBannerSlotChange}></slot>${n?this.renderHeadingRow(r,o,l):d`<slot name="heading" hidden @slotchange=${this.onHeadingSlotChange}></slot>`}`}
      <div part="body" class="body"><slot @slotchange=${this.onDefaultSlotChange}></slot></div>
      <div part="actions" class="actions" ?hidden=${!e}>
        <slot
          name="actions"
          @slotchange=${h=>{this.hasCustomActions=(h.currentTarget?.assignedElements().length??0)>0}}
        >
          ${this.secondaryAction?d`<lustrous-button
                variant="on-surface"
                ?disabled=${this.secondaryDisabled}
                aria-disabled=${this.secondaryAriaDisabled?"true":c}
                @click=${()=>this.onAction("secondary")}
                >${this.secondaryAction}</lustrous-button
              >`:c}
          ${this.primaryAction?d`<lustrous-button
                variant="accent"
                ?disabled=${this.primaryDisabled}
                aria-disabled=${this.primaryAriaDisabled?"true":c}
                @click=${()=>this.onAction("primary")}
                >${this.primaryAction}</lustrous-button
              >`:c}
        </slot>
      </div>`}renderCard(){let t=!!(this.primaryAction||this.secondaryAction||this.hasCustomActions),e=!!(this.heading||this.hasHeadingSlot),i=this.hasHeaderBanner||e||this.dismissible||!!this.onClose,r=this.label||this.getAttribute("aria-label")||"";return d`<div
      part="card"
      class="card ${t?"":"no-actions"} ${i?"":"no-header"}"
      data-lustrous-prose-direction-reset=""
      role=${this.modal?c:this.dialogRole}
      aria-labelledby=${this.modal||!e?c:"heading"}
      aria-label=${this.modal||e||!r?c:r}
    >
      <div part="scroller" class="scroller">${this.renderDialogInner()}</div>
    </div>`}render(){if(!this.modal)return this.renderCard();let t=this.initialFocus??(this.focusHeading?()=>this.headingElement:void 0),e=this.heading||this.slottedHeadingText||this.label||this.getAttribute("aria-label")||"";return this.mobileDrawer&&this.mobile.matches?d`<lustrous-bottom-sheet
        .open=${this.open}
        default-snap-point="1"
        ?scrim-blur=${this.scrimBlur}
        .dialogRole=${this.dialogRole}
        .returnFocus=${this.returnFocus}
        .initialFocus=${t}
        label=${e}
        @lustrous-toggle=${this.onModalToggle}
        @lustrous-open-change-complete=${this.onModalOpenChangeComplete}
      >
        <slot name="trigger" slot="trigger"></slot>
        <div part="drawer" class="drawer-content" data-lustrous-prose-direction-reset="">
          ${this.renderDialogInner()}
        </div>
      </lustrous-bottom-sheet>`:d`<lustrous-modal
      .open=${this.open}
      ?scrim-blur=${this.scrimBlur}
      .dialogRole=${this.dialogRole}
      .returnFocus=${this.returnFocus}
      .initialFocus=${t}
      label=${e}
      @lustrous-toggle=${this.onModalToggle}
      @lustrous-open-change-complete=${this.onModalOpenChangeComplete}
    >
      <slot name="trigger" slot="trigger"></slot>
      ${this.renderCard()}
    </lustrous-modal>`}};Y([a()],K.prototype,"heading",void 0);Y([a()],K.prototype,"label",void 0);Y([a({reflect:!0})],K.prototype,"size",void 0);Y([a({attribute:"primary-action"})],K.prototype,"primaryAction",void 0);Y([a({attribute:"secondary-action"})],K.prototype,"secondaryAction",void 0);Y([a({type:Boolean,attribute:"primary-disabled"})],K.prototype,"primaryDisabled",void 0);Y([a({type:Boolean,attribute:"secondary-disabled"})],K.prototype,"secondaryDisabled",void 0);Y([a({type:Boolean,attribute:"primary-aria-disabled"})],K.prototype,"primaryAriaDisabled",void 0);Y([a({type:Boolean,attribute:"secondary-aria-disabled"})],K.prototype,"secondaryAriaDisabled",void 0);Y([a({type:Boolean,reflect:!0})],K.prototype,"dismissible",void 0);Y([a({attribute:"close-label"})],K.prototype,"closeLabel",void 0);Y([a({type:Boolean,attribute:"close-disabled"})],K.prototype,"closeDisabled",void 0);Y([a({attribute:!1})],K.prototype,"onClose",void 0);Y([a({reflect:!0,attribute:"dialog-role"})],K.prototype,"dialogRole",void 0);Y([a({type:Boolean,reflect:!0})],K.prototype,"modal",void 0);Y([a({type:Boolean,reflect:!0,attribute:"mobile-drawer"})],K.prototype,"mobileDrawer",void 0);Y([a({type:Boolean,reflect:!0,attribute:"scrim-blur"})],K.prototype,"scrimBlur",void 0);Y([a({type:Boolean,reflect:!0,attribute:"focus-heading"})],K.prototype,"focusHeading",void 0);Y([a({attribute:!1})],K.prototype,"returnFocus",void 0);Y([a({attribute:!1})],K.prototype,"finalFocus",null);Y([a({attribute:!1})],K.prototype,"initialFocus",void 0);Y([a({type:Boolean,reflect:!0})],K.prototype,"open",void 0);Y([I("h2")],K.prototype,"headingEl",void 0);Y([x()],K.prototype,"hasCustomActions",void 0);Y([x()],K.prototype,"hasHeaderBanner",void 0);Y([x()],K.prototype,"hasHeadingSlot",void 0);Y([x()],K.prototype,"slottedHeadingText",void 0);K=Y([b("lustrous-dialog")],K);var Ma=(s,t,e)=>{let i=new Map;for(let r=t;r<=e;r++)i.set(s[r],r);return i},Lo=ko(class extends ai{constructor(s){if(super(s),s.type!==Ie.CHILD)throw Error("repeat() can only be used in text expressions")}dt(s,t,e){let i;e===void 0?e=t:t!==void 0&&(i=t);let r=[],o=[],n=0;for(let l of s)r[n]=i?i(l,n):n,o[n]=e(l,n),n++;return{values:o,keys:r}}render(s,t,e){return this.dt(s,t,e).values}update(s,[t,e,i]){let r=Aa(s),{values:o,keys:n}=this.dt(t,e,i);if(!Array.isArray(r))return this.ut=n,o;let l=this.ut??=[],h=[],p,m,g=0,v=r.length-1,$=0,C=o.length-1;for(;g<=v&&$<=C;)if(r[g]===null)g++;else if(r[v]===null)v--;else if(l[g]===n[$])h[$]=ls(r[g],o[$]),g++,$++;else if(l[v]===n[C])h[C]=ls(r[v],o[C]),v--,C--;else if(l[g]===n[C])h[C]=ls(r[g],o[C]),li(s,h[C+1],r[g]),g++,C--;else if(l[v]===n[$])h[$]=ls(r[v],o[$]),li(s,r[g],r[v]),v--,$++;else if(p===void 0&&(p=Ma(n,$,C),m=Ma(l,g,v)),p.has(l[g]))if(p.has(l[v])){let T=m.get(n[$]),D=T!==void 0?r[T]:null;if(D===null){let _=li(s,r[g]);ls(_,o[$]),h[$]=_}else h[$]=ls(D,o[$]),li(s,r[g],D),r[T]=null;$++}else Ao(r[v]),v--;else Ao(r[g]),g++;for(;$<=C;){let T=li(s,h[C+1]);ls(T,o[$]),h[$++]=T}for(;g<=v;){let T=r[g++];T!==null&&Ao(T)}return this.ut=n,Co(s,h),Et}});var Pe=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},bd={positive:"checkCircle",warning:"warning",error:"error"},gd=0,ge=class extends S{constructor(){super(...arguments),this.position="bottom-start",this.max=3,this.label="",this.closeLabel="",this.snacks=[],this.politeText="",this.assertiveText=""}static{this.styles=[k,Yt,f`
      :host {
        display: contents;
      }
      .viewport {
        position: fixed;
        inset: auto;
        margin: 0;
        border: 0;
        background: none;
        overflow: visible;
        display: flex;
        flex-direction: column-reverse;
        gap: var(--lustrous-space-s);
        width: auto;
        max-width: 100%;
        padding: var(--lustrous-space-l);
        bottom: var(--lustrous-snackbar-bottom-offset);
        inset-inline-start: 0;
        pointer-events: none;
        z-index: var(--lustrous-z-snackbar);
      }
      .viewport:not(:popover-open) {
        display: none;
      }
      :host([position^="top"]) .viewport {
        top: var(--lustrous-snackbar-top-offset);
        bottom: auto;
        flex-direction: column;
      }
      :host([position$="end"]) .viewport {
        inset-inline-start: auto;
        inset-inline-end: 0;
        align-items: flex-end;
      }
      .snack {
        box-sizing: border-box;
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--lustrous-space-m);
        width: auto;
        min-width: min(344px, calc(100vw - 32px));
        max-width: min(520px, calc(100vw - 32px));
        min-height: 56px;
        padding-block: var(--lustrous-space-m);
        padding-inline: var(--lustrous-space-2xl) var(--lustrous-space-l);
        border-radius: var(--lustrous-radius-l);
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        box-shadow: var(--lustrous-elevation-level1);
        pointer-events: auto;
        animation: lustrous-snack-in 200ms cubic-bezier(0, 0, 0.2, 1) both;
      }
      .snack.has-icon {
        padding-inline-start: var(--lustrous-space-l);
      }
      .snack.has-thumbnail {
        padding-inline-start: var(--lustrous-space-m);
      }
      .snack[data-variant="positive"] {
        background-color: var(--lustrous-color-positive-container);
        color: var(--lustrous-color-on-positive-container);
      }
      .snack[data-variant="warning"] {
        background-color: var(--lustrous-color-warning-container);
        color: var(--lustrous-color-on-warning-container);
      }
      .snack[data-variant="error"] {
        background-color: var(--lustrous-color-error-container);
        color: var(--lustrous-color-on-error-container);
      }
      .lead {
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-m);
        flex: 1 1 auto;
        min-width: 0;
      }
      .thumbnail {
        display: block;
        width: 40px;
        height: 40px;
        flex-shrink: 0;
        border-radius: var(--lustrous-radius-s);
        object-fit: cover;
      }
      .icon {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
      }
      .message {
        flex: 1 1 auto;
        min-width: 0;
        ${y("body-medium")}
      }
      .actions {
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-s);
        flex-shrink: 0;
      }
      .sr-only.sr-only {
        position: fixed;
      }
      @keyframes lustrous-snack-in {
        from {
          opacity: 0;
          transform: translateY(8px) scale(0.98);
        }
      }
      @media ${R(O.mobile)} {
        .viewport,
        .snack {
          width: 100%;
        }
      }
      @media (prefers-reduced-motion: reduce) {
        .snack {
          animation: none;
        }
      }
      @media (forced-colors: active) {
        .snack {
          border: 1px solid CanvasText;
        }
      }
    `]}show(t,e={}){let i=e.variant??"default",r=e.duration??(i==="error"||i==="warning"?6e3:4e3),o=e.id??`lustrous-snack-${++gd}`,n=e.dismissible??r===0,l={id:o,message:t,variant:i,action:e.action,thumbnail:e.thumbnail,dismissible:n,duration:r,remaining:r,startedAt:0};for(let p of this.snacks)p.id===o&&clearTimeout(p.timer);let h=this.snacks.filter(p=>p.id!==o);for(;h.length>=Math.max(1,this.max);){let p=h.shift();clearTimeout(p.timer)}return this.snacks=[...h,l],this.startTimer(l),this.announce(t,i),this.updateComplete.then(()=>this.raise()),o}announce(t,e){let i=e==="error"?"assertiveText":"politeText";this[i]="",typeof requestAnimationFrame=="function"?requestAnimationFrame(()=>{this[i]=t}):this[i]=t}dismiss(t){for(let e of[...this.snacks])(t===void 0||e.id===t)&&this.removeSnack(e.id,"api")}disconnectedCallback(){super.disconnectedCallback();for(let t of this.snacks)clearTimeout(t.timer)}raise(){let t=this.viewport;if(t?.showPopover){if(!this.snacks.length){t.matches(":popover-open")&&t.hidePopover();return}t.matches(":popover-open")&&t.hidePopover(),t.showPopover()}}startTimer(t){clearTimeout(t.timer),t.duration&&(t.startedAt=performance.now(),t.timer=setTimeout(()=>this.removeSnack(t.id,"timeout"),t.remaining))}pause(t){!t.duration||t.timer===void 0||(clearTimeout(t.timer),t.timer=void 0,t.remaining=Math.max(0,t.remaining-(performance.now()-t.startedAt)))}resume(t,e){!t.duration||t.timer!==void 0||e.matches(":hover")||e.matches(":focus-within")||this.startTimer(t)}removeSnack(t,e){let i=this.snacks.find(r=>r.id===t);i&&(clearTimeout(i.timer),this.snacks=this.snacks.filter(r=>r.id!==t),this.dispatchEvent(new CustomEvent("lustrous-snack-dismiss",{detail:{id:t,reason:e},bubbles:!0,composed:!0})),this.updateComplete.then(()=>this.raise()))}markThumbnailFailed(t,e){this.snacks=this.snacks.map(i=>i.id===t&&i.failedThumbnailSrc!==e?{...i,failedThumbnailSrc:e}:i)}render(){let t=Wt();return d`<div class="sr-only" role="status" aria-live="polite" aria-atomic="true">${this.politeText}</div>
      <div class="sr-only" role="alert" aria-live="assertive" aria-atomic="true">${this.assertiveText}</div>
      <div
        part="viewport"
        class="viewport"
        popover="manual"
        role="region"
        aria-label=${this.label||t.notifications}
        data-lustrous-snackbar-viewport=""
        data-position=${this.position}
      >
        ${Lo(this.snacks,e=>e.id,e=>{let i=bd[e.variant],r=e.thumbnail?.src?.trim()||"",o=r.length>0&&e.failedThumbnailSrc!==r,n=e.variant==="default"?"tonal":"bright";return d`<div
              part="snack"
              class="snack ${i?"has-icon":""} ${o?"has-thumbnail":""}"
              data-id=${e.id}
              data-variant=${e.variant}
              @pointerenter=${()=>this.pause(e)}
              @pointerleave=${l=>this.resume(e,l.currentTarget)}
              @focusin=${()=>this.pause(e)}
              @focusout=${l=>{let h=l.currentTarget;requestAnimationFrame(()=>this.resume(e,h))}}
            >
              <div class="lead">
                ${o?d`<img
                      part="thumbnail"
                      class="thumbnail"
                      src=${r}
                      alt=""
                      aria-hidden="true"
                      width="40"
                      height="40"
                      @error=${()=>this.markThumbnailFailed(e.id,r)}
                    />`:c}
                ${i?d`<span class="icon">${E(i,"s")}</span>`:c}
                <div class="message">${e.message}</div>
              </div>
              ${e.action||e.dismissible?d`<div class="actions">
                    ${e.action?d`<lustrous-button
                          size="s"
                          variant=${n}
                          ?disabled=${e.action.disabled}
                          @click=${()=>{e.action?.onClick?.(),this.removeSnack(e.id,"action")}}
                          >${e.action.label}</lustrous-button
                        >`:c}
                    ${e.dismissible?d`<lustrous-icon-button
                          size="s"
                          variant=${n}
                          icon="close"
                          aria-label=${this.closeLabel||t.close}
                          @click=${()=>this.removeSnack(e.id,"close")}
                        ></lustrous-icon-button>`:c}
                  </div>`:c}
            </div>`})}
      </div>`}};Pe([a({reflect:!0})],ge.prototype,"position",void 0);Pe([a({type:Number})],ge.prototype,"max",void 0);Pe([a()],ge.prototype,"label",void 0);Pe([a({attribute:"close-label"})],ge.prototype,"closeLabel",void 0);Pe([x()],ge.prototype,"snacks",void 0);Pe([x()],ge.prototype,"politeText",void 0);Pe([x()],ge.prototype,"assertiveText",void 0);Pe([I(".viewport")],ge.prototype,"viewport",void 0);ge=Pe([b("lustrous-snackbar")],ge);function vd(){let s=document.querySelector("lustrous-snackbar");return s||(s=document.createElement("lustrous-snackbar"),document.body.append(s)),s}function xv(s,t){return vd().show(s,t)}function wv(s){document.querySelector("lustrous-snackbar")?.dismiss(s)}var hi=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},yd=100,Is=class extends S{constructor(){super(...arguments),this.message="",this.announcementKey="",this.regionRole="",this.announced=null}static{this.styles=[k,Yt,f`
      :host {
        ${R(Ls)}
      }
    `]}get normalizedMessage(){return typeof this.message=="string"?this.message.trim():""}get normalizedKey(){return this.announcementKey===void 0||this.announcementKey===null?"":String(this.announcementKey)}get normalizedClearAfterMs(){return typeof this.clearAfterMs=="number"&&Number.isFinite(this.clearAfterMs)&&this.clearAfterMs>0?this.clearAfterMs:void 0}clearTimers(){this.announceTimer!==void 0&&(window.clearTimeout(this.announceTimer),this.announceTimer=void 0),this.clearTimer!==void 0&&(window.clearTimeout(this.clearTimer),this.clearTimer=void 0)}connectedCallback(){super.connectedCallback(),!!1&&this.hasUpdated&&this.lastScheduled===void 0&&this.normalizedMessage&&this.requestUpdate()}disconnectedCallback(){this.clearTimers(),this.announced=null,this.lastScheduled=void 0,super.disconnectedCallback()}willUpdate(t){super.willUpdate(t);let e=this.normalizedMessage,i=this.normalizedKey;this.announced!==null&&(this.announced.message!==e||this.announced.key!==i)&&(this.announced=null)}updated(t){if(super.updated(t),!this.isConnected)return;let e=this.normalizedMessage,i=this.normalizedKey,r=this.normalizedClearAfterMs,o=this.lastScheduled;o!==void 0&&o.message===e&&o.key===i&&o.clearAfterMs===r||(this.clearTimers(),this.lastScheduled={message:e,key:i,clearAfterMs:r},e&&(this.announceTimer=window.setTimeout(()=>{this.announceTimer=void 0,this.isConnected&&(this.announced={message:e,key:i},r!==void 0&&(this.clearTimer=window.setTimeout(()=>{this.clearTimer=void 0,this.isConnected&&(this.announced=null,this.dispatchEvent(new CustomEvent("lustrous-clear",{bubbles:!0,composed:!0})))},r)))},yd)))}render(){let t=this.normalizedMessage,e=this.normalizedKey,i=t&&this.announced!==null&&this.announced.message===t&&this.announced.key===e?this.announced.message:"";return d`<span
      part="region"
      class="sr-only"
      aria-live="polite"
      aria-atomic="true"
      role=${this.regionRole==="status"?"status":c}
      >${i}</span
    >`}};hi([a()],Is.prototype,"message",void 0);hi([a({attribute:"announcement-key"})],Is.prototype,"announcementKey",void 0);hi([a({type:Number,attribute:"clear-after-ms"})],Is.prototype,"clearAfterMs",void 0);hi([a({reflect:!0,attribute:"region-role"})],Is.prototype,"regionRole",void 0);hi([x()],Is.prototype,"announced",void 0);Is=hi([b("lustrous-live-region")],Is);var J=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},pi,Z=class extends S{constructor(){super(...arguments),this.heading="",this.headingLevel=3,this.description="",this.imageUrl="",this.imageAlt="",this.badge="",this.mediaPlacement="separate",this.variant="overlay",this.layout="auto",this.rowAlignment="center",this.primaryAction="",this.secondaryAction="",this.secondaryActionVariant="on-surface",this.primaryActionDescription="",this.secondaryActionDescription="",this.clickable=!1,this.dismissible=!1,this.closeLabel="",this.hasSlotted=!1,this.hasLeadingMediaSlot=!1,this.arrivedWithShadowRoot=!!this.shadowRoot}static{pi=this}static{this.styles=[k,Q,ft,f`
      :host {
        display: block;
      }
      [hidden] {
        display: none !important;
      }
      .banner {
        box-sizing: border-box;
        position: relative;
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-l);
        width: 100%;
        padding: var(--lustrous-space-xl);
        border-radius: var(--lustrous-radius-xl);
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        box-shadow: var(--lustrous-elevation-level1);
        --lustrous-text-muted: var(--lustrous-color-on-surface-variant);
        --lustrous-surface-control: var(--lustrous-color-surface-container-high);
      }
      :host([variant="inline"]) .banner {
        background-color: var(--lustrous-color-surface-dim);
        --lustrous-surface-control: var(--lustrous-color-surface-bright);
        box-shadow: none;
      }
      :host([variant="info"]) .banner {
        background-color: var(--lustrous-color-primary-container);
        color: var(--lustrous-color-on-primary-container);
        --lustrous-text-muted: var(--lustrous-color-on-primary-container);
        --lustrous-surface-control: var(--lustrous-color-surface-bright);
        box-shadow: none;
      }
      :host([variant="positive"]) .banner {
        background-color: var(--lustrous-color-positive-container);
        color: var(--lustrous-color-on-positive-container);
        --lustrous-text-muted: var(--lustrous-color-on-positive-container);
        --lustrous-surface-control: var(--lustrous-color-surface-bright);
        box-shadow: none;
      }
      :host([variant="warning"]) .banner {
        background-color: var(--lustrous-color-warning-container);
        color: var(--lustrous-color-on-warning-container);
        --lustrous-text-muted: var(--lustrous-color-on-warning-container);
        --lustrous-surface-control: var(--lustrous-color-surface-bright);
        box-shadow: none;
      }
      :host([variant="error"]) .banner {
        background-color: var(--lustrous-color-error-container);
        color: var(--lustrous-color-on-error-container);
        --lustrous-text-muted: var(--lustrous-color-on-error-container);
        --lustrous-surface-control: var(--lustrous-color-surface-bright);
        box-shadow: none;
      }
      .banner.row {
        flex-direction: row;
        align-items: center;
        justify-content: space-between;
      }
      .banner.row.edges {
        align-items: stretch;
        gap: var(--lustrous-space-s);
      }
      .top {
        display: flex;
        align-items: flex-start;
        gap: var(--lustrous-space-l);
        min-width: 0;
      }
      .banner.row .top {
        align-items: center;
        flex: 1 1 auto;
        min-width: 0;
      }
      .banner.row.edges .top {
        align-items: flex-start;
      }
      .media {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
      }
      .media img {
        display: block;
        border-radius: var(--lustrous-radius-m);
        object-fit: cover;
      }
      :host([image-border-radius="none"]) .media img {
        object-fit: contain;
      }
      .text {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-xs);
        flex: 1 1 auto;
        min-width: 0;
      }
      .column.dismissible .text {
        padding-inline-end: 40px;
      }
      .title-row {
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-s);
      }
      .title-badge {
        margin-inline-start: auto;
        flex-shrink: 0;
      }
      .heading {
        margin: 0;
        ${y("body-medium-emphasized")}
      }
      .description {
        margin: 0;
        ${y("body-medium")}
      }
      .has-heading .description {
        color: var(--lustrous-text-muted);
      }
      .actions {
        display: flex;
        align-items: center;
        justify-content: flex-end;
        gap: var(--lustrous-space-s);
        flex-shrink: 0;
        flex-wrap: wrap;
        max-width: 100%;
        align-self: flex-end;
      }
      .banner.single-row .actions {
        align-self: center;
        justify-content: flex-start;
        max-width: none;
        flex-wrap: nowrap;
      }
      .banner.responsive-row .actions {
        align-self: center;
        justify-content: flex-end;
        max-width: none;
        flex-wrap: nowrap;
      }
      .banner.single-row.edges .actions,
      .banner.responsive-row.edges .actions {
        align-self: flex-end;
      }
      .close {
        flex-shrink: 0;
      }
      .column > .close {
        position: absolute;
        top: var(--lustrous-space-m);
        inset-inline-end: var(--lustrous-space-m);
        z-index: 1;
      }
      .row > .close {
        position: static;
        align-self: center;
      }
      .row.edges > .close {
        align-self: flex-start;
      }
      .banner.clickable {
        padding: 0;
        gap: 0;
      }
      .surface-btn {
        all: unset;
        box-sizing: border-box;
        position: relative;
        isolation: isolate;
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-l);
        width: 100%;
        padding: var(--lustrous-space-xl);
        border-radius: inherit;
        color: inherit;
        text-align: start;
        cursor: pointer;
      }
      .banner.clickable.row .surface-btn {
        flex-direction: row;
        align-items: center;
      }
      .banner.clickable.row.edges .surface-btn {
        align-items: stretch;
        gap: var(--lustrous-space-s);
      }
      .banner.clickable.row.dismissible .surface-btn {
        padding-inline-end: 52px;
      }
      .banner.clickable.row > .close {
        position: absolute;
        top: 50%;
        inset-inline-end: var(--lustrous-space-m);
        transform: translateY(-50%);
        z-index: 1;
      }
      .banner.clickable.row.edges > .close {
        top: var(--lustrous-space-m);
        transform: none;
      }
      @media ${R(O.mobile)} {
        .banner.responsive-row,
        .banner.responsive-row.edges {
          flex-direction: column;
          justify-content: flex-start;
          align-items: stretch;
          gap: var(--lustrous-space-l);
        }
        .banner.clickable.responsive-row,
        .banner.clickable.responsive-row.edges {
          gap: 0;
        }
        .banner.clickable.responsive-row .surface-btn,
        .banner.clickable.responsive-row.edges .surface-btn {
          flex-direction: column;
          align-items: stretch;
          gap: var(--lustrous-space-l);
        }
        .banner.clickable.responsive-row.dismissible .surface-btn {
          padding-inline-end: var(--lustrous-space-xl);
        }
        .banner.responsive-row .top {
          align-items: flex-start;
          flex-grow: 0;
        }
        .banner.responsive-row.dismissible .text {
          padding-inline-end: 40px;
        }
        .banner.responsive-row .actions,
        .banner.responsive-row.edges .actions {
          flex-wrap: wrap;
          max-width: 100%;
          align-self: flex-end;
        }
        .banner.responsive-row > .close,
        .banner.responsive-row.edges > .close,
        .banner.clickable.responsive-row > .close,
        .banner.clickable.responsive-row.edges > .close {
          position: absolute;
          top: var(--lustrous-space-m);
          inset-inline-end: var(--lustrous-space-m);
          transform: none;
          z-index: 1;
        }
      }
      @media (forced-colors: active) {
        .banner {
          border: 1px solid CanvasText;
        }
        .surface-btn:focus-visible {
          outline-color: Highlight;
        }
      }
    `,P(z("image-border-radius",Object.fromEntries(Object.keys(Kt).map(t=>[t,`border-radius: var(--lustrous-radius-${t});`])),".media img"))]}static hasMeaningfulNodes(t,e){for(let i of t)if(i.nodeType===1){let r=i.getAttribute?.("slot")??"";if(e==="default-raw"){if(!r)return!0}else if(e==="leading-raw"){if(r==="leading-media")return!0}else return!0}else if(i.nodeType===3&&(i.textContent?.trim()??"")!==""&&e!=="leading-raw")return!0;return!1}syncDefaultSlot(t){if(!1)return;let e=t??(this.shadowRoot?this.renderRoot.querySelector("slot:not([name])"):null);if(e&&typeof e.assignedNodes=="function"){this.hasSlotted=pi.hasMeaningfulNodes(e.assignedNodes({flatten:!0}),"assigned");return}this.childNodes&&typeof this.childNodes[Symbol.iterator]=="function"&&(this.hasSlotted=pi.hasMeaningfulNodes(this.childNodes,"default-raw"))}syncLeadingMediaSlot(t){if(!1)return;let e=t??(this.shadowRoot?this.renderRoot.querySelector('slot[name="leading-media"]'):null);if(e&&typeof e.assignedNodes=="function"){this.hasLeadingMediaSlot=pi.hasMeaningfulNodes(e.assignedNodes({flatten:!0}),"assigned");return}this.childNodes&&typeof this.childNodes[Symbol.iterator]=="function"&&(this.hasLeadingMediaSlot=pi.hasMeaningfulNodes(this.childNodes,"leading-raw"))}syncSlots(){this.syncDefaultSlot(),this.syncLeadingMediaSlot()}connectedCallback(){super.connectedCallback(),this.hasUpdated&&this.syncSlots()}willUpdate(t){super.willUpdate(t),!!1&&!this.hasUpdated&&!this.arrivedWithShadowRoot&&this.isConnected&&this.syncSlots()}firstUpdated(t){super.firstUpdated(t),this.isConnected&&!this.arrivedWithShadowRoot&&this.syncSlots()}resolveLiveSlot(t,e){let i=t.currentTarget,r=i?.isConnected&&i.getRootNode()===this.renderRoot?i:this.renderRoot.querySelector(e);return r?.isConnected&&r.getRootNode()===this.renderRoot?r:null}onDefaultSlotChange(t){if(!this.isConnected)return;let e=this.resolveLiveSlot(t,"slot:not([name])");e&&this.syncDefaultSlot(e)}onLeadingMediaSlotChange(t){if(!this.isConnected)return;let e=this.resolveLiveSlot(t,'slot[name="leading-media"]');e&&this.syncLeadingMediaSlot(e)}onAction(t){this.dispatchEvent(new CustomEvent("lustrous-action",{detail:{action:t},bubbles:!0,composed:!0,cancelable:!0}))}onSurfaceClick(){this.dispatchEvent(new CustomEvent("lustrous-click",{bubbles:!0,composed:!0}))}onClose(t){t.stopPropagation();let e=new CustomEvent("lustrous-close-request",{detail:{reason:"dismiss"},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(e)&&(this.hidden=!0)}renderMedia(t){if(this.imageUrl){let e=this.imageSize??(t?24:72);return d`<img src=${this.imageUrl} alt=${this.imageAlt} width=${e} height=${e} />`}return this.icon?E(this.icon,t?"m":"l"):c}renderHeading(){switch(this.titleAs){case"h2":return d`<h2 id="heading" class="heading">${this.heading}</h2>`;case"h3":return d`<h3 id="heading" class="heading">${this.heading}</h3>`;case"h4":return d`<h4 id="heading" class="heading">${this.heading}</h4>`;case"p":return d`<p id="heading" class="heading">${this.heading}</p>`;case"div":return d`<div id="heading" class="heading">${this.heading}</div>`;default:return d`<div id="heading" class="heading" role="heading" aria-level=${this.headingLevel}>
          ${this.heading}
        </div>`}}render(){let t=Wt(),e=!this.clickable&&!!(this.primaryAction||this.secondaryAction),i=this.layout==="auto"&&!this.description&&!e&&!this.hasSlotted,r=this.layout==="row"||i,o=r&&this.mobileLayout==="column",n=r&&!o,l=r&&this.rowAlignment==="edges",h=this.hasLeadingMediaSlot||!!(this.icon||this.imageUrl),p=this.mediaPlacement==="separate"||r,m=this.hasLeadingMediaSlot&&p,g=this.hasLeadingMediaSlot&&!p&&!!(this.heading||this.badge),v=d`<slot name="leading-media" @slotchange=${this.onLeadingMediaSlotChange}></slot>`,$=this.variant!=="overlay",C=!!this.heading.trim(),T=!!this.description.trim(),D=!this.hasLeadingMediaSlot&&!!this.imageUrl&&this.imageAlt.trim().length>0&&(r||p||C||!!this.badge),_=this.hasLeadingMediaSlot&&(r||p||C||!!this.badge),q=C||!!this.badge.trim()||T||this.hasSlotted||D||_,vt=["banner",...[r?"row":"column",n?"single-row":"",o?"responsive-row":"",l?"edges":""],this.dismissible?"dismissible":"",this.heading?"has-heading":"",this.clickable?"clickable":""].filter(Boolean).join(" "),ke=d`<div class="top">
      ${h&&p?d`<span class="media">${m?v:this.renderMedia(!1)}</span>`:c}
      ${!m&&!g?d`<slot name="leading-media" hidden @slotchange=${this.onLeadingMediaSlotChange}></slot>`:c}
      <div class="text">
        ${this.heading||this.badge?d`<div class="title-row">
              ${h&&!p?d`<span class="media">${g?v:this.renderMedia(!0)}</span>`:c}
              ${this.heading?this.renderHeading():c}
              ${this.badge?d`<lustrous-badge class="title-badge">${this.badge}</lustrous-badge>`:c}
            </div>`:c}
        ${this.description?d`<p id="description" class="description">${this.description}</p>`:c}
        <slot @slotchange=${this.onDefaultSlotChange}></slot>
      </div>
    </div>`,Us=this.dismissible?d`<lustrous-icon-button
          class="close"
          size="s"
          icon="close"
          variant=${$?"bright":"tonal"}
          aria-label=${this.closeLabel||t.dismiss}
          @click=${this.onClose}
        ></lustrous-icon-button>`:c;if(this.clickable)return d`<section part="banner" class=${vt} aria-label=${this.heading||t.notificationBanner}>
        <button
          type="button"
          part="surface"
          class="surface-btn state-layer focus-ring"
          aria-label=${q?c:t.notificationBanner}
          @click=${this.onSurfaceClick}
        >
          ${ke}
        </button>
        ${Us}
      </section>`;let Vs=this.primaryActionDescription.trim(),je=this.secondaryActionDescription.trim(),Ue=this.primaryActionVariant??($?"bright":"tonal");return d`<section part="banner" class=${vt} aria-label=${this.heading||t.notificationBanner}>
      ${ke}
      ${e?d`<div class="actions">
            ${this.secondaryAction?d`<lustrous-button
                  size="m"
                  variant=${this.secondaryActionVariant}
                  aria-description=${je||c}
                  @click=${()=>this.onAction("secondary")}
                  >${this.secondaryAction}</lustrous-button
                >`:c}
            ${this.primaryAction?d`<lustrous-button
                  size="m"
                  variant=${Ue}
                  aria-description=${Vs||c}
                  @click=${()=>this.onAction("primary")}
                  >${this.primaryAction}</lustrous-button
                >`:c}
          </div>`:c}
      ${Us}
    </section>`}};J([a()],Z.prototype,"heading",void 0);J([a({type:Number,attribute:"heading-level"})],Z.prototype,"headingLevel",void 0);J([a({attribute:"title-as"})],Z.prototype,"titleAs",void 0);J([a()],Z.prototype,"description",void 0);J([a({reflect:!0})],Z.prototype,"icon",void 0);J([a({attribute:"image-url"})],Z.prototype,"imageUrl",void 0);J([a({type:Number,attribute:"image-size"})],Z.prototype,"imageSize",void 0);J([a({attribute:"image-alt"})],Z.prototype,"imageAlt",void 0);J([a({reflect:!0,attribute:"image-border-radius"})],Z.prototype,"imageBorderRadius",void 0);J([a()],Z.prototype,"badge",void 0);J([a({reflect:!0,attribute:"media-placement"})],Z.prototype,"mediaPlacement",void 0);J([a({reflect:!0})],Z.prototype,"variant",void 0);J([a({reflect:!0})],Z.prototype,"layout",void 0);J([a({reflect:!0,attribute:"mobile-layout"})],Z.prototype,"mobileLayout",void 0);J([a({reflect:!0,attribute:"row-alignment"})],Z.prototype,"rowAlignment",void 0);J([a({attribute:"primary-action"})],Z.prototype,"primaryAction",void 0);J([a({attribute:"secondary-action"})],Z.prototype,"secondaryAction",void 0);J([a({attribute:"primary-action-variant"})],Z.prototype,"primaryActionVariant",void 0);J([a({attribute:"secondary-action-variant"})],Z.prototype,"secondaryActionVariant",void 0);J([a({attribute:"primary-action-description"})],Z.prototype,"primaryActionDescription",void 0);J([a({attribute:"secondary-action-description"})],Z.prototype,"secondaryActionDescription",void 0);J([a({type:Boolean,reflect:!0})],Z.prototype,"clickable",void 0);J([a({type:Boolean,reflect:!0})],Z.prototype,"dismissible",void 0);J([a({attribute:"close-label"})],Z.prototype,"closeLabel",void 0);J([x()],Z.prototype,"hasSlotted",void 0);J([x()],Z.prototype,"hasLeadingMediaSlot",void 0);Z=pi=J([b("lustrous-banner")],Z);var kr=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Mo=class extends et{constructor(){super(...arguments),this.variant="flat",this.label="",this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.styles=[...[et.styles].flat(),f`
      :host {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        gap: var(--lustrous-space-s);
        padding: var(--lustrous-space-s) var(--lustrous-space-m);
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-surface);
        color: var(--lustrous-color-on-surface);
      }
      :host([variant="floating"]) {
        background-color: var(--lustrous-color-surface-bright);
        box-shadow: var(--lustrous-elevation-level1);
      }
      @media (forced-colors: active) {
        :host {
          border: 1px solid CanvasText;
        }
      }
    `]}connectedCallback(){super.connectedCallback(),this.internals&&(this.internals.role="toolbar")}willUpdate(t){super.willUpdate(t),t.has("label")&&this.internals&&(this.internals.ariaLabel=this.label||null)}};kr([a({reflect:!0})],Mo.prototype,"variant",void 0);kr([a()],Mo.prototype,"label",void 0);Mo=kr([b("lustrous-action-bar")],Mo);var Ro=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},xd={fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"},wd="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='1484' height='2070' viewBox='0 0 1484 2070'%3E%3Csvg y='0' width='1484' height='1035' viewBox='-125 -125 1484 1035'%3E%3Cfilter id='b' x='-125' y='-125' width='1484' height='1035' filterUnits='userSpaceOnUse' color-interpolation-filters='sRGB'%3E%3CfeGaussianBlur stdDeviation='125'/%3E%3C/filter%3E%3Cpath d='M984 371.5C984 438.603 929.603 493 862.5 493L757.001 493C737.446 518.534 706.646 535 672 535L530 535C482.421 535 442.096 503.945 428.187 461L333 461C287.16 461 250 423.84 250 378C250 332.16 287.16 295 333 295L436 295C461.803 295 484.856 306.774 500.079 325.242C509.574 322.482 519.614 321 530 321L594.963 321C614.133 279.107 656.416 250 705.5 250L862.5 250C929.603 250 984 304.397 984 371.5Z' fill='%23fff' filter='url(%23b)'/%3E%3C/svg%3E%3Csvg y='1035' width='1484' height='1035' viewBox='-125 -125 1484 1035'%3E%3Cfilter id='l' x='98.091' y='-60.0699' width='996.375' height='638.3739' filterUnits='userSpaceOnUse' color-interpolation-filters='sRGB'%3E%3CfeGaussianBlur stdDeviation='50'/%3E%3C/filter%3E%3Cpath d='M937.763 365.306C931.06 403.1 894.988 428.304 857.194 421.601L593.312 374.801C580.83 372.587 569.723 367.169 560.684 359.545C536.389 372.614 507.684 377.898 478.412 372.707L363.21 352.276C294.148 340.027 248.091 274.111 260.339 205.049C272.588 135.987 338.503 89.9301 407.565 102.178L522.768 122.61C581.653 133.053 623.814 182.513 627.368 239.672L881.467 284.737C919.261 291.44 944.466 327.512 937.763 365.306Z' fill='%23fff' filter='url(%23l)'/%3E%3C/svg%3E%3C/svg%3E",Bi=class extends S{constructor(){super(...arguments),this.variant="radial",this.tint="accent",this.animated=!0}static{this.styles=[k,f`
      :host {
        --_lustrous-glow: var(--lustrous-color-surface-accent);
        position: absolute;
        inset: 0;
        pointer-events: none;
        user-select: none;
        width: 100%;
      }
      :host([tint="neutral"]) {
        --_lustrous-glow: var(--lustrous-color-outline-variant);
      }
      :host([tint="tertiary"]) {
        background-image: none !important;
      }
      :host::after {
        content: "";
        position: absolute;
        inset: 0;
        border-radius: inherit;
        pointer-events: none;
        opacity: 0;
        transition: opacity var(--lustrous-duration-long500) var(--lustrous-easing-standard);
      }
      :host([tint="tertiary"])::after {
        opacity: 1;
      }
      :host([variant="radial"]),
      :host(:not([variant])) {
        inset: auto;
        top: calc(50% + 44px);
        left: 50%;
        max-width: 794px;
        height: 300px;
        border-radius: 188px;
        transform: translate(-50%, -50%);
        filter: blur(125px);
        background-image: radial-gradient(
          ellipse 100% 100% at 53% 8%,
          var(--lustrous-color-surface) 0%,
          color-mix(in srgb, var(--lustrous-color-surface) 50%, var(--_lustrous-glow)) 50%,
          var(--_lustrous-glow) 100%
        );
      }
      :host([variant="radial"])::after,
      :host(:not([variant]))::after {
        background-image:
          radial-gradient(
            ellipse 100% 100% at 53% 8%,
            var(--lustrous-color-surface) 0%,
            color-mix(in srgb, var(--lustrous-color-surface) 50%, transparent) 50%,
            transparent 100%
          ),
          radial-gradient(
            ellipse 42% 100% at 66% 81%,
            var(--lustrous-color-tertiary-container) 0%,
            var(--lustrous-color-tertiary) 50%,
            var(--lustrous-color-tertiary-container) 100%
          );
      }
      :host([variant="linear"]) {
        inset: 0;
        height: 100%;
        background-image: linear-gradient(
          45deg,
          var(--lustrous-color-surface) 45.9%,
          var(--_lustrous-glow) 100%
        );
      }
      :host([variant="linear"])::after {
        background-image: linear-gradient(
          45deg,
          var(--lustrous-color-surface) 45.9%,
          var(--lustrous-color-tertiary-container) 73%,
          var(--lustrous-color-tertiary) 100%
        );
      }
      :host([variant="masked"]) {
        inset: 0;
        height: 100%;
        overflow: clip;
      }
      :host([variant="masked"])::after {
        display: none;
      }
      .masked-layer {
        position: absolute;
        pointer-events: none;
        aspect-ratio: 1.4338;
        width: 202.18%;
        max-width: 1601.2656px;
        top: calc(50% + 44px);
        left: 50%;
        transform: translate(-50%, -50%);
        mask-image: url("${R(wd)}");
        mask-position: 0 0%;
        mask-repeat: no-repeat;
        mask-size: 100% 200%;
      }
      .masked-body {
        background-color: var(--lustrous-color-surface-accent);
        transition: background-color var(--lustrous-duration-long500) var(--lustrous-easing-standard);
      }
      :host([tint="neutral"]) .masked-body {
        background-color: var(--lustrous-color-outline-variant);
      }
      .masked-tertiary {
        position: absolute;
        inset: 0;
        opacity: 0;
        transition: opacity var(--lustrous-duration-long500) var(--lustrous-easing-standard);
        background-image: radial-gradient(
          ellipse 42% 100% at 66% 81%,
          var(--lustrous-color-tertiary-container) 0%,
          var(--lustrous-color-tertiary) 50%,
          var(--lustrous-color-tertiary-container) 100%
        );
      }
      :host([tint="tertiary"]) .masked-tertiary {
        opacity: 1;
      }
      .masked-bloom {
        background-color: var(--lustrous-color-background);
        mask-position: 0 100%;
        opacity: 0.5;
      }
      :host(:not([animated="false"]):not([variant="masked"])) {
        animation: lustrous-glow-fade var(--lustrous-duration-extralong1000) var(--lustrous-easing-standard) both;
      }
      :host(:not([animated="false"]):not([variant="linear"]):not([variant="masked"])) {
        animation-name: lustrous-glow-radial;
      }
      :host([variant="masked"]:not([animated="false"])) .masked-body {
        animation: lustrous-glow-radial var(--lustrous-duration-extralong1000) var(--lustrous-easing-standard) both;
      }
      :host([variant="masked"]:not([animated="false"])) .masked-bloom {
        animation: lustrous-glow-bloom var(--lustrous-duration-extralong1000) var(--lustrous-easing-standard) both;
      }
      @keyframes lustrous-glow-radial {
        from {
          opacity: 0;
          transform: translate(-50%, -50%) scale(0);
        }
      }
      @keyframes lustrous-glow-fade {
        from {
          opacity: 0;
        }
      }
      @keyframes lustrous-glow-bloom {
        from {
          opacity: 0;
          transform: translate(-50%, -50%) scale(0);
        }
        to {
          opacity: 0.5;
          transform: translate(-50%, -50%) scale(1);
        }
      }
      @keyframes lustrous-glow-bloom-fade {
        from {
          opacity: 0;
        }
        to {
          opacity: 0.5;
        }
      }
      @media (prefers-reduced-motion: reduce) {
        :host,
        .masked-body,
        .masked-bloom {
          animation: none !important;
        }
        :host::after,
        .masked-body,
        .masked-tertiary {
          transition: none;
        }
      }
      @media (forced-colors: active) {
        :host {
          display: none;
        }
      }
    `,P(`@media ${O.mobile} {
      :host([variant="radial"]), :host(:not([variant])) {
        top: auto; left: 0; right: 0; bottom: 0; max-width: none;
        height: calc(514px + env(safe-area-inset-bottom, 0px));
        border-radius: 0; transform: none; filter: none;
        background-image: radial-gradient(ellipse 100% 90% at 50% 0%, transparent 0%, transparent 47%,
          color-mix(in srgb, var(--_lustrous-glow) 18%, transparent) 61.2%,
          color-mix(in srgb, var(--_lustrous-glow) 39%, transparent) 74.4%,
          color-mix(in srgb, var(--_lustrous-glow) 78%, transparent) 88%,
          var(--_lustrous-glow) 100%);
      }
      :host([variant="radial"])::after, :host(:not([variant]))::after {
        background-image: radial-gradient(ellipse 100% 90% at 50% 0%, transparent 0%, transparent 47%,
          color-mix(in srgb, var(--lustrous-color-tertiary-container) 18%, transparent) 61.2%,
          color-mix(in srgb, var(--lustrous-color-tertiary-container) 39%, transparent) 74.4%,
          color-mix(in srgb, var(--lustrous-color-tertiary) 78%, transparent) 88%,
          var(--lustrous-color-tertiary) 100%);
      }
      :host(:not([animated="false"]):not([variant="linear"]):not([variant="masked"])) {
        animation-name: lustrous-glow-fade;
      }
      .masked-layer {
        top: auto; bottom: -445.7px; left: calc(50% + 45px);
        width: 1484px; max-width: none; transform: translateX(-50%);
      }
      .masked-bloom {
        bottom: -412.3px; left: calc(50% - 26.1px);
        transform: translateX(-50%) rotate(15.37deg);
      }
      :host([variant="masked"]:not([animated="false"])) .masked-body {
        animation-name: lustrous-glow-fade;
      }
      :host([variant="masked"]:not([animated="false"])) .masked-bloom {
        animation-name: lustrous-glow-bloom-fade;
      }
    }`)]}connectedCallback(){super.connectedCallback(),this.setAttribute("aria-hidden","true")}render(){return this.variant==="masked"?d`<div class="masked-layer masked-body" data-masked-glow-layer="body">
          <div class="masked-tertiary" data-masked-glow-layer="tertiary"></div>
        </div>
        <div class="masked-layer masked-bloom" data-masked-glow-layer="bloom"></div>`:c}};Ro([a({reflect:!0})],Bi.prototype,"variant",void 0);Ro([a({reflect:!0})],Bi.prototype,"tint",void 0);Ro([a({reflect:!0,converter:xd})],Bi.prototype,"animated",void 0);Bi=Ro([b("lustrous-background-glow")],Bi);var Bs=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},ds=class extends S{constructor(){super(...arguments),this.variant="single",this.heading="",this.items=[],this.buttonText="",this.buttonIcon="arrowForward",this.itemIcon="arrowForward"}static{this.styles=[k,Q,ft,f`
      :host {
        display: block;
        width: 100%;
      }
      h3 {
        margin: 0 0 var(--lustrous-space-l);
        ${y("headline-small")}
      }
      .single {
        display: flex;
        justify-content: flex-end;
      }
      .grid {
        display: grid;
        gap: var(--lustrous-space-s);
        grid-template-columns: repeat(2, minmax(0, 1fr));
      }
      :host([variant="multiple"]) .grid {
        grid-template-columns: repeat(3, minmax(0, 1fr));
      }
      .card {
        all: unset;
        box-sizing: border-box;
        position: relative;
        isolation: isolate;
        display: flex;
        flex-direction: column;
        align-items: flex-start;
        justify-content: space-between;
        gap: var(--lustrous-space-s);
        padding: var(--lustrous-space-l);
        border-radius: var(--lustrous-radius-xl);
        background-color: var(--lustrous-color-surface-dim);
        color: var(--lustrous-color-on-surface);
        text-align: start;
        cursor: pointer;
      }
      .label {
        width: 100%;
        flex-grow: 1;
        overflow-wrap: break-word;
        ${y("body-medium")}
      }
      .icon {
        display: inline-flex;
        flex-shrink: 0;
        align-self: flex-start;
      }
      @media (forced-colors: active) {
        .card {
          border: 1px solid ButtonBorder;
        }
        .card:hover,
        .card:focus-visible {
          border-color: Highlight;
        }
      }
    `,P(`@media ${O.mobile} {
      :host([variant="multiple"]) .grid { grid-template-columns: minmax(0, 1fr); }
      :host([variant="multiple"]) .card { flex-direction: row; align-items: center; gap: var(--lustrous-space-l); }
      :host([variant="multiple"]) .label { width: auto; }
      :host([variant="multiple"]) .icon { align-self: center; }
    }`)]}choose(t){this.dispatchEvent(new CustomEvent("lustrous-select",{detail:{index:t,item:this.items[t]},bubbles:!0,composed:!0}))}handlePrimaryAction(){this.dispatchEvent(new CustomEvent("lustrous-action",{detail:{action:"primary"},bubbles:!0,composed:!0}))}render(){let t=this.heading?Zt(oe(this.heading)):void 0;return d`${this.heading&&t?d`<h3 dir=${t}>${Le(this.heading,t)}</h3>`:c}
    ${this.variant==="single"?d`<div class="single">
          <lustrous-button variant="tonal" icon=${this.buttonIcon||c} @click=${this.handlePrimaryAction}>
            ${this.buttonText}
          </lustrous-button>
        </div>`:d`<div class="grid">
          ${this.items.map((e,i)=>{let r=Zt(oe(e.label));return d`<button part="card" class="card state-layer focus-ring" type="button" @click=${()=>this.choose(i)}>
              <span class="label" dir=${r}>${Le(e.label,r)}</span>
              <span class="icon" aria-hidden="true">${E(e.icon??this.itemIcon,"s")}</span>
            </button>`})}
        </div>`}`}};Bs([a({reflect:!0})],ds.prototype,"variant",void 0);Bs([a()],ds.prototype,"heading",void 0);Bs([a({attribute:!1})],ds.prototype,"items",void 0);Bs([a({attribute:"button-text"})],ds.prototype,"buttonText",void 0);Bs([a({attribute:"button-icon"})],ds.prototype,"buttonIcon",void 0);Bs([a({attribute:"item-icon"})],ds.prototype,"itemIcon",void 0);ds=Bs([b("lustrous-elicitation")],ds);var w=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Pi=R("var(--lustrous-duration-medium300) var(--lustrous-easing-standard)"),Sd=16;function ze(s,t,e){let i=t.currentTarget;if(i instanceof HTMLSlotElement&&i.isConnected&&i.getRootNode()===s.renderRoot)return i;let r=s.renderRoot.querySelector(e);return r instanceof HTMLSlotElement&&r.isConnected&&r.getRootNode()===s.renderRoot?r:null}function Ha(s){return s.nodeType===Node.ELEMENT_NODE||s.nodeType===Node.TEXT_NODE&&(s.textContent??"").trim().length>0}function ce(s){return s.assignedNodes({flatten:!0}).some(t=>Ha(t)&&!s.contains(t))}function us(s,t,e=!1){if(!1)return!1;let i=s.renderRoot.querySelector(`slot[name="${t}"]`);if(i instanceof HTMLSlotElement&&i.isConnected&&i.getRootNode()===s.renderRoot)return e?i.assignedElements({flatten:!0}).some(r=>!i.contains(r)):ce(i);for(let r of s.children)if(r.getAttribute("slot")===t)if(r instanceof HTMLSlotElement){if(e?r.assignedElements({flatten:!0}).some(n=>!(n instanceof HTMLSlotElement)):r.assignedNodes({flatten:!0}).some(n=>!(n instanceof HTMLSlotElement)&&Ha(n)))return!0}else return!0;return!1}var $d=new Set(["LUSTROUS-SIDEBAR-SCROLL-AREA","LUSTROUS-SCROLLABLE-BOX"]);function fi(s,t=!1){if(s instanceof Element&&s.assignedSlot)return s.assignedSlot;let e=s.parentNode;return!e||t&&e instanceof Element&&e.shadowRoot&&!(!(s instanceof Element&&!!s.getAttribute("slot"))&&$d.has(e.tagName)&&(e.shadowRoot.childNodes?.length??0)===0)?null:e instanceof ShadowRoot?e.host:e}function Na(s){let t=s.getRootNode();return t instanceof ShadowRoot&&t.host instanceof hs}function Tr(s){let t=fi(s);for(;t;){if(t instanceof ve)return t;t=fi(t)}}function Do(s){let t=fi(s,!0);for(;t;){if(t instanceof hs)return t;if(t instanceof HTMLElement&&t.tagName==="LUSTROUS-SCROLLABLE-BOX"&&!Na(t))return;t=fi(t,!0)}}function Ra(s){let t=fi(s,!0);for(;t;){if(t instanceof HTMLElement&&t.tagName==="LUSTROUS-SCROLLABLE-BOX")return t;if(t instanceof hs)return;t=fi(t,!0)}}function Lr(s){s.sidebarCollapsed=!1,s.sidebarDensity="default",s.sidebarSurfaceTone="surface-bright",s.sidebarLandmarkRoot=!0}function Oa(s){return s?d`<bdi dir=${Zt(oe(s))}>${s}</bdi>`:""}function _a(s,t){if(s.length<=t)return s;if(t<=0)return"";let e=s.charCodeAt(t-1),i=e>=55296&&e<=56319;return s.slice(0,i?t-1:t)}var It=class extends S{constructor(){super(...arguments),this.sidebarCollapsed=!1,this.sidebarDensity="default",this.sidebarSurfaceTone="surface-bright",this.sidebarLandmarkRoot=!0,this.arrivedWithShadowRoot=!!this.shadowRoot,this.hasHydrated=!1,this.shellMobile=new se(this,"shellMobile")}get effectiveMobile(){return this.sidebarDensity==="mobile"?!0:this.sidebarDensity==="compact-panel"?!1:this.shellMobile.matches}get effectiveCompactPanel(){return this.sidebarDensity==="compact-panel"}syncSidebarRegistration(){let t=Tr(this);this.sidebar&&this.sidebar!==t&&this.sidebar.unregisterPart(this),this.sidebar=t,this.sidebar?this.sidebar.registerPart(this):Lr(this)}connectedCallback(){super.connectedCallback(),(!this.arrivedWithShadowRoot||this.hasHydrated)&&this.syncSidebarRegistration()}firstUpdated(t){super.firstUpdated(t),this.hasHydrated=!0,this.arrivedWithShadowRoot&&this.isConnected&&this.syncSidebarRegistration()}disconnectedCallback(){super.disconnectedCallback(),this.sidebar?.unregisterPart(this),this.sidebar=void 0}};w([a({type:Boolean,reflect:!0,attribute:"data-sidebar-collapsed"})],It.prototype,"sidebarCollapsed",void 0);w([a({reflect:!0,attribute:"data-sidebar-density"})],It.prototype,"sidebarDensity",void 0);w([a({reflect:!0,attribute:"data-sidebar-tone"})],It.prototype,"sidebarSurfaceTone",void 0);w([a({attribute:!1})],It.prototype,"sidebarLandmarkRoot",void 0);var ve=class extends S{constructor(){super(...arguments),this.collapsed=!1,this.density="default",this.surfaceTone="surface-bright",this.as="aside",this.label="Sidebar navigation",this.parts=new Set,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.styles=[k,f`
      :host {
        display: flex;
        flex-direction: column;
        flex-shrink: 0;
        box-sizing: border-box;
        width: var(--_lustrous-sidebar-width, 272px);
        height: 100%;
        min-height: 0;
        overflow: hidden;
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        border-inline-end: 1px solid var(--lustrous-color-outline-variant);
        transition: width ${Pi};
      }
      :host([surface-tone="surface"]) {
        background-color: var(--lustrous-color-surface);
      }
      :host([density="compact-panel"]) {
        width: var(--_lustrous-sidebar-width, 100%);
        max-width: 100%;
        --_lustrous-compact-s-min-target: 0px;
      }
      :host([collapsed]) {
        width: var(--_lustrous-sidebar-collapsed-width, 56px);
        background-color: var(--lustrous-color-surface);
      }
      :host([density="compact-panel"][collapsed]) {
        width: var(--_lustrous-sidebar-collapsed-width, 56px);
      }
      :host([density="mobile"]) {
        min-width: 100%;
        max-width: 100%;
      }
      @media (prefers-reduced-motion: reduce) {
        :host {
          transition: none;
        }
      }
      @media ${R(O.shellMobile)} {
        :host(:not([density="compact-panel"]):not([density="mobile"])) {
          min-width: 100%;
          max-width: 100%;
        }
      }
      @media (forced-colors: active) {
        :host {
          border-inline-end: 1px solid CanvasText;
        }
      }
    `]}registerPart(t){this.parts.add(t),t.sidebarCollapsed=this.collapsed,t.sidebarDensity=this.density,t.sidebarSurfaceTone=this.surfaceTone,t.sidebarLandmarkRoot=this.as==="aside"}unregisterPart(t){this.parts.delete(t)}toggle(t){let e=t??!this.collapsed;if(e===this.collapsed)return;let i=new CustomEvent("lustrous-change",{detail:{collapsed:e},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(i)&&(this.collapsed=e)}willUpdate(t){if(super.willUpdate(t),t.has("width")&&F(this,"--_lustrous-sidebar-width",Te(this.width,"x")),t.has("collapsedWidth")&&F(this,"--_lustrous-sidebar-collapsed-width",Te(this.collapsedWidth,"x")),t.has("collapsed"))for(let e of this.parts)e.sidebarCollapsed=this.collapsed;if(t.has("density"))for(let e of this.parts)e.sidebarDensity=this.density;if(t.has("surfaceTone"))for(let e of this.parts)e.sidebarSurfaceTone=this.surfaceTone;if(t.has("as")){let e=this.as==="aside";for(let i of this.parts)i.sidebarLandmarkRoot=e}this.internals&&(this.as==="aside"?(this.internals.role="complementary",this.internals.ariaLabel=this.label||null):(this.internals.role=null,this.internals.ariaLabel=null))}render(){return d`<slot></slot>`}};w([a({type:Boolean,reflect:!0})],ve.prototype,"collapsed",void 0);w([a({reflect:!0})],ve.prototype,"density",void 0);w([a({reflect:!0,attribute:"surface-tone"})],ve.prototype,"surfaceTone",void 0);w([a({reflect:!0})],ve.prototype,"as",void 0);w([a()],ve.prototype,"width",void 0);w([a({attribute:"collapsed-width"})],ve.prototype,"collapsedWidth",void 0);w([a()],ve.prototype,"label",void 0);ve=w([b("lustrous-sidebar")],ve);var Cr=class extends It{constructor(){super(...arguments),this.visibleWhen="expanded"}static{this.styles=[k,f`
      :host {
        display: grid;
        grid-template-columns: minmax(0, 1fr);
        flex-shrink: 0;
        grid-template-rows: 1fr;
        opacity: 1;
        pointer-events: auto;
        visibility: inherit;
        transition:
          grid-template-rows var(--lustrous-duration-medium300) var(--lustrous-easing-standard),
          opacity var(--lustrous-motion-fade),
          visibility 0s 0s;
      }
      :host([data-sidebar-collapsed]:not([visible-when="collapsed"])),
      :host([visible-when="collapsed"]:not([data-sidebar-collapsed])) {
        grid-template-rows: 0fr;
        opacity: 0;
        pointer-events: none;
        visibility: hidden;
        transition:
          grid-template-rows var(--lustrous-duration-medium300) var(--lustrous-easing-standard),
          opacity var(--lustrous-motion-fade),
          visibility 0s var(--lustrous-duration-short150);
      }
      .inner {
        min-height: 0;
        overflow: clip;
      }
      @media (prefers-reduced-motion: reduce) {
        :host,
        :host([data-sidebar-collapsed]:not([visible-when="collapsed"])),
        :host([visible-when="collapsed"]:not([data-sidebar-collapsed])) {
          transition: none;
        }
      }
    `]}render(){let t=this.visibleWhen==="collapsed"?this.sidebarCollapsed:!this.sidebarCollapsed;return d`<div class="inner" ?inert=${!t} aria-hidden=${t?c:"true"}><slot></slot></div>`}};w([a({reflect:!0,attribute:"visible-when"})],Cr.prototype,"visibleWhen",void 0);Cr=w([b("lustrous-sidebar-collapse")],Cr);var ye=class extends dt{constructor(){super(...arguments),this.variant="on-surface",this.icon="bolt",this.muted=!1,this.badge=!1,this.sidebarCollapsed=!1,this.sidebarDensity="default",this.sidebarSurfaceTone="surface-bright",this.sidebarLandmarkRoot=!0,this.arrivedWithShadowRoot=!!this.shadowRoot,this.hasHydrated=!1,this.shellMobile=new se(this,"shellMobile")}static{this.styles=[...Oe,f`
      :host {
        flex-shrink: 0;
        width: 36px;
        height: 36px;
        --_badge-offset: -4px;
      }
      :host([data-sidebar-density="compact-panel"]:not([data-sidebar-collapsed])) {
        width: 36px;
        height: 36px;
        --_badge-offset: -4px;
      }
      :host([data-sidebar-density="mobile"]:not([data-sidebar-collapsed])) {
        width: 48px;
        height: 48px;
        --_badge-offset: 2px;
      }
      @media ${R(O.shellMobile)} {
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"]):not([data-sidebar-collapsed])) {
          width: 48px;
          height: 48px;
          --_badge-offset: 2px;
        }
      }
      :host([data-sidebar-collapsed]) {
        width: 32px;
        height: 32px;
        --_badge-offset: -4px;
      }
      .btn {
        width: 100%;
        height: 100%;
        padding: 0;
        gap: 0;
        border-radius: var(--lustrous-radius-full);
      }
      /* Keeps the collapsed trailing header toggle transparent until hovered or focused. */
      :host([data-collapsed-expand-hidden]) .btn.btn:not(.disabled):not(.aria-disabled),
      :host([data-collapsed-expand-hidden]) .btn.btn {
        color: transparent;
        forced-color-adjust: none;
      }
      :host([data-collapsed-expand-hidden]) .btn.btn::before {
        border-color: transparent;
      }
      .badge {
        position: absolute;
        z-index: 1;
        top: var(--_badge-offset);
        inset-inline-end: var(--_badge-offset);
      }
      @media (forced-colors: active) {
        :host([data-collapsed-expand-hidden]) .btn.btn:not(.disabled):not(.aria-disabled),
        :host([data-collapsed-expand-hidden]) .btn.btn {
          color: transparent;
          forced-color-adjust: none;
        }
        :host([data-collapsed-expand-hidden]) .btn.btn::before {
          border-color: transparent;
        }
      }
    `]}get effectiveMobile(){return this.sidebarDensity==="mobile"?!0:this.sidebarDensity==="compact-panel"?!1:this.shellMobile.matches}syncSidebarRegistration(){let t=Tr(this);this.sidebar&&this.sidebar!==t&&this.sidebar.unregisterPart(this),this.sidebar=t,this.sidebar?this.sidebar.registerPart(this):Lr(this)}connectedCallback(){super.connectedCallback(),(!this.arrivedWithShadowRoot||this.hasHydrated)&&this.syncSidebarRegistration()}disconnectedCallback(){super.disconnectedCallback(),this.sidebar?.unregisterPart(this),this.sidebar=void 0}firstUpdated(t){super.firstUpdated(t),this.hasHydrated=!0,this.arrivedWithShadowRoot&&this.isConnected&&this.syncSidebarRegistration(),this.label||console.warn("<lustrous-sidebar-icon-button> requires an aria-label attribute.",this)}render(){let t=this.effectiveMobile&&!this.sidebarCollapsed?"m":"s";return this.renderControl(`variant-${this.variant} ${this.muted?"muted":""}`,d`${E(this.icon,t)}${this.badge?d`<lustrous-badge-indicator class="badge" part="badge"></lustrous-badge-indicator>`:c}`)}};w([a({reflect:!0})],ye.prototype,"variant",void 0);w([a({reflect:!0})],ye.prototype,"icon",void 0);w([a({type:Boolean,reflect:!0})],ye.prototype,"muted",void 0);w([a({type:Boolean,reflect:!0})],ye.prototype,"badge",void 0);w([a({type:Boolean,reflect:!0,attribute:"data-sidebar-collapsed"})],ye.prototype,"sidebarCollapsed",void 0);w([a({reflect:!0,attribute:"data-sidebar-density"})],ye.prototype,"sidebarDensity",void 0);w([a({reflect:!0,attribute:"data-sidebar-tone"})],ye.prototype,"sidebarSurfaceTone",void 0);w([a({attribute:!1})],ye.prototype,"sidebarLandmarkRoot",void 0);ye=w([b("lustrous-sidebar-icon-button")],ye);var Ar=class extends S{constructor(){super(...arguments),this.label=""}static{this.styles=[k,f`
      :host {
        display: flex;
        flex-direction: column;
        flex-shrink: 0;
      }
      nav,
      .group {
        display: flex;
        flex-direction: column;
        flex-shrink: 0;
        min-width: 0;
      }
    `]}render(){let t=this.label.trim()?this.label:void 0;return t?d`<nav aria-label=${t}><slot></slot></nav>`:d`<div class="group"><slot></slot></div>`}};w([a()],Ar.prototype,"label",void 0);Ar=w([b("lustrous-sidebar-group")],Ar);var Da=f`
  height: 48px;
  margin-top: var(--lustrous-space-s);
`,kt=class extends It{constructor(){super(...arguments),this.label="",this.hideLogo=!1,this.dismissVariant="trailing-close",this.collapseLabel="Close sidebar",this.expandLabel="Open sidebar",this.hasActions=!1,this.hasLogo=!1,this.toggleHovered=!1,this.toggleFocused=!1,this.toggledWhileCollapsed=null,this.onLogoSlotChange=t=>{if(!this.isConnected)return;let e=ze(this,t,'slot[name="logo"]');e&&(this.hasLogo=ce(e))},this.onActionsSlotChange=t=>{if(!this.isConnected)return;let e=ze(this,t,'slot[name="actions"]');e&&(this.hasActions=e.assignedElements({flatten:!0}).length>0)},this.onToggleMouseEnter=()=>{this.toggleHovered=!0},this.onToggleMouseLeave=()=>{this.toggleHovered=!1},this.onToggleFocusIn=()=>{this.toggleFocused=!0},this.onToggleFocusOut=t=>{let e=t.currentTarget,i=t.relatedTarget;(!e||!i||!G(e,i))&&(this.toggleFocused=!1)},this.onToggleClick=t=>{let e=t.currentTarget;this.dismissVariant==="leading-back"&&this.shadowRoot?.activeElement===e&&(this.toggledWhileCollapsed=this.sidebarCollapsed),this.sidebar?.toggle()},this.onToggleBlur=()=>{this.toggledWhileCollapsed===this.sidebarCollapsed&&(this.toggledWhileCollapsed=null)}}static{this.styles=[k,Q,f`
      :host {
        position: relative;
        display: flex;
        align-items: center;
        flex-shrink: 0;
        width: 100%;
        height: 56px;
      }
      :host([data-sidebar-density="compact-panel"]) {
        height: 52px;
        margin-top: 0;
      }
      .leading-back,
      .leading-menu {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        margin-inline-start: 10px;
      }
      .leading-menu {
        width: 36px;
        height: 36px;
      }
      .leading-back lustrous-tooltip,
      .leading-menu lustrous-tooltip,
      .toggle lustrous-tooltip {
        display: inline-flex;
      }
      .brand {
        box-sizing: border-box;
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-s);
        height: 36px;
        min-width: 0;
        margin-inline: 10px;
        padding-inline: 6px;
        border-radius: var(--lustrous-radius-full);
        color: inherit;
        text-decoration: none;
        transition:
          margin-inline ${Pi},
          padding-inline ${Pi};
      }
      a.brand {
        cursor: pointer;
      }
      .brand.focus-ring:focus-visible {
        outline-offset: -3px;
      }
      :host([dismiss-variant="leading-back"]:not([data-sidebar-collapsed])) .brand {
        margin-inline-start: 4px;
      }
      .logo {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        width: 24px;
        height: 24px;
      }
      .logo.muted {
        color: var(--lustrous-text-muted);
      }
      .logo[hidden] {
        display: none;
      }
      .label {
        overflow: hidden;
        white-space: nowrap;
        transition: opacity 150ms ease;
        ${y("body-large-emphasized")}
      }
      :host([data-sidebar-collapsed]) .label {
        opacity: 0;
      }
      .toggle {
        position: absolute;
        z-index: 10;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        inset-inline-end: 10px;
        width: 36px;
        height: 36px;
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-surface-bright);
        transition: inset-inline-end ${Pi};
      }
      :host([data-sidebar-tone="surface"]) .toggle {
        background-color: var(--lustrous-color-surface);
      }
      /* Collapsed trailing toggle stays mounted and interactive; icon is transparent until hovered or focused. */
      :host([data-sidebar-collapsed]) .toggle {
        inset-inline-end: 12px;
        width: 32px;
        height: 32px;
        background-color: transparent;
      }
      :host([data-sidebar-collapsed]) .toggle.collapsed-engaged {
        background-color: var(--lustrous-color-surface);
      }
      .actions {
        position: absolute;
        z-index: 10;
        inset-inline-end: 50px;
        display: flex;
        align-items: center;
        justify-content: center;
        gap: var(--lustrous-space-xs);
        height: 36px;
        min-width: 36px;
        opacity: 1;
        pointer-events: inherit;
        visibility: inherit;
        transition:
          opacity 150ms ease,
          visibility 0s 0s;
      }
      :host(:is([dismiss-variant="leading-back"], [dismiss-variant="leading-menu"]):not([data-sidebar-collapsed])) .actions {
        inset-inline-end: 10px;
      }
      :host([data-sidebar-collapsed]) .actions {
        opacity: 0;
        pointer-events: none;
        visibility: hidden;
        transition:
          opacity 150ms ease,
          visibility 0s 150ms;
      }
      .actions[hidden] {
        display: none;
      }
      :host([data-sidebar-density="mobile"]) {
        ${Da}
      }
      :host([data-sidebar-density="mobile"]) .leading-menu {
        margin-inline-start: 8px;
        width: 48px;
        height: 48px;
      }
      :host([data-sidebar-density="mobile"]:not([data-sidebar-collapsed])) a.brand {
        height: 44px;
        min-width: 44px;
      }
      :host([data-sidebar-density="mobile"]:not([data-sidebar-collapsed]):not([dismiss-variant="leading-back"])) .brand {
        gap: var(--lustrous-space-m);
        margin-inline-start: 16px;
        padding-inline-start: 6px;
      }
      :host([data-sidebar-density="mobile"]:not([data-sidebar-collapsed])[dismiss-variant="leading-back"]) .brand {
        gap: var(--lustrous-space-m);
      }
      :host([data-sidebar-density="mobile"]) .label {
        ${y("headline-small")}
      }
      :host([data-sidebar-density="mobile"]) .actions {
        inset-inline-end: 60px;
        height: 48px;
        min-width: 48px;
      }
      :host([data-sidebar-density="mobile"]:is([dismiss-variant="leading-back"], [dismiss-variant="leading-menu"]):not([data-sidebar-collapsed])) .actions {
        inset-inline-end: 8px;
      }
      :host([data-sidebar-density="mobile"]:not([data-sidebar-collapsed])) .toggle {
        inset-inline-end: 8px;
        width: 48px;
        height: 48px;
      }
      @media ${R(O.shellMobile)} {
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) {
          ${Da}
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .leading-menu {
          margin-inline-start: 8px;
          width: 48px;
          height: 48px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"]):not([data-sidebar-collapsed])) a.brand {
          height: 44px;
          min-width: 44px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"]):not([data-sidebar-collapsed]):not([dismiss-variant="leading-back"])) .brand {
          gap: var(--lustrous-space-m);
          margin-inline-start: 16px;
          padding-inline-start: 6px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"]):not([data-sidebar-collapsed])[dismiss-variant="leading-back"]) .brand {
          gap: var(--lustrous-space-m);
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .label {
          ${y("headline-small")}
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .actions {
          inset-inline-end: 60px;
          height: 48px;
          min-width: 48px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"]):is([dismiss-variant="leading-back"], [dismiss-variant="leading-menu"]):not([data-sidebar-collapsed])) .actions {
          inset-inline-end: 8px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"]):not([data-sidebar-collapsed])) .toggle {
          inset-inline-end: 8px;
          width: 48px;
          height: 48px;
        }
      }
      @media (prefers-reduced-motion: reduce) {
        .brand,
        .toggle,
        .actions,
        :host([data-sidebar-collapsed]) .actions {
          transition: none;
        }
      }
    `]}get anchorElement(){if(this.dismissVariant==="leading-menu")return this.shadowRoot?.querySelector(".leading-menu")??null;let t=this.dismissVariant==="leading-back"&&!this.sidebarCollapsed;return(this.hideLogo?this.sidebarCollapsed:this.hasLogo||!t)?this.shadowRoot?.querySelector(".logo")??null:this.shadowRoot?.querySelector(".brand")??null}syncLightDomSlots(){this.hasActions=us(this,"actions",!0),this.hasLogo=us(this,"logo")}connectedCallback(){super.connectedCallback(),this.hasUpdated&&this.syncLightDomSlots()}disconnectedCallback(){super.disconnectedCallback(),this.toggleHovered=!1,this.toggleFocused=!1}willUpdate(t){super.willUpdate(t),!!1&&this.isConnected&&!this.hasAttribute("defer-hydration")&&(!this.hasUpdated&&!this.arrivedWithShadowRoot||this.hasUpdated&&(t.has("dismissVariant")&&t.get("dismissVariant")==="leading-menu"&&this.dismissVariant!=="leading-menu"||t.has("hideLogo")&&t.get("hideLogo")===!0&&!this.hideLogo))&&this.syncLightDomSlots(),!(this.dismissVariant==="trailing-close"||this.dismissVariant==="leading-back"&&this.sidebarCollapsed)&&(this.toggleHovered||this.toggleFocused)&&(this.toggleHovered=!1,this.toggleFocused=!1)}firstUpdated(t){if(super.firstUpdated(t),!!1&&this.isConnected&&!this.arrivedWithShadowRoot&&!this.hasAttribute("defer-hydration")){let e=this.renderRoot.querySelector('slot[name="actions"]');e&&(this.hasActions=e.assignedElements({flatten:!0}).length>0);let i=this.renderRoot.querySelector('slot[name="logo"]');i&&(this.hasLogo=ce(i))}}updated(t){if(super.updated(t),t.has("sidebarCollapsed")&&this.toggledWhileCollapsed!==null&&this.toggledWhileCollapsed!==this.sidebarCollapsed){this.toggledWhileCollapsed=null;let e=this.sidebarCollapsed?this.trailingBtn:this.backBtn;e&&e.updateComplete.then(()=>{e.isConnected&&e.focus({preventScroll:!0})})}}render(){let t=this.sidebarCollapsed?this.expandLabel:this.collapseLabel,e=this.effectiveMobile,i=this.effectiveCompactPanel,r=(e||i)&&!this.sidebarCollapsed,o=this.dismissVariant==="leading-menu",n=this.dismissVariant==="leading-back"&&!this.sidebarCollapsed,l=!o&&!n,h=!o&&!this.sidebarCollapsed&&!!this.logoHref,p=this.toggleHovered||this.toggleFocused,m=this.sidebarCollapsed&&!p,g=this.sidebarCollapsed&&p?"tonal":"on-surface",v=this.hideLogo?this.sidebarCollapsed:this.hasLogo||!n,$=d`<span class="logo ${this.hideLogo?"muted":""}" ?hidden=${!v}
        >${this.hideLogo?this.sidebarCollapsed?E("sideNav","s"):c:d`<slot name="logo" @slotchange=${this.onLogoSlotChange}></slot>`}</span
      >
      <span class="label" aria-hidden=${this.sidebarCollapsed?"true":c}>${this.label}</span>`;return d`${o?d`<span class="leading-menu">
            <lustrous-tooltip content=${t} side=${this.sidebarCollapsed?"right":"bottom"}>
              <lustrous-sidebar-icon-button
                class="menu-btn"
                icon="menu"
                muted
                aria-label=${t}
                aria-expanded=${this.sidebarCollapsed?"false":"true"}
                @click=${this.onToggleClick}
              ></lustrous-sidebar-icon-button>
            </lustrous-tooltip>
          </span>`:c}
      ${n?d`<span class="leading-back">
            <lustrous-tooltip content=${this.collapseLabel} side="bottom">
              <lustrous-sidebar-icon-button
                part="dismiss-button"
                class="back-btn"
                muted
                icon="arrowBack"
                aria-label=${this.collapseLabel}
                aria-expanded="true"
                @blur=${this.onToggleBlur}
                @click=${this.onToggleClick}
              ></lustrous-sidebar-icon-button>
            </lustrous-tooltip>
          </span>`:c}
      ${o?c:h?d`<a
              part="brand"
              class="brand focus-ring"
              href=${L(this.logoHref)}
              aria-label=${this.logoLabel||c}
              >${$}</a
            >`:d`<span part="brand" class="brand">${$}</span>`}
      <span
        part="actions"
        class="actions"
        ?hidden=${!this.hasActions}
        ?inert=${this.sidebarCollapsed}
        aria-hidden=${this.sidebarCollapsed?"true":c}
        ><slot name="actions" @slotchange=${this.onActionsSlotChange}></slot
      ></span>
      ${l?d`<span
            class="toggle ${this.sidebarCollapsed&&p?"collapsed-engaged":""}"
            @mouseenter=${this.onToggleMouseEnter}
            @mouseleave=${this.onToggleMouseLeave}
            @focusin=${this.onToggleFocusIn}
            @focusout=${this.onToggleFocusOut}
          >
            <lustrous-tooltip content=${t} side=${this.sidebarCollapsed?"right":"bottom"}>
              <lustrous-sidebar-icon-button
                variant=${g}
                muted
                icon=${r?"close":"sideNav"}
                ?data-collapsed-expand-hidden=${m}
                aria-label=${t}
                aria-expanded=${this.sidebarCollapsed?"false":"true"}
                @blur=${this.onToggleBlur}
                @click=${this.onToggleClick}
              ></lustrous-sidebar-icon-button>
            </lustrous-tooltip>
          </span>`:c}`}};w([a()],kt.prototype,"label",void 0);w([a({type:Boolean,reflect:!0,attribute:"hide-logo"})],kt.prototype,"hideLogo",void 0);w([a({reflect:!0,attribute:"logo-href"})],kt.prototype,"logoHref",void 0);w([a({attribute:"logo-label"})],kt.prototype,"logoLabel",void 0);w([a({reflect:!0,attribute:"dismiss-variant"})],kt.prototype,"dismissVariant",void 0);w([a({attribute:"collapse-label"})],kt.prototype,"collapseLabel",void 0);w([a({attribute:"expand-label"})],kt.prototype,"expandLabel",void 0);w([x()],kt.prototype,"hasActions",void 0);w([x()],kt.prototype,"hasLogo",void 0);w([x()],kt.prototype,"toggleHovered",void 0);w([x()],kt.prototype,"toggleFocused",void 0);w([I(".back-btn")],kt.prototype,"backBtn",void 0);w([I(".toggle lustrous-sidebar-icon-button")],kt.prototype,"trailingBtn",void 0);kt=w([b("lustrous-sidebar-header")],kt);var Er=class extends It{constructor(){super(...arguments),this.label="Navigation"}static{this.styles=[k,f`
      :host {
        display: flex;
        flex: 1 1 auto;
        min-height: 0;
      }
      nav {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-width: 0;
        min-height: 0;
        padding-top: var(--lustrous-space-xs);
        padding-bottom: var(--lustrous-space-s);
      }
    `]}render(){return d`<nav aria-label=${this.label}><slot></slot></nav>`}};w([a()],Er.prototype,"label",void 0);Er=w([b("lustrous-sidebar-nav")],Er);var hs=class extends It{constructor(){super(...arguments),this.hasStickyStart=!1,this.stickySections=new Set,this.onStickyStartCapture=t=>{if(!t.composed||this.box&&t.composedPath()[0]===this.box)return;let e=t,i=e.detail?.source;i instanceof te&&Do(i)===this&&this.setSectionStickyStart(i,!!(e.detail.active&&i.isConnected))},this.onSlotChange=t=>{if(!this.isConnected)return;let e=ze(this,t,"slot:not([name])");e&&(this.pruneStickySections(),this.syncAssignedStickySections(e))}}static{this.styles=[k,f`
      :host {
        display: flex;
        flex: 1 1 auto;
        min-height: 0;
      }
      lustrous-scrollable-box {
        flex: 1 1 auto;
        min-width: 0;
        min-height: 0;
        width: 100%;
      }
      .content {
        display: flex;
        flex-direction: column;
      }
    `]}clearBoxStickySource(t){this.box?.isConnected&&this.box.dispatchEvent(new CustomEvent(Xe,{detail:{active:!1,source:t}}))}setSectionStickyStart(t,e){e?this.stickySections.add(t):this.stickySections.delete(t)&&this.clearBoxStickySource(t),this.pruneStickySections()}pruneStickySections(){for(let t of[...this.stickySections])(!t.isConnected||Do(t)!==this)&&(this.stickySections.delete(t),this.clearBoxStickySource(t),t.isConnected&&t.hasUpdated&&t.syncStickyStart());(!this.arrivedWithShadowRoot||this.hasHydrated)&&(this.hasStickyStart=this.stickySections.size>0)}syncAssignedStickySections(t){let e=new Set,i=r=>{for(let o of r)if(!e.has(o)){if(e.add(o),o instanceof te){o.isConnected&&o.hasUpdated&&o.syncStickyStart();continue}o.tagName==="LUSTROUS-SIDEBAR-SCROLL-AREA"||o.tagName==="LUSTROUS-SCROLLABLE-BOX"||(o instanceof HTMLSlotElement?i(o.assignedElements({flatten:!0})):o.shadowRoot?i(o.shadowRoot.children):i(o.children))}};i(t.assignedElements({flatten:!0}))}connectedCallback(){super.connectedCallback(),this.addEventListener(Xe,this.onStickyStartCapture,{capture:!0}),this.pruneStickySections()}disconnectedCallback(){super.disconnectedCallback(),this.removeEventListener(Xe,this.onStickyStartCapture,{capture:!0})}firstUpdated(t){super.firstUpdated(t),this.pruneStickySections()}updated(t){super.updated(t),t.has("sidebarCollapsed")&&this.sidebarCollapsed&&this.box?.scrollElement?.scrollTo({top:0,behavior:bt()?"auto":"smooth"})}render(){return d`<lustrous-scrollable-box
      scrim=${this.hasStickyStart?"end":"both"}
      scrim-size=${Sd}
      overflow-y=${this.sidebarCollapsed?"hidden":"auto"}
      ><div class="content"><slot @slotchange=${this.onSlotChange}></slot></div
    ></lustrous-scrollable-box>`}};w([I("lustrous-scrollable-box")],hs.prototype,"box",void 0);w([x()],hs.prototype,"hasStickyStart",void 0);hs=w([b("lustrous-sidebar-scroll-area")],hs);var te=class extends It{constructor(){super(...arguments),this.heading="",this.collapsible=!1,this.expanded=!0,this.toggleLabel="",this.stickyHeaderReplacement=!1,this.hasAction=!1,this.hasHeaderReplacement=!1,this.clip=!1,this.lastStickyStart=!1,this.observedSlotTargets=new Set,this.awaitedWrapperTags=new Set,this.onAncestorSlotChange=()=>{this.isConnected&&this.hasUpdated&&this.syncStickyStart()},this.onActionSlotChange=t=>{if(!this.isConnected)return;let e=ze(this,t,'slot[name="action"]');e&&(this.hasAction=e.assignedElements({flatten:!0}).length>0)},this.onHeaderReplacementSlotChange=t=>{if(!this.isConnected)return;let e=ze(this,t,'slot[name="header-replacement"]');e&&(this.hasHeaderReplacement=ce(e))}}static{this.styles=[k,Q,Re,f`
      :host {
        display: grid;
        grid-template-columns: minmax(0, 1fr);
        flex-shrink: 0;
        grid-template-rows: 1fr;
        opacity: 1;
        pointer-events: auto;
        visibility: inherit;
        transition:
          grid-template-rows var(--lustrous-duration-medium300) var(--lustrous-easing-standard),
          opacity var(--lustrous-motion-fade),
          visibility 0s 0s;
      }
      :host([data-sidebar-collapsed]) {
        grid-template-rows: 0fr;
        opacity: 0;
        pointer-events: none;
        visibility: hidden;
        transition:
          grid-template-rows var(--lustrous-duration-medium300) var(--lustrous-easing-standard),
          opacity var(--lustrous-motion-fade),
          visibility 0s var(--lustrous-duration-short150);
      }
      .collapse-inner {
        min-height: 0;
        overflow: clip;
      }
      section {
        display: flex;
        flex-direction: column;
        margin-top: var(--lustrous-space-m);
        overflow: hidden;
        white-space: nowrap;
      }
      section.sticky-header {
        overflow: clip;
      }
      .header-replacement {
        display: flex;
        flex-direction: column;
      }
      .header-replacement[hidden] {
        display: none;
      }
      .header-replacement.sticky {
        position: sticky;
        top: 0;
        z-index: 1;
        background-color: var(--lustrous-color-surface-bright);
      }
      :host([data-sidebar-tone="surface"]) .header-replacement.sticky {
        background-color: var(--lustrous-color-surface);
      }
      .section-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        height: 28px;
        padding-inline: var(--lustrous-space-l) var(--lustrous-space-m);
        color: var(--lustrous-color-on-surface-variant);
        white-space: nowrap;
        ${y("body-small-emphasized")}
      }
      .section-header[hidden] {
        display: none;
      }
      .section-header.collapsible {
        height: 32px;
        padding-inline: 0;
      }
      .toggle {
        all: unset;
        box-sizing: border-box;
        display: flex;
        flex: 1 1 auto;
        align-items: center;
        gap: var(--lustrous-space-xs);
        min-width: 0;
        height: 100%;
        padding-inline-start: var(--lustrous-space-l);
        color: var(--lustrous-color-on-surface-variant);
        cursor: pointer;
        user-select: none;
      }
      .toggle.focus-ring:focus-visible {
        outline-offset: -3px;
      }
      .title {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
      }
      .chevron {
        display: inline-flex;
        flex-shrink: 0;
        transition: opacity 200ms ease;
      }
      @media ${R(O.shellDesktop)} {
        :host(:not([data-sidebar-density="mobile"])) .chevron {
          opacity: 0;
        }
        :host(:not([data-sidebar-density="mobile"])) .section-header.collapsible:hover .chevron,
        :host(:not([data-sidebar-density="mobile"])) .toggle:focus-visible .chevron {
          opacity: 1;
        }
      }
      :host([data-sidebar-density="compact-panel"]) .section-header {
        height: 32px;
        padding-inline: var(--lustrous-space-xl) var(--lustrous-space-m);
        ${y("body-medium")}
      }
      :host([data-sidebar-density="compact-panel"]) .section-header.collapsible {
        height: 36px;
        padding-inline: 0;
      }
      :host([data-sidebar-density="compact-panel"]) .toggle {
        padding-inline-start: var(--lustrous-space-xl);
      }
      :host([data-sidebar-density="compact-panel"]) .chevron {
        opacity: 0;
      }
      :host([data-sidebar-density="compact-panel"]) .section-header.collapsible:hover .chevron,
      :host([data-sidebar-density="compact-panel"]) .toggle:focus-visible .chevron {
        opacity: 1;
      }
      :host([expanded="false"]) .chevron {
        opacity: 1 !important;
      }
      .action {
        display: flex;
        flex-shrink: 0;
        align-items: center;
        margin-inline-end: var(--lustrous-space-m);
      }
      .action[hidden] {
        display: none;
      }
      .body {
        display: flex;
        flex-direction: column;
      }
      :host([collapsible]) .body {
        display: grid;
        grid-template-rows: 1fr;
        transition: grid-template-rows 200ms cubic-bezier(0.2, 0, 0, 1);
      }
      :host([collapsible]) .body.folded {
        grid-template-rows: 0fr;
      }
      .inner {
        display: flex;
        flex-direction: column;
        min-height: 0;
      }
      .body.clip .inner {
        overflow: hidden;
      }
      :host([data-sidebar-density="mobile"]) section {
        margin-top: var(--lustrous-space-l);
      }
      :host([data-sidebar-density="mobile"]) .section-header {
        padding-inline: var(--lustrous-space-2xl) var(--lustrous-space-s);
        ${y("body-large")}
      }
      :host([data-sidebar-density="mobile"]) .section-header.collapsible {
        height: 44px;
        padding-inline: 0;
      }
      :host([data-sidebar-density="mobile"]) .toggle {
        padding-inline-start: var(--lustrous-space-2xl);
      }
      :host([data-sidebar-density="mobile"]) .chevron {
        opacity: 1;
      }
      :host([data-sidebar-density="mobile"]) .chevron svg {
        width: 24px;
        height: 24px;
      }
      :host([data-sidebar-density="mobile"]) .action {
        margin-inline-end: var(--lustrous-space-s);
      }
      @media ${R(O.shellMobile)} {
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) section {
          margin-top: var(--lustrous-space-l);
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .section-header {
          padding-inline: var(--lustrous-space-2xl) var(--lustrous-space-s);
          ${y("body-large")}
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .section-header.collapsible {
          height: 44px;
          padding-inline: 0;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .toggle {
          padding-inline-start: var(--lustrous-space-2xl);
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .chevron svg {
          width: 24px;
          height: 24px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .action {
          margin-inline-end: var(--lustrous-space-s);
        }
      }
      @media (prefers-reduced-motion: reduce) {
        :host,
        :host([data-sidebar-collapsed]),
        .chevron,
        :host([collapsible]) .body {
          transition: none;
        }
      }
    `]}get isHeaderSticky(){return this.hasHeaderReplacement&&this.stickyHeaderReplacement&&!this.sidebarCollapsed}syncLightDomSlots(){this.hasAction=us(this,"action",!0),this.hasHeaderReplacement=us(this,"header-replacement")}clearScrollBoxSticky(t){!!1&&t?.isConnected&&t.dispatchEvent(new CustomEvent(Xe,{detail:{active:!1,source:this}}))}clearStickySlotObservers(){for(let t of this.observedSlotTargets)t.removeEventListener("slotchange",this.onAncestorSlotChange);this.observedSlotTargets.clear()}syncStickySlotObservers(){if(!this.isConnected||!this.stickyHeaderReplacement&&!this.lastStickyStart){this.clearStickySlotObservers();return}let t=new Set,e=this;for(;e;)if(e instanceof Element){if(e.assignedSlot&&t.add(e.assignedSlot),e!==this){if(e.shadowRoot&&t.add(e.shadowRoot),e.namespaceURI==="http://www.w3.org/1999/xhtml"&&typeof e.localName=="string"&&e.localName.includes("-")&&typeof customElements<"u"&&!customElements.get(e.localName)){let i=e.localName;this.awaitedWrapperTags.has(i)||(this.awaitedWrapperTags.add(i),customElements.whenDefined(i).then(()=>{this.isConnected&&this.hasUpdated&&(this.stickyHeaderReplacement||this.lastStickyStart)&&this.syncStickyStart()},()=>{}))}if(e instanceof hs||e instanceof HTMLElement&&e.tagName==="LUSTROUS-SCROLLABLE-BOX"&&!Na(e))break}e=e.assignedSlot??e.parentNode}else if(e instanceof ShadowRoot)e=e.host;else break;for(let i of this.observedSlotTargets)t.has(i)||(i.removeEventListener("slotchange",this.onAncestorSlotChange),this.observedSlotTargets.delete(i));for(let i of t)this.observedSlotTargets.has(i)||(i.addEventListener("slotchange",this.onAncestorSlotChange),this.observedSlotTargets.add(i))}syncStickyStart(t=!1){if(!1)return;let e=this.scrollArea,i=this.scrollBox,r=this.lastStickyStart,o=this.isConnected?Do(this):void 0,n=this.isConnected?Ra(this):void 0;if(this.isConnected&&(!this.arrivedWithShadowRoot||this.hasHydrated)){let g=Tr(this);g!==this.sidebar&&(this.sidebar?.unregisterPart(this),this.sidebar=g,g?g.registerPart(this):Lr(this))}let l=e!==o,h=i!==n,p=this.isConnected&&this.isHeaderSticky&&!!(o||n),m=t||p!==r||p&&(l||h);this.scrollArea=o,this.scrollBox=n,this.lastStickyStart=p,this.toggleAttribute(ao,p),r&&(l&&e&&e.setSectionStickyStart(this,!1),h&&i&&this.clearScrollBoxSticky(i)),m&&(this.scrollArea?.setSectionStickyStart(this,p),p||this.clearScrollBoxSticky(this.scrollBox),this.scrollBox&&cr(this,p)),this.syncStickySlotObservers()}connectedCallback(){super.connectedCallback();let t=Do(this),e=Ra(this);this.lastStickyStart&&(this.scrollArea&&this.scrollArea!==t&&this.scrollArea.setSectionStickyStart(this,!1),this.scrollBox&&this.scrollBox!==e&&this.clearScrollBoxSticky(this.scrollBox)),this.scrollArea=t,this.scrollBox=e,this.hasUpdated&&(this.syncLightDomSlots(),this.syncStickyStart(!0))}disconnectedCallback(){super.disconnectedCallback(),clearTimeout(this.clipTimer),this.clearStickySlotObservers();let t=this.scrollArea,e=this.scrollBox;this.scrollArea=void 0,this.scrollBox=void 0,this.lastStickyStart&&(this.lastStickyStart=!1,t?.setSectionStickyStart(this,!1),this.removeAttribute(ao),this.clearScrollBoxSticky(e),cr(this,!1))}willUpdate(t){super.willUpdate(t),!!1&&this.isConnected&&!this.hasAttribute("defer-hydration")&&(!this.hasUpdated&&!this.arrivedWithShadowRoot?this.syncLightDomSlots():this.hasUpdated&&(t.has("collapsible")||t.has("hasHeaderReplacement")&&t.get("hasHeaderReplacement")===!0&&!this.hasHeaderReplacement)&&(this.hasAction=us(this,"action",!0)));let e=this.hasHeaderReplacement||this.expanded;(t.has("expanded")||t.has("collapsible")||t.has("hasHeaderReplacement"))&&(clearTimeout(this.clipTimer),this.collapsible?e?this.prevEffectiveExpanded===!1&&typeof window<"u"?(this.clip=!0,this.clipTimer=setTimeout(()=>{this.clip=!1},220)):this.clip=!1:this.clip=!0:this.clip=!1),this.prevEffectiveExpanded=e}firstUpdated(t){if(super.firstUpdated(t),!!1&&this.isConnected&&!this.arrivedWithShadowRoot&&!this.hasAttribute("defer-hydration")){let e=this.renderRoot.querySelector('slot[name="action"]');e&&(this.hasAction=e.assignedElements({flatten:!0}).length>0);let i=this.renderRoot.querySelector('slot[name="header-replacement"]');i&&(this.hasHeaderReplacement=ce(i))}}updated(t){super.updated(t),this.syncStickyStart()}toggle(){let t=!this.expanded,e=new CustomEvent("lustrous-toggle",{detail:{open:t},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(e)&&(this.expanded=t)}renderAction(){return d`<slot name="action" @slotchange=${this.onActionSlotChange}></slot>`}render(){let t=this.hasHeaderReplacement||this.expanded,e=this.collapsible&&!t,i=this.isHeaderSticky,r=this.collapsible?d`<div class="section-header collapsible">
          <button
            part="toggle"
            class="toggle focus-ring"
            type="button"
            aria-expanded=${this.expanded?"true":"false"}
            aria-controls="body"
            aria-label=${this.toggleLabel||(this.heading?`Toggle ${this.heading}`:c)}
            @click=${()=>this.toggle()}
          >
            <span id="h" class="title">${this.heading}</span>
            <span class="chevron" aria-hidden="true">${Nt(this.expanded,"s","end")}</span>
          </button>
          <span class="action" ?hidden=${!this.hasAction}>${this.renderAction()}</span>
        </div>`:d`<div class="section-header" ?hidden=${!this.heading&&!this.hasAction}>
          <span id="h">${this.heading}</span>
          ${this.renderAction()}
        </div>`;return d`<div
      class="collapse-inner"
      ?inert=${this.sidebarCollapsed}
      aria-hidden=${this.sidebarCollapsed?"true":c}
    >
      <section
        class=${i?"sticky-header":""}
        aria-labelledby=${!this.hasHeaderReplacement&&this.heading?"h":c}
        ?inert=${this.sidebarCollapsed}
      >
        <div class="header-replacement ${i?"sticky":""}" ?hidden=${!this.hasHeaderReplacement}>
          <slot name="header-replacement" @slotchange=${this.onHeaderReplacementSlotChange}></slot>
        </div>
        ${this.hasHeaderReplacement?c:r}
        <div part="body" id="body" class="body ${e?"folded":""} ${this.clip?"clip":""}" ?inert=${e}>
          <div class="inner"><slot></slot></div>
        </div>
      </section>
    </div>`}};w([a()],te.prototype,"heading",void 0);w([a({type:Boolean,reflect:!0})],te.prototype,"collapsible",void 0);w([a({reflect:!0,converter:{fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"}})],te.prototype,"expanded",void 0);w([a({attribute:"toggle-label"})],te.prototype,"toggleLabel",void 0);w([a({type:Boolean,reflect:!0,attribute:"sticky-header-replacement"})],te.prototype,"stickyHeaderReplacement",void 0);w([x()],te.prototype,"hasAction",void 0);w([x()],te.prototype,"hasHeaderReplacement",void 0);w([x()],te.prototype,"clip",void 0);te=w([b("lustrous-sidebar-section")],te);var ps=class extends It{constructor(){super(...arguments),this.heading="",this.description="",this.liveText="",this.hasHeadingSlot=!1,this.onHeadingSlotChange=t=>{if(!this.isConnected)return;let e=ze(this,t,'slot[name="heading"]');e&&(this.hasHeadingSlot=ce(e))}}static{this.styles=[k,Yt,f`
      :host {
        display: grid;
        grid-template-columns: minmax(0, 1fr);
        flex-shrink: 0;
        grid-template-rows: 1fr;
        opacity: 1;
        pointer-events: auto;
        visibility: inherit;
        transition:
          grid-template-rows var(--lustrous-duration-medium300) var(--lustrous-easing-standard),
          opacity var(--lustrous-motion-fade),
          visibility 0s 0s;
      }
      :host([data-sidebar-collapsed]) {
        grid-template-rows: 0fr;
        opacity: 0;
        pointer-events: none;
        visibility: hidden;
        transition:
          grid-template-rows var(--lustrous-duration-medium300) var(--lustrous-easing-standard),
          opacity var(--lustrous-motion-fade),
          visibility 0s var(--lustrous-duration-short150);
      }
      .collapse-inner {
        min-height: 0;
        overflow: clip;
      }
      .message {
        display: flex;
        align-items: flex-start;
        gap: var(--lustrous-space-m);
        box-sizing: border-box;
        width: calc(var(--_lustrous-sidebar-width, 272px) - 20px);
        margin-inline: 10px;
        padding: var(--lustrous-space-s);
        overflow: hidden;
        white-space: normal;
        ${y("body-small")}
      }
      :host([data-sidebar-density="compact-panel"]) .message {
        width: auto;
        padding: var(--lustrous-space-s) var(--lustrous-space-m);
      }
      bdi {
        display: inline;
      }
      .icon {
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: center;
        width: 20px;
        height: 18px;
      }
      .icon[hidden],
      .heading[hidden],
      .description[hidden] {
        display: none;
      }
      .text {
        display: flex;
        flex-direction: column;
        flex-grow: 1;
        min-width: 0;
      }
      .description {
        color: var(--lustrous-text-muted);
      }
      @media (prefers-reduced-motion: reduce) {
        :host,
        :host([data-sidebar-collapsed]) {
          transition: none;
        }
      }
    `]}syncLightDomSlots(){this.hasHeadingSlot=us(this,"heading")}connectedCallback(){super.connectedCallback(),this.hasUpdated&&this.syncLightDomSlots()}disconnectedCallback(){super.disconnectedCallback(),clearTimeout(this.liveTimer)}willUpdate(t){super.willUpdate(t),!!1&&!this.hasUpdated&&!this.arrivedWithShadowRoot&&this.isConnected&&!this.hasAttribute("defer-hydration")&&this.syncLightDomSlots()}firstUpdated(t){if(super.firstUpdated(t),!!1&&this.isConnected&&!this.arrivedWithShadowRoot&&!this.hasAttribute("defer-hydration")){let e=this.renderRoot.querySelector('slot[name="heading"]');e&&(this.hasHeadingSlot=ce(e))}}updated(t){super.updated(t),t.has("announcement")&&(clearTimeout(this.liveTimer),this.announcement===void 0?this.liveText="":this.liveTimer=setTimeout(()=>{this.liveText=this.announcement??""},100))}render(){return d`<div
      class="collapse-inner"
      ?inert=${this.sidebarCollapsed}
      aria-hidden=${this.sidebarCollapsed?"true":c}
    >
      <div class="message">
        ${this.announcement!==void 0?d`<span class="sr-only" role="status">${this.liveText}</span>`:c}
        <span part="icon" class="icon" ?hidden=${!this.icon} aria-hidden="true"
          >${this.icon?E(this.icon,"s"):c}</span
        >
        <div part="text" class="text" ?inert=${this.sidebarCollapsed}>
          <div class="heading" ?hidden=${!this.heading&&!this.hasHeadingSlot}>
            <slot name="heading" @slotchange=${this.onHeadingSlotChange}>${Oa(this.heading)}</slot>
          </div>
          <div class="description" ?hidden=${!this.description}>${Oa(this.description)}</div>
          <slot></slot>
        </div>
      </div>
    </div>`}};w([a({reflect:!0})],ps.prototype,"icon",void 0);w([a()],ps.prototype,"heading",void 0);w([a()],ps.prototype,"description",void 0);w([a()],ps.prototype,"announcement",void 0);w([x()],ps.prototype,"liveText",void 0);w([x()],ps.prototype,"hasHeadingSlot",void 0);ps=w([b("lustrous-sidebar-message")],ps);var Ia=class extends It{static{this.styles=[k,f`
      :host {
        display: flex;
        flex-direction: column;
        flex-shrink: 0;
        gap: var(--lustrous-space-xs);
        width: 100%;
        padding-block: var(--lustrous-space-s);
      }
      :host([data-sidebar-density="compact-panel"]) {
        padding-inline: 0;
        padding-bottom: var(--lustrous-space-m);
      }
      :host([data-sidebar-density="mobile"]) {
        padding-inline: 12px 10px;
        padding-bottom: 14px;
      }
      @media ${R(O.shellMobile)} {
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) {
          padding-inline: 12px 10px;
          padding-bottom: 14px;
        }
      }
    `]}render(){return d`<slot></slot>`}};Ia=w([b("lustrous-sidebar-footer")],Ia);var Ba=28,Oo=28,Ps=36,kd=20,Cd=16,_o=4,Pa=6,Ad=150,Ed=128,B=class extends It{constructor(){super(...arguments),this.label="",this.active=!1,this.disabled=!1,this.pending=!1,this.hasPendingIcon=!1,this.pinned=!1,this.pinnedLabel="Pinned",this.badge=!1,this.badgeLabel="",this.pillBadge="",this.badgePlacement="trailing",this.badgeSize="default",this.badgeVariant="default",this.editing=!1,this.maxEditLength=Ed,this.itemsOpenOnHover=!1,this.meta="",this.actionsLabel="More options for {label}",this.nestOpen=!1,this.actionsOpen=!1,this.hasOpenedActionsMenu=!1,this.actionsInitialFocus="popup",this.hasBadgeSlot=!1,this.hasLeadingSlot=!1,this.editDraft="",this.notifiedActionsOpen=!1,this.notifiedItemsOpen=!1,this.editBaseline="",this.editHasEdited=!1,this.editSettled=!1,this.editSelectedInitial=!1,this.wasEditing=!1,this.shouldRestoreRowFocus=!1,this.editEscapeShortcut=new As(this,{keys:"Escape",enabled:!1,allowInInput:!0,phase:"capture",priority:1,onTrigger:()=>this.cancelEdit()}),this.onBadgeSlotChange=t=>{if(!this.isConnected)return;let e=ze(this,t,'slot[name="badge"]');e&&(this.hasBadgeSlot=ce(e))},this.onLeadingSlotChange=t=>{if(!this.isConnected)return;let e=ze(this,t,'slot[name="leading"]');e&&(this.hasLeadingSlot=ce(e))},this.onActionsOpenChange=t=>{if(t.target!==t.currentTarget)return;t.stopPropagation();let e=t;if(!e.detail.open){let i=e.detail.sourceEvent,r=e.detail.reason==="outside-press"&&(!(i instanceof MouseEvent)||i.button===0)&&this.isEventOnOverflow(i?.target,i),o=i&&"relatedTarget"in i?i.relatedTarget:null,n=e.detail.reason==="focus-out"&&this.isEventOnOverflow(o);if(r||n){e.preventDefault();return}}this.setActionsOpen(e.detail.open)},this.onOverflowClick=t=>{this.hasEffectiveActions&&!this.isInlineEditing&&this.actionsOpen?this.setActionsOpen(!1):(this.actionsInitialFocus=t.detail===0?"first":"popup",this.setActionsOpen(!0))},this.onOverflowKeydown=t=>{if(this.hasEffectiveActions&&!this.isInlineEditing&&this.actionsOpen){t.key==="Escape"&&(t.preventDefault(),t.stopPropagation(),this.setActionsOpen(!1),this.overflowBtn?.focus({preventScroll:!0}));return}t.key==="ArrowDown"?(t.preventDefault(),this.actionsInitialFocus="first",this.setActionsOpen(!0)):t.key==="ArrowUp"&&(t.preventDefault(),this.actionsInitialFocus="last",this.setActionsOpen(!0))}}static{this.shadowRootOptions={...S.shadowRootOptions,delegatesFocus:!0}}static{this.styles=[k,Q,ft,f`
      :host {
        display: block;
        flex-shrink: 0;
      }
      lustrous-tooltip.row-tip {
        display: block;
        flex: 1 1 auto;
        min-width: 0;
        width: 100%;
      }
      lustrous-tooltip.badge {
        display: inline-flex;
      }
      .shell {
        position: relative;
        min-width: 0;
        display: flex;
        align-items: center;
        margin-inline: 10px;
      }
      :host(:not([disabled]):not([as="div"])) .shell:hover .row::after {
        opacity: 1;
      }
      lustrous-menu.nest {
        display: block;
        width: 100%;
      }
      .row {
        all: unset;
        box-sizing: border-box;
        position: relative;
        isolation: isolate;
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-m);
        width: 100%;
        height: 36px;
        padding-inline: 8px;
        border-radius: var(--lustrous-radius-full);
        color: var(--lustrous-color-on-surface);
        text-decoration: none;
        cursor: pointer;
        transition:
          padding-inline ${Pi},
          background-color 150ms ease;
      }
      .row.focus-ring:focus-visible {
        outline-offset: -3px;
      }
      .row.reserve {
        padding-inline-end: var(--_lustrous-reserve);
      }
      :host([data-sidebar-collapsed]) .row {
        padding-inline: 8px;
      }
      .row.active,
      .row.nest-open {
        background-color: var(--lustrous-color-surface-dim);
      }
      .row.non-interactive {
        cursor: default;
      }
      :host([disabled]) .row {
        opacity: 0.5;
        cursor: not-allowed;
      }
      :host([disabled]) .row::after {
        opacity: 0;
      }
      .icon {
        position: relative;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        width: 20px;
        height: 20px;
      }
      .icon.muted {
        color: var(--lustrous-text-muted);
      }
      .leading {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
      }
      .leading[hidden] {
        display: none;
      }
      .label-track {
        display: flex;
        align-items: center;
        flex: 1 1 auto;
        min-width: 0;
        gap: var(--lustrous-space-m);
      }
      .label-track.inline {
        gap: var(--lustrous-space-s);
      }
      .label-track.inline .label {
        flex: 0 1 auto;
      }
      .collapsed-unread {
        position: absolute;
        top: -4px;
        inset-inline-end: -4px;
        z-index: 1;
      }
      .label,
      .meta,
      .pill-badge {
        overflow: hidden;
        white-space: nowrap;
        transition: opacity 150ms ease;
      }
      .pill-badge {
        display: inline-flex;
        align-items: center;
        flex-shrink: 0;
        overflow: visible;
      }
      .pill-badge[hidden] {
        display: none;
      }
      .label {
        flex: 1 1 auto;
        min-width: 0;
        text-overflow: ellipsis;
        ${y("body-small")}
      }
      .row.active .label {
        ${y("body-small-emphasized")}
      }
      .meta {
        flex-shrink: 0;
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }
      .glimmer {
        display: block;
        width: 72%;
        height: 12px;
        border-radius: var(--lustrous-radius-xs);
        background: linear-gradient(
          90deg,
          var(--lustrous-color-surface-container) 0%,
          var(--lustrous-color-surface-container-high) 50%,
          var(--lustrous-color-surface-container) 100%
        );
        background-size: 200% 100%;
        animation: lustrous-sidebar-shimmer 1.4s ease-in-out infinite;
      }
      .glimmer.pending-icon {
        width: 100%;
        height: 100%;
        border-radius: var(--lustrous-radius-full);
      }
      @keyframes lustrous-sidebar-shimmer {
        from {
          background-position: 200% 0;
        }
        to {
          background-position: -200% 0;
        }
      }
      .edit-frame {
        box-sizing: border-box;
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-m);
        width: 100%;
        height: 36px;
        padding-inline: 11px;
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-surface-bright);
        border: 1px solid var(--lustrous-color-outline);
        outline: 2px solid transparent;
        outline-offset: -2px;
        cursor: text;
      }
      :host([data-sidebar-tone="surface"]) .edit-frame {
        background-color: var(--lustrous-color-surface);
      }
      .edit-frame:focus-within {
        border-color: var(--lustrous-color-primary);
        outline-color: var(--lustrous-color-primary);
      }
      .edit-input {
        all: unset;
        user-select: text;
        -webkit-user-select: text;
        box-sizing: border-box;
        flex: 1 1 auto;
        min-width: 0;
        width: 100%;
        color: var(--lustrous-color-on-surface);
        caret-color: currentColor;
        ${y("body-small")}
      }
      :host([data-sidebar-collapsed]) .label,
      :host([data-sidebar-collapsed]) .pill-badge,
      :host([data-sidebar-collapsed]) .meta {
        opacity: 0;
        pointer-events: none;
      }
      .trailing {
        position: absolute;
        top: 0;
        bottom: 0;
        inset-inline-end: ${_o}px;
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-xs);
        opacity: 1;
        pointer-events: inherit;
        visibility: inherit;
        transition:
          opacity 150ms ease,
          visibility 0s 0s;
      }
      .trailing.passthrough {
        pointer-events: none;
      }
      :host([data-sidebar-collapsed]) .trailing {
        opacity: 0;
        pointer-events: none;
        visibility: hidden;
        transition:
          opacity 150ms ease,
          visibility 0s 150ms;
      }
      .trailing.editing-hidden {
        opacity: 0;
        pointer-events: none;
        visibility: hidden;
      }
      .slot {
        position: relative;
        display: flex;
        align-items: center;
        justify-content: center;
        width: ${Ba}px;
        height: 100%;
      }
      .badge {
        transition: opacity 150ms ease;
      }
      lustrous-badge-indicator.labelled {
        pointer-events: auto;
      }
      .status {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
      }
      .status.needs-input {
        color: var(--lustrous-color-error);
      }
      .status.in-progress {
        color: var(--lustrous-color-on-surface);
      }
      .slot .badge,
      .slot .pin {
        position: absolute;
      }
      .pin {
        display: inline-flex;
        transition: opacity 150ms ease;
      }
      .overflow {
        opacity: 0;
        transition: opacity 150ms ease;
      }
      .shell.has-actions:hover .overflow,
      .shell.has-actions:focus-within .overflow,
      .shell.actions-open .overflow {
        opacity: 1;
      }
      .shell.has-actions:hover .swap,
      .shell.has-actions:focus-within .swap,
      .shell.actions-open .swap {
        opacity: 0;
      }
      :host([data-sidebar-density="compact-panel"]:not([data-sidebar-collapsed])) .row {
        height: 40px;
        border-radius: var(--lustrous-radius-s);
        padding-inline-start: 12px;
      }
      :host([data-sidebar-density="compact-panel"]:not([data-sidebar-collapsed])) .row:not(.reserve) {
        padding-inline-end: 12px;
      }
      :host([data-sidebar-density="compact-panel"]) .label {
        ${y("body-large")}
      }
      :host([data-sidebar-density="compact-panel"]) .row.active .label {
        ${y("body-large-emphasized")}
      }
      :host([data-sidebar-density="compact-panel"]) .edit-frame {
        height: 40px;
        border-radius: var(--lustrous-radius-s);
        padding-inline: 11px;
      }
      :host([data-sidebar-density="compact-panel"]) .edit-input {
        ${y("body-large")}
      }
      :host([data-sidebar-density="compact-panel"]) .trailing {
        inset-inline-end: ${Pa}px;
      }
      :host([data-sidebar-density="compact-panel"]) .slot {
        width: ${Oo}px;
      }
      :host([data-sidebar-density="compact-panel"]) .overflow,
      :host([data-sidebar-density="compact-panel"]) .overflow::part(button) {
        width: ${Oo}px;
        height: ${Oo}px;
      }
      :host([data-sidebar-density="mobile"]) .row {
        height: 44px;
        gap: var(--lustrous-space-m);
      }
      :host([data-sidebar-density="mobile"]:not([data-sidebar-collapsed])) .row {
        padding-inline-start: 16px;
      }
      :host([data-sidebar-density="mobile"]:not([data-sidebar-collapsed])) .row:not(.reserve) {
        padding-inline-end: 16px;
      }
      :host([data-sidebar-density="mobile"]) .icon,
      :host([data-sidebar-density="mobile"]) .icon svg {
        width: 24px;
        height: 24px;
      }
      :host([data-sidebar-density="mobile"]) .label {
        ${y("body-large")}
      }
      :host([data-sidebar-density="mobile"]) .row.active .label {
        ${y("body-large-emphasized")}
      }
      :host([data-sidebar-density="mobile"]) .edit-frame {
        height: 44px;
        padding-inline: 15px;
      }
      :host([data-sidebar-density="mobile"]) .edit-input {
        ${y("body-large")}
      }
      :host([data-sidebar-density="mobile"]) .trailing {
        inset-inline-end: 0;
      }
      :host([data-sidebar-density="mobile"]) .slot {
        width: ${Ps}px;
      }
      :host([data-sidebar-density="mobile"]) .overflow,
      :host([data-sidebar-density="mobile"]) .overflow::part(button) {
        --_lustrous-compact-s-min-target: 0px;
        width: ${Ps}px;
        height: ${Ps}px;
      }
      :host([data-sidebar-density="mobile"]) .shell.has-actions .overflow {
        opacity: 1;
      }
      :host([data-sidebar-density="mobile"]) .shell.has-actions .swap {
        opacity: 0;
      }
      @media ${R(O.shellMobile)} {
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .row {
          height: 44px;
          gap: var(--lustrous-space-m);
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"]):not([data-sidebar-collapsed])) .row {
          padding-inline-start: 16px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"]):not([data-sidebar-collapsed])) .row:not(.reserve) {
          padding-inline-end: 16px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .icon,
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .icon svg {
          width: 24px;
          height: 24px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .label {
          ${y("body-large")}
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .row.active .label {
          ${y("body-large-emphasized")}
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .edit-frame {
          height: 44px;
          padding-inline: 15px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .edit-input {
          ${y("body-large")}
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .trailing {
          inset-inline-end: 0;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .slot {
          width: ${Ps}px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .overflow,
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .overflow::part(button) {
          --_lustrous-compact-s-min-target: 0px;
          width: ${Ps}px;
          height: ${Ps}px;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .shell.has-actions .overflow {
          opacity: 1;
        }
        :host(:not([data-sidebar-density="compact-panel"]):not([data-sidebar-density="mobile"])) .shell.has-actions .swap {
          opacity: 0;
        }
      }
      @media (prefers-reduced-motion: reduce) {
        .row,
        .trailing,
        :host([data-sidebar-collapsed]) .trailing,
        .glimmer {
          transition: none;
          animation: none;
        }
      }
      @media (forced-colors: active) {
        .row.active,
        .row.nest-open {
          border: 1px solid Highlight;
        }
        .edit-frame {
          border-color: ButtonBorder;
        }
        .edit-frame:focus-within {
          border-color: Highlight;
          outline-color: Highlight;
        }
        .status.needs-input {
          color: Highlight;
        }
        .status.in-progress {
          color: CanvasText;
        }
      }
    `]}static get observedAttributes(){return[...super.observedAttributes,"role"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),t==="role"&&e!==i&&this.requestUpdate()}get isNonInteractive(){return this.as==="div"}get isInlineEditing(){return!this.isNonInteractive&&this.editing&&!this.sidebarCollapsed}get hasEffectiveActions(){return!this.isNonInteractive&&!!this.actions?.length&&!this.pending}get hasEffectiveNest(){return!this.isNonInteractive&&!!this.items?.length}syncLightDomSlots(){this.hasBadgeSlot=us(this,"badge"),this.hasLeadingSlot=us(this,"leading")}connectedCallback(){super.connectedCallback(),this.hasUpdated&&this.syncLightDomSlots()}disconnectedCallback(){super.disconnectedCallback(),this.nestOpen=!1,this.actionsOpen=!1,this.actionsInitialFocus="popup",this.notifiedActionsOpen=!1,this.notifiedItemsOpen=!1}notifyPopupOpenChanges(){let t=this.hasEffectiveActions&&!this.isInlineEditing&&this.actionsOpen,e=this.hasEffectiveNest&&!this.isInlineEditing&&this.nestOpen;t!==this.notifiedActionsOpen&&(this.notifiedActionsOpen=t,this.dispatchEvent(new CustomEvent("lustrous-actions-open-change",{detail:{open:t},bubbles:!0,composed:!0}))),e!==this.notifiedItemsOpen&&(this.notifiedItemsOpen=e,this.dispatchEvent(new CustomEvent("lustrous-items-open-change",{detail:{open:e},bubbles:!0,composed:!0})))}setActionsOpen(t){let e=t&&this.hasEffectiveActions&&!this.isInlineEditing;e&&(this.hasOpenedActionsMenu=!0,this.nestOpen=!1),this.actionsOpen=e,e||(this.actionsInitialFocus="popup"),this.notifyPopupOpenChanges()}isEventOnOverflow(t,e){let i=this.overflowBtn;return i?t instanceof Node&&G(i,t)?!0:e&&typeof e.composedPath=="function"?e.composedPath().includes(i):!1:!1}onNestToggle(t){if(t.target!==t.currentTarget)return;t.stopPropagation();let e=t.detail.open&&this.hasEffectiveNest&&!this.isInlineEditing;this.nestOpen=e,e&&(this.actionsOpen=!1,this.actionsInitialFocus="popup"),this.notifyPopupOpenChanges()}onActionsToggle(t){t.target===t.currentTarget&&(t.stopPropagation(),this.setActionsOpen(t.detail.open))}onRowClick(t){(this.disabled||this.isNonInteractive)&&(t.preventDefault(),t.stopImmediatePropagation(),t.stopPropagation())}onEditFrameMouseDown(t){t.target!==this.editInputEl&&(t.preventDefault(),this.editInputEl?.focus({preventScroll:!0}))}onEditFocus(t){this.editSelectedInitial||(this.editSelectedInitial=!0,t.currentTarget.select())}onEditInput(t){let e=t.currentTarget;this.editHasEdited=!0;let i=_a(e.value,Math.max(0,this.maxEditLength));e.value!==i&&(e.value=i),this.editDraft=i}onEditKeydown(t){if(!(t.isComposing||t.keyCode===229)){if(t.key==="Escape"){t.preventDefault(),t.stopPropagation(),this.cancelEdit();return}t.key==="Enter"&&(t.preventDefault(),t.stopPropagation(),this.settleEdit(!0))}}onEditBlur(t){this.isInlineEditing&&(t.relatedTarget===null&&typeof document<"u"&&!document.hasFocus()||this.settleEdit(!1))}runEditExit(t,e){if(!this.editSettled){this.editSettled=!0,this.shouldRestoreRowFocus=t;try{e()}finally{this.editSettled=!1}}}settleEdit(t){this.runEditExit(t,()=>{let e=this.editDraft.trim(),i=this.editBaseline.trim();if(this.editHasEdited&&e.length>0&&e!==i){this.nestOpen=!1,this.actionsOpen=!1;let r=new CustomEvent("lustrous-edit-commit",{detail:{value:e},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(r)&&(this.editing=!1)}else{this.nestOpen=!1,this.actionsOpen=!1;let r=new CustomEvent("lustrous-edit-cancel",{bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(r)&&(this.editing=!1)}})}cancelEdit(){this.runEditExit(!0,()=>{this.nestOpen=!1,this.actionsOpen=!1;let t=new CustomEvent("lustrous-edit-cancel",{bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(t)&&(this.editing=!1)})}get badgeKind(){return this.badge===!0?"unread":this.badge||void 0}get leftBadge(){return!!this.badgeKind&&(this.pinned||this.effectiveMobile&&this.hasEffectiveActions)}trailingReserve(){let t=this.hasEffectiveActions,e=this.badgeKind;if(!(e||this.pinned||t))return 0;let i=this.effectiveMobile,r=this.effectiveCompactPanel,o=this.leftBadge?(e==="unread"?kd:Cd)+_o:0,n=i?0:r?Pa:_o,l=i?Ps:r?Oo:Ba;return n+o+l+_o}willUpdate(t){super.willUpdate(t);let e=this.isInlineEditing,i=t.has("href")&&t.get("href")!==void 0!=(this.href!==void 0),r=t.has("items")&&!!t.get("items")?.length!=!!this.items?.length;if(!!1&&this.isConnected&&!this.hasAttribute("defer-hydration")&&(!this.hasUpdated&&!this.arrivedWithShadowRoot||this.hasUpdated&&(this.wasEditing&&!e||i||t.has("as")||r))&&this.syncLightDomSlots(),this.prevSidebarCollapsed!==void 0&&this.prevSidebarCollapsed!==this.sidebarCollapsed&&(this.nestOpen=!1,this.actionsOpen=!1),this.prevSidebarCollapsed=this.sidebarCollapsed,this.hasEffectiveActions||(this.actionsOpen=!1,this.hasOpenedActionsMenu=!1),this.hasEffectiveNest||(this.nestOpen=!1),e&&!this.wasEditing){let n=Math.max(0,this.maxEditLength);this.editBaseline=_a(this.defaultEditValue??this.label,n),this.editDraft=this.editBaseline,this.editHasEdited=!1,this.editSettled=!1,this.editSelectedInitial=!1,this.nestOpen=!1,this.actionsOpen=!1}this.actionsOpen&&this.hasEffectiveActions&&!e?this.hasOpenedActionsMenu=!0:this.actionsInitialFocus!=="popup"&&(this.actionsInitialFocus="popup"),this.editEscapeShortcut.setEnabled(e);let o=this.trailingReserve();F(this,"--_lustrous-reserve",o?`${o}px`:void 0)}firstUpdated(t){if(super.firstUpdated(t),!!1&&this.isConnected&&!this.arrivedWithShadowRoot&&!this.hasAttribute("defer-hydration")){let e=this.renderRoot.querySelector('slot[name="badge"]');e&&(this.hasBadgeSlot=ce(e));let i=this.renderRoot.querySelector('slot[name="leading"]');i&&(this.hasLeadingSlot=ce(i))}}updated(t){super.updated(t);let e=this.isInlineEditing;if(e&&!this.wasEditing){this.wasEditing=!0;let i=this.editInputEl;this.actionsMenu&&(this.actionsMenu.returnFocus=i??null),!!this.actionsMenu?.shadowRoot?.querySelector(".menu:popover-open")&&this.actionsMenu?(this.actionsMenu.open=!1,this.actionsMenu.updateComplete.then(()=>{this.isInlineEditing&&this.editInputEl?.isConnected&&(this.shadowRoot?.activeElement!==this.editInputEl&&this.editInputEl.focus({preventScroll:!0}),this.editInputEl.select(),this.editSelectedInitial=!0)})):i&&(i.focus({preventScroll:!0}),i.select(),this.editSelectedInitial=!0)}else if(!e&&this.wasEditing&&(this.wasEditing=!1,this.actionsMenu&&(this.actionsMenu.returnFocus=null),this.shouldRestoreRowFocus)){this.shouldRestoreRowFocus=!1;let i=()=>{!this.isInlineEditing&&!this.sidebarCollapsed&&this.rowEl?.isConnected&&(this.rowEl.focus({preventScroll:!0}),this.shadowRoot?.activeElement!==this.rowEl&&requestAnimationFrame(()=>{!this.isInlineEditing&&!this.sidebarCollapsed&&this.rowEl?.isConnected&&this.rowEl.focus({preventScroll:!0})}))};this.rowTip?this.rowTip.updateComplete.then(i):i()}this.rowTip&&(this.rowTip.truncationTarget=this.sidebarCollapsed?null:this.labelEl??null,this.rowTip.anchor=this.rowEl??null),this.notifyPopupOpenChanges()}renderBadge(t,e){let i=this.badgeLabel,r=i?"":`badge ${e}`,o=t==="unread"?d`<lustrous-badge-indicator class="${r} ${i?"labelled":""}"></lustrous-badge-indicator>`:d`<span class="status ${t} ${r}" aria-hidden="true"
            >${t==="needs-input"?E("flag","xs"):d`<lustrous-spinner size="xs" speed="slow" tone="default"></lustrous-spinner>`}</span
          >`;return i?d`<lustrous-tooltip class="badge ${e}" content=${i}>${o}</lustrous-tooltip>`:o}renderInlineEdit(t){let e=oe(this.editDraft),i=Math.max(0,this.maxEditLength);return d`<div class="edit-frame" @mousedown=${this.onEditFrameMouseDown}>
      ${this.icon?d`<span class="icon" aria-hidden="true">${E(this.icon,t?"m":"s")}</span>`:c}
      <input
        part="edit-input"
        class="edit-input"
        type="text"
        autocomplete="off"
        enterkeyhint="done"
        maxlength=${i}
        aria-label=${this.editInputLabel??`Rename ${this.label}`}
        dir=${e==="neutral"?c:e}
        .value=${this.editDraft}
        @focus=${this.onEditFocus}
        @input=${this.onEditInput}
        @keydown=${this.onEditKeydown}
        @blur=${this.onEditBlur}
      />
    </div>`}render(){let t=this.isNonInteractive,e=this.isInlineEditing,i=this.hasEffectiveActions,r=this.hasEffectiveNest,o=i&&!e&&this.actionsOpen,n=r&&!e&&this.nestOpen,l=this.badgeKind,h=l&&this.leftBadge,p=l&&!this.leftBadge,m=this.effectiveMobile,g=!!l||this.pinned||i,v=i||!!(this.badgeLabel&&(h||p)),$=this.trailingReserve(),C=!this.pending&&(!!this.pillBadge||this.hasBadgeSlot),T=C&&this.badgePlacement==="inline",D=this.pillBadge&&!this.hasBadgeSlot&&!this.pending&&!this.sidebarCollapsed?this.pillBadge:void 0,q=[this.pinned?this.pinnedLabel:void 0,l&&this.badgeLabel?this.badgeLabel:void 0,D].filter(Ja=>!!Ja).join(", "),lt=q?"badge-desc":c,vt=e||n||!this.sidebarCollapsed&&(m||this.pending||o||this.itemsOpenOnHover&&r),ke=Zt(oe(this.label)),Us=this.label?d`<bdi dir=${ke}>${Le(this.label,ke)}</bdi>`:this.label,Vs=this.icon?d`<span class="icon ${this.pending?"muted":""}">${E(this.icon,"s")}</span>`:this.pending&&this.hasPendingIcon?d`<span class="icon"><span part="pending-icon" class="glimmer pending-icon" aria-hidden="true"></span></span>`:c,je=d`
      ${Vs}
      <span class="leading" aria-hidden="true" ?hidden=${this.sidebarCollapsed||!this.hasLeadingSlot}>
        <slot name="leading" @slotchange=${this.onLeadingSlotChange}></slot>
      </span>
      <span class="label-track ${T?"inline":""}">
        <span class="label"
          >${this.pending?d`<span part="glimmer" class="glimmer" aria-hidden="true"></span>`:Us}</span
        >
        <span
          class="pill-badge"
          ?hidden=${!C}
          aria-hidden=${this.pillBadge&&!this.hasBadgeSlot?"true":c}
        >
          <slot name="badge" @slotchange=${this.onBadgeSlotChange}>
            ${this.pillBadge?d`<lustrous-badge size=${this.badgeSize} variant=${this.badgeVariant}>${this.pillBadge}</lustrous-badge>`:c}
          </slot>
        </span>
      </span>
      ${this.meta?d`<span class="meta" aria-hidden="true">${this.meta}</span>`:c}
      ${this.sidebarCollapsed&&l==="unread"&&!this.pending?d`<lustrous-badge-indicator class="collapsed-unread"></lustrous-badge-indicator>`:c}
    `,Ue=this.pending?"true":c,Fi=`row state-layer focus-ring ${this.active?"active":""} ${n?"nest-open":""} ${$&&!this.sidebarCollapsed?"reserve":""}`,At=!t&&this.href===void 0&&!r&&this.pressed!==void 0?String(this.pressed):c,Ve=!t&&this.active&&At===c?"page":c,vs=r?"trigger":c,Nr=this.pending&&this.label?this.label:c,Za=this.pending&&this.label&&this.getAttribute("role")?this.label:c,zo=t?d`<div
          part="row"
          class="row non-interactive ${this.active?"active":""} ${$&&!this.sidebarCollapsed?"reserve":""}"
          data-pending=${Ue}
          aria-describedby=${lt}
          aria-label=${Za}
          @click=${this.onRowClick}
        >
          ${je}
        </div>`:this.href!==void 0&&!r?d`<a
            part="row"
            class=${Fi}
            href=${L(this.disabled?void 0:this.href)}
            target=${L(this.target)}
            data-pending=${Ue}
            aria-current=${Ve}
            aria-describedby=${lt}
            aria-disabled=${this.disabled?"true":c}
            aria-label=${Nr}
            role=${this.disabled?"link":c}
            @click=${this.onRowClick}
            >${je}</a
          >`:d`<button
            part="row"
            slot=${vs}
            class=${Fi}
            type="button"
            data-pending=${Ue}
            aria-current=${Ve}
            aria-pressed=${At}
            aria-describedby=${lt}
            ?disabled=${this.disabled}
            aria-label=${Nr}
            @click=${this.onRowClick}
          >
            ${je}
          </button>`,Xa=t?zo:d`<lustrous-tooltip
          class="row-tip"
          content=${this.label}
          side="right"
          delay="0"
          ?disabled=${vt}
          ?only-when-truncated=${!this.sidebarCollapsed}
          .truncationTarget=${this.sidebarCollapsed?null:this.labelEl??null}
          .anchor=${this.rowEl??null}
        >
          ${r?d`<lustrous-menu
                class="nest"
                side="inline-end"
                align="start"
                max-height="available"
                label=${this.label}
                ?open=${n}
                .items=${this.items??[]}
                ?open-on-hover=${this.itemsOpenOnHover&&!this.sidebarCollapsed}
                hover-open-delay="0"
                hover-close-delay=${Ad}
                @lustrous-toggle=${this.onNestToggle}
                >${zo}</lustrous-menu
              >`:zo}
        </lustrous-tooltip>`,Fr=this.actionsLabel.replace("{label}",this.label);return d`<div class="shell ${i&&!e?"has-actions":""} ${o?"actions-open":""}">
      ${e?this.renderInlineEdit(m):Xa}
      ${g?d`<span
            class="trailing ${v?"":"passthrough"} ${e?"editing-hidden":""}"
            ?inert=${this.sidebarCollapsed||e}
            aria-hidden=${e?"true":c}
          >
            ${h?this.renderBadge(l,""):c}
            <span class="slot">
              ${p?this.renderBadge(l,"swap"):c}
              ${this.pinned?d`<span class="pin swap" aria-hidden="true">${E("pin","xs")}</span>`:c}
              ${i?d`<lustrous-icon-button
                      class="overflow"
                      size=${m?"s":"xs"}
                      icon=${m&&this.pinned&&!o?"pin":"moreVert"}
                      aria-haspopup="menu"
                      aria-expanded=${o?"true":"false"}
                      aria-label=${Fr}
                      @click=${this.onOverflowClick}
                      @keydown=${this.onOverflowKeydown}
                    ></lustrous-icon-button>
                    ${this.hasOpenedActionsMenu?d`<lustrous-menu
                          class="actions"
                          side="bottom"
                          align="start"
                          .anchor=${this.overflowBtn??null}
                          label=${Fr}
                          initial-focus-target=${this.actionsInitialFocus}
                          ?open=${o}
                          .returnFocus=${this.editInputEl??null}
                          .items=${this.actions??[]}
                          @lustrous-open-change=${this.onActionsOpenChange}
                          @lustrous-toggle=${this.onActionsToggle}
                        ></lustrous-menu>`:c}`:c}
            </span>
          </span>`:c}
      ${lt!==c?d`<span id="badge-desc" hidden>${q}</span>`:c}
    </div>`}};w([a({reflect:!0})],B.prototype,"as",void 0);w([a()],B.prototype,"label",void 0);w([a({reflect:!0})],B.prototype,"icon",void 0);w([a({type:Boolean,reflect:!0})],B.prototype,"active",void 0);w([a({reflect:!0,converter:{fromAttribute:s=>s===null?void 0:s!=="false",toAttribute:s=>s===void 0?null:s?"":"false"}})],B.prototype,"pressed",void 0);w([a({type:Boolean,reflect:!0})],B.prototype,"disabled",void 0);w([a({type:Boolean,reflect:!0})],B.prototype,"pending",void 0);w([a({type:Boolean,reflect:!0,attribute:"has-pending-icon"})],B.prototype,"hasPendingIcon",void 0);w([a({type:Boolean,reflect:!0})],B.prototype,"pinned",void 0);w([a({attribute:"pinned-label"})],B.prototype,"pinnedLabel",void 0);w([a({reflect:!0,converter:{fromAttribute:s=>s===null||s==="false"?!1:s===""||s==="true"?"unread":s,toAttribute:s=>s?s===!0||s==="unread"?"":String(s):null}})],B.prototype,"badge",void 0);w([a({attribute:"badge-label"})],B.prototype,"badgeLabel",void 0);w([a({attribute:"pill-badge"})],B.prototype,"pillBadge",void 0);w([a({reflect:!0,attribute:"badge-placement"})],B.prototype,"badgePlacement",void 0);w([a({reflect:!0,attribute:"badge-size"})],B.prototype,"badgeSize",void 0);w([a({reflect:!0,attribute:"badge-variant"})],B.prototype,"badgeVariant",void 0);w([a({type:Boolean,reflect:!0})],B.prototype,"editing",void 0);w([a({attribute:"default-edit-value"})],B.prototype,"defaultEditValue",void 0);w([a({type:Number,attribute:"max-edit-length"})],B.prototype,"maxEditLength",void 0);w([a({attribute:"edit-input-label"})],B.prototype,"editInputLabel",void 0);w([a({type:Boolean,attribute:"items-open-on-hover"})],B.prototype,"itemsOpenOnHover",void 0);w([a()],B.prototype,"meta",void 0);w([a({reflect:!0})],B.prototype,"href",void 0);w([a({reflect:!0})],B.prototype,"target",void 0);w([a({attribute:!1})],B.prototype,"items",void 0);w([a({attribute:!1})],B.prototype,"actions",void 0);w([a({attribute:"actions-label"})],B.prototype,"actionsLabel",void 0);w([x()],B.prototype,"nestOpen",void 0);w([x()],B.prototype,"actionsOpen",void 0);w([x()],B.prototype,"hasOpenedActionsMenu",void 0);w([x()],B.prototype,"actionsInitialFocus",void 0);w([x()],B.prototype,"hasBadgeSlot",void 0);w([x()],B.prototype,"hasLeadingSlot",void 0);w([x()],B.prototype,"editDraft",void 0);w([I("lustrous-tooltip.row-tip")],B.prototype,"rowTip",void 0);w([I(".label")],B.prototype,"labelEl",void 0);w([I("[part=row]")],B.prototype,"rowEl",void 0);w([I("[part=edit-input]")],B.prototype,"editInputEl",void 0);w([I("lustrous-icon-button.overflow")],B.prototype,"overflowBtn",void 0);w([I("lustrous-menu.actions")],B.prototype,"actionsMenu",void 0);B=w([b("lustrous-sidebar-item")],B);var za=class extends st{constructor(){super(...arguments),this.onSidebarChange=t=>{let e=t.detail;t.target?.localName!=="lustrous-sidebar"||!e?.collapsed||!this.open||(t.preventDefault(),this.requestClose("dismiss"))},this.onDrawerDefaultSlotChange=t=>{if(!this.isConnected)return;let e=ze(this,t,"slot:not([name])");e&&Xt(e.assignedElements({flatten:!0}))}}static{this.managesShortcutScope=!1}static{this.styles=[...[st.styles].flat(),f`
      .viewport {
        align-items: stretch;
        justify-content: flex-start;
        padding: 0;
      }
      dialog[open] .viewport,
      dialog[data-ending-style] .viewport,
      :host([full-screen]) dialog[open] .viewport,
      :host([full-screen]) dialog[data-ending-style] .viewport {
        animation: none;
      }
      dialog[open]::backdrop {
        animation-duration: 400ms;
        animation-timing-function: cubic-bezier(0.25, 0.8, 0.25, 1);
      }
      dialog[data-ending-style]::backdrop {
        animation-duration: var(--lustrous-duration-medium250);
        animation-timing-function: var(--lustrous-easing-standard-neutral);
      }
      .panel {
        box-sizing: border-box;
        display: flex;
        flex-direction: column;
        width: min(320px, 85vw);
        height: 100%;
        overflow: hidden;
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        pointer-events: auto;
      }
      dialog[open] .panel {
        animation: lustrous-drawer-in 400ms cubic-bezier(0.25, 0.8, 0.25, 1);
      }
      :host(:dir(rtl)) dialog[open] .panel {
        animation-name: lustrous-drawer-in-rtl;
      }
      dialog[data-ending-style] .panel {
        animation: lustrous-drawer-out var(--lustrous-duration-medium250) var(--lustrous-easing-standard-neutral)
          forwards;
        pointer-events: none;
      }
      :host(:dir(rtl)) dialog[data-ending-style] .panel {
        animation-name: lustrous-drawer-out-rtl;
      }
      @keyframes lustrous-drawer-in {
        from {
          transform: translateX(-100%);
        }
      }
      @keyframes lustrous-drawer-in-rtl {
        from {
          transform: translateX(100%);
        }
      }
      @keyframes lustrous-drawer-out {
        to {
          transform: translateX(-100%);
        }
      }
      @keyframes lustrous-drawer-out-rtl {
        to {
          transform: translateX(100%);
        }
      }
      ::slotted(lustrous-sidebar) {
        --_lustrous-sidebar-width: 100%;
        --_lustrous-sidebar-collapsed-width: 100%;
        flex: 1 1 auto;
        min-height: 0;
      }
      @media (prefers-reduced-motion: reduce) {
        dialog[open] .panel,
        :host(:dir(rtl)) dialog[open] .panel,
        dialog[data-ending-style] .panel,
        :host(:dir(rtl)) dialog[data-ending-style] .panel,
        dialog[open]::backdrop,
        dialog[data-ending-style]::backdrop {
          animation: none;
        }
      }
      @media (forced-colors: active) {
        .panel {
          border-inline-end: 1px solid CanvasText;
        }
      }
    `]}getEnterDurationMs(){return bt()?0:400}getExitDurationMs(){return bt()?0:250}connectedCallback(){super.connectedCallback(),this.addEventListener("lustrous-change",this.onSidebarChange)}disconnectedCallback(){super.disconnectedCallback(),this.removeEventListener("lustrous-change",this.onSidebarChange)}render(){return d`<slot name="trigger" @slotchange=${this.onTriggerSlotChange}></slot>
      <dialog
        part="dialog"
        role=${this.dialogRole}
        tabindex="-1"
        aria-modal=${this.open?"true":c}
        data-lustrous-shortcut-scope=""
        data-lustrous-sidebar-drawer=""
        data-lustrous-prose-direction-reset=""
        aria-label=${this.label||c}
        @cancel=${this.onCancel}
        @close=${this.onNativeClose}
        @pointerdown=${this.onPointerDown}
        @click=${this.onClick}
      >
        <div part="viewport" class="viewport">
          <div part="panel" class="panel"><slot @slotchange=${this.onDrawerDefaultSlotChange}></slot></div>
        </div>
      </dialog>`}};za=w([b("lustrous-sidebar-drawer")],za);var ut=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},zs,at=class extends S{constructor(){super(...arguments),this.open=!1,this.rootTag="aside",this.presentation="split",this.focusOnOpen=!1,this.side="inline-end",this.label="",this.border=!0,this.closeOnEscape=!0,this.scrollable=!0,this.scrim="both",this.liveMessage="",this.previousFocus=null,this.escapeOwnedByModal=!1,this.shortcutScope=new Tt(this,{active:!1}),this.onEscapeCapture=t=>{t.key==="Escape"&&(this.escapeOwnedByModal=this.open&&zs.modalOpen())},this.onDocumentKeydown=t=>{!this.open||!this.closeOnEscape||t.key!=="Escape"||t.defaultPrevented||this.escapeOwnedByModal||(this.presentation==="takeover"||this.focusInside())&&this.shortcutScope.canHandleEscape(t)&&this.requestClose(t)}}static{zs=this}static{this.styles=[k,Yt,f`
      :host {
        display: block;
        height: 100%;
        min-height: 0;
      }
      :host(:not([open])) {
        display: none;
      }
      .panel {
        display: flex;
        flex-direction: column;
        height: 100%;
        width: 100%;
        outline: none;
      }
      .panel:focus-visible .card {
        outline: 2.5px solid var(--lustrous-color-on-surface);
        outline-offset: 2px;
      }
      .card {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-height: 0;
        overflow: hidden;
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        animation-duration: var(--lustrous-duration-medium300);
        animation-fill-mode: both;
        animation-timing-function: var(--lustrous-easing-standard);
        animation-name: lustrous-side-panel-in-takeover;
        transform-origin: 50% 50%;
      }
      .split .card {
        margin: var(--lustrous-space-m);
        border: 1px solid var(--lustrous-color-outline-variant);
        border-radius: var(--lustrous-radius-2xl);
        animation-duration: var(--lustrous-duration-medium400);
        animation-timing-function: var(--lustrous-easing-emphasized-decelerate);
        animation-name: lustrous-side-panel-in-split-end;
        transform-origin: 100% 50%;
      }
      :host([border="false"]) .split .card {
        border: 0;
      }
      :host([shadow]:not([shadow="false"]):not([shadow="2"])) .split .card {
        box-shadow: var(--lustrous-elevation-level1);
      }
      :host([shadow="2"]) .split .card {
        box-shadow: var(--lustrous-elevation-level2);
      }
      .split.start .card {
        animation-name: lustrous-side-panel-in-split-start;
        transform-origin: 0% 50%;
      }
      .split.end .card:dir(rtl) {
        animation-name: lustrous-side-panel-in-split-start;
        transform-origin: 0% 50%;
      }
      .split.start .card:dir(rtl) {
        animation-name: lustrous-side-panel-in-split-end;
        transform-origin: 100% 50%;
      }
      .header,
      .footer {
        flex-shrink: 0;
        display: flex;
        flex-direction: column;
      }
      .header[hidden],
      .footer[hidden] {
        display: none;
      }
      lustrous-scrollable-box {
        flex: 1 1 0;
        min-height: 0;
      }
      .body-unscrolled {
        display: flex;
        flex-direction: column;
        flex: 1 1 0;
        min-height: 0;
        width: 100%;
        overflow: hidden;
        position: relative;
      }
      @keyframes lustrous-side-panel-in-split-end {
        from {
          opacity: 0;
          transform: translateX(24px) scale(0.98);
        }
        to {
          opacity: 1;
          transform: translateX(0) scale(1);
        }
      }
      @keyframes lustrous-side-panel-in-split-start {
        from {
          opacity: 0;
          transform: translateX(-24px) scale(0.98);
        }
        to {
          opacity: 1;
          transform: translateX(0) scale(1);
        }
      }
      @keyframes lustrous-side-panel-in-takeover {
        from {
          opacity: 0;
          transform: scale(0.96);
        }
        to {
          opacity: 1;
          transform: scale(1);
        }
      }
      @media (prefers-reduced-motion: reduce) {
        .card,
        .split .card,
        .split.start .card,
        .split.end .card:dir(rtl),
        .split.start .card:dir(rtl) {
          animation: none;
        }
      }
      @media (forced-colors: active) {
        .card {
          border: 1px solid CanvasText;
        }
      }
    `,P(z("margin",Object.fromEntries(Object.entries(Es()).map(([t,e])=>[t,`margin: ${e};`])),".split .card"),z("border-radius",Object.fromEntries(Object.keys(Kt).map(t=>[t,`border-radius: var(--lustrous-radius-${t});`])),".split .card"))]}connectedCallback(){super.connectedCallback(),this.shortcutScope.setActive(this.open&&this.presentation==="takeover"),document.addEventListener("keydown",this.onEscapeCapture,!0),document.addEventListener("keydown",this.onDocumentKeydown)}disconnectedCallback(){super.disconnectedCallback(),document.removeEventListener("keydown",this.onEscapeCapture,!0),document.removeEventListener("keydown",this.onDocumentKeydown),this.open&&this.restoreFocus(!0)}static activeElement(){let t=document.activeElement;for(;t?.shadowRoot?.activeElement;)t=t.shadowRoot.activeElement;return t}restoreFocus(t=!1){let e=zs.activeElement(),i=!e||e===document.body||e===document.documentElement||G(this,e)||t&&!e.isConnected,r=this.returnFocus?.isConnected?this.returnFocus:this.previousFocus?.isConnected?this.previousFocus:null;this.previousFocus=null,i&&r&&r.focus({preventScroll:!0})}focusInside(){return this.matches(":focus-within")||G(this,zs.activeElement())}requestClose(t){let e=new CustomEvent("lustrous-close-request",{detail:{reason:"escape"},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(e)&&t.preventDefault()}static modalOpen(){if(typeof document>"u")return!1;let t=e=>{if(e.querySelector('dialog:modal:not([data-ending-style]), [aria-modal="true"]:popover-open'))return!0;for(let i of e.querySelectorAll("*"))if(i.shadowRoot&&t(i.shadowRoot))return!0;return!1};return t(document)}willUpdate(t){if(super.willUpdate(t),(t.has("open")||t.has("presentation"))&&this.shortcutScope.setActive(this.open&&this.presentation==="takeover"),t.has("open")&&this.open&&t.get("open")===!1&&typeof document<"u"){let e=zs.activeElement();this.previousFocus=e instanceof HTMLElement?e:null}(t.has("open")||t.has("focusOnOpen")||t.has("announcement")||t.has("label"))&&(this.liveMessage=this.open&&!this.focusOnOpen?this.announcement??this.label:"")}updated(t){if(super.updated(t),!t.has("open"))return;let e=t.get("open");if(this.open&&!e){if(e===void 0&&!this.previousFocus){let i=zs.activeElement();this.previousFocus=i instanceof HTMLElement?i:null}this.focusOnOpen&&this.panelEl?.focus({preventScroll:!0})}else!this.open&&e&&this.restoreFocus()}get hasHeader(){return typeof this.querySelector=="function"&&!!this.querySelector(":scope > [slot=header]")}get hasFooter(){return typeof this.querySelector=="function"&&!!this.querySelector(":scope > [slot=footer]")}render(){let t=`panel ${this.presentation} ${this.side==="inline-start"?"start":"end"}`,e=this.rootTag==="div",i=e&&this.panelRole?this.panelRole:void 0,r=!e||i!==void 0?this.label||c:c,o=d`<div part="card" class="card">
      <div class="header" ?hidden=${!this.hasHeader}>
        <slot name="header" @slotchange=${()=>this.requestUpdate()}></slot>
      </div>
      ${this.scrollable?d`<lustrous-scrollable-box part="body" height="full" scrim=${this.scrim}
            ><slot></slot
          ></lustrous-scrollable-box>`:d`<div part="body" class="body-unscrolled"><slot></slot></div>`}
      <div class="footer" ?hidden=${!this.hasFooter}>
        <slot name="footer" @slotchange=${()=>this.requestUpdate()}></slot>
      </div>
    </div>`;return d`<div class="sr-only" role="status" aria-live="polite" aria-atomic="true">${this.liveMessage}</div>
      ${this.open?e?d`<div
              part="aside panel"
              class=${t}
              role=${i??c}
              aria-label=${r}
              tabindex="-1"
            >
              ${o}
            </div>`:d`<aside part="aside panel" class=${t} aria-label=${this.label||c} tabindex="-1">
              ${o}
            </aside>`:c}`}};ut([a({type:Boolean,reflect:!0})],at.prototype,"open",void 0);ut([a({reflect:!0,attribute:"root-tag"})],at.prototype,"rootTag",void 0);ut([a({reflect:!0,attribute:"panel-role"})],at.prototype,"panelRole",void 0);ut([a({reflect:!0})],at.prototype,"presentation",void 0);ut([a({type:Boolean,attribute:"focus-on-open"})],at.prototype,"focusOnOpen",void 0);ut([a({reflect:!0})],at.prototype,"side",void 0);ut([a()],at.prototype,"label",void 0);ut([a()],at.prototype,"announcement",void 0);ut([a({attribute:!1})],at.prototype,"returnFocus",void 0);ut([a({reflect:!0,converter:{fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"}})],at.prototype,"border",void 0);ut([a({reflect:!0})],at.prototype,"shadow",void 0);ut([a({reflect:!0})],at.prototype,"margin",void 0);ut([a({reflect:!0,attribute:"border-radius"})],at.prototype,"borderRadius",void 0);ut([a({reflect:!0,attribute:"close-on-escape",converter:{fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"}})],at.prototype,"closeOnEscape",void 0);ut([a({reflect:!0,converter:{fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"}})],at.prototype,"scrollable",void 0);ut([a({reflect:!0})],at.prototype,"scrim",void 0);ut([I(".panel")],at.prototype,"panelEl",void 0);ut([x()],at.prototype,"liveMessage",void 0);at=zs=ut([b("lustrous-side-panel")],at);var fs=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},He=class extends S{constructor(){super(...arguments),this.tabs=[],this.label="",this.variant="pill",this.align="start",this.hasPanels=!1}static{this.styles=[k,Q,ft,f`
      :host {
        display: block;
        /* Neutralize legacy HTML align attribute mapping to text-align so
           align="center" does not center slotted tab-panel text. */
        text-align: inherit;
      }
      .list-wrap {
        display: flex;
        justify-content: center;
        width: 100%;
      }
      .list {
        display: flex;
        gap: var(--lustrous-space-s);
        overflow-x: auto;
        overflow-y: hidden;
        scrollbar-width: none;
        padding-block: var(--lustrous-space-s);
        padding-inline: var(--lustrous-space-s);
        margin-block: calc(-1 * var(--lustrous-space-s));
        margin-inline: calc(-1 * var(--lustrous-space-s));
      }
      .list.centered {
        max-width: calc(100% + 2 * var(--lustrous-space-s));
      }
      .list::-webkit-scrollbar {
        display: none;
      }
      .tab {
        all: unset;
        box-sizing: border-box;
        position: relative;
        isolation: isolate;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        gap: var(--lustrous-space-xs);
        flex-shrink: 0;
        height: 36px;
        min-width: 48px;
        padding-inline: var(--lustrous-space-l);
        border-radius: var(--lustrous-radius-full);
        color: var(--lustrous-color-on-surface-variant);
        cursor: pointer;
        white-space: nowrap;
        ${y("body-large")}
      }
      @media ${R(O.mobile)} {
        .tab {
          min-height: 44px;
        }
      }
      .tab[aria-selected="true"] {
        background-color: light-dark(var(--lustrous-color-surface-dim), var(--lustrous-color-surface-container-high));
        color: var(--lustrous-color-on-surface);
      }
      :host([variant="underline"]) .list {
        gap: var(--lustrous-space-l);
        padding-block: var(--lustrous-space-s) 0;
        padding-inline: var(--lustrous-space-s);
        margin-block: calc(-1 * var(--lustrous-space-s)) 0;
        margin-inline: calc(-1 * var(--lustrous-space-s));
        border-bottom: 1px solid var(--lustrous-color-outline-variant);
      }
      :host([variant="underline"]) .tab {
        height: 40px;
        padding-inline: var(--lustrous-space-s);
        border-radius: var(--lustrous-radius-s) var(--lustrous-radius-s) 0 0;
        ${y("body-medium-emphasized")}
      }
      :host([variant="underline"]) .tab[aria-selected="true"] {
        background-color: transparent;
        color: var(--lustrous-color-primary);
        box-shadow: inset 0 -2.5px 0 0 var(--lustrous-color-primary);
      }
      .tab[aria-disabled="true"] {
        cursor: default;
        color: var(--lustrous-color-state-disabled-label);
        background-image: linear-gradient(var(--lustrous-color-state-disabled), var(--lustrous-color-state-disabled));
      }
      :host([variant="underline"]) .tab[aria-disabled="true"] {
        background-image: none;
      }
      .tab[aria-disabled="true"]::after {
        opacity: 0;
      }
      .panel:focus-visible {
        outline: 2.5px solid var(--lustrous-color-on-surface);
        outline-offset: 2px;
      }
      @media (forced-colors: active) {
        .tab[aria-selected="true"] {
          border: 1px solid Highlight;
        }
        :host([variant="underline"]) .tab[aria-selected="true"] {
          border: 0;
          border-bottom: 3px solid Highlight;
          box-shadow: none;
        }
        .tab[aria-disabled="true"] {
          color: GrayText;
          background-image: none;
        }
        .panel:focus-visible {
          outline-color: Highlight;
        }
      }
    `]}tabValue(t,e){return t.value??String(e)}get selectedValue(){if(this.value!==void 0&&this.tabs.some((e,i)=>this.tabValue(e,i)===this.value))return this.value;let t=this.tabs.findIndex(e=>!e.disabled);return t>=0?this.tabValue(this.tabs[t],t):void 0}connectedCallback(){super.connectedCallback(),this.updatePanels(),typeof MutationObserver<"u"&&(this.observer??=new MutationObserver(()=>this.updatePanels()),this.observer.observe(this,{childList:!0,attributes:!0,attributeFilter:["slot"]}))}disconnectedCallback(){super.disconnectedCallback(),this.observer?.disconnect()}updatePanels(){this.children&&(this.hasPanels=[...this.children].some(t=>t.hasAttribute("slot")))}select(t){t!==this.selectedValue&&(this.value=t,this.dispatchEvent(new CustomEvent("lustrous-change",{detail:{value:t},bubbles:!0,composed:!0})))}onKeydown(t){let e=[...this.buttons];if(!e.length)return;let i=getComputedStyle(this).direction==="rtl",r=Math.max(0,e.indexOf(this.shadowRoot.activeElement??e[0])),o;switch(t.key){case"ArrowRight":o=r+(i?-1:1);break;case"ArrowLeft":o=r+(i?1:-1);break;case"Home":o=0;break;case"End":o=e.length-1;break;default:return}t.preventDefault();let n=(o+e.length)%e.length,l=e[n];l.focus(),l.scrollIntoView({block:"nearest",inline:"nearest"}),this.tabs[n]?.disabled||this.select(this.tabValue(this.tabs[n],n))}render(){let t=this.selectedValue,e=this.align==="center",i=d`<div
      part="list"
      class=${e?"list centered":"list"}
      role="tablist"
      aria-label=${this.label||c}
      @keydown=${this.onKeydown}
    >
      ${this.tabs.map((r,o)=>{let n=this.tabValue(r,o),l=n===t;return d`<button
          part=${l?"tab tab-selected":"tab"}
          class="tab state-layer focus-ring"
          role="tab"
          type="button"
          id="tab-${o}"
          aria-selected=${l?"true":"false"}
          aria-controls=${this.hasPanels?"panel":c}
          aria-disabled=${r.disabled?"true":c}
          tabindex=${l?"0":"-1"}
          @click=${()=>!r.disabled&&this.select(n)}
        >
          ${r.icon?E(r.icon,"xs"):c}
          <span>${r.label}</span>
        </button>`})}
    </div>`;return d`${e?d`<div class="list-wrap">${i}</div>`:i}
      ${this.hasPanels&&t!==void 0?d`<div
            part="panel"
            class="panel"
            id="panel"
            role="tabpanel"
            tabindex="0"
            aria-labelledby="tab-${this.tabs.findIndex((r,o)=>this.tabValue(r,o)===t)}"
          >
            <slot name=${t}></slot>
          </div>`:c}`}};fs([a({attribute:!1})],He.prototype,"tabs",void 0);fs([a({reflect:!0})],He.prototype,"value",void 0);fs([a()],He.prototype,"label",void 0);fs([a({reflect:!0})],He.prototype,"variant",void 0);fs([a({reflect:!0})],He.prototype,"align",void 0);fs([x()],He.prototype,"hasPanels",void 0);fs([oo("button.tab")],He.prototype,"buttons",void 0);He=fs([b("lustrous-tabs")],He);var Hs=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},ms=class extends S{constructor(){super(...arguments),this.options=[],this.value="",this.label="",this.variant="default",this.size="s"}static{this.styles=[k,Q,f`
      :host {
        display: inline-flex;
        vertical-align: middle;
      }
      .track {
        position: relative;
        isolation: isolate;
        display: inline-grid;
        grid-auto-columns: minmax(0, 1fr);
        grid-auto-flow: column;
        align-items: center;
        width: 100%;
        padding: 2px;
        border-radius: var(--lustrous-radius-full);
        color: var(--lustrous-color-on-surface);
      }
      :host(:not([variant="transparent"])) .track {
        background-color: light-dark(var(--lustrous-color-surface-dim), var(--lustrous-color-surface-container));
      }
      .indicator {
        position: absolute;
        z-index: 0;
        top: 2px;
        bottom: 2px;
        left: calc(2px + var(--_lustrous-i, 0) * (100% - 4px) / var(--_lustrous-n, 1));
        width: calc((100% - 4px) / var(--_lustrous-n, 1));
        border-radius: var(--lustrous-radius-full);
        background-color: light-dark(
          var(--lustrous-color-surface-bright),
          var(--lustrous-color-surface-container-highest)
        );
        box-shadow: 0 1px 3px 0 light-dark(var(--lustrous-color-elevation1), transparent);
        outline: 1px solid light-dark(var(--lustrous-color-outline-variant), var(--lustrous-color-on-surface-low));
        outline-offset: -1px;
        pointer-events: none;
        transition:
          left 260ms cubic-bezier(0.2, 0, 0, 1),
          width 260ms cubic-bezier(0.2, 0, 0, 1);
      }
      .indicator:dir(rtl) {
        left: auto;
        right: calc(2px + var(--_lustrous-i, 0) * (100% - 4px) / var(--_lustrous-n, 1));
        transition:
          right 260ms cubic-bezier(0.2, 0, 0, 1),
          width 260ms cubic-bezier(0.2, 0, 0, 1);
      }
      .indicator[hidden] {
        display: none;
      }
      .seg {
        all: unset;
        box-sizing: border-box;
        position: relative;
        z-index: 1;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        gap: var(--lustrous-space-xs);
        height: 28px;
        min-width: 0;
        padding-inline: var(--lustrous-space-m);
        border-radius: var(--lustrous-radius-full);
        cursor: pointer;
        white-space: nowrap;
        user-select: none;
        color: var(--lustrous-color-on-surface-variant);
        transition: color 180ms ease;
        ${y("body-small-emphasized")}
      }
      :host([size="m"]) .seg {
        height: 36px;
        ${y("body-medium-emphasized")}
      }
      .seg:hover:not([aria-selected="true"]):not(:disabled) {
        color: var(--lustrous-color-on-surface);
      }
      .seg[aria-selected="true"] {
        color: var(--lustrous-color-on-surface);
      }
      .seg[aria-selected="true"]::after,
      .seg[aria-selected="true"]:hover::after,
      .seg[aria-selected="true"]:active::after {
        transition: none;
        opacity: 0;
      }
      .seg:disabled {
        cursor: default;
        color: var(--lustrous-color-state-disabled-label);
      }
      @media (max-width: 768px) {
        .seg::before {
          content: "";
          position: absolute;
          inset-inline: 0;
          top: 50%;
          height: 44px;
          transform: translateY(-50%);
        }
      }
      .badge {
        font-family: var(--lustrous-font-code);
        font-size: 11px;
        line-height: 14px;
        padding: 0 5px;
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-on-surface-low);
        font-variant-numeric: tabular-nums;
      }
      @media (prefers-reduced-motion: reduce) {
        .indicator,
        .indicator:dir(rtl) {
          transition: none;
        }
      }
      @media (forced-colors: active) {
        .track {
          border: 1px solid CanvasText;
        }
        .indicator {
          forced-color-adjust: none;
          border: 2px solid Highlight;
          background-color: Canvas;
          box-shadow: none;
          outline: none;
        }
        .seg[aria-selected="true"] {
          color: CanvasText;
        }
        .seg:disabled {
          color: GrayText;
        }
      }
    `]}willUpdate(t){super.willUpdate(t),(t.has("options")||t.has("value"))&&(F(this,"--_lustrous-n",String(Math.max(1,this.options.length))),F(this,"--_lustrous-i",String(Math.max(0,this.options.findIndex(e=>e.value===this.value)))))}select(t){t!==this.value&&(this.value=t,this.dispatchEvent(new CustomEvent("lustrous-change",{detail:{value:t},bubbles:!0,composed:!0})))}onKeydown(t){let e=this.options.filter(l=>!l.disabled);if(!e.length)return;let i=getComputedStyle(this).direction==="rtl",r=Math.max(0,e.findIndex(l=>l.value===this.value)),o;switch(t.key){case"ArrowRight":o=r+(i?-1:1);break;case"ArrowLeft":o=r+(i?1:-1);break;case"Home":o=0;break;case"End":o=e.length-1;break;default:return}t.preventDefault();let n=e[(o+e.length)%e.length];this.select(n.value),this.updateComplete.then(()=>{[...this.buttons].find(l=>l.dataset.value===n.value)?.focus()})}render(){let t=this.options.some(i=>i.value===this.value&&!i.disabled),e=this.options.find(i=>!i.disabled)?.value;return d`
      <div part="track" class="track" role="tablist" aria-label=${this.label||c} @keydown=${this.onKeydown}>
        <span part="indicator" class="indicator" ?hidden=${!t} aria-hidden="true"></span>
        ${this.options.map(i=>{let r=i.value===this.value,o=r||!t&&i.value===e;return d`
            <button
              part=${r?"segment segment-selected":"segment"}
              class="seg focus-ring"
              role="tab"
              type="button"
              data-value=${i.value}
              aria-selected=${r?"true":"false"}
              tabindex=${o?"0":"-1"}
              ?disabled=${i.disabled}
              @click=${()=>this.select(i.value)}
            >
              ${i.icon?E(i.icon,"xs"):c}
              <span>${i.label}</span>
              ${i.badge!==void 0?d`<span class="badge">${i.badge}</span>`:c}
            </button>
          `})}
      </div>
    `}};Hs([a({type:Array,attribute:!1})],ms.prototype,"options",void 0);Hs([a({reflect:!0})],ms.prototype,"value",void 0);Hs([a()],ms.prototype,"label",void 0);Hs([a({reflect:!0})],ms.prototype,"variant",void 0);Hs([a({reflect:!0})],ms.prototype,"size",void 0);Hs([oo("button.seg")],ms.prototype,"buttons",void 0);ms=Hs([b("lustrous-segmented-control")],ms);var xe=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Rr=f`
  :host {
    --_item-radius: var(--_segmented-radius, var(--lustrous-radius-l));
    border-radius: var(--_segmented-seam-radius, var(--lustrous-radius-xs));
  }
  :host([border-radius="s"]) {
    --_item-radius: var(--lustrous-radius-s);
  }
  :host([border-radius="m"]) {
    --_item-radius: var(--lustrous-radius-m);
  }
  :host([border-radius="l"]) {
    --_item-radius: var(--lustrous-radius-l);
  }
  :host([border-radius="xl"]) {
    --_item-radius: var(--lustrous-radius-xl);
  }
  :host([border-radius="2xl"]) {
    --_item-radius: var(--lustrous-radius-2xl);
  }

  :host(:first-child) {
    border-top-left-radius: var(--_item-radius);
    border-top-right-radius: var(--_item-radius);
  }
  :host(:last-child) {
    border-bottom-left-radius: var(--_item-radius);
    border-bottom-right-radius: var(--_item-radius);
  }
  :host(:first-child:last-child) {
    border-radius: var(--_item-radius);
  }

  :host([data-segmented-divider]:not([position])) {
    position: relative;
  }
  :host([data-segmented-divider]:not(:last-child))::after {
    content: "";
    position: absolute;
    bottom: 0;
    inset-inline: var(--lustrous-space-l);
    height: 1px;
    background-color: var(--lustrous-color-on-surface-low);
    pointer-events: none;
  }

  @media (forced-colors: active) {
    :host(
      :not([position]):not([border]):not([border-block]):not([border-inline]):not([border-top]):not([border-bottom]):not(
          [border-start]
        ):not([border-end])
    ) {
      position: relative;
    }
    :host(
      :not([border]):not([border-block]):not([border-inline]):not([border-top]):not([border-bottom]):not([border-start]):not(
          [border-end]
        )
    )::before {
      content: "";
      position: absolute;
      inset: 0;
      border: 1px solid CanvasText;
      border-radius: inherit;
      pointer-events: none;
    }
    :host([data-segmented-divider]:not(:last-child))::after {
      background-color: CanvasText;
    }
  }
`;function Or(s){if(typeof s.closest!="function")return;let t=s.closest("lustrous-segmented-list");if(!t)return;let e=t.divider??(t.hasAttribute("divider")&&t.getAttribute("divider")!=="false");s.toggleAttribute("data-segmented-divider",!!e)}var Ns=class extends S{constructor(){super(...arguments),this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0,this.borderRadius="l",this.divider=!1,this.as="ul",this.label="",this.syncChildren=()=>{let t=this.renderRoot.querySelector("slot");for(let e of t?.assignedElements()??[])e.toggleAttribute("data-segmented-divider",this.divider)}}static{this.styles=[k,f`
      :host {
        display: flex;
        flex-direction: column;
        min-width: 0;
        gap: var(--lustrous-space-xs);
        --_segmented-radius: var(--lustrous-radius-l);
        --_segmented-seam-radius: var(--lustrous-radius-xs);
      }
      :host([divider]:not([divider="false"])) {
        gap: 0px;
        --_segmented-seam-radius: 0px;
      }
      :host([border-radius="s"]) {
        --_segmented-radius: var(--lustrous-radius-s);
      }
      :host([border-radius="m"]) {
        --_segmented-radius: var(--lustrous-radius-m);
      }
      :host([border-radius="l"]),
      :host(:not([border-radius])) {
        --_segmented-radius: var(--lustrous-radius-l);
      }
      :host([border-radius="xl"]) {
        --_segmented-radius: var(--lustrous-radius-xl);
      }
      :host([border-radius="2xl"]) {
        --_segmented-radius: var(--lustrous-radius-2xl);
      }
    `,P(Js())]}connectedCallback(){super.connectedCallback(),this.internals&&(this.internals.role="list")}willUpdate(t){super.willUpdate(t),t.has("label")&&this.internals&&(this.internals.ariaLabel=this.label||null)}updated(t){super.updated(t),t.has("divider")&&this.syncChildren()}render(){return d`<slot @slotchange=${this.syncChildren}></slot>`}};xe([a({reflect:!0,attribute:"border-radius"})],Ns.prototype,"borderRadius",void 0);xe([a({type:Boolean,reflect:!0})],Ns.prototype,"divider",void 0);xe([a({reflect:!0})],Ns.prototype,"as",void 0);xe([a({reflect:!0})],Ns.prototype,"gap",void 0);xe([a()],Ns.prototype,"label",void 0);Ns=xe([b("lustrous-segmented-list")],Ns);var Mr=class extends A{constructor(){super(...arguments),this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0,this.hasAction=!1}static{this.styles=[...wt,Rr,f`
      .action-row {
        display: flex;
        flex-direction: row;
        align-items: center;
        justify-content: space-between;
        gap: var(--lustrous-space-m);
        width: 100%;
      }
      .action-body {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-xs);
        flex-grow: 1;
        min-width: 0;
      }
      .action-slot {
        display: flex;
        flex-direction: row;
        align-items: center;
        gap: var(--lustrous-space-s);
        flex-shrink: 0;
      }
    `]}connectedCallback(){super.connectedCallback(),this.internals&&(this.internals.role="listitem"),this.hasAction=typeof this.querySelector=="function"&&this.querySelector('[slot="action"]')!==null,Or(this)}disconnectedCallback(){this.removeAttribute("data-segmented-divider"),super.disconnectedCallback()}onActionSlotChange(t){this.hasAction=t.target.assignedNodes({flatten:!0}).length>0}render(){return this.hasAction?d`<div part="row" class="action-row">
        <div part="body" class="action-body"><slot></slot></div>
        <div part="action" class="action-slot"><slot name="action" @slotchange=${this.onActionSlotChange}></slot></div>
      </div>`:d`<slot></slot><slot name="action" @slotchange=${this.onActionSlotChange}></slot>`}};xe([x()],Mr.prototype,"hasAction",void 0);Mr=xe([b("lustrous-segmented-list-item")],Mr);var Fa=class extends _t{constructor(){super(...arguments),this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.styles=[..._t.styles,Rr,f`
      :host {
        width: 100%;
        text-align: start;
        box-sizing: border-box;
      }
      .inner:focus-visible {
        outline-offset: -3px;
      }
    `]}connectedCallback(){super.connectedCallback(),this.internals&&!this.getAttribute("role")&&(this.internals.role="listitem"),Or(this)}disconnectedCallback(){this.removeAttribute("data-segmented-divider"),super.disconnectedCallback()}};Fa=xe([b("lustrous-segmented-list-button")],Fa);var ja=class extends _t{constructor(){super(...arguments),this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.styles=[..._t.styles,Rr,f`
      :host {
        display: block;
        width: 100%;
        text-align: start;
        box-sizing: border-box;
      }
      .inner:focus-visible {
        outline-offset: -3px;
      }
    `]}connectedCallback(){super.connectedCallback(),this.internals&&!this.getAttribute("role")&&(this.internals.role="listitem"),Or(this)}disconnectedCallback(){this.removeAttribute("data-segmented-divider"),super.disconnectedCallback()}};ja=xe([b("lustrous-segmented-list-link")],ja);var Bt=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},_r=class extends et{constructor(){super(...arguments),this.label="",this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.styles=[...[et.styles].flat(),f`
      :host {
        flex-direction: column;
      }
    `]}connectedCallback(){super.connectedCallback(),this.direction="column",this.internals&&(this.internals.role="list")}willUpdate(t){super.willUpdate(t),t.has("label")&&this.internals&&(this.internals.ariaLabel=this.label||null)}};Bt([a()],_r.prototype,"label",void 0);_r=Bt([b("lustrous-list")],_r);var Vt=class extends S{constructor(){super(...arguments),this.label="",this.description="",this.selected=!1,this.disabled=!1,this.isStatic=!1,this.hasEnd=!1,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.shadowRootOptions={...S.shadowRootOptions,delegatesFocus:!0}}static{this.styles=[k,Q,ft,f`
      :host {
        display: block;
        width: 100%;
      }
      .row {
        all: unset;
        box-sizing: border-box;
        position: relative;
        isolation: isolate;
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-s);
        width: 100%;
        padding: var(--lustrous-space-m) var(--lustrous-space-l);
        border-radius: var(--lustrous-radius-l);
        color: var(--lustrous-color-on-surface);
        text-align: start;
        text-decoration: none;
        cursor: pointer;
      }
      .row.has-start {
        padding-inline-start: var(--lustrous-space-s);
      }
      .row.static {
        cursor: default;
      }
      .row.selected {
        background-color: light-dark(var(--lustrous-color-surface-dim), var(--lustrous-color-surface-container-high));
      }
      :host([disabled]) .row {
        opacity: 0.5;
        cursor: default;
        pointer-events: none;
      }
      .start,
      .end {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
      }
      .end[hidden] {
        display: none;
      }
      .text {
        display: flex;
        flex-direction: column;
        flex: 1 1 auto;
        min-width: 0;
      }
      .label,
      .desc {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
      .label {
        ${y("body-medium")}
      }
      .desc {
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }
      @media (forced-colors: active) {
        .row.selected {
          border: 1px solid Highlight;
        }
        :host([disabled]) .row {
          opacity: 1;
          color: GrayText;
        }
      }
    `]}connectedCallback(){super.connectedCallback(),this.internals&&(this.internals.role="listitem"),typeof this.querySelector=="function"&&(this.hasEnd=!!this.querySelector(":scope > [slot=end]"))}render(){let t=["row",this.startIcon?"has-start":"",this.selected?"selected":"",this.isStatic?"static":"state-layer focus-ring"].filter(Boolean).join(" "),e=d`
      ${this.startIcon?d`<span class="start">${E(this.startIcon,"m")}</span>`:c}
      <span class="text">
        <span class="label">${this.label}</span>
        ${this.description?d`<span class="desc">${this.description}</span>`:c}
        <slot></slot>
      </span>
      <span class="end" ?hidden=${!this.hasEnd&&!this.endIcon}>
        <slot
          name="end"
          @slotchange=${r=>{this.hasEnd=r.target.assignedElements().length>0}}
          >${this.endIcon?E(this.endIcon,"s"):c}</slot
        >
      </span>
    `,i=this.selected?"true":c;return this.isStatic?d`<div part="row" class=${t} aria-current=${i}>${e}</div>`:this.href!==void 0?d`<a
        part="row"
        class=${t}
        href=${L(this.disabled?void 0:this.href)}
        target=${L(this.target)}
        rel=${L(this.rel??(this.target==="_blank"?"noopener noreferrer":void 0))}
        aria-current=${i}
        aria-disabled=${this.disabled?"true":c}
        role=${this.disabled?"link":c}
        tabindex=${this.disabled?"-1":c}
        >${e}</a
      >`:d`<button part="row" class=${t} type="button" ?disabled=${this.disabled} aria-current=${i}>
      ${e}
    </button>`}};Bt([a()],Vt.prototype,"label",void 0);Bt([a()],Vt.prototype,"description",void 0);Bt([a({reflect:!0,attribute:"start-icon"})],Vt.prototype,"startIcon",void 0);Bt([a({reflect:!0,attribute:"end-icon"})],Vt.prototype,"endIcon",void 0);Bt([a({type:Boolean,reflect:!0})],Vt.prototype,"selected",void 0);Bt([a({type:Boolean,reflect:!0})],Vt.prototype,"disabled",void 0);Bt([a({type:Boolean,reflect:!0,attribute:"static"})],Vt.prototype,"isStatic",void 0);Bt([a({reflect:!0})],Vt.prototype,"href",void 0);Bt([a({reflect:!0})],Vt.prototype,"target",void 0);Bt([a({reflect:!0})],Vt.prototype,"rel",void 0);Bt([x()],Vt.prototype,"hasEnd",void 0);Vt=Bt([b("lustrous-list-item")],Vt);var Ct=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Dr=class extends et{constructor(){super(...arguments),this.label="",this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.styles=[...[et.styles].flat(),f`
      :host {
        flex-direction: column;
      }
    `]}connectedCallback(){super.connectedCallback(),this.direction="column",this.internals&&(this.internals.role="list")}willUpdate(t){super.willUpdate(t),t.has("label")&&this.internals&&(this.internals.ariaLabel=this.label||null)}};Ct([a()],Dr.prototype,"label",void 0);Dr=Ct([b("lustrous-timeline")],Dr);var Pt=class extends S{constructor(){super(...arguments),this.heading="",this.headingVariant="body-large-emphasized",this.timeLabel="",this.status="default",this.markerLabel="",this.compact=!1,this.hideConnector=!1,this.hasMarkerSlot=!1,this.hasHeadingSlot=!1,this.hasTimeSlot=!1,this.hasBody=!1,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.styles=[k,f`
      :host {
        display: block;
      }
      [hidden] {
        display: none !important;
      }
      .row {
        display: flex;
        gap: var(--lustrous-space-l);
      }
      :host([compact]) .row {
        gap: var(--lustrous-space-m);
      }
      :host(:not(:last-child):is([status="past"], [status="active"], [status="future"])) .row {
        min-height: 80px;
      }
      .markers {
        display: flex;
        flex-direction: column;
        align-items: center;
        min-width: 24px;
      }
      .dot {
        flex-shrink: 0;
        width: 16px;
        height: 16px;
        margin-top: 4px;
        border: 1.5px solid var(--lustrous-color-on-surface);
        border-radius: 50%;
      }
      :host([status="past"]) .dot {
        border-color: transparent;
        background-color: var(--lustrous-color-tertiary);
      }
      :host([status="active"]) .dot {
        border-color: transparent;
        background-color: var(--lustrous-color-primary);
      }
      :host([status="future"]) .dot {
        border-color: transparent;
        background-color: var(--lustrous-color-outline);
      }
      .icon {
        display: flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: center;
        width: 24px;
        height: 24px;
        color: var(--lustrous-color-on-surface);
      }
      .connector {
        flex-grow: 1;
        width: 1.5px;
        margin-block: 4px;
        color: var(--lustrous-color-outline);
        background-image: radial-gradient(circle, currentColor 1px, transparent 1px);
        background-position: top center;
        background-repeat: repeat-y;
        background-size: 100% 4px;
      }
      :host(:last-child) .connector,
      :host([hide-connector]) .connector {
        display: none;
      }
      .content {
        display: flex;
        flex-direction: column;
        flex-grow: 1;
        min-width: 0;
        padding-bottom: var(--lustrous-space-l);
      }
      :host(:last-child) .content {
        padding-bottom: 0;
      }
      .spaced {
        margin-bottom: var(--lustrous-space-xs);
      }
      @media (forced-colors: active) {
        .dot {
          border-color: CanvasText;
        }
        :host(:is([status="past"], [status="future"])) .dot {
          forced-color-adjust: none;
          border-color: CanvasText;
          background-color: CanvasText;
        }
        :host([status="active"]) .dot {
          forced-color-adjust: none;
          border-color: Highlight;
          background-color: Highlight;
        }
        .connector {
          forced-color-adjust: none;
          color: CanvasText;
        }
      }
    `]}connectedCallback(){super.connectedCallback(),this.internals&&(this.internals.role="listitem"),typeof this.querySelector=="function"&&(this.hasMarkerSlot=!!this.querySelector(":scope > [slot=marker]"),this.hasHeadingSlot=!!this.querySelector(":scope > [slot=heading]"),this.hasTimeSlot=!!this.querySelector(":scope > [slot=time-label]")),this.childNodes&&(this.hasBody=[...this.childNodes].some(Ua))}onSlotChange(t){let e=t.target,i=e.assignedNodes().some(r=>e.name?r.nodeType===1:Ua(r));e.name==="marker"?this.hasMarkerSlot=i:e.name==="heading"?this.hasHeadingSlot=i:e.name==="time-label"?this.hasTimeSlot=i:this.hasBody=i}renderMarker(){if(!this.hasMarkerSlot&&this.icon)return d`<span part="marker" class="icon">${E(this.icon,"s")}</span>`;let t=this.status!=="default"&&!!this.markerLabel;return d`<span part="marker" class="icon" ?hidden=${!this.hasMarkerSlot}
        ><slot name="marker" @slotchange=${this.onSlotChange}></slot></span
      >${this.hasMarkerSlot?c:d`<span
            part="marker"
            class="dot"
            role=${t?"img":c}
            aria-label=${t?this.markerLabel:c}
            aria-hidden=${t?c:"true"}
          ></span>`}`}render(){let t=!!this.heading||this.hasHeadingSlot,e=!!this.timeLabel||this.hasTimeSlot;return d`<div part="row" class="row">
      <div class="markers">
        ${this.renderMarker()}
        <span part="connector" class="connector" aria-hidden="true"></span>
      </div>
      <div part="content" class="content">
        <lustrous-text
          block
          class=${e||this.hasBody?"spaced":""}
          variant=${this.headingVariant}
          ?hidden=${!t}
          ><slot name="heading" @slotchange=${this.onSlotChange}>${this.heading}</slot></lustrous-text
        >
        <lustrous-text
          block
          muted
          class=${this.hasBody?"spaced":""}
          variant="caption"
          ?hidden=${!e}
          ><slot name="time-label" @slotchange=${this.onSlotChange}>${this.timeLabel}</slot></lustrous-text
        >
        <slot @slotchange=${this.onSlotChange}></slot>
      </div>
    </div>`}};Ct([a()],Pt.prototype,"heading",void 0);Ct([a({attribute:"heading-variant"})],Pt.prototype,"headingVariant",void 0);Ct([a({attribute:"time-label"})],Pt.prototype,"timeLabel",void 0);Ct([a({reflect:!0})],Pt.prototype,"status",void 0);Ct([a({attribute:"marker-label"})],Pt.prototype,"markerLabel",void 0);Ct([a({reflect:!0})],Pt.prototype,"icon",void 0);Ct([a({type:Boolean,reflect:!0})],Pt.prototype,"compact",void 0);Ct([a({type:Boolean,reflect:!0,attribute:"hide-connector"})],Pt.prototype,"hideConnector",void 0);Ct([x()],Pt.prototype,"hasMarkerSlot",void 0);Ct([x()],Pt.prototype,"hasHeadingSlot",void 0);Ct([x()],Pt.prototype,"hasTimeSlot",void 0);Ct([x()],Pt.prototype,"hasBody",void 0);Pt=Ct([b("lustrous-timeline-item")],Pt);function Ua(s){return s.nodeType===1?!s.hasAttribute("slot"):s.nodeType===3&&!!s.textContent?.trim()}var Ir=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Va="button, [role='button'], lustrous-button, lustrous-icon-button, lustrous-togglable-button, lustrous-togglable-icon-button, lustrous-pressable",Io=class extends S{constructor(){super(...arguments),this.expanded=!1,this.onControlClick=t=>{this.control?.disabled||this.control?.getAttribute("aria-disabled")==="true"||(t.preventDefault(),this.toggle())}}static{this.styles=[k,f`
      :host {
        display: block;
      }
      .content {
        display: grid;
        grid-template-rows: 0fr;
        transition: grid-template-rows var(--lustrous-duration-short200) var(--lustrous-easing-standard);
      }
      :host([expanded]) .content {
        grid-template-rows: 1fr;
      }
      /* Clip only the block axis so inline-bleeding children keep their horizontal edges and corners. */
      .inner {
        min-width: 0;
        min-height: 0;
        overflow-x: visible;
        overflow-y: clip;
      }
      /* Softly masks the bottom edge while folding shut. */
      :host(:not([expanded])) .inner {
        mask-image: linear-gradient(to bottom, black 0, black calc(100% - 40px), transparent 100%);
      }
      @media (prefers-reduced-motion: reduce) {
        .content {
          transition: none;
        }
      }
    `,P(z("inline-bleed",Object.fromEntries(Object.entries(Es()).map(([t,e])=>[t,`margin-inline: calc(-1 * ${e}); padding-inline: ${e};`])),".inner"))]}get open(){return this.expanded}set open(t){this.expanded=!!t}static get observedAttributes(){return[...super.observedAttributes,"open"]}attributeChangedCallback(t,e,i){super.attributeChangedCallback(t,e,i),t==="open"&&(this.expanded=i!==null&&i!=="false")}disconnectedCallback(){super.disconnectedCallback(),this.control?.removeEventListener("click",this.onControlClick)}toggle(t){let e=t??!this.expanded;if(e===this.expanded)return;let i=new CustomEvent("lustrous-toggle",{detail:{open:e,expanded:e},bubbles:!0,composed:!0,cancelable:!0});this.dispatchEvent(i)&&(this.expanded=e)}onTriggerSlotChange(t){let e=t.target.assignedElements({flatten:!0}),i;for(let r of e)if(i=r.matches(Va)?r:r.querySelector(Va),i)break;i!==this.control&&(this.control?.removeEventListener("click",this.onControlClick),this.control=i,i?.addEventListener("click",this.onControlClick),this.syncControl())}syncControl(){let t=this.control;t&&(t.localName==="lustrous-button"||t.localName==="lustrous-icon-button"?"expanded"in t?t.expanded=this.expanded:t.setAttribute("expanded",this.expanded?"":"false"):t.setAttribute("aria-expanded",String(this.expanded)))}updated(t){super.updated(t),t.has("expanded")&&this.syncControl()}render(){return d`<slot name="trigger" @slotchange=${this.onTriggerSlotChange}></slot>
      <div part="content" class="content" ?inert=${!this.expanded} aria-hidden=${this.expanded?"false":"true"}>
        <div class="inner"><slot></slot></div>
      </div>`}};Ir([a({type:Boolean,reflect:!0})],Io.prototype,"expanded",void 0);Ir([a({reflect:!0,attribute:"inline-bleed"})],Io.prototype,"inlineBleed",void 0);Io=Ir([b("lustrous-collapsible-container")],Io);var we=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},qa="lustrous.card.open.",de=class extends S{constructor(){super(...arguments),this.heading="",this.headingLevel=3,this.subtitle="",this.badge="",this.badgeTone="accent",this.storageKey="",this.open=!0,this.hasActions=!1}static{this.styles=[Re,k,Q,ft,f`
      :host {
        display: block;
      }
      .card {
        background-color: var(--lustrous-color-surface-bright);
        color: var(--lustrous-color-on-surface);
        border: 1px solid var(--lustrous-color-on-surface-low);
        border-radius: var(--lustrous-radius-m);
        box-shadow: var(--lustrous-elevation-level1);
        --lustrous-text-muted: var(--lustrous-color-on-surface-variant);
      }
      .header {
        display: flex;
        align-items: center;
      }
      .header.has-actions {
        gap: var(--lustrous-space-s);
        padding-inline-end: var(--lustrous-space-m);
      }
      .heading {
        flex: 1 1 auto;
        min-width: 0;
        margin: 0;
      }
      .toggle {
        all: unset;
        box-sizing: border-box;
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-s);
        width: 100%;
        min-height: 48px;
        padding: var(--lustrous-space-m) var(--lustrous-space-l);
        border-radius: var(--lustrous-radius-m);
        cursor: pointer;
        user-select: none;
      }
      .title {
        display: inline-flex;
        align-items: center;
        gap: var(--lustrous-space-s);
        min-width: 0;
        ${y("body-medium-emphasized")}
      }
      .title-icon,
      .chevron {
        display: inline-flex;
        flex-shrink: 0;
        color: var(--lustrous-color-on-surface-variant);
      }
      .chevron {
        margin-inline-start: auto;
      }
      .badge {
        flex-shrink: 0;
      }
      .subtitle {
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small")}
      }
      .actions {
        display: flex;
        align-items: center;
        gap: var(--lustrous-space-s);
        flex-shrink: 0;
      }
      .body {
        padding: var(--lustrous-space-m) var(--lustrous-space-l) var(--lustrous-space-l);
        border-top: 1px solid var(--lustrous-color-on-surface-low);
      }
      .body[hidden] {
        display: none;
      }
      @media (forced-colors: active) {
        .card {
          border-color: CanvasText;
        }
      }
    `]}connectedCallback(){super.connectedCallback(),this.children&&(this.hasActions=[...this.children].some(t=>t.getAttribute("slot")==="actions"))}willUpdate(t){if(super.willUpdate(t),t.has("storageKey")&&this.storageKey)try{let e=globalThis.localStorage?.getItem(qa+this.storageKey);(e==="true"||e==="false")&&(this.open=e==="true")}catch{}}toggle(t){if(this.open=t??!this.open,this.storageKey)try{globalThis.localStorage?.setItem(qa+this.storageKey,String(this.open))}catch{}this.dispatchEvent(new CustomEvent("lustrous-toggle",{detail:{open:this.open},bubbles:!0,composed:!0}))}onActionsSlotChange(t){this.hasActions=t.target.assignedElements({flatten:!0}).length>0}render(){let t=Math.min(6,Math.max(2,Math.trunc(Number(this.headingLevel)||3)));return d`
      <div part="card" class="card">
        <div part="header" class=${this.hasActions?"header has-actions":"header"}>
          <div class="heading" role="heading" aria-level=${t}>
            <button
              part="toggle"
              class="toggle focus-ring state-layer"
              type="button"
              aria-expanded=${this.open?"true":"false"}
              aria-controls="body"
              @click=${()=>this.toggle()}
            >
              <span class="title">
                ${this.icon?d`<span class="title-icon">${E(this.icon,"s")}</span>`:c}
                <slot name="heading">${this.heading}</slot>
              </span>
              ${this.badge?d`<lustrous-badge part="badge" class="badge" tone=${this.badgeTone}>${this.badge}</lustrous-badge>`:c}
              ${this.subtitle?d`<span class="subtitle">${this.subtitle}</span>`:c}
              <span class="chevron">${Nt(this.open,"s")}</span>
            </button>
          </div>
          <div class="actions"><slot name="actions" @slotchange=${this.onActionsSlotChange}></slot></div>
        </div>
        <div part="body" class="body" id="body" ?hidden=${!this.open}><slot></slot></div>
      </div>
    `}};we([a()],de.prototype,"heading",void 0);we([a({type:Number,attribute:"heading-level"})],de.prototype,"headingLevel",void 0);we([a()],de.prototype,"subtitle",void 0);we([a({reflect:!0})],de.prototype,"icon",void 0);we([a()],de.prototype,"badge",void 0);we([a({reflect:!0,attribute:"badge-tone"})],de.prototype,"badgeTone",void 0);we([a({attribute:"storage-key"})],de.prototype,"storageKey",void 0);we([a({type:Boolean,reflect:!0})],de.prototype,"open",void 0);we([x()],de.prototype,"hasActions",void 0);de=we([b("lustrous-collapsible-card")],de);var zi=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},mi=class extends S{constructor(){super(...arguments),this.value=0,this.label="",this.tone="default",this.decorative=!1,this.internals=typeof this.attachInternals=="function"?this.attachInternals():void 0}static{this.styles=[k,f`
      :host {
        display: block;
        width: 100%;
      }
      .track {
        height: 10px;
        width: 100%;
        overflow: hidden;
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-surface-container-high);
      }
      .fill {
        display: block;
        height: 100%;
        width: var(--_lustrous-progress, 0%);
        border-radius: var(--lustrous-radius-full);
        background-color: var(--lustrous-color-primary);
        transition: width 250ms cubic-bezier(0.2, 0, 0, 1);
      }
      :host([tone="accent"]) .fill {
        background-color: var(--lustrous-color-accent);
      }
      :host([tone="positive"]) .fill {
        background-color: var(--lustrous-color-positive);
      }
      :host([tone="warning"]) .fill {
        background-color: var(--lustrous-color-warning);
      }
      :host([tone="error"]) .fill {
        background-color: var(--lustrous-color-error);
      }
      @media (forced-colors: active) {
        .track {
          border: 1px solid ButtonText;
        }
        .fill,
        :host([tone="accent"]) .fill,
        :host([tone="positive"]) .fill,
        :host([tone="warning"]) .fill,
        :host([tone="error"]) .fill {
          forced-color-adjust: none;
          border: 1px solid Highlight;
          background-color: Highlight;
        }
      }
    `]}get clampedValue(){let t=Number(this.value);return Number.isFinite(t)?Math.min(100,Math.max(0,t)):0}willUpdate(t){super.willUpdate(t);let e=this.clampedValue;F(this,"--_lustrous-progress",`${e}%`);let i=this.internals;i&&(this.decorative?(i.role=null,i.ariaHidden="true",i.ariaValueNow=i.ariaValueMin=i.ariaValueMax=i.ariaLabel=null):(i.role="progressbar",i.ariaHidden=null,i.ariaValueMin="0",i.ariaValueMax="100",i.ariaValueNow=String(e),i.ariaLabel=this.label||null))}render(){return d`<div part="track" class="track"><span part="fill" class="fill"></span></div>`}};zi([a({type:Number})],mi.prototype,"value",void 0);zi([a()],mi.prototype,"label",void 0);zi([a({reflect:!0})],mi.prototype,"tone",void 0);zi([a({type:Boolean,reflect:!0})],mi.prototype,"decorative",void 0);mi=zi([b("lustrous-progress-bar")],mi);var Hi=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},bi=class extends S{constructor(){super(...arguments),this.shape="rect"}static{this.styles=[k,f`
      :host {
        display: block;
        box-sizing: border-box;
        width: var(--_lustrous-width, 100%);
        height: var(--_lustrous-height, 16px);
        border-radius: var(--lustrous-radius-s);
        background-color: var(--lustrous-color-on-surface-low);
        background-image: linear-gradient(
          90deg,
          transparent 0%,
          color-mix(in srgb, currentColor 8%, transparent) 50%,
          transparent 100%
        );
        background-size: 200% 100%;
        animation: lustrous-skeleton-shimmer 1.5s ease-in-out infinite;
      }
      :host([shape="text"]) {
        border-radius: var(--lustrous-radius-full);
      }
      :host([shape="circle"]) {
        width: var(--_lustrous-width, var(--_lustrous-height, 40px));
        height: var(--_lustrous-height, var(--_lustrous-width, 40px));
        aspect-ratio: 1 / 1;
        border-radius: var(--lustrous-radius-full);
        flex-shrink: 0;
      }
      @keyframes lustrous-skeleton-shimmer {
        from {
          background-position: 200% 0;
        }
        to {
          background-position: -200% 0;
        }
      }
      @media (prefers-reduced-motion: reduce) {
        :host {
          animation: none;
          background-image: none;
        }
      }
      @media (forced-colors: active) {
        :host {
          border: 1px solid ButtonText;
          background-image: none;
        }
      }
    `,P(ro())]}connectedCallback(){super.connectedCallback(),this.setAttribute("aria-hidden","true")}willUpdate(t){super.willUpdate(t),t.has("width")&&F(this,"--_lustrous-width",Te(this.width,"x")),t.has("height")&&F(this,"--_lustrous-height",Te(this.height,"y"))}render(){return d``}};Hi([a({reflect:!0})],bi.prototype,"width",void 0);Hi([a({reflect:!0})],bi.prototype,"height",void 0);Hi([a({reflect:!0})],bi.prototype,"shape",void 0);Hi([a({reflect:!0,attribute:"border-radius"})],bi.prototype,"borderRadius",void 0);bi=Hi([b("lustrous-skeleton")],bi);var Fs=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},bs=class extends S{constructor(){super(...arguments),this.label="",this.code="",this.wrap=!1,this.noCopy=!1,this.copyLabel="",this.copied=!1,this.handleCopy=async()=>{let t=this.text;try{if(!navigator.clipboard?.writeText)return;await navigator.clipboard.writeText(t)}catch{return}this.copied=!0,this.dispatchEvent(new CustomEvent("lustrous-copy",{detail:{code:t},bubbles:!0,composed:!0})),clearTimeout(this.resetTimer),this.resetTimer=setTimeout(()=>{this.copied=!1},1500)}}static{this.styles=[k,Q,Yt,f`
      :host {
        display: block;
      }
      .surface {
        background-color: var(--lustrous-color-code-background);
        color: var(--lustrous-color-code-primary-text);
        border: 1px solid var(--lustrous-color-code-outline);
        border-radius: var(--lustrous-radius-m);
        overflow: hidden;
      }
      .header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--lustrous-space-s);
        min-height: 36px;
        padding: var(--lustrous-space-xs) var(--lustrous-space-s) var(--lustrous-space-xs) var(--lustrous-space-l);
        border-bottom: 1px solid var(--lustrous-color-code-outline);
        color: var(--lustrous-color-code-grey-text);
        ${y("body-small-emphasized")}
      }
      .label {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
      .copy-btn {
        margin-inline-start: auto;
        color: var(--lustrous-color-code-primary-text);
      }
      .copy-btn.copied {
        color: var(--lustrous-color-code-green-text);
      }
      pre {
        margin: 0;
        padding: var(--lustrous-space-m) var(--lustrous-space-l);
        background-color: var(--lustrous-color-code-background);
        color: var(--lustrous-color-code-primary-text);
        overflow-x: auto;
        white-space: pre;
        font-family: var(--lustrous-font-code);
        font-size: 13px;
        line-height: 20px;
        font-variant-numeric: tabular-nums;
        tab-size: 2;
      }
      :host([wrap]) pre {
        white-space: pre-wrap;
        overflow-wrap: anywhere;
      }
      @media (forced-colors: active) {
        .surface {
          border-color: CanvasText;
        }
        .header {
          border-bottom-color: CanvasText;
        }
      }
    `]}get text(){return this.code||this.textContent?.trim()||""}disconnectedCallback(){super.disconnectedCallback(),clearTimeout(this.resetTimer)}render(){let t=!!this.label||!this.noCopy,e=this.copyLabel||(this.label?`Copy ${this.label}`:"Copy code");return d`
      <div part="surface" class="surface">
        ${t?d`<div part="header" class="header">
              ${this.label?d`<span class="label">${this.label}</span>`:c}
              ${this.noCopy?c:d`<lustrous-icon-button
                    part="copy-button"
                    class=${this.copied?"copy-btn copied":"copy-btn"}
                    size="xs"
                    variant="on-surface"
                    icon=${this.copied?"check":"copy"}
                    aria-label=${e}
                    @click=${this.handleCopy}
                  ></lustrous-icon-button>`}
              <span class="sr-only" role="status" aria-live="polite"
                >${this.copied?"Copied to clipboard":""}</span
              >
            </div>`:c}
        <pre part="pre" class="focus-ring" tabindex="0">${this.code?this.code:d`<slot></slot>`}</pre>
      </div>
    `}};Fs([a()],bs.prototype,"label",void 0);Fs([a()],bs.prototype,"code",void 0);Fs([a({type:Boolean,reflect:!0})],bs.prototype,"wrap",void 0);Fs([a({type:Boolean,reflect:!0,attribute:"no-copy"})],bs.prototype,"noCopy",void 0);Fs([a({attribute:"copy-label"})],bs.prototype,"copyLabel",void 0);Fs([x()],bs.prototype,"copied",void 0);bs=Fs([b("lustrous-code-block")],bs);var Bo=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Ni=class extends S{constructor(){super(...arguments),this.size="s",this.hasSlottedContent=!0}static{this.styles=[k,f`
      :host {
        display: inline-flex;
        align-items: center;
        vertical-align: middle;
        flex-shrink: 0;
      }
      .group {
        display: inline-flex;
        align-items: center;
        gap: var(--lustrous-space-xs);
        flex-shrink: 0;
      }
      kbd {
        box-sizing: border-box;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        min-width: 22px;
        padding: 2px var(--lustrous-space-xs);
        border: 1px solid var(--lustrous-color-outline-variant);
        border-radius: var(--lustrous-radius-xs);
        background-color: var(--lustrous-color-surface-container);
        color: var(--lustrous-color-on-surface);
        box-shadow: 0 1px 0 0 var(--lustrous-color-outline-variant);
        font-family: var(--lustrous-font-code);
        font-size: 12px;
        line-height: 16px;
        font-weight: 500;
        text-align: center;
        white-space: nowrap;
      }
      :host([size="m"]) kbd {
        min-width: 28px;
        padding: var(--lustrous-space-xs) var(--lustrous-space-s);
        border-radius: var(--lustrous-radius-s);
        ${y("code")}
      }
      kbd[hidden] {
        display: none;
      }
      @media (forced-colors: active) {
        kbd {
          border: 1px solid CanvasText;
          box-shadow: none;
        }
      }
    `]}connectedCallback(){super.connectedCallback(),this.syncSlottedContent()}syncSlottedContent(){typeof this.querySelector=="function"&&(this.hasSlottedContent=(this.textContent??"").trim().length>0||this.children.length>0)}onSlotChange(){this.syncSlottedContent()}resolvedKeycaps(){if(this.keys!==void 0)return typeof this.keys=="string"?io(this.keys):this.keys.length===0?[]:this.keys.some(t=>t.length>1&&t.includes("+"))?io(this.keys):this.keys}render(){let t=this.resolvedKeycaps();return t!==void 0?t.length===0?c:d`<span part="group" class="group" dir="ltr"
        >${t.map(e=>d`<kbd part="key">${e}</kbd>`)}</span
      >`:d`<kbd part="key" ?hidden=${!this.hasSlottedContent}
      ><slot @slotchange=${this.onSlotChange}></slot
    ></kbd>`}};Bo([a({converter:{fromAttribute:s=>s??void 0,toAttribute:s=>typeof s=="string"?s:null}})],Ni.prototype,"keys",void 0);Bo([a({reflect:!0})],Ni.prototype,"size",void 0);Bo([x()],Ni.prototype,"hasSlottedContent",void 0);Ni=Bo([b("lustrous-kbd")],Ni);var Ne=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},Se=class extends S{constructor(){super(...arguments),this.open=!1,this.heading="Keyboard shortcuts",this.size="m",this.dismissible=!1,this.closeLabel="",this.sections=[]}static{this.styles=[k,f`
      :host {
        display: contents;
      }
      .sections {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-l);
        width: 100%;
      }
      .section-title {
        margin: 0 0 var(--lustrous-space-s);
        color: var(--lustrous-color-on-surface-variant);
        ${y("body-small-emphasized")}
      }
      .list {
        margin: 0;
      }
      .row {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--lustrous-space-m);
        padding-block: var(--lustrous-space-xs);
      }
      .term {
        min-width: 0;
        color: var(--lustrous-color-on-surface);
        ${y("body-medium")}
      }
      .keys {
        margin: 0;
        flex-shrink: 0;
      }
    `]}show(){this.open=!0}hide(){this.open=!1}onDialogToggle(t){t.target===t.currentTarget&&(t.stopPropagation(),this.open!==t.detail.open&&(this.open=t.detail.open))}updated(t){super.updated(t),t.has("open")&&t.get("open")!==void 0&&this.dispatchEvent(new CustomEvent("lustrous-toggle",{detail:{open:this.open},bubbles:!0,composed:!0}))}render(){let t=this.closeLabel||Wt().close,e=this.sections.filter(i=>i.rows.length>0);return d`<lustrous-dialog
      part="dialog"
      modal
      .open=${this.open}
      heading=${this.heading}
      size=${this.size}
      ?dismissible=${this.dismissible}
      close-label=${t}
      secondary-action=${t}
      .returnFocus=${this.returnFocus}
      .initialFocus=${this.initialFocus}
      @lustrous-toggle=${this.onDialogToggle}
    >
      <slot name="trigger" slot="trigger"></slot>
      <div part="sections" class="sections">
        ${e.map(i=>d`<section part="section" class="section">
            <h3 part="section-title" class="section-title">${i.title}</h3>
            <dl class="list">
              ${i.rows.map(r=>d`<div part="row" class="row">
                  <dt class="term">${r.description}</dt>
                  <dd class="keys" dir="ltr"><lustrous-kbd size="m" .keys=${r.keys}></lustrous-kbd></dd>
                </div>`)}
            </dl>
          </section>`)}
      </div>
      <slot></slot>
    </lustrous-dialog>`}};Ne([a({type:Boolean,reflect:!0})],Se.prototype,"open",void 0);Ne([a()],Se.prototype,"heading",void 0);Ne([a({reflect:!0})],Se.prototype,"size",void 0);Ne([a({type:Boolean,reflect:!0})],Se.prototype,"dismissible",void 0);Ne([a({attribute:"close-label"})],Se.prototype,"closeLabel",void 0);Ne([a({attribute:!1})],Se.prototype,"sections",void 0);Ne([a({attribute:!1})],Se.prototype,"returnFocus",void 0);Ne([a({attribute:!1})],Se.prototype,"initialFocus",void 0);Se=Ne([b("lustrous-keyboard-shortcuts-modal")],Se);var ee=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o},qt=class extends A{constructor(){super(...arguments),this.src="",this.alt="",this.decorative=!1,this.decoding="async",this.referrerPolicy="no-referrer"}static{this.styles=[...wt,f`
      :host {
        overflow: hidden;
      }
      img {
        display: block;
        width: 100%;
        height: 100%;
        border-radius: inherit;
      }
      :host([aspect-ratio]) img {
        height: auto;
        aspect-ratio: inherit;
      }
    `,P(z("aspect-ratio",{"1/1":"aspect-ratio: 1 / 1;","16/9":"aspect-ratio: 16 / 9;","4/3":"aspect-ratio: 4 / 3;","3/2":"aspect-ratio: 3 / 2;","21/9":"aspect-ratio: 21 / 9;","9/16":"aspect-ratio: 9 / 16;","3/4":"aspect-ratio: 3 / 4;"}),z("object-fit",Object.fromEntries(["contain","cover","fill","none","scale-down"].map(t=>[t,`object-fit: ${t};`])),"img"),":host([object-fit]) img { height: 100%; }")]}relay(t){this.dispatchEvent(new Event(t.type))}render(){return d`<img
      part="img"
      src=${this.src}
      alt=${this.decorative?"":this.alt}
      aria-hidden=${this.decorative?"true":c}
      loading=${L(this.loading)}
      decoding=${this.decoding}
      referrerpolicy=${this.referrerPolicy}
      srcset=${L(this.srcset)}
      sizes=${L(this.sizes)}
      draggable=${L(this.imgDraggable===void 0?void 0:String(this.imgDraggable))}
      @load=${this.relay}
      @error=${this.relay}
    />`}};ee([a()],qt.prototype,"src",void 0);ee([a()],qt.prototype,"alt",void 0);ee([a({type:Boolean,reflect:!0})],qt.prototype,"decorative",void 0);ee([a({reflect:!0,attribute:"object-fit"})],qt.prototype,"objectFit",void 0);ee([a({reflect:!0,attribute:"aspect-ratio"})],qt.prototype,"aspectRatio",void 0);ee([a({reflect:!0})],qt.prototype,"loading",void 0);ee([a()],qt.prototype,"decoding",void 0);ee([a({attribute:"referrerpolicy"})],qt.prototype,"referrerPolicy",void 0);ee([a({type:Boolean,attribute:"draggable"})],qt.prototype,"imgDraggable",void 0);ee([a()],qt.prototype,"srcset",void 0);ee([a()],qt.prototype,"sizes",void 0);qt=ee([b("lustrous-image")],qt);var Pr=400,zr=250,Td="cubic-bezier(0.35, 0, 0, 1)",Ld="cubic-bezier(0.2, 0, 0, 1)",Md=.08;function Br(s){return Math.round(s*1e3)/1e3}function Po(s){if(!s||typeof window>"u")return null;let t=s.getBoundingClientRect();return t.width<=0||t.height<=0?null:{left:t.left,top:t.top,width:t.width,height:t.height}}function Ka(s,t){if(s.width<=0||s.height<=0||t.width<=0||t.height<=0)return null;let e=s.left+s.width/2,i=s.top+s.height/2,r=t.left+t.width/2,o=t.top+t.height/2,n=Br(e-r),l=Br(i-o),h=Math.min(s.width/t.width,s.height/t.height),p=Br(Math.max(Md,Math.min(1,h)));return{deltaX:n,deltaY:l,scale:p,transform:`translate3d(${n}px, ${l}px, 0) scale(${p})`}}function Wa(s,t){if(!s||!t||bt()||typeof s.animate!="function")return null;let e=s.getBoundingClientRect(),i=Ka(t,e);return i?s.animate([{transform:i.transform,opacity:.85},{transform:"translate3d(0px, 0px, 0) scale(1)",opacity:1}],{duration:Pr,easing:Td,fill:"backwards"}):null}function Ga(s,t,e){if(!s||!t||bt()||typeof s.animate!="function")return null;let i=s.getBoundingClientRect(),r=Ka(t,i);if(!r)return null;let o=e&&e!=="none"?e:"translate3d(0px, 0px, 0) scale(1)";return s.animate([{transform:o},{transform:r.transform}],{duration:zr,easing:Ld,fill:"forwards"})}var $e=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o};var Hr="calc(100vh - 180px)",Ya=`min(${Hr}, calc(100vw - 128px))`,gt=class extends st{static{this.styles=[...[st.styles].flat(),f`
      dialog {
        ${yn}
        color: var(--lustrous-color-on-surface);
        --lustrous-text-muted: var(--lustrous-color-on-surface-variant);
        font-family: var(--lustrous-font-body);
      }
      .ambient-layer {
        position: fixed;
        inset: 0;
        pointer-events: none;
      }
      .ambient {
        position: fixed;
        inset: 0;
        width: 100vw;
        height: 100vh;
        object-fit: cover;
        filter: blur(96px) saturate(2) brightness(0.45);
        transform: scale(1.4);
        opacity: 0.65;
        pointer-events: none;
      }
      .popup {
        position: fixed;
        inset: 0;
        pointer-events: none;
        animation-name: none;
      }
      .viewport {
        position: relative;
        flex-direction: column;
        gap: var(--lustrous-space-m);
        padding: var(--lustrous-space-3xl);
      }
      /* Disable LustrousModal's viewport scale/fade so the stage handles container-transform or fallback motion alone. */
      dialog[open] .viewport,
      dialog[data-ending-style] .viewport,
      :host([full-screen]) dialog[open] .viewport,
      :host([full-screen]) dialog[data-ending-style] .viewport {
        animation-name: none;
      }
      dialog[open]::backdrop,
      dialog[open] .ambient-layer {
        animation-name: lustrous-lightbox-fade-in;
        animation-duration: var(--lustrous-duration-medium250);
        animation-timing-function: var(--lustrous-easing-standard);
        animation-fill-mode: both;
      }
      dialog[data-ending-style]::backdrop,
      dialog[data-ending-style] .ambient-layer {
        animation-name: lustrous-lightbox-fade-out;
        animation-duration: var(--lustrous-duration-medium250);
        animation-timing-function: var(--lustrous-easing-standard);
        animation-fill-mode: both;
        pointer-events: none;
      }
      dialog[data-ending-style] .popup {
        animation-name: lustrous-lightbox-fade-out;
        animation-duration: var(--lustrous-duration-medium250);
        animation-timing-function: var(--lustrous-easing-standard);
        animation-fill-mode: both;
        pointer-events: none;
      }
      .stage {
        pointer-events: auto;
        display: flex;
        align-items: center;
        justify-content: center;
        max-width: 100%;
        max-height: ${R(Hr)};
      }
      dialog[open] .stage.fallback-enter {
        animation-name: lustrous-lightbox-stage-in;
        animation-duration: var(--lustrous-duration-medium300);
        animation-timing-function: var(--lustrous-easing-standard);
        animation-fill-mode: both;
      }
      dialog[data-ending-style] .stage.fallback-exit {
        animation-name: lustrous-lightbox-stage-out;
        animation-duration: var(--lustrous-duration-medium250);
        animation-timing-function: var(--lustrous-easing-standard);
        animation-fill-mode: both;
      }
      .stage > img,
      .stage > video {
        display: block;
        max-width: 100%;
        max-height: ${R(Hr)};
        border-radius: var(--lustrous-radius-m);
        object-fit: contain;
      }
      :host([rounded]) .stage > img,
      :host([rounded]) .stage > video,
      :host([rounded]) .stage {
        border-radius: var(--lustrous-radius-l);
        overflow: hidden;
      }
      .stage > .hidden {
        display: none;
      }
      .loading {
        width: ${R(Ya)};
        height: ${R(Ya)};
        max-width: 100%;
        max-height: 100%;
        aspect-ratio: 1 / 1;
        overflow: hidden;
      }
      .loading lustrous-skeleton {
        width: 100%;
        height: 100%;
      }
      .missing {
        display: flex;
        align-items: center;
        justify-content: center;
        width: 320px;
        height: 320px;
        max-width: 100%;
        border-radius: var(--lustrous-radius-m);
        background-color: var(--lustrous-color-surface-dim);
        color: var(--lustrous-color-on-surface-variant);
      }
      .actions {
        pointer-events: auto;
      }
      .back {
        position: absolute;
        top: var(--lustrous-space-m);
        inset-inline-start: var(--lustrous-space-3xl);
        pointer-events: auto;
      }
      .nav {
        position: absolute;
        top: 50%;
        transform: translateY(-50%);
        pointer-events: auto;
      }
      dialog[open] .actions,
      dialog[open] .nav,
      dialog[open] .back {
        animation-name: lustrous-lightbox-fade-in;
        animation-delay: var(--lustrous-duration-short100);
        animation-duration: var(--lustrous-duration-short200);
        animation-timing-function: var(--lustrous-easing-standard);
        animation-fill-mode: both;
      }
      dialog[data-ending-style] .actions,
      dialog[data-ending-style] .nav,
      dialog[data-ending-style] .back {
        animation-name: lustrous-lightbox-fade-out;
        animation-delay: var(--lustrous-duration-instant);
        animation-duration: var(--lustrous-duration-short150);
        animation-timing-function: var(--lustrous-easing-linear);
        animation-fill-mode: both;
      }
      .nav-prev {
        inset-inline-start: var(--lustrous-space-l);
      }
      .nav-next {
        inset-inline-end: var(--lustrous-space-l);
      }
      @keyframes lustrous-lightbox-fade-in {
        from {
          opacity: 0;
        }
        to {
          opacity: 1;
        }
      }
      @keyframes lustrous-lightbox-fade-out {
        from {
          opacity: 1;
        }
        to {
          opacity: 0;
        }
      }
      @keyframes lustrous-lightbox-stage-in {
        from {
          opacity: 0;
          transform: scale(0.92);
        }
        to {
          opacity: 1;
          transform: scale(1);
        }
      }
      @keyframes lustrous-lightbox-stage-out {
        from {
          transform: scale(1);
        }
        to {
          transform: scale(0.92);
        }
      }
      @media (max-width: 768px) {
        .back {
          inset-inline-start: var(--lustrous-space-m);
        }
        .nav-prev {
          inset-inline-start: var(--lustrous-space-s);
        }
        .nav-next {
          inset-inline-end: var(--lustrous-space-s);
        }
      }
      @media (prefers-reduced-motion: reduce) {
        dialog[open]::backdrop,
        dialog[open] .ambient-layer,
        dialog[data-ending-style]::backdrop,
        dialog[data-ending-style] .ambient-layer,
        dialog[data-ending-style] .popup,
        dialog[open] .actions,
        dialog[open] .nav,
        dialog[open] .back,
        dialog[data-ending-style] .actions,
        dialog[data-ending-style] .nav,
        dialog[data-ending-style] .back,
        dialog[open] .stage.fallback-enter,
        dialog[data-ending-style] .stage.fallback-exit {
          animation-name: none;
        }
      }
      @media (forced-colors: active) {
        .missing {
          border: 1px solid CanvasText;
        }
      }
    `]}constructor(){super(),this.heading="",this.closeLabel="",this.rounded=!1,this.loaded=!1,this.failed=!1,this.enteredWithOrigin=!1,this.hasPlayedEnter=!1,this.activeEnterAnim=null,this.activeExitAnim=null,this.prevShortcut=new As(this,{keys:"ArrowLeft",enabled:!1,phase:"capture",scope:this.shortcutScope,onTrigger:t=>this.handleArrowKey(t,"left")}),this.nextShortcut=new As(this,{keys:"ArrowRight",enabled:!1,phase:"capture",scope:this.shortcutScope,onTrigger:t=>this.handleArrowKey(t,"right")}),this.scrim="immersive",this.scrimBlur=!0}handleArrowKey(t,e){let i=t.composedPath()[0];if(typeof HTMLMediaElement<"u"&&i instanceof HTMLMediaElement)return!1;let r=getComputedStyle(this.dialog??this).direction==="rtl",n=e==="left"!==r?this.navigation?.onPrevious:this.navigation?.onNext;return n?(n(),!0):!1}disconnectedCallback(){this.cancelStageAnimations(),this.hasPlayedEnter=!1,this.enteredWithOrigin=!1,super.disconnectedCallback()}getEnterDurationMs(){return bt()?0:this.originRect?Pr:300}getExitDurationMs(){return bt()?0:zr}onCloseComplete(){this.cancelStageAnimations()}cancelStageAnimations(){this.activeEnterAnim?.cancel(),this.activeEnterAnim=null,this.activeExitAnim?.cancel(),this.activeExitAnim=null}willUpdate(t){if(super.willUpdate(t),(t.has("heading")||!this.label)&&(this.label=this.heading||this.defaultHeading()),t.has("open")&&(this.open?this.enteredWithOrigin=!!this.originRect:t.get("open")===!0&&(this.enteredWithOrigin=!1)),t.has("open")||t.has("navigation")){let e=this.open&&!!(this.navigation?.onPrevious||this.navigation?.onNext);this.prevShortcut.setEnabled(e),this.nextShortcut.setEnabled(e)}}updated(t){let e=t.has("open")&&this.open,i=t.has("open")&&!this.open&&t.get("open")===!0;e&&(this.cancelStageAnimations(),this.hasPlayedEnter=!1);let r=null;if(i&&(this.activeEnterAnim&&this.stageEl&&typeof getComputedStyle=="function"&&(r=getComputedStyle(this.stageEl).transform),this.activeEnterAnim?.cancel(),this.activeEnterAnim=null,this.hasPlayedEnter=!1),super.updated(t),this.open&&!this.isLoading&&!this.hasPlayedEnter&&!this.activeEnterAnim&&this.dialog?.open){this.hasPlayedEnter=!0;let o=Wa(this.stageEl??null,this.originRect??null);o&&(this.activeEnterAnim=o,o.finished.then(()=>{this.activeEnterAnim===o&&(this.activeEnterAnim=null)},()=>{this.activeEnterAnim===o&&(this.activeEnterAnim=null)}))}if(i&&this.exiting){this.activeExitAnim?.cancel(),this.activeExitAnim=null;let o=Ga(this.stageEl??null,this.originRect??null,r);o&&(this.activeExitAnim=o,o.finished.then(()=>{this.activeExitAnim===o&&(this.activeExitAnim=null)},()=>{this.activeExitAnim===o&&(this.activeExitAnim=null)}))}}defaultHeading(){return"Media preview"}markLoaded(){this.loaded||(this.loaded=!0,this.dispatchEvent(new Event("load")))}renderMedia(){return c}get isLoading(){return!1}get ambientSrc(){}get resolvedAmbientCrossOrigin(){return this.ambientCrossOrigin}render(){let t=this.renderMedia(),e=this.ambientSrc,i=this.resolvedAmbientCrossOrigin,r=this.open&&!this.isLoading&&!this.originRect&&!this.enteredWithOrigin,o=!this.open&&!this.originRect,n=`stage ${r?"fallback-enter":""} ${o?"fallback-exit":""}`;return d`<slot name="trigger" @slotchange=${this.onTriggerSlotChange}></slot>
      <dialog
        role=${this.dialogRole}
        aria-modal=${this.open?"true":c}
        data-lustrous-shortcut-scope=""
        data-lustrous-prose-direction-reset=""
        part="dialog"
        tabindex="-1"
        aria-label=${this.label||c}
        @cancel=${this.onCancel}
        @close=${this.onNativeClose}
        @pointerdown=${this.onPointerDown}
        @click=${this.onClick}
      >
        ${e?d`<div class="ambient-layer">
              <img
                class="ambient"
                src=${e}
                crossorigin=${i??c}
                alt=""
                aria-hidden="true"
                referrerpolicy="no-referrer"
              />
            </div>`:c}
        <div class="popup" ?inert=${!this.open}>
          <div part="viewport" class="viewport">
            <div part="stage" class=${n}>
              ${this.isLoading?d`<div class="loading"><lustrous-skeleton shape="rect" border-radius="m"></lustrous-skeleton></div>`:c}
              ${t===c?d`<div class="missing" role="img" aria-label="Media unavailable">${E("hideImage","xl")}</div>`:t}
            </div>
            <div part="actions" class="actions"><slot name="actions"></slot></div>
          </div>
          ${this.navigation?d`<lustrous-icon-button
                  part="previous-button"
                  class="nav nav-prev"
                  icon="chevronLeft"
                  size="m"
                  variant="tonal"
                  ?disabled=${!this.navigation.onPrevious}
                  aria-label=${this.navigation.previousLabel}
                  @click=${()=>this.navigation?.onPrevious?.()}
                ></lustrous-icon-button>
                <lustrous-icon-button
                  part="next-button"
                  class="nav nav-next"
                  icon="chevronRight"
                  size="m"
                  variant="tonal"
                  ?disabled=${!this.navigation.onNext}
                  aria-label=${this.navigation.nextLabel}
                  @click=${()=>this.navigation?.onNext?.()}
                ></lustrous-icon-button>`:c}
          <lustrous-icon-button
            class="back"
            size="s"
            variant="tonal"
            icon="arrowBack"
            aria-label=${this.closeLabel||Wt().close}
            @click=${()=>this.requestClose("dismiss")}
          ></lustrous-icon-button>
        </div>
      </dialog>`}};$e([a()],gt.prototype,"heading",void 0);$e([a({attribute:"close-label"})],gt.prototype,"closeLabel",void 0);$e([a({type:Boolean,reflect:!0})],gt.prototype,"rounded",void 0);$e([a({attribute:!1})],gt.prototype,"navigation",void 0);$e([a({attribute:!1})],gt.prototype,"originRect",void 0);$e([a({reflect:!0,attribute:"ambient-cross-origin"})],gt.prototype,"ambientCrossOrigin",void 0);$e([I(".stage")],gt.prototype,"stageEl",void 0);$e([x()],gt.prototype,"loaded",void 0);$e([x()],gt.prototype,"failed",void 0);$e([x()],gt.prototype,"enteredWithOrigin",void 0);var gi=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o};var js=class extends gt{constructor(){super(...arguments),this.src="",this.loading=!1,this.hasCustomMedia=!1,this.onCustomMediaSlotChange=t=>{let e=t.currentTarget;this.hasCustomMedia=(e?.assignedElements().length??0)>0,this.onDefaultSlotChange(t)}}defaultHeading(){return"Image preview"}willUpdate(t){super.willUpdate(t),t.has("src")?(this.loaded=!1,this.failed=!1):t.has("open")&&this.open&&this.failed&&(this.failed=!1)}connectedCallback(){super.connectedCallback(),this.children&&(this.hasCustomMedia=[...this.children].some(t=>!t.hasAttribute("slot")))}get isLoading(){return this.loading||!!this.src&&!this.loaded&&!this.failed}get ambientSrc(){return this.hasCustomMedia?this.loading?void 0:this.ambientSrcProp??(this.src||void 0):this.loaded&&!this.failed?this.ambientSrcProp??(this.src||void 0):void 0}get resolvedAmbientCrossOrigin(){return this.ambientSrcProp===void 0?this.ambientCrossOrigin??this.crossOrigin:this.ambientCrossOrigin}renderMedia(){return this.src?this.failed?c:d`<img
      class=${this.loaded?"":"hidden"}
      src=${this.src}
      crossorigin=${this.crossOrigin??c}
      alt=${this.label}
      decoding="async"
      referrerpolicy="no-referrer"
      @load=${()=>this.markLoaded()}
      @error=${()=>{this.failed=!0,this.dispatchEvent(new Event("error"))}}
    />`:this.hasCustomMedia?d`<slot @slotchange=${this.onCustomMediaSlotChange}></slot>`:c}};gi([a()],js.prototype,"src",void 0);gi([a({attribute:"ambient-src"})],js.prototype,"ambientSrcProp",void 0);gi([a({reflect:!0,attribute:"cross-origin"})],js.prototype,"crossOrigin",void 0);gi([a({type:Boolean})],js.prototype,"loading",void 0);gi([x()],js.prototype,"hasCustomMedia",void 0);js=gi([b("lustrous-photo-lightbox")],js);var gs=function(s,t,e,i){var r=arguments.length,o=r<3?t:i===null?i=Object.getOwnPropertyDescriptor(t,e):i,n;if(typeof Reflect=="object"&&typeof Reflect.decorate=="function")o=Reflect.decorate(s,t,e,i);else for(var l=s.length-1;l>=0;l--)(n=s[l])&&(o=(r<3?n(o):r>3?n(t,e,o):n(t,e))||o);return r>3&&o&&Object.defineProperty(t,e,o),o};var Fe=class extends gt{constructor(){super(...arguments),this.src="",this.captionsLabel="Captions",this.captionsSrclang="en",this.autoplay=!0}get videoElement(){return this.video??void 0}defaultHeading(){return"Video preview"}disconnectedCallback(){this.video?.pause(),super.disconnectedCallback()}willUpdate(t){super.willUpdate(t),t.has("src")?(this.loaded=!1,this.failed=!1):t.has("open")&&this.open&&this.failed&&(this.failed=!1)}updated(t){super.updated(t);let e=this.video;e&&(t.has("open")&&!this.open?e.pause():(t.has("open")||t.has("src"))&&this.open&&this.autoplay&&e.play().catch(()=>{}))}get isLoading(){return!this.poster&&!this.loaded&&!this.failed&&!!this.src}get ambientSrc(){return this.failed?void 0:this.poster}renderMedia(){return!this.src||this.failed?c:d`${Lo([this.src],t=>t,t=>d`<video
        class=${this.loaded||this.poster?"":"hidden"}
        src=${t}
        poster=${L(this.poster)}
        aria-label=${this.label}
        controls
        playsinline
        preload="metadata"
        @loadeddata=${()=>this.markLoaded()}
        @error=${()=>{this.failed=!0,this.dispatchEvent(new Event("error"))}}
      >
        ${this.captionsSrc?d`<track
              kind="captions"
              src=${this.captionsSrc}
              srclang=${this.captionsSrclang}
              label=${this.captionsLabel}
              default
            />`:c}
      </video>`)}`}};gs([a()],Fe.prototype,"src",void 0);gs([a()],Fe.prototype,"poster",void 0);gs([a({attribute:"captions-src"})],Fe.prototype,"captionsSrc",void 0);gs([a({attribute:"captions-label"})],Fe.prototype,"captionsLabel",void 0);gs([a({attribute:"captions-srclang"})],Fe.prototype,"captionsSrclang",void 0);gs([a({converter:{fromAttribute:s=>s!=="false",toAttribute:s=>s?null:"false"}})],Fe.prototype,"autoplay",void 0);gs([I("video")],Fe.prototype,"video",void 0);Fe=gs([b("lustrous-video-lightbox")],Fe);export{tr as DEFAULT_LUSTROUS_LABELS,Pc as LUSTROUS_DIRECTIONAL_ICONS,mp as LUSTROUS_FILLED_ICON_NAMES,wd as LUSTROUS_GLOW_MASK_URL,bp as LUSTROUS_ICON_NAMES,zc as LUSTROUS_INLINE_END_ICONS,Al as LUSTROUS_SHORTCUT_SCOPE_ATTR,ao as LUSTROUS_STICKY_START_ATTR,Xe as LUSTROUS_STICKY_START_EVENT,Mo as LustrousActionBar,Rn as LustrousActiveShortcutsController,Bi as LustrousBackgroundGlow,ii as LustrousBadge,yr as LustrousBadgeIndicator,Z as LustrousBanner,ae as LustrousBottomSheet,A as LustrousBox,ne as LustrousButton,dt as LustrousButtonBase,$t as LustrousCheckBase,To as LustrousCheckbox,Me as LustrousChevronIcon,bs as LustrousCodeBlock,de as LustrousCollapsibleCard,Io as LustrousCollapsibleContainer,K as LustrousDialog,S as LustrousElement,ds as LustrousElicitation,et as LustrousFlex,Ye as LustrousFlexItem,Mt as LustrousGrid,Qs as LustrousGridItem,ts as LustrousIcon,le as LustrousIconButton,qt as LustrousImage,Ni as LustrousKbd,Se as LustrousKeyboardShortcutsModal,gt as LustrousLightboxBase,me as LustrousLink,_r as LustrousList,Vt as LustrousListItem,Is as LustrousLiveRegion,se as LustrousMediaController,j as LustrousMenu,st as LustrousModal,js as LustrousPhotoLightbox,X as LustrousPopover,_t as LustrousPressable,mi as LustrousProgressBar,Mi as LustrousProseDirectionScope,Qe as LustrousProseText,be as LustrousRadio,Qt as LustrousRadioGroup,yt as LustrousScrollableBox,Dt as LustrousSearchBar,ms as LustrousSegmentedControl,Ns as LustrousSegmentedList,Fa as LustrousSegmentedListButton,Mr as LustrousSegmentedListItem,ja as LustrousSegmentedListLink,it as LustrousSelect,As as LustrousShortcutController,Tt as LustrousShortcutScopeController,at as LustrousSidePanel,ve as LustrousSidebar,Cr as LustrousSidebarCollapse,za as LustrousSidebarDrawer,Ia as LustrousSidebarFooter,Ar as LustrousSidebarGroup,kt as LustrousSidebarHeader,ye as LustrousSidebarIconButton,B as LustrousSidebarItem,ps as LustrousSidebarMessage,Er as LustrousSidebarNav,It as LustrousSidebarPart,hs as LustrousSidebarScrollArea,te as LustrousSidebarSection,bi as LustrousSkeleton,ge as LustrousSnackbar,Be as LustrousSpinner,_e as LustrousSplitButton,Os as LustrousSwitch,He as LustrousTabs,rt as LustrousText,Ds as LustrousTextArea,N as LustrousTextInput,Dr as LustrousTimeline,Pt as LustrousTimelineItem,So as LustrousTogglableButton,$o as LustrousTogglableIconButton,Ft as LustrousTooltip,Fe as LustrousVideoLightbox,so as LustrousViewportController,zt as ROOT_SCOPE_ID,ir as ShortcutManager,O as breakpoints,Kr as buttonSize,Po as captureLightboxOriginRect,fp as clearCustomLustrousIcons,lo as countProseWords,ys as darkColors,wv as dismissSnack,ht as durations,pt as easings,co as estimateDirectionFromWordCounts,oe as estimateProseDirection,uo as findTechnicalLtrRanges,jr as focusRing,Ur as fonts,uu as formatShortcut,cu as formatShortcutHint,mu as getActiveShortcutIds,hu as getAriaKeyShortcuts,Li as getDocumentDirection,Wt as getLustrousLabels,Xs as getSharedShortcutManager,io as getShortcutKeyLabels,vd as getSnackbar,Ln as hasExternalOpenModalDialog,pu as hasOpenModalDialog,Cc as hasStrongLtrText,dr as hasStrongRtlText,Wr as iconButtonSize,Gr as iconScale,Ws as iconSizes,Yr as iconStrokes,au as installLustrousFonts,xn as installLustrousTheme,Hc as isInlineEndIcon,Zs as isMacPlatform,$l as isolateBidi,Ho as lightColors,k as lustrousBase,wt as lustrousBoxStyles,Oe as lustrousButtonStyles,Re as lustrousChevronStyles,yn as lustrousDarkDeclarations,Q as lustrousFocusRing,Qo as lustrousIconStyles,Oi as lustrousIconToneStyles,Jd as lustrousLightDeclarations,ft as lustrousStateLayer,Gh as lustrousTextShimmer,xl as lustrousTheme,vn as lustrousThemeCssText,y as lustrousType,Xd as lustrousTypography,sr as matchesParsedChord,du as matchesShortcut,Ks as menuCompactItem,qr as mobileTypeScale,Vi as mobileTypographySteps,Zr as motion,or as normalizeShortcutChords,cr as notifyStickyStart,On as parseShortcutChord,No as platterMaterialDark,vi as platterMaterialLight,ji as platterMaterialLightColors,Fo as platterMaterialLightShadows,Kt as radius,tu as readLustrousThemePreference,Xt as reconnectProseScopes,fu as registerActiveShortcut,pp as registerLustrousIcons,Nt as renderChevron,E as renderIcon,Le as renderIsolatedTechnicalTokens,bu as resetKeyboardShortcutsForTesting,Zt as resolveDirection,sa as resolveLanguageDirection,eu as resolveLustrousTheme,ar as resolveTracks,iu as setLustrousLabels,Qd as setLustrousTheme,xv as showSnack,qs as spacing,Vr as typeScale,qe as typography,Ys as typographyDeclarations,Ui as zIndex};
/*! Bundled license information:

@lit/reactive-element/css-tag.js:
  (**
   * @license
   * Copyright 2019 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

@lit/reactive-element/reactive-element.js:
lit-html/lit-html.js:
lit-element/lit-element.js:
@lit/reactive-element/decorators/custom-element.js:
@lit/reactive-element/decorators/property.js:
@lit/reactive-element/decorators/state.js:
@lit/reactive-element/decorators/event-options.js:
@lit/reactive-element/decorators/base.js:
@lit/reactive-element/decorators/query.js:
@lit/reactive-element/decorators/query-all.js:
@lit/reactive-element/decorators/query-async.js:
@lit/reactive-element/decorators/query-assigned-nodes.js:
lit-html/directive.js:
lit-html/directives/repeat.js:
  (**
   * @license
   * Copyright 2017 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

lit-html/is-server.js:
  (**
   * @license
   * Copyright 2022 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

@lit/reactive-element/decorators/query-assigned-elements.js:
  (**
   * @license
   * Copyright 2021 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

lit-html/directives/if-defined.js:
  (**
   * @license
   * Copyright 2018 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

lit-html/directive-helpers.js:
lit-html/directives/live.js:
  (**
   * @license
   * Copyright 2020 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)
*/
