// Node built-in http2 (nghttp2). One session, the full probe sequence.
const http2 = require('http2');
const HOST = process.env.SERVER_URL || 'https://127.0.0.1:8443';
const HUFF = '{}{}{}{}{}{}';            // raw 12, huffman 24
const AUTH = 'Bearer servertoken123';
const SHORT = 'a=1';                     // 3 bytes
const LONG  = 'r=012345678901234567';    // 20 bytes

const pad={};{const cs='abcdefghijklmnopqrstuvwxyz0123456789';for(let i=0;i<40;i++){let v='';for(let j=0;j<1000;j++)v+=cs[(i*7919+j*31)%36];pad['x-pad-'+i]=v;}}
const seq = [
  [':path', '/p/probe', 'GET', {}],
  [':path', '/',        'GET', {}],
  [':path', '/v/PUT',   'PUT', {}],
  [':path', '/r/1',     'PUT', {}],
  [':path', '/r/2',     'PUT', {}],
  [':path', '/a/1',     'GET', {authorization: AUTH}],
  [':path', '/a/2',     'GET', {authorization: AUTH}],
  [':path', '/h/1',     'GET', {'x-server-huff': HUFF}],
  [':path', '/h/2',     'GET', {'x-server-huff': HUFF}],
  [':path', '/k/1',     'GET', {cookie: SHORT}],
  [':path', '/k/2',     'GET', {cookie: SHORT}],
  [':path', '/k/3',     'GET', {cookie: LONG}],
  [':path', '/k/4',     'GET', {cookie: LONG}],
  [':path', '/n/1',     'GET', {'x-^^^^^^^^': 'v'}],
  [':path', '/n/2',     'GET', {'x-^^^^^^^^': 'v'}],
  [':path', '/bigheaders', 'GET', pad],
  [':path', '/sz/1000', 'GET', {'x-big': 'y'.repeat(1000)}],
  [':path', '/sz/2011', 'GET', {'x-big': 'y'.repeat(2011)}],
  [':path', '/sz/2012', 'GET', {'x-big': 'y'.repeat(2012)}],
  [':path', '/sz/3035', 'GET', {'x-big': 'y'.repeat(3035)}],
  [':path', '/sz/3036', 'GET', {'x-big': 'y'.repeat(3036)}],
  [':path', '/sz/4059', 'GET', {'x-big': 'y'.repeat(4059)}],
  [':path', '/sz/4060', 'GET', {'x-big': 'y'.repeat(4060)}],
  [':path', '/sz/6107', 'GET', {'x-big': 'y'.repeat(6107)}],
  [':path', '/sz/6108', 'GET', {'x-big': 'y'.repeat(6108)}],
  [':path', '/sz/9000', 'GET', {'x-big': 'y'.repeat(9000)}],

];

(async () => {
  const c = http2.connect(HOST, { rejectUnauthorized: false });
  c.on('error', e => { console.error('session error:', e.message); process.exit(1); });
  await new Promise(r => c.once('connect', r));
  for (const [, path, method, extra] of seq) {
    await new Promise((res) => {
      const req = c.request(Object.assign({ ':method': method, ':path': path }, extra));
      req.on('response', () => {});
      req.on('end', res);
      req.on('error', () => res());
      req.resume();
      req.end();
    });
  }
  // DATA frame chunk size. Last, on a warm connection: a client only honours our
  // MAX_FRAME_SIZE once our SETTINGS have been processed, so an upload sent as
  // the FIRST request on a connection reads as the 16384 default instead.
  // large upload: reveals the client's DATA frame chunk size
  await new Promise((res) => {
    const req = c.request({ ':method': 'POST', ':path': '/upload' });
    req.on('end', res); req.on('error', () => res()); req.resume();
    req.end('x'.repeat(400000));
  });
  console.log('NODE http2 done:', seq.length, 'requests');
  c.close();
})();
