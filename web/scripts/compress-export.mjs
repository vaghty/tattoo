import { readdirSync, readFileSync, writeFileSync, statSync } from 'node:fs';
import { resolve } from 'node:path';
import { gzipSync } from 'node:zlib';
const root=resolve(import.meta.dirname,'../out');
let count=0,saved=0;
function visit(dir){for(const name of readdirSync(dir)){const file=resolve(dir,name);if(statSync(file).isDirectory()){visit(file);continue}if(!/\.(html|js|css|svg|json|txt|xml|webmanifest)$/.test(file))continue;const raw=readFileSync(file);if(raw.length<512)continue;const gzip=gzipSync(raw,{level:9});if(gzip.length>=raw.length)continue;writeFileSync(file+'.gz',gzip);count++;saved+=raw.length-gzip.length}}
visit(root);console.log(`Precompressed ${count} static files; ${saved} fewer bytes across their gzip variants.`);
