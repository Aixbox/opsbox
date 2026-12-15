import { execFileSync } from 'node:child_process';
import { cpSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { render } from './page.mjs';

const repo = 'Aixbox/opsbox';
const release = JSON.parse(execFileSync('gh', [
  'release', 'view', '--repo', repo, '--json', 'tagName,assets',
], { encoding: 'utf8' }));

if (!/^v[\d.]+[\w.+-]*$/.test(release.tagName)) throw Error('Unexpected version');
const downloads = {};
for (const [key, file] of Object.entries({
  windows: 'windows-installer.exe', winZip: 'windows-portable.zip',
  macos: 'macos.dmg', macZip: 'macos-portable.zip',
})) {
  const name = `opsbox-${release.tagName}-${file}`;
  const asset = release.assets.find(item => item.name === name && item.size > 0);
  if (!asset) throw Error(`Missing release asset: ${name}`);
  downloads[key] = {
    url: `https://github.com/${repo}/releases/download/${release.tagName}/${name}`,
    size: `${(asset.size / 1e6).toFixed(1)} MB`,
  };
}

const out = new URL('../_site/', import.meta.url);
mkdirSync(out, { recursive: true });
for (const file of ['assets', 'style.css', 'app.js']) {
  cpSync(new URL(file, import.meta.url), new URL(file, out), { recursive: true });
}
const icons = readFileSync(new URL('assets/icons.svg', out), 'utf8');
for (const [lang, file] of [['zh-CN', 'index.html'], ['en', 'en.html']]) {
  const html = render({ lang, downloads, version: release.tagName, repo });
  for (const [, id] of html.matchAll(/icons.svg#([\w-]+)/g)) {
    if (!icons.includes(`id="${id}"`)) throw Error(`Unknown icon: ${id}`);
  }
  writeFileSync(new URL(file, out), html, 'utf8');
}
console.log(`Built ${out.pathname} using ${repo} ${release.tagName}`);
