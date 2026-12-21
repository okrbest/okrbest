// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// okrbest: check that the Korean catalogs and the server email templates name the
// product O'talk (specs/035-otalk-rebrand-assets, contracts/check-rebrand-cli.md).
//
//   node i18n/scripts/check_rebrand.mjs
//
// Run from the repository root. Exits 1 when a ko value says Mattermost, 매터모스트 or
// OKR.BEST, an English value says Mattermost or OKR.BEST, a template says Mattermost or links to
// mattermost.com, or a catalog value or webapp code string links to mattermost.com, outside
// i18n/rebrand-exceptions.json (specs/036-otalk-links-en-brand/contracts/checks.md). The
// :mattermost: emoji code and HTML comments (source copyright notices) do not count.
// An exception whose key is gone or no longer names a brand fails too, so the list
// does not outlive what it excuses.
import fs from 'node:fs';
import path from 'node:path';

const CATALOG_BRANDS = /Mattermost|매터모스트|OKR\.BEST/;

// Templates are what customers receive, so a link to the upstream site counts as much as the name.
const TEMPLATE_BRANDS = /Mattermost|mattermost\.com/;
const REASONS = new Set(['oss-notice', 'license-product', 'license-agreement', 'upstream-service', 'license-vendor']);
const LINK_REASONS = new Set([...REASONS, 'functional']);

