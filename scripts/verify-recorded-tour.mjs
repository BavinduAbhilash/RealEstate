import { spawn } from 'node:child_process';
import fs from 'node:fs/promises';
import path from 'node:path';

const baseUrl = process.argv[2] || 'http://127.0.0.1:4173';
const outputDirectory = path.resolve(process.argv[3] || 'tmp/browser-test');
const browserCandidates = process.platform === 'win32'
  ? ['C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe', 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe']
  : ['/usr/bin/google-chrome', '/usr/bin/chromium', '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'];

const browserPath = await (async () => {
  for (const candidate of browserCandidates) {
    try { await fs.access(candidate); return candidate; } catch { /* try next local browser */ }
  }
  throw new Error('Chrome or Edge is required for local Street View verification');
})();

await fs.mkdir(outputDirectory, { recursive: true });
const profileDirectory = path.join(outputDirectory, `chrome-profile-${Date.now()}`);
await fs.mkdir(profileDirectory, { recursive: true });
const debuggingPort = 9223;
const browser = spawn(browserPath, [
  '--headless=new', '--disable-gpu', '--no-first-run', '--no-default-browser-check',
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
  const hold = async (selector, milliseconds) => {
    const point = await centreOf(selector);
    if (!point) throw new Error(`Control not found: ${selector}`);
    await call('Input.dispatchMouseEvent', { type: 'mousePressed', x: point.x, y: point.y, button: 'left', buttons: 1, clickCount: 1 });
    await wait(milliseconds);
    await call('Input.dispatchMouseEvent', { type: 'mouseReleased', x: point.x, y: point.y, button: 'left', buttons: 0, clickCount: 1 });
    await wait(450);
  };

  await call('Page.enable');
  await call('Runtime.enable');
  await call('Emulation.setDeviceMetricsOverride', { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });

  await call('Page.navigate', { url: `${baseUrl}/#view=details&property=prop-5170-source-home` });
  await wait(2500);
  const details = await evaluate(`(() => {
    const title=[...document.querySelectorAll('h1,h2')].find(node=>node.textContent.includes('Private Family Home'));
    const launch=[...document.querySelectorAll('button')].find(node=>node.textContent.includes('Open source Street View'));
    const hero=document.querySelector('img[src*="video-5170-walk/cover.webp"]');
    return {title:title?.textContent?.trim(),launchButton:launch?.textContent?.trim(),heroLoaded:Boolean(hero&&hero.complete&&hero.naturalWidth>0)};
  })()`);
  await capture('listing-details.png');
  if (!details.title || !details.launchButton || !details.heroLoaded) throw new Error(`Listing verification failed: ${JSON.stringify(details)}`);

  await call('Page.navigate', { url: `${baseUrl}/#view=tour&property=prop-5170-source-home` });
  await wait(2500);
  const before = await evaluate(`(() => {
    const viewer=document.querySelector('[data-testid="source-streetview-viewer"]');
    const frame=document.querySelector('[data-testid="streetview-current-frame"]');
    return {viewer:Boolean(viewer),alt:frame?.getAttribute('alt'),loaded:Boolean(frame&&frame.complete&&frame.naturalWidth>0),src:frame?.getAttribute('src')};
  })()`);
  if (!before.viewer || !before.loaded || !before.alt?.includes('point 1 of 120')) throw new Error(`Street View boot failed: ${JSON.stringify(before)}`);
  await capture('streetview-start.png');

  await hold('[data-testid="streetview-walk-forward"]', 1200);
  const forward = await evaluate(`document.querySelector('[data-testid="streetview-current-frame"]')?.getAttribute('alt')`);
  const forwardPoint = Number(forward?.match(/point (\d+) of/)?.[1]);
  if (!(forwardPoint >= 5)) throw new Error(`Hold-to-walk forward failed: ${forward}`);
  await capture('streetview-walking.png');

  await hold('[data-testid="streetview-walk-back"]', 650);
  const reverse = await evaluate(`document.querySelector('[data-testid="streetview-current-frame"]')?.getAttribute('alt')`);
  const reversePoint = Number(reverse?.match(/point (\d+) of/)?.[1]);
  if (!(reversePoint < forwardPoint)) throw new Error(`Hold-to-walk backward failed: ${forward} -> ${reverse}`);

  await evaluate(`[...document.querySelectorAll('button')].find(node=>node.textContent.trim()==='Sleeping room').click()`);
  await wait(650);
  const roomJump = await evaluate(`document.querySelector('[data-testid="streetview-current-frame"]')?.getAttribute('alt')`);
  if (!roomJump?.startsWith('Sleeping room')) throw new Error(`Room jump failed: ${roomJump}`);

  await call('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true });
  await wait(500);
  const mobile = await evaluate(`(() => {
    const frame=document.querySelector('[data-testid="streetview-current-frame"]');
    const forward=document.querySelector('[data-testid="streetview-walk-forward"]');
    return {frameVisible:Boolean(frame&&frame.getBoundingClientRect().height>0),forwardVisible:Boolean(forward&&forward.getBoundingClientRect().width>0),viewport:[innerWidth,innerHeight]};
  })()`);
  if (!mobile.frameVisible || !mobile.forwardVisible) throw new Error(`Mobile Street View failed: ${JSON.stringify(mobile)}`);
  await capture('streetview-mobile.png');

  const assetChecks = await Promise.all([
    '/tours/video-5170-walk/tour-manifest.json', '/tours/video-5170-walk/cover.webp',
    '/tours/video-5170-walk/street-frames/point-120.webp', '/tours/original-candidate/scene-filtered.sog',
    '/splat-viewer/index.html'
  ].map(async asset => {
    const response = await fetch(`${baseUrl}${asset}`, { method: 'HEAD' });
    return { asset, ok: response.ok, contentType: response.headers.get('content-type') };
  }));
  if (assetChecks.some(asset => !asset.ok)) throw new Error(`A current or preserved comparison asset is unavailable: ${JSON.stringify(assetChecks)}`);

  console.log(JSON.stringify({ details, before, forward, reverse, roomJump, mobile, assetChecks }, null, 2));
  socket.close();
} finally {
  browser.kill();
}
