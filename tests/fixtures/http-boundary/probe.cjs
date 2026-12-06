const assert = require("node:assert/strict");
const { spawn } = require("node:child_process");
(async () => {
 assert.ok(process.env.NULANG_BIN, "provide trusted NULANG_BIN");
 const child = spawn(process.env.NULANG_BIN, ["nula","dev","--port","18080"], {cwd:__dirname, stdio:["ignore","inherit","inherit"]});
 try {
   let ready = false;
   for(let i=0;i<30;i++){
     try { const r=await fetch("http://127.0.0.1:18080/"); if(r.ok){ assert.match(await r.text(), /local fixture/); ready=true;break;} } catch{}
     await new Promise(r=>setTimeout(r,200));
   }
   assert.equal(ready,true,"isolated server did not start");
   const r=await fetch("http://127.0.0.1:18080/mutate",{method:"POST",headers:{"Origin":"https://untrusted.invalid","Content-Type":"application/x-www-form-urlencoded"},body:"fixture=1"});
   const body=await r.text();
   console.log("normal GET verified; cross-origin mutation status:",r.status,"handler reached:",body.includes("mutation handler reached"));
   assert.ok(r.status===403 || r.status===400, "production default should reject untrusted mutation; this is only an unauthenticated development fixture");
 } finally { child.kill("SIGTERM"); }
})().catch(e=>{console.error(e);process.exitCode=1;});
