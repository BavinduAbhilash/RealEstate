import { spawn } from 'node:child_process';
import fs from 'node:fs/promises';
import path from 'node:path';

const baseUrl = process.argv[2] || 'http://127.0.0.1:4173';
const outputDirectory = path.resolve(process.argv[3] || 'tmp/browser-test-generative-360');
const browserCandidates = process.platform === 'win32'
  ? ['C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe', 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe']
  : ['/usr/bin/google-chrome', '/usr/bin/chromium', '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'];

const browserPath = await (async () => {
  for (const candidate of browserCandidates) {
    try { await fs.access(candidate); return candidate; } catch { /* try next local browser */ }
  }
  throw new Error('Chrome or Edge is required for local 360° tour verification');
})();

await fs.mkdir(outputDirectory, { recursive: true });
const profileDirectory = path.join(outputDirectory, `chrome-profile-${Date.now()}`);
await fs.mkdir(profileDirectory, { recursive: true });
const debuggingPort = 9223;
const browser = spawn(browserPath, [
  '--headless=new', '--enable-webgl', '--ignore-gpu-blocklist', '--no-first-run', '--no-default-browser-check',
  `--remote-debugging-port=${debuggingPort}`, `--user-data-dir=${profileDirectory}`, 'about:blank'
], { stdio: 'ignore', windowsHide: true });

const wait = milliseconds => new Promise(resolve => setTimeout(resolve, milliseconds));

async function waitForDebugger() {
  for (let attempt = 0; attempt < 40; attempt += 1) {
    try {
      const response = await fetch(`http://127.0.0.1:${debuggingPort}/json/version`);
      if (response.ok) return;
    } catch { /* browser is still starting */ }
    await wait(250);
  }
  throw new Error('The local browser debugging endpoint did not start');
}

try {
  await waitForDebugger();
  const targets = await fetch(`http://127.0.0.1:${debuggingPort}/json/list`).then(response => response.json());
  const target = targets.find(item => item.type === 'page');
  if (!target) throw new Error('No browser page was available for verification');
  const socket = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((resolve, reject) => {
    socket.addEventListener('open', resolve, { once: true });
    socket.addEventListener('error', reject, { once: true });
  });

  let nextId = 0;
  const pending = new Map();
  socket.addEventListener('message', event => {
    const message = JSON.parse(event.data);
    if (!message.id || !pending.has(message.id)) return;
    const request = pending.get(message.id);
    pending.delete(message.id);
    if (message.error) request.reject(new Error(message.error.message));
    else request.resolve(message.result);
  });
  const call = (method, params = {}) => new Promise((resolve, reject) => {
    const id = ++nextId;
    pending.set(id, { resolve, reject });
    socket.send(JSON.stringify({ id, method, params }));
  });
  const evaluate = async expression => {
    const result = await call('Runtime.evaluate', { expression, returnByValue: true, awaitPromise: true });
    if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description || result.exceptionDetails.text);
    return result.result.value;
  };
  const capture = async name => {
    const result = await call('Page.captureScreenshot', { format: 'png', fromSurface: true, captureBeyondViewport: false });
    await fs.writeFile(path.join(outputDirectory, name), Buffer.from(result.data, 'base64'));
  };
  const centreOf = selector => evaluate(`(() => {
    const node=document.querySelector(${JSON.stringify(selector)});
    if(!node) return null;
    const rect=node.getBoundingClientRect();
    return {x:rect.left+rect.width/2,y:rect.top+rect.height/2};
  })()`);
  const click = async selector => {
    const point = await centreOf(selector);
    if (!point) throw new Error(`Control not found: ${selector}`);
    await call('Input.dispatchMouseEvent', { type: 'mousePressed', x: point.x, y: point.y, button: 'left', buttons: 1, clickCount: 1 });
    await call('Input.dispatchMouseEvent', { type: 'mouseReleased', x: point.x, y: point.y, button: 'left', buttons: 0, clickCount: 1 });
  };

  await call('Page.enable');
  await call('Runtime.enable');
  await call('Emulation.setDeviceMetricsOverride', { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });

  await call('Page.navigate', { url: `${baseUrl}/#view=details&property=prop-5170-source-home` });
  await wait(2200);
  const details = await evaluate(`(() => {
    const title=[...document.querySelectorAll('h1,h2')].find(node=>node.textContent.includes('Private Family Home'));
    const launch=[...document.querySelectorAll('button')].find(node=>node.textContent.includes('Open 360° Street View'));
    const hero=document.querySelector('img[src*="video-5170-walk/cover.webp"]');
    return {title:title?.textContent?.trim(),launchButton:launch?.textContent?.trim(),heroLoaded:Boolean(hero&&hero.complete&&hero.naturalWidth>0)};
  })()`);
  await capture('listing-details.png');
  if (!details.title || !details.launchButton || !details.heroLoaded) throw new Error(`Listing verification failed: ${JSON.stringify(details)}`);

  await call('Page.navigate', { url: `${baseUrl}/#view=tour&property=prop-5170-source-home` });
  await wait(2400);
  const boot = await evaluate(`(() => {
    const viewer=document.querySelector('[data-testid="generative-360-viewer"]');
    const canvas=document.querySelector('[data-testid="generative-360-canvas"]');
    if(!viewer||!canvas) return {viewer:Boolean(viewer),canvas:Boolean(canvas)};
    const gl=canvas.getContext('webgl');
    const pixels=new Uint8Array(64*64*4);
    gl.readPixels(Math.max(0,canvas.width/2-32),Math.max(0,canvas.height/2-32),64,64,gl.RGBA,gl.UNSIGNED_BYTE,pixels);
    let nonBlack=0;
    for(let index=0;index<pixels.length;index+=4) if(pixels[index]+pixels[index+1]+pixels[index+2]>24) nonBlack+=1;
    return {viewer:true,canvas:true,node:viewer.dataset.currentNode,yaw:Number(viewer.dataset.yaw),width:canvas.width,height:canvas.height,nonBlackRatio:nonBlack/(64*64),webgl:Boolean(gl)};
  })()`);
  if (!boot.viewer || !boot.canvas || !boot.webgl || boot.node !== 'main-living' || boot.nonBlackRatio < 0.8) throw new Error(`360° boot failed: ${JSON.stringify(boot)}`);
  await capture('generative-360-main.png');

  const stagePoint = await centreOf('[data-testid="generative-360-canvas"]');
  if (!stagePoint) throw new Error('The 360° canvas was not available for drag testing');
  await call('Input.dispatchMouseEvent', { type: 'mousePressed', x: stagePoint.x, y: stagePoint.y, button: 'left', buttons: 1, clickCount: 1 });
  await call('Input.dispatchMouseEvent', { type: 'mouseMoved', x: stagePoint.x + 260, y: stagePoint.y + 25, button: 'left', buttons: 1 });
  await call('Input.dispatchMouseEvent', { type: 'mouseReleased', x: stagePoint.x + 260, y: stagePoint.y + 25, button: 'left', buttons: 0, clickCount: 1 });
  await wait(250);
  const draggedYaw = await evaluate(`Number(document.querySelector('[data-testid="generative-360-viewer"]')?.dataset.yaw)`);
  if (Math.abs(draggedYaw - boot.yaw) < 0.5) throw new Error(`Free-look drag did not rotate the panorama: ${boot.yaw} -> ${draggedYaw}`);

  await click('[data-testid="pano-reset-view"]');
  await wait(250);
  await click('[data-testid="pano-hotspot-corridor"]');
  await wait(700);
  const corridor = await evaluate(`document.querySelector('[data-testid="generative-360-viewer"]')?.dataset.currentNode`);
  if (corridor !== 'corridor') throw new Error(`Floor-marker navigation failed: ${corridor}`);
  await capture('generative-360-corridor.png');

  await click('[data-testid="pano-room-bedroom"]');
  await wait(700);
  const bedroom = await evaluate(`document.querySelector('[data-testid="generative-360-viewer"]')?.dataset.currentNode`);
  if (bedroom !== 'bedroom') throw new Error(`Room navigation failed: ${bedroom}`);
  await capture('generative-360-bedroom.png');

  await call('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true });
  await wait(500);
  const mobile = await evaluate(`(() => {
    const canvas=document.querySelector('[data-testid="generative-360-canvas"]');
    const room=document.querySelector('[data-testid="pano-room-main-living"]');
    return {canvasVisible:Boolean(canvas&&canvas.getBoundingClientRect().height>300),roomVisible:Boolean(room&&room.getBoundingClientRect().width>0),viewport:[innerWidth,innerHeight]};
  })()`);
  if (!mobile.canvasVisible || !mobile.roomVisible) throw new Error(`Mobile 360° view failed: ${JSON.stringify(mobile)}`);
  await capture('generative-360-mobile.png');

  const assetChecks = await Promise.all([
    '/tours/video-5170-walk/tour-manifest.json', '/tours/video-5170-walk/generation-provenance.json', '/tours/video-5170-walk/cover.webp',
    '/tours/video-5170-walk/panoramas/front-vestibule.webp', '/tours/video-5170-walk/panoramas/main-living.webp',
    '/tours/video-5170-walk/panoramas/bedroom.webp', '/tours/video-5170-walk/panoramas/corridor.webp',
    '/tours/video-5170-walk/street-frames/point-120.webp', '/tours/original-candidate/scene-filtered.sog',
    '/splat-viewer/index.html'
  ].map(async asset => {
    const response = await fetch(`${baseUrl}${asset}`, { method: 'HEAD' });
    return { asset, ok: response.ok, contentType: response.headers.get('content-type') };
  }));
  if (assetChecks.some(asset => !asset.ok)) throw new Error(`A current or preserved comparison asset is unavailable: ${JSON.stringify(assetChecks)}`);

  console.log(JSON.stringify({ details, boot, draggedYaw, corridor, bedroom, mobile, assetChecks }, null, 2));
  socket.close();
} finally {
  browser.kill();
}
