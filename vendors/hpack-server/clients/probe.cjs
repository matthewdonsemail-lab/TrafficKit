// npm i puppeteer-core   (and supply a browser via the env vars below)
const puppeteer=require('puppeteer-core');
const U=process.env.SERVER_URL||'https://127.0.0.1:8443/p/probe';
const which=process.argv[2];
const CFG = which==='ff'
 ? {browser:'firefox', executablePath:process.env.FIREFOX_PATH, headless:true, acceptInsecureCerts:true}
 : {executablePath:process.env.CHROME_PATH||'C:/Program Files/Google/Chrome/Application/chrome.exe', headless:'new', acceptInsecureCerts:true,
    args:['--no-first-run','--no-default-browser-check','--ignore-certificate-errors']};
if (which==='ff' && !process.env.FIREFOX_PATH) {
  console.error('set FIREFOX_PATH to a Firefox binary (puppeteer-core does not download one)');
  process.exit(1);
}
(async()=>{
 const b=await puppeteer.launch({...CFG, protocolTimeout:60000});
 try{
   const p=await b.newPage();
   await p.goto(U,{waitUntil:'load',timeout:30000});
   await new Promise(r=>setTimeout(r,12000));
   console.log(which.toUpperCase(), (await p.evaluate(()=>document.getElementById('o').textContent)).replace(/\n/g,' | '));
 } finally { await b.close(); }
})().catch(e=>console.error(which,'FATAL',e.message));