// An address on the upstream site or any of its subdomains.
const UPSTREAM_URL = /https?:\/\/(?:[a-z0-9-]+\.)*mattermost\.com[^\s'"`)<>\]\\]*/gi;
const CODE_DIR = 'webapp/channels/src';
const CATALOGS = {
    webapp: 'webapp/channels/src/i18n/ko.json',
    server: 'server/i18n/ko.json',
};

// English names the product O'talk as well (036); the names it keeps are listed per key.
const EN_BRANDS = /\bMattermost\b|OKR\.BEST/;
const EN_CATALOGS = {
    webapp: 'webapp/channels/src/i18n/en.json',
    server: 'server/i18n/en.json',
};
const TEMPLATES = 'server/templates';
const EXCEPTIONS = 'i18n/rebrand-exceptions.json';

const root = process.cwd();
const read = (rel) => fs.readFileSync(path.join(root, rel), 'utf8');
const problems = [];
const violations = [];

const strip = (text) => text.replace(/:mattermost:/g, '');
const context = (text) => text.replace(/\s+/g, ' ').slice(0, 100);

// webapp ko is {key: text}; server ko is [{id, translation}] where a plural translation
// is {one, other, ...}. Either way, yield [key, text] for every string.
function* entries(surface, body) {
    if (surface === 'webapp') {
        for (const [key, value] of Object.entries(body)) {
            const text = typeof value === 'string' ? value : value?.defaultMessage;
            if (typeof text === 'string') {
                yield [key, text];
            }
        }
        return;
    }
    for (const {id, translation} of body) {
        const texts = typeof translation === 'string' ? [translation] : Object.values(translation ?? {});
        for (const text of texts) {
            if (typeof text === 'string') {
                yield [id, text];
            }
        }
    }
}

const exceptions = JSON.parse(read(EXCEPTIONS));
let checked = 0;
let excused = 0;

// links: address prefix -> reason. A * stands for exactly one subdomain label.
const linkPatterns = exceptions.links ?? {};
const linkMatchers = Object.keys(linkPatterns).map((pattern) => [
    pattern,
    new RegExp('^' + pattern.split('*').map((part) => part.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('[a-z0-9-]+'), 'i'),
]);
const usedPatterns = new Set();
function checkLinks(where, text) {
    for (const url of text.match(UPSTREAM_URL) ?? []) {
        const hit = linkMatchers.find(([, re]) => re.test(url));
        if (hit) {
            usedPatterns.add(hit[0]);
        } else {
            violations.push(`${where}: ${url}`);
        }
    }
}

for (const [surface, file] of Object.entries(CATALOGS)) {
    const allowed = exceptions[surface] ?? {};
    for (const [key, reason] of Object.entries(allowed)) {
        if (!REASONS.has(reason)) {
            problems.push(`예외 이유가 잘못됨: ${key} "${reason}"`);
        }
    }

    const branded = new Set();
    const present = new Set();
    for (const [key, text] of entries(surface, JSON.parse(read(file)))) {
        checked++;
        present.add(key);
        checkLinks(`${surface} ko  ${key}`, text);
        const found = strip(text).match(CATALOG_BRANDS);
        if (!found) {
            continue;
        }
        branded.add(key);
        if (key in allowed) {
            continue;
        }
        violations.push(`${surface} ko  ${key}: ${found[0]} — ${context(text)}`);
    }

    for (const key of Object.keys(allowed)) {
        if (!present.has(key)) {
            problems.push(`낡은 예외: ${surface} ko ${key} (키가 없다)`);
        } else if (branded.has(key)) {
            excused++;
        } else {
            problems.push(`낡은 예외: ${surface} ko ${key} (브랜드 표기가 없다)`);
        }
    }
}

for (const [surface, file] of Object.entries(EN_CATALOGS)) {
    const allowed = exceptions[`${surface}_en`] ?? {};
    for (const [key, reason] of Object.entries(allowed)) {
        if (!REASONS.has(reason)) {
            problems.push(`예외 이유가 잘못됨: ${key} "${reason}"`);
        }
    }
    const branded = new Set();
    const present = new Set();
    for (const [key, text] of entries(surface, JSON.parse(read(file)))) {
        checked++;
        present.add(key);
        checkLinks(`${surface} en  ${key}`, text);
        const found = strip(text).match(EN_BRANDS);
        if (!found) {
            continue;
        }
        if (found[0] === 'Mattermost') {
            branded.add(key);
            if (key in allowed) {
                continue;
            }
        }
        violations.push(`${surface} en  ${key}: ${found[0]} — ${context(text)}`);
    }
    for (const key of Object.keys(allowed)) {
        if (!present.has(key)) {
            problems.push(`낡은 예외: ${surface} en ${key} (키가 없다)`);
        } else if (branded.has(key)) {
            excused++;
        } else {
            problems.push(`낡은 예외: ${surface} en ${key} (브랜드 표기가 없다)`);
        }
    }
}

// Webapp screen code: string literals only. Test files and comments do not reach a screen.
const codeFiles = (dir) => fs.readdirSync(path.join(root, dir), {withFileTypes: true}).flatMap((d) => {
    const rel = `${dir}/${d.name}`;
    if (d.isDirectory()) {
        return d.name === 'node_modules' ? [] : codeFiles(rel);
    }
    return (/\.tsx?$/).test(d.name) && !(/\.test\.tsx?$/).test(d.name) && !d.name.endsWith('.d.ts') ? [rel] : [];
});
const uncomment = (text) => text.
    replace(/\/\*[\s\S]*?\*\//g, (comment) => comment.replace(/[^\n]/g, '')).
    replace(/(^|[^:\\])\/\/.*$/gm, '$1');
if (fs.existsSync(path.join(root, CODE_DIR))) {
    for (const rel of codeFiles(CODE_DIR).sort()) {
        const lines = uncomment(read(rel)).split('\n');
        for (let i = 0; i < lines.length; i++) {
            checked++;
            checkLinks(`${rel}  ${i + 1}`, lines[i]);
        }
    }
}

for (const [pattern, reason] of Object.entries(linkPatterns)) {
    if (!LINK_REASONS.has(reason)) {
        problems.push(`예외 이유가 잘못됨: ${pattern} "${reason}"`);
    }
    if (!usedPatterns.has(pattern)) {
        problems.push(`낡은 예외 링크: ${pattern}`);
    }
}

for (const name of fs.readdirSync(path.join(root, TEMPLATES)).filter((f) => f.endsWith('.html')).sort()) {
    const rel = `${TEMPLATES}/${name}`;

    // Blank out comments but keep their newlines, so line numbers stay true.
    const text = read(rel).replace(/<!--[\s\S]*?-->/g, (comment) => comment.replace(/[^\n]/g, ''));
    const lines = text.split('\n');
    for (let i = 0; i < lines.length; i++) {
        checked++;
        const found = lines[i].match(TEMPLATE_BRANDS);
        if (found) {
            violations.push(`${rel}  ${i + 1}: ${found[0]} — ${context(lines[i])}`);
        }
    }
}

for (const line of [...violations, ...problems]) {
    console.error(line);
}
if (violations.length) {
    console.error(`브랜드 표기 위반 ${violations.length}건 — O'talk으로 고치거나, 남겨야 할 이유가 있으면 ${EXCEPTIONS}에 올린다`);
}
if (violations.length || problems.length) {
    process.exit(1);
}
console.log(`check-rebrand: OK (${checked}개 문구, 예외 ${excused}개)`);
