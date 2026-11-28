#!/usr/bin/env node
/** Rebuild the read-only upstream/Desktop -> native consumer audit. No implementation is changed. */
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { createRequire } from 'node:module';
import { pathToFileURL, fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const arg = (name, fallback) => { const i = process.argv.indexOf(name); return i < 0 ? fallback : process.argv[i + 1]; };
const upstream = path.resolve(root, arg('--upstream', '.research/upstream/dsh-full'));
const sdk = path.resolve(arg('--sdk', 'E:/DSH-Tauri-data/dependencies/dsh-0.2.1-rc.5-41234040595'));
const out = path.resolve(root, arg('--out', '.cache/nonbilling-parity-inventory.json'));
const req = createRequire(path.join(upstream, 'package.json'));
const ts = req('typescript');
const include = await import(pathToFileURL(path.join(upstream, 'vendor/include/lib/index.js')).href);
const { parseEntryYaml, applyEntryPatches } = include;
const normalize = p => p.replaceAll('\\', '/');
const rel = p => normalize(path.relative(root, p));
const digest = value => crypto.createHash('sha256').update(value).digest('hex');
const sourceFiles = new Map();
const read = p => { const text = fs.readFileSync(p, 'utf8'); sourceFiles.set(rel(p), { path: rel(p), sha256: digest(text), bytes: Buffer.byteLength(text) }); return text; };
const json = p => JSON.parse(read(p));
const exists = p => fs.existsSync(p);
const dir = p => exists(p) ? fs.readdirSync(p, { withFileTypes: true }).sort((a,b) => a.name.localeCompare(b.name, 'en')) : [];
function walk(p, accept, result = []) { for (const entry of dir(p)) { if (entry.isDirectory() && !['node_modules','lib','.git','.desktop-build','.desktop-dev'].includes(entry.name)) walk(path.join(p, entry.name), accept, result); else if (entry.isFile() && accept(entry.name)) result.push(path.join(p, entry.name)); } return result; }
const unique = xs => [...new Set(xs)];
const countBy = (rows, key) => Object.fromEntries(unique(rows.map(x => x[key])).sort().map(k => [k, rows.filter(x => x[key] === k).length]));
const source = (p, line = 1, extra = {}) => ({ path: rel(p), line, ...extra });
const records = [];
const recordIds = new Map();
const add = r => { const id='cap-'+digest(JSON.stringify([r.kind,r.source,r.capability])).slice(0,20); const prior=recordIds.get(id); if(prior){prior.extractionOccurrences=(prior.extractionOccurrences??1)+1;return;} const row={id,nativeConsumer:[],testEvidence:[],status:'unknown',...r};records.push(row);recordIds.set(id,row); };

// Only two filesystem levels are inspected for package manifests; research build/runtime trees are never crawled.
const packages = new Map();
for (const group of dir(path.join(upstream,'packages'))) if(group.isDirectory()) for(const pkg of dir(path.join(upstream,'packages',group.name))) {
  const p = path.join(upstream,'packages',group.name,pkg.name,'package.json');
  if(pkg.isDirectory() && exists(p)) { const manifest=json(p); packages.set(manifest.name,{dir:path.dirname(p),manifest,group:group.name}); }
}
for (const p of ['apps/cli/package.json','apps/desktop/package.json']) { const manifest=json(path.join(upstream,p)); packages.set(manifest.name,{dir:path.dirname(path.join(upstream,p)),manifest,group:'apps'}); }
const profileOwner=path.join(upstream,'apps/desktop/src/project-manager.ts');
const profileText=read(profileOwner);
if(!profileText.includes('PROFILE_TEMPLATES.web') || !profileText.includes('initProfile(projectDir, WEB_PROFILE.bundles)')) throw new Error('Desktop profile ownership changed; inspect the profile before updating this audit.');
const templateFile=path.join(upstream,'packages/util/official-bundles/src/bundles.ts');
const templateText=read(templateFile);
const templateMatch=templateText.match(/\bweb:\s*\{\s*bundles:\s*\[([^\]]+)\]/);
if(!templateMatch) throw new Error('Cannot resolve Desktop web profile tuple.');
const bundleNames=[...templateMatch[1].matchAll(/'([^']+)'/g)].map(m=>m[1]);
const layers=[];
for(const name of bundleNames) { const pkg=packages.get(name); if(!pkg) throw new Error('Missing bundle '+name); for(const patch of [pkg.manifest.dsh.bundle.patch].flat()) { const p=path.resolve(pkg.dir,patch); layers.push({bundle:name,path:p,text:read(p)}); } }
const compositionRows=[];
let rowOrdinal=0;
for(const layer of layers) {
  const parsed=parseEntryYaml(layer.text);
  if(!Array.isArray(parsed)) throw new Error('Not a patch list: '+layer.path);
  layer.patches=parsed;
  const ids=[...layer.text.matchAll(/^[ \t]*-[ \t]+id:[ \t]*([^\r\n#]+)/gm)].map(m=>({id:m[1].trim().replace(/^['"]|['"]$/g,''),line:layer.text.slice(0,m.index).split('\n').length,used:false}));
  const locate=id=>{const found=ids.find(x=>!x.used&&x.id===id); if(found){found.used=true;return found.line;}return 1;};
  function collect(rows, scope, operation) { for(const row of rows) {
    if(!row || typeof row!=='object') continue;
    if(row.id) compositionRows.push({ordinal:++rowOrdinal,id:row.id,package:row.name??null,scope,operation,source:source(layer.path,locate(row.id)),disabled:row.disabled??false,config:row.config??null});
    if(Array.isArray(row.insert)) collect(row.insert, scope, 'insert');
    if(row.group && Array.isArray(row.config)) collect(row.config,scope+'/'+row.id,'group-member');
    if(Array.isArray(row.config?.plugins)) collect(row.config.plugins,'preset:'+row.config.id,'preset-member');
  }}
  collect(parsed,'host','patch');
}
const patchWarnings=[];
const composed=applyEntryPatches([],structuredClone(layers.flatMap(x=>x.patches)),(...args)=>patchWarnings.push(args.map(String).join(' '))).data;
const effective=[];
function flatten(rows,scope='host',parentDisabled=false) { for(const row of rows) {
  effective.push({row,scope,parentDisabled});
  if(row.group&&Array.isArray(row.config)) flatten(row.config,scope+'/'+row.id,parentDisabled||row.disabled===true);
  if(Array.isArray(row.config?.plugins)) flatten(row.config.plugins,'preset:'+row.config.id,parentDisabled||row.disabled===true);
}}
flatten(composed);
const environment={profile:'desktop',platform:'win32',primaryRuntime:'present',note:'Only recognized disabled expressions are evaluated. Config !!js is preserved without evaluation; user/home overlays are intentionally outside shipped defaults.'};
function activation(disabled,parent=false) {
  if(parent) return {state:'disabled',reason:'An owning group or preset row is disabled.'};
  if(disabled===true) return {state:'disabled',reason:'Literal disabled: true'};
  if(!disabled) return {state:'enabled',reason:'No disabled expression'};
  const x=disabled.__jsExpr;
  const value=new Map([
    ["ctx.get('profileContext')?.name !== 'desktop'",false],
    ["ctx.get('profileContext')?.name !== 'desktop' || !process.env.DSH_PRIMARY_RUNTIME",false],
    ["process.platform === 'win32'",true],["process.platform !== 'win32'",false],
    ["!ctx.get('profileContext')",false],
  ]).get(x);
  return value===undefined?{state:'conditional-unknown',reason:'Unrecognized expression; not executed by this read-only audit.',expression:x??disabled}:{state:value?'disabled':'enabled',reason:'Evaluated recognized Desktop/Windows predicate only',expression:x};
}
const billingPattern=/(?:billing|top[-_ ]?up|topup|recharge|purchase|payment|checkout|accountBalance|creditBalance|billingPortal)/i;
const billingReason=text=>billingPattern.test(text)?'Excluded only for payment, balance, usage billing or top-up behavior under the explicit nonbilling scope. Account login, policy notices, credentials and identity remain in scope.':null;
const rowByPackage=new Map();
for(const item of effective) {
  const a=activation(item.row.disabled,item.parentDisabled);
  const origins=compositionRows.filter(x=>x.id===item.row.id&&(x.scope===item.scope||x.scope==='host'&&item.scope==='host'));
  item.source=origins.find(x=>x.package)?.source??origins[0]?.source??source(layers[0].path);
  item.activation=a;
  item.excludeReason=billingReason(item.row.name??'');
  if(item.row.name) { const list=rowByPackage.get(item.row.name)??[];list.push(item);rowByPackage.set(item.row.name,list); }
  add({kind:'composition-row',source:item.source,capability:{id:item.row.id,package:item.row.name??null,scope:item.scope,activation:a,config:item.row.config??null,history:origins.map(x=>({ordinal:x.ordinal,operation:x.operation,source:x.source}))},status:item.excludeReason?'billing-excluded':a.state==='disabled'?'disabled-in-default-composition':'unknown',excludeReason:item.excludeReason});
}
for(const declaration of compositionRows)add({kind:'composition-declaration',source:declaration.source,package:declaration.package,plane:declaration.scope.startsWith('preset:')?'preset':'host',capability:{id:declaration.id,package:declaration.package,scope:declaration.scope,operation:declaration.operation,disabled:declaration.disabled,ordinal:declaration.ordinal},status:declaration.operation==='patch'?'composition-overlay-source':'composition-insertion-source',nativeConsumer:[],testEvidence:[]});
const duplicateComposition=[];
for(const scope of unique(compositionRows.map(x=>x.scope))) for(const id of unique(compositionRows.filter(x=>x.scope===scope).map(x=>x.id))) {
  const history=compositionRows.filter(x=>x.scope===scope&&x.id===id); if(history.length>1) duplicateComposition.push({scope,id,count:history.length,kind:history.filter(x=>x.operation!=='patch').length>1?'duplicate-insert-or-group-id':'intentional-overlay',sources:history.map(x=>({operation:x.operation,package:x.package,source:x.source}))});
}
const activePackages=new Set(effective.filter(x=>x.row.name&&x.activation.state!=='disabled'&&!x.excludeReason).map(x=>x.row.name.split('/').slice(0,2).join('/')));
const dependencyReachability=new Map([...activePackages].map(n=>[n,{reason:'effective-composition-row'}]));
const queue=[...activePackages];
while(queue.length){const name=queue.shift();const pkg=packages.get(name);if(!pkg)continue;for(const dep of Object.keys({...pkg.manifest.dependencies,...pkg.manifest.peerDependencies}))if(packages.has(dep)&&!dependencyReachability.has(dep)){dependencyReachability.set(dep,{reason:'dependency-of',parent:name});queue.push(dep);}}
// Client declaration metadata adds informational/static browser edges; preserve their origin.
for(const [name,pkg] of packages) if(dependencyReachability.has(name)) for(const dep of pkg.manifest.dsh?.client?.inject??[]) if(packages.has(dep)&&!dependencyReachability.has(dep))dependencyReachability.set(dep,{reason:'client-inject-of',parent:name});
const selectedPackages=[...dependencyReachability].filter(([n])=>packages.has(n)).sort(([a],[b])=>a.localeCompare(b));
const nativeTextFiles=walk(path.join(root,'internal'),n=>/\.(?:go|mjs|js)$/.test(n));
const nativeFiles=nativeTextFiles.map(p=>({path:p,rel:rel(p),text:read(p),test:/(?:_test\.go|\.test\.m?js)$/.test(p)}));
const nativeProduction=nativeFiles.filter(x=>!x.test),nativeTests=nativeFiles.filter(x=>x.test);
const uncomment=text=>text.replace(/\/\*[\s\S]*?\*\//g,m=>m.replace(/[^\n]/g,' ')).replace(/^[ \t]*\/\/.*$/gm,'');
for(const file of nativeFiles){file.code=uncomment(file.text);file.textLines=file.text.split(/\r?\n/);file.codeLines=file.code.split(/\r?\n/);}
const referenceCache=new Map();
function refs(term,files=nativeProduction,limit=30){const group=files===nativeProduction?'production':files===nativeTests?'tests':null;const key=group?JSON.stringify([group,term,limit]):null;if(key&&referenceCache.has(key))return referenceCache.get(key);const found=[];for(const f of files){let at=-1;while((at=f.code.indexOf(term,at+1))>=0){const line=f.code.slice(0,at).split('\n').length;found.push({path:f.rel,line,excerpt:f.textLines[line-1].trim().slice(0,320)});if(found.length>=limit){if(key)referenceCache.set(key,found);return found;}}}if(key)referenceCache.set(key,found);return found;}
function wordRefs(term,files=nativeProduction,limit=30){if(!term)return[];const pattern=new RegExp('\\b'+term.replace(/[.*+?^$()|[\]\\]/g,'\\$&')+'\\b');const found=[];for(const f of files)for(const [i,line]of f.codeLines.entries())if(pattern.test(line)){found.push({path:f.rel,line:i+1,excerpt:f.textLines[i].trim().slice(0,320)});if(found.length>=limit)return found;}return found;}
const methodCallRefs=(service,method)=>{const result=[]; for(const x of refs('"'+service+'/'+method+'"',nativeProduction.filter(f=>f.rel==='internal/host/dsh/administration.mjs')))result.push({...x,match:'registered-administration-route'});for(const f of nativeProduction){const patterns=[new RegExp('(?:[A-Za-z_]*[Cc]all)\\s*\\(\\s*(?:[^,\\n]+,\\s*)?'+JSON.stringify(service)+'\\s*,\\s*'+JSON.stringify(method),'g')];for(const re of patterns)for(const m of f.code.matchAll(re))result.push({path:f.rel,line:f.code.slice(0,m.index).split('\n').length,excerpt:m[0].slice(0,280),match:'literal-service-method-call'});}return result;};
const rootProviderFile=path.join(root,'internal/app/native_plugins_integration.go');
const rootProvider=sourceFiles.has(rel(rootProviderFile))?nativeFiles.find(f=>f.path===rootProviderFile).code:read(rootProviderFile);
const runtimeServiceFile=nativeFiles.find(f=>f.rel==='internal/plugins/nativeplugin/services.go');
const runtimeNames=runtimeServiceFile?.code.match(/var runtimeServiceNames = \[\]string\{([\s\S]*?)\}/)?.[1]??'';
const serviceProviders=new Map();
for(const m of runtimeNames.matchAll(/"([^"]+)"/g))serviceProviders.set(m[1],{kind:'runtime-built-in',source:source(path.join(root,'internal/plugins/nativeplugin/services.go'),runtimeServiceFile.text.slice(0,runtimeServiceFile.text.indexOf('var runtimeServiceNames')).split('\n').length)});
const servicesBlock=rootProvider.match(/Services:\s*map\[string\]any\{([\s\S]*?)\n\s*\},/)?.[1]??'';
for(const m of servicesBlock.matchAll(/"([^"]+)"\s*:\s*([^,\n]+)/g)) serviceProviders.set(m[1],{kind:'root-provider',expression:m[2].trim(),source:source(rootProviderFile,rootProvider.slice(0,rootProvider.indexOf(m[0])).split('\n').length)});
const faceFiles={slots:['internal/plugins/nativeplugin/ctx_faces.go','internal/plugins/nativeplugin/engine.go'],locale:['internal/plugins/nativeplugin/ctx_faces.go'],commands:['internal/plugins/nativeplugin/ctx_faces.go','internal/plugins/nativeplugin/command_wiring.go'],commandUi:['internal/plugins/nativeplugin/ctx_faces.go','internal/plugins/nativeplugin/command_wiring.go'],contextMenus:['internal/plugins/nativeplugin/ctx_faces.go','internal/plugins/nativeplugin/menu_wiring.go'],shortcuts:['internal/plugins/nativeplugin/shortcuts_face.go','internal/app/native_shortcuts_provider.go'],sessions:['internal/plugins/nativeplugin/sessions_face.go','internal/app/native_sessions_catalog.go'],layout:['internal/app/native_plugins_layout.go'],theme:['internal/app/native_plugins_theme.go'],configForms:['internal/app/native_config_forms.go']};
faceFiles.commandUi=unique([...(faceFiles.commandUi??[]),'internal/plugins/nativeplugin/ctx_faces.go']);
faceFiles.locale=unique([...(faceFiles.locale??[]),'internal/plugins/nativeplugin/locale.go']);
const providerReferenceCache=new Map();
function providerRefs(service,method){
 const cacheKey=JSON.stringify([service,method]);if(providerReferenceCache.has(cacheKey))return providerReferenceCache.get(cacheKey);
 const provider=serviceProviders.get(service);if(!provider)return[];
 const fn=provider.expression?.match(/[.]([A-Za-z_]\w*)\s*[(]/)?.[1];
 const blocks=[];
 if(fn)for(const file of nativeProduction){
  const begin=file.code.search(new RegExp('^func .*\\b'+fn+'\\s*[(]','m'));if(begin<0)continue;
  const next=file.code.slice(begin+1).search(/^func /m),end=next<0?file.code.length:begin+1+next;
  const body=file.code.slice(begin,end),signature=body.slice(0,body.indexOf('{'));
  blocks.push({...file,code:file.code.slice(0,begin).replace(/[^\n]/g,' ')+body});
  const receiver=signature.match(/[)]\s+[*]?([A-Za-z_]\w*)\s*$/)?.[1];
  if(receiver)for(const candidate of nativeProduction){
   const binding=candidate.code.search(new RegExp('^func [(][^)]*[*]?\\b'+receiver+'[)] BindNativeService\\s*[(]','m'));if(binding<0)continue;
   const following=candidate.code.slice(binding+1).search(/^func /m),stop=following<0?candidate.code.length:binding+1+following;
   blocks.push({...candidate,code:candidate.code.slice(0,binding).replace(/[^\n]/g,' ')+candidate.code.slice(binding,stop)});
  }
 }
 const companions=nativeProduction.filter(f=>(faceFiles[service]??[]).includes(f.rel)&&f.rel!=='internal/app/native_plugins_integration.go');
 const selected=[...blocks,...companions];
 const result=(method?refs('"'+method+'"',selected):[]).map(x=>({...x,match:'native-face-key',provider}));
 providerReferenceCache.set(cacheKey,result);return result;
}
const nativeSlotRefs=slot=>{let direct=refs('"'+slot+'"',nativeProduction.filter(f=>!f.rel.startsWith('internal/plugins/nativeplugin/slot_contract')));const domain=slot.split('.')[0];const generic=refs('Contributions("'+domain+'")',nativeProduction.filter(f=>!f.rel.startsWith('internal/plugins/nativeplugin/')));return unique([...direct,...generic].map(x=>JSON.stringify(x))).map(x=>JSON.parse(x));};
function testRefs(terms){const found=[];for(const term of unique(terms).filter(x=>x&&x.length>2))for(const x of refs(term,nativeTests,12))if(!found.some(y=>y.path===x.path&&y.line===x.line))found.push({...x,kind:'static-test-reference',executed:false,result:'not-run-by-this-audit'});return found.slice(0,24);}
const codeFiles=[];
for(const [name] of selectedPackages){const pkg=packages.get(name);for(const p of walk(path.join(pkg.dir,'src'),n=>/\.(?:ts|tsx)$/.test(n)&&!n.endsWith('.d.ts')))codeFiles.push({path:p,package:name,plane:normalize(p).includes('/src/client/')?'client':'host'});}
for(const p of walk(path.join(upstream,'apps/desktop/src'),n=>/\.(?:ts|tsx)$/.test(n)&&!n.endsWith('.d.ts')))if(!codeFiles.some(x=>x.path===p))codeFiles.push({path:p,package:'@deepseek-ai/dsh-desktop',plane:'desktop-native'});
for(const p of walk(path.join(upstream,'apps/desktop/renderer'),n=>n.endsWith('.js')))codeFiles.push({path:p,package:'@deepseek-ai/dsh-desktop',plane:'desktop-native'});
const astFiles=codeFiles.map(f=>({...f,text:read(f.path)})).map(f=>({...f,ast:ts.createSourceFile(f.path,f.text,ts.ScriptTarget.Latest,true,f.path.endsWith('x')?ts.ScriptKind.TSX:ts.ScriptKind.TS)}));
const lineOf=(f,node)=>f.ast.getLineAndCharacterOfPosition(node.getStart(f.ast)).line+1;
const nodeSource=(f,node)=>source(f.path,lineOf(f,node));
const nameOf=n=>n&&('text'in n)?String(n.text):n?.getText?.()??null;
const isPublic=node=>node.name?.kind!==ts.SyntaxKind.PrivateIdentifier&&!(node.modifiers??[]).some(m=>[ts.SyntaxKind.PrivateKeyword,ts.SyntaxKind.ProtectedKeyword,ts.SyntaxKind.StaticKeyword].includes(m.kind));
const declarationIndex=new Map();
for(const f of astFiles){const visit=n=>{if((ts.isInterfaceDeclaration(n)||ts.isClassDeclaration(n)||ts.isTypeAliasDeclaration(n))&&n.name){const key=n.name.text;const list=declarationIndex.get(key)??[];list.push({f,node:n});declarationIndex.set(key,list);}ts.forEachChild(n,visit);};visit(f.ast);}
function resolveDecl(type,f){if(!type)return[];let name;if(ts.isTypeReferenceNode(type))name=(ts.isIdentifier(type.typeName)?type.typeName.text:type.typeName.getText(f.ast)).split('.').at(-1);else if(ts.isImportTypeNode(type))name=type.qualifier?.getText(f.ast).split('.').at(-1);else return[];const matches=declarationIndex.get(name)??[];const local=matches.filter(x=>x.f.package===f.package);return local.length?local:matches;}
function contractMembers(type,f,prefix='',seen=new Set(),depth=0){if(!type||depth>5)return[];if(ts.isUnionTypeNode(type)||ts.isIntersectionTypeNode(type))return type.types.flatMap(t=>contractMembers(t,f,prefix,seen,depth+1));let owners=[];if(ts.isTypeLiteralNode(type))owners=[{f,node:type}];else owners=resolveDecl(type,f);const result=[];for(const owner of owners){const key=owner.f.path+':'+owner.node.pos;if(seen.has(key))continue;const next=new Set([...seen,key]);if(ts.isTypeAliasDeclaration(owner.node)){result.push(...contractMembers(owner.node.type,owner.f,prefix,next,depth+1));continue;}for(const m of owner.node.members??[]){if(!isPublic(m)||!m.name||m.name.kind===ts.SyntaxKind.ComputedPropertyName)continue;const name=nameOf(m.name);if(name==='constructor')continue;const full=prefix+name;if(ts.isMethodSignature(m)||ts.isMethodDeclaration(m)||ts.isGetAccessor(m)||ts.isSetAccessor(m)||ts.isPropertySignature(m)||ts.isPropertyDeclaration(m)){const method=ts.isMethodSignature(m)||ts.isMethodDeclaration(m)||(m.type && ts.isFunctionTypeNode(m.type));result.push({name:full,kind:method?'method':'property',signature:m.getText(owner.f.ast).split(/\{\s*\n/)[0].slice(0,1600),source:nodeSource(owner.f,m),declarationOwner:nameOf(owner.node.name),resolution:owners.length>1?'ambiguous-type-name':'resolved'});if(!method&&m.type)result.push(...contractMembers(m.type,owner.f,full+'.',next,depth+1));}}for(const heritage of owner.node.heritageClauses??[])for(const t of heritage.types){const fake=ts.factory.createTypeReferenceNode(t.expression.getText(owner.f.ast));result.push(...contractMembers(fake,owner.f,prefix,next,depth+1));}}return result;}
const serviceDeclarations=[];
const dynamicExtractions=[];
const constantIndex=new Map();for(const f of astFiles){const scan=n=>{if(ts.isVariableDeclaration(n)&&ts.isIdentifier(n.name)&&n.initializer){const rows=constantIndex.get(n.name.text)??[];rows.push({f,node:n.initializer});constantIndex.set(n.name.text,rows);}ts.forEachChild(n,scan);};scan(f.ast);}
const literal=(node,f,depth=0)=>{if(!node||depth>6)return null;if(ts.isStringLiteralLike(node)||ts.isNumericLiteral(node))return node.text;if(ts.isParenthesizedExpression(node)||ts.isAsExpression(node)||ts.isSatisfiesExpression(node))return literal(node.expression,f,depth+1);if(ts.isIdentifier(node)){const rows=constantIndex.get(node.text)??[];const local=rows.filter(x=>x.f.path===f.path),pkg=rows.filter(x=>x.f.package===f.package);const choices=local.length?local:pkg.length?pkg:rows;if(choices.length===1)return literal(choices[0].node,choices[0].f,depth+1);}return null;};
const objectProp=(node,key)=>ts.isObjectLiteralExpression(node??{})?node.properties.find(p=>p.name&&nameOf(p.name)===key):null;
const valueOfProp=(node,key,f)=>{const p=objectProp(node,key);return p&&'initializer'in p?literal(p.initializer,f):null;};
function callPath(n,f){if(ts.isPropertyAccessExpression(n))return callPath(n.expression,f)+'.'+n.name.text;if(ts.isIdentifier(n))return n.text;return n.getText(f.ast).slice(0,200);}
const userEntryKinds=new Set(['slot-contribution','shortcut-registration','command-registration','desktop-preload-method']);
for(const f of astFiles){
  if(f.plane==='desktop-native'){
    const exports=f.ast.statements.filter(n=>(n.modifiers??[]).some(x=>x.kind===ts.SyntaxKind.ExportKeyword)).map(n=>({kind:ts.SyntaxKind[n.kind],name:n.name?nameOf(n.name):n.getText(f.ast).slice(0,160),source:nodeSource(f,n)}));
    add({kind:'desktop-module-surface',source:source(f.path),package:f.package,plane:'desktop-native',capability:{module:rel(f.path),exports},status:'desktop-module-behavior-unverified'});
  }
  const visit=n=>{
    if(f.plane==='desktop-native'&&(ts.isFunctionDeclaration(n)&&n.name&&(n.modifiers??[]).some(x=>x.kind===ts.SyntaxKind.ExportKeyword)||ts.isMethodDeclaration(n)&&ts.isClassDeclaration(n.parent)&&isPublic(n))){const method=nameOf(n.name);add({kind:'desktop-native-operation',source:nodeSource(f,n),package:f.package,plane:'desktop-native',capability:{method,signature:n.getText(f.ast).split(/\{\s*\n/)[0].slice(0,1300)},nativeConsumer:wordRefs(method,nativeProduction,8),testEvidence:testRefs([method]),status:'desktop-native-equivalent-unknown'});}
    if(ts.isInterfaceDeclaration(n)&&n.name.text==='Context'&&n.parent&&ts.isModuleBlock(n.parent))for(const member of n.members){if(!member.name||!member.type)continue;const service=nameOf(member.name);const members=contractMembers(member.type,f);serviceDeclarations.push({service,type:member.type.getText(f.ast),package:f.package,plane:f.plane,source:nodeSource(f,member),members:members.length,unknown:members.length===0?'No concrete service member type resolved; inspect imported alias or indexed/generic type.':null});add({kind:'service-provider-declaration',source:nodeSource(f,member),package:f.package,plane:f.plane,capability:{service,type:member.type.getText(f.ast),members:members.length},nativeConsumer:serviceProviders.has(service)?[serviceProviders.get(service)]:[],status:f.plane!=='client'?'host-runtime-service-unverified':serviceProviders.has(service)?'provider-present-unverified':'native-provider-gap',testEvidence:testRefs([service])});for(const m of members){const consumers=providerRefs(service,m.name.split('.')[0]);add({kind:'public-service-'+m.kind,source:m.source,package:f.package,plane:f.plane,capability:{service,method:m.name,typeOwner:m.declarationOwner,signature:m.signature,resolution:m.resolution,serviceDeclaration:nodeSource(f,member)},nativeConsumer:consumers,testEvidence:testRefs([service+'.'+m.name,m.name]),status:f.plane!=='client'?'host-runtime-service-unverified':!serviceProviders.has(service)?'native-provider-gap':consumers.length?'static-consumer-found-unverified':'provider-method-unknown'});}}
    if((ts.isMethodDeclaration(n)||ts.isMethodSignature(n))&&n.name){const decorators=ts.canHaveDecorators(n)?ts.getDecorators(n):undefined;for(const decorator of decorators??[]){const expr=decorator.expression;const called=ts.isCallExpression(expr);const label=called?expr.expression.getText(f.ast):expr.getText(f.ast);if(label==='Remote'){const method=called&&ts.isStringLiteralLike(expr.arguments[0]??{})?expr.arguments[0].text:nameOf(n.name);let owner=n.parent;const constructor=owner.members?.find(x=>ts.isConstructorDeclaration(x));const ns=constructor?.getText(f.ast).match(/namespace:\s*['"]([^'"]+)['"]/)?.[1]??constructor?.getText(f.ast).match(/super\(\s*ctx\s*,\s*['"]([^'"]+)['"]/)?.[1]??f.text.match(/namespace:\s*['"]([^'"]+)['"]/)?.[1]??null;const consumers=ns?methodCallRefs(ns,method):[];const contextNames=serviceDeclarations.filter(x=>x.type===nameOf(owner.name)).map(x=>x.service);for(const contextName of contextNames)for(const x of refs('.'+contextName+'.'+nameOf(n.name)+'('))consumers.push({...x,match:'direct-real-host-service-call'});add({kind:'host-remote-method',source:nodeSource(f,n),package:f.package,plane:'host',capability:{namespace:ns,method,implementationMethod:nameOf(n.name),signature:n.getText(f.ast).split(/\{\s*\n/)[0].slice(0,1800),stream:called&&expr.arguments.some(a=>a.getText(f.ast).includes('stream')),serviceOwner:nameOf(owner.name)},nativeConsumer:consumers,testEvidence:testRefs([ns?ns+'.'+method:method,method]),status:consumers.some(x=>x.match!=='registered-administration-route')?'static-consumer-found-unverified':consumers.length?'adapter-route-no-native-root-call':'host-remote-consumer-unknown'});}}}
    if(ts.isCallExpression(n)){
      const cp=callPath(n.expression,f),arg0=n.arguments[0];
      if(f.plane==='desktop-native'&&(/^(?:app|dialog|shell|clipboard|nativeTheme|session|powerMonitor|systemPreferences)\./.test(cp)||/[.](?:setWindowOpenHandler|setPermissionRequestHandler|setPermissionCheckHandler|setCertificateVerifyProc|downloadURL|openDevTools|loadURL|loadFile|insertCSS|executeJavaScript)$/.test(cp)))add({kind:'desktop-electron-operation',source:nodeSource(f,n),package:f.package,plane:'desktop-native',capability:{operation:cp,arguments:n.arguments.map(x=>x.getText(f.ast).slice(0,300))},nativeConsumer:[],testEvidence:[],status:'desktop-native-equivalent-unknown'});
      if(f.plane==='desktop-native'&&/[.](?:on|once|addEventListener)$/.test(cp)&&literal(arg0,f))add({kind:'desktop-lifecycle-event',source:nodeSource(f,n),package:f.package,plane:'desktop-native',capability:{owner:cp.slice(0,cp.lastIndexOf('.')),event:literal(arg0,f),handler:n.arguments[1]?.getText(f.ast).slice(0,450)},nativeConsumer:[],testEvidence:[],status:'desktop-native-equivalent-unknown'});
      if(/(?:[.]connection[.]fetch[.]register|[.]webServer[.](?:route|register))$/.test(cp)){
        const route=valueOfProp(arg0,'path',f)??literal(arg0,f),methodProp=objectProp(arg0,'methods');
        const methods=methodProp&&'initializer'in methodProp&&ts.isArrayLiteralExpression(methodProp.initializer)?methodProp.initializer.elements.map(x=>literal(x,f)):null;
        add({kind:'host-http-route',source:nodeSource(f,n),package:f.package,plane:'host',capability:{route,methods,registration:cp,expression:n.getText(f.ast).slice(0,1500)},nativeConsumer:route?refs(route):[],testEvidence:testRefs([route]),status:route?'host-http-equivalent-unknown':'dynamic-target-unknown'});
      }
      if(f.plane==='client'&&/^ctx\.[a-zA-Z][\w]*(?:\.[a-zA-Z][\w]*)+$/.test(cp)&&!cp.startsWith('ctx.slots.')&&!cp.startsWith('ctx.fiber.')) {
        const parts=cp.slice(4).split('.'), service=parts[0], method=parts.slice(1).join('.');
        const consumers=service==='remote'&&parts.length>=3?methodCallRefs(parts[1],parts.slice(2).join('.')):providerRefs(service,parts[1]);
        add({kind:'client-service-use',source:nodeSource(f,n),package:f.package,plane:'client',capability:{service,method,call:cp,arguments:n.arguments.map(a=>a.getText(f.ast).slice(0,260))},nativeConsumer:consumers,testEvidence:testRefs([cp.slice(4),parts.at(-1)]),status:consumers.length?'static-consumer-found-unverified':service==='remote'?'host-remote-consumer-unknown':serviceProviders.has(service)?'provider-method-unknown':'native-provider-gap'});
      }
      if(/(?:^|\.)slots\.(register|registerFactory|inject)$/.test(cp)){
        const method=cp.split('.').at(-1);let slot=method==='inject'?literal(arg0,f):valueOfProp(arg0,'name',f);const dynamic=slot===null;
        const kind=method==='inject'?'slot-injection':method==='registerFactory'?'slot-factory':'slot-contribution';
        const consumers=slot?nativeSlotRefs(slot):[];const id=arg0&&valueOfProp(arg0,'id',f);const key=arg0&&valueOfProp(arg0,'key',f);
        add({kind,source:nodeSource(f,n),package:f.package,plane:f.plane,capability:{slot,id,key,domain:slot?.split('.')[0]??null,expression:dynamic?n.getText(f.ast).slice(0,1100):null,userEntry:kind==='slot-contribution'?slot:null},nativeConsumer:consumers,testEvidence:testRefs([slot,id].filter(Boolean)),status:dynamic?'dynamic-target-unknown':consumers.some(x=>!x.path.startsWith('internal/'))?'static-consumer-found-unverified':consumers.length?'registered-no-root-consumer':'slot-consumer-unknown'});
        const children=objectProp(arg0,'children');if(children&&'initializer'in children&&ts.isObjectLiteralExpression(children.initializer))for(const p of children.initializer.properties){if(!p.name)continue;const child=nameOf(p.name);add({kind:'slot-domain-declaration',source:nodeSource(f,p),package:f.package,plane:f.plane,capability:{slot:child,parent:slot,domain:child?.split('.')[0],declaration:p.getText(f.ast).slice(0,700)},nativeConsumer:nativeSlotRefs(child),testEvidence:testRefs([child]),status:nativeSlotRefs(child).some(x=>!x.path.startsWith('internal/'))?'static-consumer-found-unverified':'slot-consumer-unknown'});}
      }else if(/^(?:ctx|scope)\..*\.(?:register|provide|define|register[A-Z]\w*|provide[A-Z]\w*)$/.test(cp)||cp==='ctx.provide'){
        const target=cp.slice(4,cp.lastIndexOf('.')),method=cp.split('.').at(-1);const id=literal(arg0,f)??valueOfProp(arg0,'id',f)??valueOfProp(arg0,'name',f);const kind=target==='shortcuts'?'shortcut-registration':/command/i.test(target)?'command-registration':'contribution-registration';
        add({kind,source:nodeSource(f,n),package:f.package,plane:f.plane,capability:{target,method,id,expression:n.getText(f.ast).slice(0,1200),userEntry:userEntryKinds.has(kind)?id:null},nativeConsumer:id?refs('"'+id+'"'):[],testEvidence:testRefs([id]),status:id?'registration-consumer-unverified':'dynamic-target-unknown'});
      }
      if(cp==='contextBridge.exposeInMainWorld'){
        const global=literal(arg0,f),value=n.arguments[1];const methods=[];
        function objectMethods(object,prefix=''){if(!ts.isObjectLiteralExpression(object??{}))return;for(const p of object.properties){if(!p.name)continue;const key=prefix+nameOf(p.name);if(ts.isMethodDeclaration(p)||ts.isPropertyAssignment(p)&&(ts.isArrowFunction(p.initializer)||ts.isFunctionExpression(p.initializer)))methods.push({method:key,node:p});else if(ts.isPropertyAssignment(p)&&ts.isObjectLiteralExpression(p.initializer))objectMethods(p.initializer,key+'.');}}
        objectMethods(value);add({kind:'desktop-preload-global',source:nodeSource(f,n),package:f.package,plane:'desktop-native',capability:{global,expression:value?.getText(f.ast).slice(0,700),directMethods:methods.length},nativeConsumer:global?refs('"'+global+'"'):[],testEvidence:testRefs([global]),status:'desktop-native-unverified'});
        for(const m of methods)add({kind:'desktop-preload-method',source:nodeSource(f,m.node),package:f.package,plane:'desktop-native',capability:{global,method:m.method,expression:m.node.getText(f.ast).slice(0,1100),billingExcluded:global==='dshPlatform'},excludeReason:global==='dshPlatform'?'Usage/top-up Platform document is explicitly outside nonbilling parity.':null,status:global==='dshPlatform'?'billing-excluded':'desktop-native-unverified',nativeConsumer:refs(m.method),testEvidence:testRefs([global,m.method])});
      }
      if(cp==='ipcMain.handle'||cp==='ipcMain.on')add({kind:'desktop-ipc-handler',source:nodeSource(f,n),package:f.package,plane:'desktop-native',capability:{channel:literal(arg0,f)??arg0?.getText(f.ast),handlerKind:cp},nativeConsumer:[],testEvidence:[],status:'desktop-native-unverified'});
    }
    if(ts.isVariableDeclaration(n)&&n.name&&n.name.getText(f.ast)==='inject'&&n.initializer&&ts.isArrayLiteralExpression(n.initializer))for(const item of n.initializer.elements){const service=literal(item,f);if(service){const base=service.split('.')[0];add({kind:'service-injection',source:nodeSource(f,item),package:f.package,plane:f.plane,capability:{service,requiredBy:f.package},nativeConsumer:serviceProviders.has(service)?[serviceProviders.get(service)]:serviceProviders.has(base)?[serviceProviders.get(base)]:[],status:f.plane!=='client'?'host-runtime-service-unverified':serviceProviders.has(service)?'provider-present-unverified':service.includes('.')?'namespaced-provider-unknown':'native-provider-gap'});}}
    if(ts.isInterfaceDeclaration(n)&&f.plane==='desktop-native'&&/^(?:Dsh.*Api|.*Bridge|.*Api)$/.test(n.name.text)){
      for(const member of contractMembers(ts.factory.createTypeReferenceNode(n.name.text),f).filter(x=>x.kind==='method'))add({kind:'desktop-public-api',source:member.source,package:f.package,plane:'desktop-native',capability:{interface:n.name.text,method:member.name,signature:member.signature},nativeConsumer:refs(member.name.split('.').at(-1)),testEvidence:testRefs([member.name]),status:'desktop-native-unverified'});
    }
    if(ts.isVariableDeclaration(n)&&n.name&&/^(?:DESKTOP|MANDATORY|PLATFORM)_IPC$/.test(n.name.getText(f.ast))&&n.initializer){let object=n.initializer;if(ts.isAsExpression(object))object=object.expression;if(ts.isObjectLiteralExpression(object))for(const p of object.properties){if(!p.name||!('initializer'in p))continue;add({kind:'desktop-ipc-channel',source:nodeSource(f,p),package:f.package,plane:'desktop-native',capability:{table:n.name.getText(f.ast),key:nameOf(p.name),channel:literal(p.initializer,f)},excludeReason:n.name.getText(f.ast)==='PLATFORM_IPC'?'Usage/top-up Platform IPC is explicitly outside nonbilling parity.':null,status:n.name.getText(f.ast)==='PLATFORM_IPC'?'billing-excluded':'desktop-native-unverified'});}}
    if(ts.isInterfaceDeclaration(n)&&n.name.text==='SlotMap')for(const p of n.members)if(p.name)add({kind:'slot-type-contract',source:nodeSource(f,p),package:f.package,plane:f.plane,capability:{slot:nameOf(p.name),signature:p.getText(f.ast).slice(0,1000)},nativeConsumer:nativeSlotRefs(nameOf(p.name)),status:'slot-contract-unverified'});
    ts.forEachChild(n,visit);
  };visit(f.ast);
}

for(const p of walk(path.join(upstream,'apps/desktop/renderer'),n=>n.endsWith('.html'))){const text=read(p);const entries=[...text.matchAll(/<(?:button|a|input|select)\b([^>]*?)(?:>|\/\/>)/g)].map(m=>({attributes:m[1],line:text.slice(0,m.index).split('\n').length}));add({kind:'desktop-native-document',source:source(p),package:'@deepseek-ai/dsh-desktop',plane:'desktop-native',capability:{document:path.basename(p),title:text.match(/<title>([^<]*)<\/title>/)?.[1]??null,userEntries:entries},nativeConsumer:[],testEvidence:testRefs([path.basename(p)]),status:'desktop-native-equivalent-unknown'});}
// Explicit lifecycle capabilities complement IPC and ordinary plugin registrations.
const lifecycle=[
 ['single-instance','single-instance.ts','startup_windows.go','Acquire|SingleInstance|singleInstance'],
 ['backend-start-stop','backend-controller.ts','runtime.go','close|Close|start|Start'],
 ['host-owned-authentication','parent-authentication.ts','internal/host/dsh/dsh.go','token|Token|cookie|Cookie'],
 ['profile-recovery-disable-plugins','project-manager.ts','official_host_recovery.go','recover|Recover|disable'],
 ['fatal-error-report-and-recovery','fatal-recovery.ts','official_host_recovery.go','recover|Recover|error|Error'],
 ['crash-report-retention','crash-report.ts','official_host_recovery.go','report|Report|crash|Crash'],
 ['close-confirm-running-tasks','quit-confirmation.ts','official_window.go','quit|Quit|close|Close'],
 ['tray-background-reopen-quit','tray.ts','official_tray.go','tray|Tray|quit|Quit'],
 ['external-browser-directory-picker','directory-picker.ts','official_workspace_picker.go','picker|Picker|directory|Directory'],
 ['native-file-save-clipboard','file-actions.ts','official_file_actions_windows.go','Save|Clipboard|save|clipboard'],
 ['native-file-drag-lifecycle','file-drag.ts','official_file_actions_windows.go','drag|Drag'],
 ['browser-guest-sandbox-and-partitions','browser-guests.ts','official_browser_panel.go','browser|Browser'],
 ['microphone-permission','microphone-permissions.ts','official_browser_panel.go','microphone|Microphone'],
 ['native-keyboard-recording','keyboard.ts','official_shortcuts_runtime.go','shortcut|Shortcut'],
 ['command-installation-repair','command-management.ts','official_cli_management.go','command|Command'],
 ['window-layout-persistence','windows-layout.ts','official_window.go','Window|window'],
 ['startup-failure-retry','startup-error.ts','startup.go','retry|Retry|error|Error'],
 ['update-channel-and-status','update-channel.ts','official_app_update.go','channel|Channel'],
 ['update-download-verify-install','update-coordinator.ts','official_app_update.go','update|Update'],
 ['update-stop-tasks-before-restart','update-coordinator.ts','official_runtime_updater.go','stop|Stop|restart|Restart'],
 ['mandatory-update-gate','mandatory-update-policy.ts','official_app_update.go','mandatory|Mandatory'],
 ['update-rollback-journal','update-journal.ts','official_runtime_updater.go','journal|Journal|rollback|Rollback'],
 ['welcome-onboarding-account','welcome-window.ts','official_onboarding.go','onboarding|Onboarding'],
 ['locale-bootstrap-native-theme','locale-cache.ts','official_locale.go','locale|Locale'],
 ['operation-history-export','operation-report.ts','official_feedback.go','report|Report'],
 ['application-menu-and-about','main.ts','official_more_menu.go','menu|Menu'],
];
for(const [id,up,go,pattern]of lifecycle){const p=path.join(upstream,'apps/desktop/src',up);if(!exists(p))continue;const sourceGo=go.startsWith('internal/')?go:`internal/app/${go}`;const f=nativeProduction.filter(x=>x.rel===sourceGo);const consumers=refs('',f,1).length?f.flatMap(x=>x.code.split(/\r?\n/).map((line,i)=>({line,i})).filter(x=>new RegExp(pattern).test(x.line)).slice(0,8).map(x=>({path:sourceGo,line:x.i+1,excerpt:x.line.trim().slice(0,260)}))):[];add({kind:'desktop-lifecycle',source:source(p),package:'@deepseek-ai/dsh-desktop',plane:'desktop-native',capability:{id},nativeConsumer:consumers,testEvidence:testRefs([id,up.replace('.ts','')]),status:consumers.length?'static-consumer-found-unverified':'desktop-native-consumer-unknown'});}

// Installed runtime is a separate baseline, never silently treated as the newer source checkout.
const sdkManifestPath=path.join(sdk,'node_modules/@deepseek-ai/dsh/package.json');
const installed={root:normalize(sdk),available:exists(sdkManifestPath),version:null,composition:[],missingPackages:[],versionDifferences:[],effectiveRows:[],compositionDifferences:[]};
const installedPatches=[];
if(installed.available){installed.version=json(sdkManifestPath).version;for(const name of bundleNames){const p=path.join(sdk,'node_modules',name,'package.json');if(!exists(p)){installed.missingPackages.push(name);continue;}const pkg=json(p);for(const patch of [pkg.dsh?.bundle?.patch??[]].flat()){const file=path.resolve(path.dirname(p),patch);if(exists(file)){const text=read(file);installedPatches.push(...parseEntryYaml(text));installed.composition.push({bundle:name,source:source(file),sha256:digest(text),lineCount:text.split('\n').length});}}}for(const [name]of selectedPackages){const p=path.join(sdk,'node_modules',name,'package.json');if(!exists(p)){installed.missingPackages.push(name);continue;}const manifest=json(p);const expected=packages.get(name).manifest.version;if(manifest.version!==expected)installed.versionDifferences.push({package:name,sourceVersion:expected,installedVersion:manifest.version});}}
if(installedPatches.length){const data=applyEntryPatches([],structuredClone(installedPatches),()=>{}).data;const gather=(rows,scope='host')=>{for(const row of rows){installed.effectiveRows.push({id:row.id,package:row.name??null,scope,disabled:row.disabled??false});if(row.group&&Array.isArray(row.config))gather(row.config,scope+'/'+row.id);if(Array.isArray(row.config?.plugins))gather(row.config.plugins,'preset:'+row.config.id);}};gather(data);const keys=unique([...effective.map(x=>x.scope+'|'+x.row.id),...installed.effectiveRows.map(x=>x.scope+'|'+x.id)]);for(const key of keys){const current=effective.find(x=>x.scope+'|'+x.row.id===key),old=installed.effectiveRows.find(x=>x.scope+'|'+x.id===key);if(!current||!old||current.row.name!==old.package||JSON.stringify(current.row.disabled??false)!==JSON.stringify(old.disabled))installed.compositionDifferences.push({key,source:current?{package:current.row.name??null,disabled:current.row.disabled??false}:null,installed:old??null});}}
for(const r of records){const cap=r.capability;const target=[cap.method,cap.slot,cap.id,cap.channel,cap.global].filter(Boolean).join(' ');const mixedAccount=r.package?.includes('account')||cap.namespace==='account';if((mixedAccount&&/^(?:getBalance|getUnnotifiedBonuses|ackBonusNotified|balance|billing|topup|recharge|purchase)/i.test(cap.method??''))||billingPattern.test(target)){r.status='billing-excluded';r.excludeReason=billingReason(target)||'Exact balance/bonus billing operation is excluded; other account operations remain in scope.';}}
const packageInventory=selectedPackages.map(([name,reachability])=>{const pkg=packages.get(name);const rows=rowByPackage.get(name)??[];const caps=records.filter(r=>r.package===name||r.capability.package===name);const client=pkg.manifest.dsh?.client;return {name,source:source(path.join(pkg.dir,'package.json')),version:pkg.manifest.version,group:pkg.group,client:client??null,reachability,shipping:rows.length?'composition-row':client?'client-dependency-not-proven-activated':'host-dependency',compositionRows:rows.map(x=>({id:x.row.id,scope:x.scope,activation:x.activation,source:x.source})),capabilityCount:caps.length,publicMethodCount:caps.filter(x=>x.kind==='public-service-method').length,contributionDomains:unique(caps.map(x=>x.capability.domain).filter(Boolean)),userEntries:caps.filter(x=>userEntryKinds.has(x.kind)).map(x=>({id:x.id,kind:x.kind,source:x.source,capability:x.capability})),status:'not-runtime-verified'};});

// Describe the native adapter's actual declared Host composition and its route allowlist.
const nativeProfileFile=nativeProduction.find(x=>x.rel==='internal/host/dsh/native_profile.mjs');
const nativeProfile={source:nativeProfileFile?{path:nativeProfileFile.rel,line:194}:null,bundles:[],hostRows:[],settingsRows:[],note:'These declarations describe generated/seeded native profiles. Existing on-disk user profiles are not assumed reset or active.'};
if(nativeProfileFile){const ast=ts.createSourceFile(nativeProfileFile.path,nativeProfileFile.text,ts.ScriptTarget.Latest,true,ts.ScriptKind.JS);const scan=n=>{
 if(ts.isCallExpression(n)&&ts.isPropertyAccessExpression(n.expression)&&n.expression.name.text==='push'){
  const owner=n.expression.expression.getText(ast);
  if(owner==='bundles')for(const value of n.arguments)if(ts.isStringLiteralLike(value))nativeProfile.bundles.push(value.text);
  if(owner==='rows')for(const row of n.arguments)if(ts.isArrayLiteralExpression(row)){const values=row.elements.map(x=>ts.isStringLiteralLike(x)?x.text:null);const item={id:values[0],package:values[1],config:values[2]??null,condition:row.parent?.parent?.getText(ast).slice(0,180),source:{path:nativeProfileFile.rel,line:ast.getLineAndCharacterOfPosition(row.getStart(ast)).line+1}};nativeProfile.hostRows.push(item);add({kind:'native-host-composition-row',source:item.source,plane:'native-host',capability:item,nativeConsumer:[{path:nativeProfileFile.rel,line:199,match:'conditional-profile-overlay-row'}],testEvidence:testRefs([item.id,item.package]),status:'native-profile-declaration-unverified'});}
 }
 if(ts.isVariableDeclaration(n)&&ts.isIdentifier(n.name)&&n.initializer&&ts.isArrayLiteralExpression(n.initializer)){
 const variable=n.name.text;if(['requiredHost','managedHost'].includes(variable))for(const row of n.initializer.elements)if(ts.isArrayLiteralExpression(row)){const values=row.elements.map(x=>ts.isStringLiteralLike(x)?x.text:null);const item={id:values[0],package:values[1],config:values[2]??null,condition:variable==='requiredHost'?'all-native-profiles':'management-profile-only',source:{path:nativeProfileFile.rel,line:ast.getLineAndCharacterOfPosition(row.getStart(ast)).line+1}};nativeProfile.hostRows.push(item);add({kind:'native-host-composition-row',source:item.source,plane:'native-host',capability:item,nativeConsumer:[{path:nativeProfileFile.rel,line:199,match:'used-to-generate-profile-overlay'}],testEvidence:testRefs([item.id,item.package]),status:'native-profile-declaration-unverified'});}
 if(variable==='shellSettings')nativeProfile.settingsRows=n.initializer.elements.map(x=>ts.isStringLiteralLike(x)?x.text:null);
 if(variable==='bundles')nativeProfile.bundles=n.initializer.elements.map(x=>ts.isStringLiteralLike(x)?x.text:null);
}ts.forEachChild(n,scan);};scan(ast);}
const adapterRoutes=[];
const adapterFile=nativeProduction.find(x=>x.rel==='internal/host/dsh/administration.mjs');
if(adapterFile){const ast=ts.createSourceFile(adapterFile.path,adapterFile.text,ts.ScriptTarget.Latest,true,ts.ScriptKind.JS);const scan=n=>{if(ts.isVariableDeclaration(n)&&ts.isIdentifier(n.name)&&n.name.text==='routes'&&n.initializer){const objects=[];const seek=x=>{if(ts.isObjectLiteralExpression(x))objects.push(x);else ts.forEachChild(x,seek);};seek(n.initializer);for(const object of objects)for(const p of object.properties){if(!p.name||!ts.isStringLiteralLike(p.name)||!p.name.text.includes('/'))continue;const [namespace,method]=p.name.text.split('/');const consumers=methodCallRefs(namespace,method).filter(x=>x.match!=='registered-administration-route');const item={namespace,method,parameters:'initializer'in p&&ts.isArrayLiteralExpression(p.initializer)?p.initializer.elements.map(x=>ts.isStringLiteralLike(x)?x.text:null):[],source:{path:adapterFile.rel,line:ast.getLineAndCharacterOfPosition(p.getStart(ast)).line+1}};adapterRoutes.push(item);add({kind:'native-adapter-route',source:item.source,plane:'native-host',capability:item,nativeConsumer:consumers,testEvidence:testRefs([namespace+'/'+method,method]),status:consumers.length?'static-consumer-found-unverified':'adapter-route-no-native-root-call'});}}ts.forEachChild(n,scan);};scan(ast);}
for(const record of records.filter(x=>x.kind==='composition-row')){const cap=record.capability,matching=nativeProfile.hostRows.filter(x=>x.package===cap.package);const base=cap.history.some(x=>x.source.path.includes('/bundle/base/'));if(record.status!=='unknown')continue;if(base||cap.scope.startsWith('preset:')){record.nativeConsumer=[{path:nativeProfileFile.rel,line:249,match:base?'native-profile-loads-dsh-base':'native-profile-includes-four-preset-patches'}];record.status='sdk-host-composition-reused-unverified';}else if(matching.length){record.nativeConsumer=matching.map(x=>({...x.source,match:'native-host-half-mount'}));record.status='native-host-half-mounted-client-unknown';}else{const refsFound=refs(cap.package??'',nativeProduction.filter(x=>!x.rel.startsWith('internal/plugins/nativeplugin/')),8);record.nativeConsumer=refsFound.map(x=>({...x,match:'package-name-reference-only'}));record.status=refsFound.length?'package-reference-no-behavior-verification':'native-composition-consumer-unknown';}}
for(const r of records){const cap=r.capability;const target=[cap.method,cap.slot,cap.id,cap.channel,cap.global].filter(Boolean).join(' ');const mixedAccount=r.package?.includes('account')||cap.namespace==='account';if((mixedAccount&&/^(?:getBalance|getUnnotifiedBonuses|ackBonusNotified|balance|billing|topup|recharge|purchase)/i.test(cap.method??''))||billingPattern.test(target)){r.status='billing-excluded';r.excludeReason=billingReason(target)||'Exact balance/bonus billing operation is excluded; other account operations remain in scope.';}}
// Keep executed framework tests distinct from behavioral parity acceptance.
const evidenceFile=path.resolve(root,arg('--test-evidence','.cache/nonbilling-parity-go-tests.jsonl'));
let executedTestEvidence={available:exists(evidenceFile),source:rel(evidenceFile),tests:[],command:"powershell.exe -NoProfile -ExecutionPolicy Bypass -Command \". ./ops/go-env.ps1; go test ./internal/plugins/nativeplugin -count=1 -json -run '^(TestDeclaredServiceMissingIsReported|TestSlotsServiceQueryFace|TestSlotInjectCollapseDisposesAndRedeclarationReruns)$'\"",scope:'Native framework registration/query/lifecycle behavior only. Does not validate official plugin UI or real Host service parity.'};
if(exists(evidenceFile)){const bytes=fs.readFileSync(evidenceFile);const text=(bytes[0]===255&&bytes[1]===254?bytes.toString('utf16le'):bytes.toString('utf8')).replace(/^\uFEFF/,'');const events=text.split(/\r?\n/).filter(Boolean).map(x=>JSON.parse(x));sourceFiles.set(rel(evidenceFile),{path:rel(evidenceFile),sha256:digest(bytes),bytes:bytes.length,encoding:bytes[0]===255?'utf16le':'utf8'});executedTestEvidence.tests=events.filter(x=>x.Test&&['pass','fail','skip'].includes(x.Action)).map(x=>({test:x.Test,result:x.Action,time:x.Time,elapsed:x.Elapsed}));executedTestEvidence.packageResults=events.filter(x=>!x.Test&&['pass','fail','skip'].includes(x.Action));for(const r of records)if(r.capability.service==='slots'&&r.kind==='public-service-method'){const test=r.capability.method==='inject'?'TestSlotInjectCollapseDisposesAndRedeclarationReruns':['entries','spec','snapshot'].includes(r.capability.method)?'TestSlotsServiceQueryFace':null;const event=executedTestEvidence.tests.find(x=>x.test===test);if(event)r.testEvidence.push({kind:'executed-native-framework-test',executed:true,...event,evidence:rel(evidenceFile),limitation:'Only the generic native framework method; official contribution consumption and full parity remain unverified.'});}}
// Independently executed contribution checks are separate from the earlier registry checks.
const contributionEvidenceFile=path.resolve(root,arg('--contribution-evidence','.cache/nonbilling-parity-contribution-test-results.json'));
const contributionVerification={sourceEvidence:rel(contributionEvidenceFile),available:exists(contributionEvidenceFile),runs:[],adapter:null,sourceApplicability:'Execution timestamps identify the tested state. Concurrent source edits require a fresh test run after integration.'};
if(exists(contributionEvidenceFile)){
 const captured=json(contributionEvidenceFile);
 for(const run of captured.tests??[]){
  const result=run.result;
  const events=(result?.stdout?.text??'').split(/\r?\n/).filter(Boolean).flatMap(line=>{try{return [JSON.parse(line)]}catch{return []}});
  const tests=events.filter(x=>x.Test&&['pass','fail','skip'].includes(x.Action)).map(x=>({test:x.Test,result:x.Action,time:x.Time,elapsed:x.Elapsed}));
  const failedBuild=events.some(x=>x.FailedBuild||x.Action==='build-fail');
  contributionVerification.runs.push({key:run.key,command:run.command,environment:run.environment,exitCode:result?.exitCode??null,status:failedBuild?'build-blocked':result?.exitCode===0&&tests.some(x=>x.result==='pass')?'tests-passed':result?.exitCode===0?'not-executed-or-skipped':'failed',tests,diagnostics:events.filter(x=>/undefined:|cannot |too many errors|build failed/i.test(x.Output??'')).map(x=>x.Output.trim()),failedBuild:events.filter(x=>x.FailedBuild).map(x=>x.FailedBuild),limitation:run.key==='owner-framework'?'Generic native owner props, Promise settlement and lifetime signal only; does not exercise the real SDK.':'Only the named real-SDK contribution acceptance test. A build failure or skipped test proves no SDK behavior.'});
 }
}
const metadataAdapter=nativeProduction.find(x=>x.rel==='internal/app/official_deliverables_fetch.go');
if(metadataAdapter){
 const adapter=nativeProduction.find(x=>x.rel==='internal/plugins/nativeplugin/native_fetch.go');
 const wiring=nativeProduction.find(x=>x.rel==='internal/app/native_plugins_integration.go');
 const nativeSource=(file,needle)=>{const at=file?.code.indexOf(needle)??-1;return at<0?null:{path:file.rel,line:file.code.slice(0,at).split('\n').length,excerpt:file.textLines[file.code.slice(0,at).split('\n').length-1].trim(),match:'explicit-native-file-metadata-adaptation'};};
 const consumers=[nativeSource(metadataAdapter,'func (f *nativeDeliverableFetch) PrepareNativeFetch'),nativeSource(metadataAdapter,'Operation: "list-file-apps"'),nativeSource(adapter,'func (h *gojaHost) installNativeFetch'),nativeSource(wiring,'"nativeDocumentFetch":')].filter(Boolean);
 const sdkRun=contributionVerification.runs.find(x=>x.key==='installed-sdk-contribution');
 const executed=contributionVerification.runs.flatMap(run=>run.tests.map(test=>({kind:run.key==='owner-framework'?'executed-native-owner-framework-test':'executed-real-sdk-contribution-test',executed:true,...test,evidence:rel(contributionEvidenceFile),limitation:run.limitation})));
 if(sdkRun?.status==='build-blocked')executed.push({kind:'real-sdk-contribution-test-build-blocked',executed:false,result:'build-blocked',command:sdkRun.command,evidence:rel(contributionEvidenceFile),diagnostics:sdkRun.diagnostics,failedBuild:sdkRun.failedBuild});
 const checks={randomOwnerToken:metadataAdapter.code.includes('var token [16]byte')&&metadataAdapter.code.includes('rand.Read(token[:])'),onlyRelativeURL:metadataAdapter.code.includes('parsed.IsAbs()'),onlyGET:metadataAdapter.code.includes('strings.ToUpper(method) != "GET"'),exactAuthorizedURL:metadataAdapter.code.includes('state.ActionURL == address'),projectAndSessionOwner:metadataAdapter.code.includes('owner.Project != a.project.Path || owner.Session != a.sessionID'),realSDKApplications:metadataAdapter.code.includes('Operation: "list-file-apps"'),gojaResponseOKAndJSON:!!adapter?.code.includes('ok:result.status>=200&&result.status<300')&&adapter.code.includes('json:function()'),abortSignalForwarding:!!adapter?.code.includes('object.Get("addEventListener")')&&adapter.code.includes('options.signal.reason'),rootProviderWired:!!wiring?.code.includes('"nativeDocumentFetch":')};
 contributionVerification.adapter={source:consumers[0],url:'/api/native/file-actions?owner=<opaque-token>&sessionId=<session>',officialURL:'api/present.open?sessionId=<session>&seq=<event-seq>&index=<file-index>',protocol:'Native document metadata adaptation, not literal official HTTP-route compatibility.',controlsFoundInExecutableSource:checks,status:sdkRun?.status==='build-blocked'?'native-sdk-integration-build-blocked':'native-sdk-integration-unverified',nativeConsumer:consumers,testEvidence:executed};
 for(const record of records)if(['deliverables.file.actions','deliverables.review.file.actions'].includes(record.capability.slot)){
  record.nativeConsumer.push(...consumers);
  record.testEvidence.push(...executed);
  record.nativeAdaptation={metadataURL:contributionVerification.adapter.url,status:contributionVerification.adapter.status,wireCompatibility:'Native document adapter uses an authorized owner token; original Session event coordinates are not exposed by this native URL.'};
 }
 add({kind:'native-metadata-adapter',plane:'native-client-bridge',source:consumers[0]??{path:metadataAdapter.rel,line:1},capability:{id:'deliverables-file-application-metadata',url:contributionVerification.adapter.url,method:'GET',operation:'list-file-apps',officialContribution:'@deepseek-ai/dsh-client-ui-open-in-app/FileRouteAction',protocol:contributionVerification.adapter.protocol},nativeConsumer:consumers,testEvidence:executed,status:contributionVerification.adapter.status});
}
executedTestEvidence.contributionRuns=contributionVerification.runs;
// Executed results retain their own coverage and source applicability; never promote a static match to parity.
const behaviorEvidence=[];
for(const entry of dir(path.join(root,'.cache'))){
 if(!entry.isFile()||!/^nonbilling-parity-.*-test-results[.]json$/.test(entry.name))continue;
 const evidencePath=path.join(root,'.cache',entry.name),captured=json(evidencePath);
 for(const run of captured.tests??[]){
  const inputs=run.inputs??captured.inputs??[];
  const applicability=inputs.length?(inputs.every(input=>exists(path.resolve(root,input.path))&&digest(fs.readFileSync(path.resolve(root,input.path)))===input.sha256)?'current-input-hashes-match':'input-hashes-changed'):'historical-no-input-hashes';
  const result=run.result??{},events=run.events??(result.stdout?.text??'').split(/\r?\n/).filter(Boolean).flatMap(line=>{try{return[JSON.parse(line)]}catch{return[]}});
  const deniedTests=new Set(events.filter(x=>x.Test&&/spawn EPERM/.test(x.Output??'')).map(x=>x.Test));
  for(const event of events.filter(x=>x.Test&&['pass','fail','skip'].includes(x.Action)))behaviorEvidence.push({evidence:rel(evidencePath),key:run.key,command:run.command,test:event.Test,result:event.Action,executed:event.Action!=='skip',time:event.Time,elapsed:event.Elapsed,exitCode:result.exitCode??null,sourceApplicability:applicability,environmentFailure:deniedTests.has(event.Test)?'sandbox-platform-spawn-EPERM':undefined,coverage:run.coverage??captured.limitation??'Only the named test behavior; no full official plugin or visual parity claim.'});
 }
}
const evidenceMatches=(record,test)=>{
 const cap=record.capability,service=cap.service??cap.target,method=cap.method,slot=cap.slot;
 if(test==='TestNativeContributionsWorkspaceToastKindPayloadDismissal')return slot==='workspace.toast';
 if(test==='TestNativeContributionsDeliverableActionsUseInstalledSDKAndSettle')return ['deliverables.file.actions','deliverables.review.file.actions'].includes(slot)||cap.id==='deliverables-file-application-metadata';
 if(test==='TestNativeContributionsRightbarRegistrationActionNavigationCloseUnload')return service==='sidebarRightTabs'&&method==='register'||service==='sidebarRight'&&['openTab','close','registerCloseHandler'].includes(method)||['sidebar.right.pane.tab','sidebar.right.pane.tab.title'].includes(slot);
 if(test==='TestNativeContributionsScopedTabRefreshAndCloseKeepOriginalSession')return service==='sidebarRight'&&['openTab','close'].includes(method)||slot==='sidebar.right.pane.tab';
 if(test==='TestNativeContributionsRightbarExplicitDestinationKeepsOccurrence')return service==='sidebarRight'&&method==='openResource';
 if(test==='TestNativeContributionsRightbarReplaceTabUsesOfficialTabID')return service==='sidebarRight'&&method==='openTab';
 if(test==='TestNativeContributionsRightbarCrossSessionUsesAdoptedWorkspace')return service==='sidebarRight'&&['openTabIn','openResourceIn','closeIn','tabsIn'].includes(method);
 if(test==='TestNativeContributionsDeliverableActionsSettleWithoutPlatformLaunch')return ['deliverables.file.actions','deliverables.review.file.actions'].includes(slot);
 if(test==='TestNativeContributionsDeliverableMetadataOwnerAuthorization')return cap.id==='deliverables-file-application-metadata';
 if(test==='TestNativeContributionsRightbarCommandsMenuFlashAndHistory')return service==='sidebarRight'&&['focusedTarget','commandTarget','isTargetCurrent','canCloseTarget','closeTarget','openTabFromTarget','menuTabs','flashOf','splitBlock','toggleFullscreen','_undo','_redo'].includes(method);
 if(test==='TestNativeContributionsRightbarSplitReasonsAndGuideClose')return service==='sidebarRight'&&['splitBlock','toggleFullscreen','closeTarget'].includes(method);
 if(test==='TestNativeContributionsRightbarFocusedTargetUsesNativeControl')return service==='sidebarRight'&&['focusedTarget','closeTarget','isTargetCurrent'].includes(method);
 return false;
};
for(const record of records)for(const evidence of behaviorEvidence)if(evidenceMatches(record,evidence.test))record.testEvidence.push({kind:'executed-scoped-native-behavior-test',...evidence,fullOfficialParity:false});
const currentSDK=behaviorEvidence.find(x=>x.test==='TestNativeContributionsDeliverableActionsUseInstalledSDKAndSettle'&&x.result==='pass'&&x.exitCode===0&&x.sourceApplicability==='current-input-hashes-match');
if(currentSDK&&contributionVerification.adapter){
 contributionVerification.adapter.currentExecutedEvidence=currentSDK;contributionVerification.adapter.status='native-sdk-metadata-and-invalid-action-tested';
 for(const record of records){if(record.kind==='native-metadata-adapter')record.status=contributionVerification.adapter.status;if(record.nativeAdaptation)record.nativeAdaptation.status=contributionVerification.adapter.status;}
}
const deniedSDK=behaviorEvidence.find(x=>x.test==='TestNativeContributionsDeliverableActionsUseInstalledSDKAndSettle'&&x.environmentFailure);
if(!currentSDK&&deniedSDK&&contributionVerification.adapter){
 contributionVerification.adapter.status='native-sdk-platform-call-denied';contributionVerification.adapter.currentExecutedEvidence=deniedSDK;contributionVerification.adapter.historicalRunsNote='Earlier contributionRuns and build-blocked entries are retained history. Current SDK platform call is unverified because sandbox denied its child process.';
 for(const record of records){if(record.kind==='native-metadata-adapter')record.status=contributionVerification.adapter.status;if(record.nativeAdaptation)record.nativeAdaptation.status=contributionVerification.adapter.status;}
}
const providerSurfaceReview=serviceDeclarations.filter(x=>x.plane==='client').map(declaration=>{
 const methods=unique(records.filter(x=>x.package===declaration.package&&x.capability.service===declaration.service&&x.kind==='public-service-method').map(x=>x.capability.method));
 const missing=methods.filter(method=>!providerRefs(declaration.service,method.split('.')[0]).length);
 return {service:declaration.service,type:declaration.type,source:declaration.source,provider:serviceProviders.get(declaration.service)??null,declaredMethods:methods,methodsWithoutNativeFaceKey:missing,status:'syntactic-provider-surface-only',behaviorEvidence:behaviorEvidence.filter(x=>records.some(record=>record.capability.service===declaration.service&&evidenceMatches(record,x.test))).map(x=>({test:x.test,result:x.result,sourceApplicability:x.sourceApplicability,evidence:x.evidence})),limitation:'A native map key establishes exposure only. Missing matches can require alias/type resolution or another native entry; present keys need behavior tests.'};
});

const review={
 executedScopedBehavior:behaviorEvidence,
 providerSurface:providerSurfaceReview,
 exposedNativeMethodsWithoutBehaviorEvidence:providerSurfaceReview.filter(x=>x.provider).map(x=>({service:x.service,methods:x.declaredMethods.filter(method=>!records.some(record=>record.capability.service===x.service&&record.capability.method===method&&record.testEvidence.some(evidence=>evidence.executed&&evidence.result==='pass'&&evidence.sourceApplicability==='current-input-hashes-match')))})),
 nativeFaceMethodsNotLocated:providerSurfaceReview.filter(x=>x.methodsWithoutNativeFaceKey.length).map(x=>({service:x.service,providerPresent:!!x.provider,methods:x.methodsWithoutNativeFaceKey,source:x.source})), 
 duplicateIds:duplicateComposition.map(x=>({id:x.id,scope:x.scope,kind:x.kind,count:x.count,sources:x.sources})),
 clientMissingProviders:unique(records.filter(x=>x.status==='native-provider-gap'&&x.plane==='client').map(x=>x.capability.service)).sort().map(service=>({service,capabilities:records.filter(x=>x.status==='native-provider-gap'&&x.capability.service===service).length,source:serviceDeclarations.filter(x=>x.service===service&&x.plane==='client').map(x=>x.source)})),
 hostRemoteByNamespace:unique(records.filter(x=>x.kind==='host-remote-method').map(x=>x.capability.namespace??'<unresolved>')).sort().map(namespace=>{const rows=records.filter(x=>x.kind==='host-remote-method'&&(x.capability.namespace??'<unresolved>')===namespace);return {namespace,total:rows.length,consumerKnown:rows.filter(x=>x.status==='static-consumer-found-unverified').map(x=>x.capability.method),adapterOnly:rows.filter(x=>x.status==='adapter-route-no-native-root-call').map(x=>x.capability.method),unknown:rows.filter(x=>x.status==='host-remote-consumer-unknown').map(x=>x.capability.method),billing:rows.filter(x=>x.status==='billing-excluded').map(x=>x.capability.method)};}),
 billingExclusions:records.filter(x=>x.status==='billing-excluded').map(x=>({id:x.id,kind:x.kind,capability:x.capability,reason:x.excludeReason,source:x.source})),
 nativeProviderKeys:[...serviceProviders.keys()].sort(),
 nativeAdapterRoutes:adapterRoutes.length,
 installedCompositionDifferenceCount:installed.compositionDifferences.length,
 contributionVerification,
 noRuntimeEquivalenceClaim:true
};

// Required top-level fields are present for every item, even when explicitly unknown.
for(const r of records){if(r.excludeReason===null)delete r.excludeReason;r.testEvidence??=[];r.nativeConsumer??=[];if(!r.nativeConsumer.length&&r.status==='unknown')r.unknown='No executable native consumer was identified by exact registration/service matching. This is not a claim that the feature is absent.';}
const requiredScope=['sessions','conversation','composer','tool-cards','settings','plugin-market','account-nonbilling','workspaces','search','tasks','terminal','deliverables','navigation','local-integration','native-exit-recovery-updates'];
const scopeRules={sessions:/session/i,conversation:/conversation|chat|turn|trajectory/i,composer:/input|composer|attachment|reference|model-selection|permission|plan|goal/i,'tool-cards':/tool|approval|workflow|user-questions/i,settings:/settings|configForms/i,'plugin-market':/plugin|connector/i,'account-nonbilling':/account|credential|authentication|onboarding|identity/i,workspaces:/workspace|file/i,search:/search|query/i,tasks:/schedule|jobs|task|goal/i,terminal:/terminal/i,deliverables:/deliverable|present|export|preview/i,navigation:/layout|sidebar|shortcut|navigation/i,'local-integration':/desktop|native|directory|drag|clipboard|open-in-app/i,'native-exit-recovery-updates':/quit|tray|recovery|update|crash|backend|single-instance/i};
const scopeCoverage=requiredScope.map(name=>{const re=scopeRules[name];const entries=records.filter(x=>re.test(JSON.stringify(x.capability))||re.test(x.package??''));return {name,count:entries.length,statusCounts:countBy(entries,'status'),unknownCount:entries.filter(x=>/unknown|gap|unverified/.test(x.status)).length};});
const unknowns=records.filter(x=>/unknown|gap/.test(x.status)).map(x=>({id:x.id,kind:x.kind,source:x.source,capability:x.capability,status:x.status}));
const result={schemaVersion:1,generator:{path:rel(fileURLToPath(import.meta.url)),sha256:digest(read(fileURLToPath(import.meta.url))),command:'node scripts/audit-parity-inventory.mjs',checkCommand:'node scripts/audit-parity-inventory.mjs --check',readOnlyScope:'Only scripts/audit-parity-inventory.mjs and the requested .cache audit artifacts may be written. Source/runtime files are read only.',methodology:['The real upstream parseEntryYaml and applyEntryPatches produce the effective shipped composition.','Default Desktop is the official web profile tuple; Windows predicates are evaluated only from the explicit allowlist.','Every public Context service member, decorated Host Remote, contribution registration, SlotMap entry, preload/IPC entry and selected lifecycle is emitted with source lines.','Native references are executable source text matches, not filename completion claims. Missing or dynamic matches remain explicit unknowns.','Static test references do not count as executed evidence or complete parity. No row in this inventory claims verified full parity.','Installed 0.2.1-rc.5 runtime and newer source are reported separately; wire compatibility needs real-service tests.'],limits:['TypeScript type resolution is syntactic with local-package preference; generic/indexed/import aliases that cannot be resolved are explicit unknowns.','Dynamic contribution names and methods are listed with source expressions. A static match cannot establish lifecycle, visuals, errors or cancellation equivalence.','Static reachability through package dependency metadata can include internal libraries, retained as dependency-only rather than claimed enabled browser plugins.','Exact behavior requires real Windows UI/runtime acceptance. No user credentials, secret config or private home files are read.']},baseline:{sourceRoot:rel(upstream),sourceVersion:packages.get('@deepseek-ai/dsh')?.manifest.version??null,desktopProfile:{source:source(profileOwner,31),templatesSource:source(templateFile,14),bundles:bundleNames,environment,layers:layers.map(x=>({bundle:x.bundle,source:source(x.path),sha256:digest(x.text)})),userOverlays:'Not included: shipped defaults are authoritative; existing .desktop-dev profile is user state.'},installed},summary:{unresolvedActivations:unique(effective.filter(x=>x.activation.state==='conditional-unknown').map(x=>x.activation.expression)),clientServiceDeclarations:serviceDeclarations.filter(x=>x.plane==='client').length,unresolvedServiceDeclarations:serviceDeclarations.filter(x=>x.unknown),hostRemoteMethodsWithAdapter:records.filter(x=>x.kind==='host-remote-method'&&x.nativeConsumer.length).length,compositionDeclarations:compositionRows.length,effectiveCompositionRows:effective.length,compositionPatchWarnings:patchWarnings.length,duplicateCompositionIds:duplicateComposition.length,reachablePackages:packageInventory.length,shippedClientPackages:packageInventory.filter(x=>x.client).length,serviceDeclarations:serviceDeclarations.length,capabilities:records.length,byKind:countBy(records,'kind'),byStatus:countBy(records,'status'),billingExcluded:records.filter(x=>x.status==='billing-excluded').length,unknowns:unknowns.length,verifiedComplete:0,productionFilesScanned:nativeProduction.length,testFilesScanned:nativeTests.length,sourceFilesScanned:astFiles.length},scopeCoverage,review,executedTestEvidence,nativeProfile,adapterRoutes,compositionDeclarations:compositionRows,duplicateComposition,patchWarnings,packageInventory,serviceDeclarations,nativeProviderInventory:[...serviceProviders].map(([name,value])=>({name,...value})),billingExclusionPolicy:{rule:'Exclude payment/top-up/billing behavior only, never entire authentication/account packages.',compositionExclusions:effective.filter(x=>x.excludeReason).map(x=>({id:x.row.id,reason:x.excludeReason})),mixedAccountMethods:'Account and Platform mixed services are retained; only exact billing methods/entries are excluded.',note:'No blanket exclusion is inferred from the account package name.'},capabilities:records,unknowns,inputFiles:[...sourceFiles.values()].sort((a,b)=>a.path.localeCompare(b.path))};
const failures=[];
for(const scope of scopeCoverage)if(scope.count===0)failures.push('Uncovered required scope: '+scope.name);
if(new Set(records.map(x=>x.id)).size!==records.length)failures.push('Duplicate capability ids');
for(const r of records)if(!r.source?.path||!r.source.line||!r.capability||!r.status||!Array.isArray(r.nativeConsumer)||!Array.isArray(r.testEvidence))failures.push('Invalid required evidence shape: '+r.id);
if(compositionRows.length<100||effective.length<100)failures.push('Suspiciously incomplete shipping composition');
if(records.some(x=>x.status==='complete'||x.status==='verified'))failures.push('Static inventory must never claim completed parity');
result.validation={passed:failures.length===0,failures,exactCombination:'Applied official Include patch implementation to all bundle patch paths in declared order.',runtimeBehavior:'Not executed by this static generator.'};
const serialized=JSON.stringify(result,null,2)+'\n';
if(process.argv.includes('--report'))console.log(JSON.stringify(result.review[arg('--report')]??result.review,null,2));
if(process.argv.includes('--check')){if(!exists(out))throw new Error('Inventory missing; generate it first.');const old=fs.readFileSync(out,'utf8');let changedInputFiles=[];if(old!==serialized){let previous;try{previous=JSON.parse(old)}catch{}const oldFiles=new Map((previous?.inputFiles??[]).map(x=>[x.path,x.sha256]));const newFiles=new Map(result.inputFiles.map(x=>[x.path,x.sha256]));changedInputFiles=unique([...oldFiles.keys(),...newFiles.keys()]).filter(p=>oldFiles.get(p)!==newFiles.get(p));failures.push(changedInputFiles.length?'Inventory is stale; source inputs changed. Rerun after concurrent edits settle.':'Inventory content differs despite identical input hashes; inspect generator determinism.');}console.log(JSON.stringify({check:failures.length?'failed':'passed',...result.summary,failures,changedInputFiles},null,2));if(failures.length)process.exitCode=1;}else{fs.mkdirSync(path.dirname(out),{recursive:true});fs.writeFileSync(out,serialized);console.log(JSON.stringify({output:rel(out),...result.summary,validation:result.validation},null,2));if(failures.length)process.exitCode=1;}
