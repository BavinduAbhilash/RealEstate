import { spawn } from 'node:child_process';
import fs from 'node:fs/promises';
import path from 'node:path';

const baseUrl = process.argv[2] || 'http://127.0.0.1:4173';
const outputDirectory = path.resolve(process.argv[3] || 'tmp/browser-test');
const browserCandidates = process.platform === 'win32'
  ? [
      'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe',
      'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe'
    ]
  : ['/usr/bin/google-chrome', '/usr/bin/chromium', '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'];

const browserPath = await (async () => {
  for (const candidate of browserCandidates) {
    try {
      await fs.access(candidate);
      return candidate;
    } catch {
      // Try the next locally installed browser.
    }
  }
  throw new Error('Chrome or Edge is required for the local walkthrough verification');
})();

await fs.mkdir(outputDirectory, { recursive: true });
const profileDirectory = path.join(outputDirectory, `chrome-profile-${Date.now()}`);
await fs.mkdir(profileDirectory, { recursive: true });
const debuggingPort = 9223;
const browser = spawn(browserPath, [
  '--headless=new',
  '--disable-gpu',
  '--no-first-run',
  '--no-default-browser-check',
  `--remote-debugging-port=${debuggingPort}`,
  `--user-data-dir=${profileDirectory}`,
  'about:blank'
], { stdio: 'ignore', windowsHide: true });

const wait = milliseconds => new Promise(resolve => setTimeout(resolve, milliseconds));

async function waitForDebugger() {
  for (let attempt = 0; attempt < 30; attempt += 1) {
    try {
      const response = await fetch(`http://127.0.0.1:${debuggingPort}/json/version`);
      if (response.ok) return;
    } catch {
      // Browser is still starting.
    }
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
    const { resolve, reject } = pending.get(message.id);
    pending.delete(message.id);
    if (message.error) reject(new Error(message.error.message));
    else resolve(message.result);
  });

  const call = (method, params = {}) => new Promise((resolve, reject) => {
    const id = ++nextId;
    pending.set(id, { resolve, reject });
    socket.send(JSON.stringify({ id, method, params }));
  });

  const evaluate = async expression => {
    const result = await call('Runtime.evaluate', {
      expression,
      returnByValue: true,
      awaitPromise: true
    });
    if (result.exceptionDetails) throw new Error(result.exceptionDetails.text);
    return result.result.value;
  };

  const capture = async name => {
    const result = await call('Page.captureScreenshot', {
      format: 'png',
      fromSurface: true,
      captureBeyondViewport: false
    });
    await fs.writeFile(path.join(outputDirectory, name), Buffer.from(result.data, 'base64'));
  };

  await call('Page.enable');
  await call('Runtime.enable');
  await call('Emulation.setDeviceMetricsOverride', {
    width: 1440,
    height: 1000,
    deviceScaleFactor: 1,
    mobile: false
  });

  await call('Page.navigate', { url: `${baseUrl}/#view=details&property=prop-5170-source-home` });
  await wait(3500);
  const details = await evaluate(`(() => {
    const title = [...document.querySelectorAll('h1,h2')].find(node => node.textContent.includes('Private Family Home'));
    const launchButton = [...document.querySelectorAll('button')].find(node => node.textContent.includes('Launch 3D Stroll Viewer'));
    const hero = document.querySelector('img[src*="video-5170-walk/cover.webp"]');
    return {
      title: title?.textContent?.trim(),
      launchButton: launchButton?.textContent?.trim(),
      heroLoaded: Boolean(hero && hero.complete && hero.naturalWidth > 0)
    };
  })()`);
  await capture('listing-details.png');
  if (!details.title || !details.launchButton || !details.heroLoaded) {
    throw new Error(`Listing verification failed: ${JSON.stringify(details)}`);
  }

  await call('Page.navigate', { url: `${baseUrl}/#view=tour&property=prop-5170-source-home` });
  await wait(3500);
  const before = await evaluate(`(() => {
    const viewer = document.querySelector('[data-testid="tour-recorded-viewer"]');
    const frame = document.querySelector('[data-testid="tour-current-frame"]');
    const begin = [...document.querySelectorAll('button')].find(node => node.textContent.includes('Begin walkthrough'));
    return {
      viewer: Boolean(viewer),
      frameAlt: frame?.getAttribute('alt'),
      frameLoaded: Boolean(frame && frame.complete && frame.naturalWidth > 0),
      begin: Boolean(begin)
    };
  })()`);
  await capture('tour-guide.png');
  if (!before.viewer || !before.frameLoaded || !before.begin) {
    throw new Error(`Tour boot verification failed: ${JSON.stringify(before)}`);
  }

  await evaluate(`[...document.querySelectorAll('button')].find(node => node.textContent.includes('Begin walkthrough')).click()`);
  await wait(300);
  await evaluate(`document.querySelector('[data-testid="tour-step-forward"]').click()`);
  await wait(700);
  const afterStep = await evaluate(`document.querySelector('[data-testid="tour-current-frame"]').getAttribute('alt')`);
  if (!afterStep?.includes('viewpoint 2 of 24')) {
    throw new Error(`Forward step failed: ${afterStep}`);
  }

  await evaluate(`document.querySelector('[data-testid="tour-autowalk"]').click()`);
  await wait(1750);
  const afterAuto = await evaluate(`document.querySelector('[data-testid="tour-current-frame"]').getAttribute('alt')`);
  if (!afterAuto?.includes('viewpoint 3 of 24')) {
    throw new Error(`Auto-walk failed: ${afterAuto}`);
  }
  await capture('tour-walking.png');

  await call('Emulation.setDeviceMetricsOverride', {
    width: 390,
    height: 844,
    deviceScaleFactor: 1,
    mobile: true
  });
  await wait(350);
  const mobileFrameLoaded = await evaluate(`(() => {
    const frame = document.querySelector('[data-testid="tour-current-frame"]');
    return Boolean(frame && frame.complete && frame.naturalWidth > 0);
  })()`);
  if (!mobileFrameLoaded) throw new Error('The recorded viewpoint did not survive the mobile viewport change');
  await capture('tour-mobile.png');

  const assetChecks = await Promise.all([
    '/tours/video-5170-walk/tour-manifest.json',
    '/tours/video-5170-walk/guided-walk.mp4',
    '/tours/video-5170-walk/cover.webp',
    '/tours/video-5170-walk/frames/view-24.webp'
  ].map(async asset => {
    const response = await fetch(`${baseUrl}${asset}`, { method: 'HEAD' });
    return { asset, ok: response.ok, contentType: response.headers.get('content-type') };
  }));
  if (assetChecks.some(asset => !asset.ok)) {
    throw new Error(`One or more tour assets are unavailable: ${JSON.stringify(assetChecks)}`);
  }

  console.log(JSON.stringify({ details, before, afterStep, afterAuto, mobileFrameLoaded, assetChecks }, null, 2));
  socket.close();
} finally {
  browser.kill();
}
