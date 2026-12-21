// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// okrbest: O'talk 브랜드 원본(이 디렉터리의 SVG)에서 웹앱·메일이 쓰는 PNG·SVG를 만든다.
// 파일 이름과 경로는 업스트림 그대로 두고 내용만 바꾼다(specs/035-otalk-rebrand-assets).
//
//   node branding/otalk/build.mjs                      # 전부
//   node branding/otalk/build.mjs --only=email,web     # 묶음만 (email | web | favicon)
//   node branding/otalk/build.mjs --out=/tmp/x         # 다른 디렉터리로 (재현성 확인용)
//
// 저장소 루트의 webapp/node_modules/sharp를 쓴다. `cd webapp && npm ci`가 되어 있어야 한다.

import {createRequire} from 'node:module';
import fs from 'node:fs';
import path from 'node:path';
import {fileURLToPath} from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(here, '../..');
const require = createRequire(path.join(root, 'webapp/package.json'));
const sharp = require('sharp');

const args = Object.fromEntries(process.argv.slice(2).map((a) => a.replace(/^--/, '').split('=')));
const only = args.only ? new Set(args.only.split(',')) : null;
const out = path.resolve(args.out ?? path.join(root, 'webapp/channels/src/images'));

const NAVY = '#333D9D';
const MENTION_RED = '#D24B4E';
const GRAY = '#8D8D8D';

const source = (name) => fs.readFileSync(path.join(here, name), 'utf8');
const recolor = (svg, color) => svg.replace(/fill="#[0-9A-Fa-f]{6}"/g, `fill="${color}"`);
const square = (svg) => svg.replace(/ rx="[^"]*"/, '');

// SVG를 정확한 픽셀 크기로 그린다. 밀도를 크게 잡고 줄여 가장자리를 매끄럽게 한다.
async function raster(svg, width, height) {
    return sharp(Buffer.from(svg), {density: 1200}).
        resize(width, height, {fit: 'fill'}).
        png({compressionLevel: 9, adaptiveFiltering: false}).
        toBuffer();
}

async function write(rel, buffer) {
    const file = path.join(out, rel);
    fs.mkdirSync(path.dirname(file), {recursive: true});
    fs.writeFileSync(file, buffer);
    console.log(`  ${rel}`);
}

const wordmark = source('wordmark.svg');
const wordmarkWhite = source('wordmark-white.svg');
const [, , vbW, vbH] = wordmark.match(/viewBox="([^"]+)"/)[1].split(/\s+/).map(Number);
const ratio = vbW / vbH;
const widthFor = (height) => Math.round(height * ratio);

async function email() {
    console.log('email');
    for (const [rel, height, svg] of [
        ['logo_email_dark.png', 44, wordmark],
        ['logo_email_blue.png', 44, wordmark],
        ['logo_email_gray.png', 22, recolor(wordmark, GRAY)],
        ['logo-email.png', 48, wordmark],
    ]) {
        await write(rel, await raster(svg, widthFor(height), height));
    }
}

async function web() {
    console.log('web');
    await write('logo.png', await raster(wordmark, widthFor(91), 91));
    await write('logoWhite.png', await raster(wordmarkWhite, widthFor(36), 36));
    await write('logo.svg', Buffer.from(wordmark));
}

// 업스트림 파비콘처럼 오른쪽 아래에 흰 테두리 점을 얹는다(64px 기준 지름 24px, 테두리 3px).
function badge(svg, size, color) {
    const r = size * 0.1875;
    const stroke = Math.max(1, size * 0.047);
    const c = size - r - (stroke / 2);
    const inner = svg.replace(/<svg[^>]*>/, '').replace('</svg>', '');
    const vb = svg.match(/viewBox="([^"]+)"/)[1];
    return `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 ${size} ${size}" width="${size}" height="${size}">` +
        `<svg viewBox="${vb}" width="${size}" height="${size}">${inner}</svg>` +
        `<circle cx="${c}" cy="${c}" r="${r}" fill="${color}" stroke="#FFFFFF" stroke-width="${stroke}"/></svg>`;
}

async function favicon() {
    console.log('favicon');
    const icon = source('icon.svg');
    const appIcon = source('app-icon.svg');
    for (const size of [16, 24, 32, 64, 96]) {
        await write(`favicon/favicon-default-${size}x${size}.png`, await raster(icon, size, size));
        await write(`favicon/favicon-mentions-${size}x${size}.png`, await raster(badge(icon, size, MENTION_RED), size, size));
        await write(`favicon/favicon-unread-${size}x${size}.png`, await raster(badge(icon, size, NAVY), size, size));
    }
    for (const size of [16, 32, 96]) {
        await write(`favicon/favicon-${size}x${size}.png`, await raster(icon, size, size));
    }
    for (const size of [57, 60, 72, 76, 120, 144, 152]) {
        await write(`favicon/apple-touch-icon-${size}x${size}.png`, await raster(square(appIcon), size, size));
    }
    await write('favicon/android-chrome-192x192.png', await raster(appIcon, 192, 192));
}

console.log(`O'talk brand assets → ${path.relative(root, out) || out} (wordmark ratio ${ratio.toFixed(3)})`);
for (const [name, run] of Object.entries({email, web, favicon})) {
    if (!only || only.has(name)) {
        await run(); // eslint-disable-line no-await-in-loop
    }
}
