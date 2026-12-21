// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// okrbest: check that the Korean catalogs and the server email templates name the
// product O'talk (specs/035-otalk-rebrand-assets, contracts/check-rebrand-cli.md).
//
//   node i18n/scripts/check_rebrand.mjs
//
// Run from the repository root. Exits 1 when a ko value says Mattermost, 매터모스트 or
// OKR.BEST, an English value says OKR.BEST, or a template says Mattermost or links to
// mattermost.com, outside
// i18n/rebrand-exceptions.json. The
// :mattermost: emoji code and HTML comments (source copyright notices) do not count.
// An exception whose key is gone or no longer names a brand fails too, so the list
// does not outlive what it excuses.
import fs from 'node:fs';
import path from 'node:path';

const CATALOG_BRANDS = /Mattermost|매터모스트|OKR\.BEST/;

// Templates are what customers receive, so a link to the upstream site counts as much as the name.
const TEMPLATE_BRANDS = /Mattermost|mattermost\.com/;
const REASONS = new Set(['oss-notice', 'license-product', 'license-agreement', 'upstream-service', 'license-vendor']);
const CATALOGS = {
    webapp: 'webapp/channels/src/i18n/ko.json',
    server: 'server/i18n/ko.json',
};

// The English source still names Mattermost in many upstream strings, which a later spec
// sorts out; only the retired OKR.BEST is held back there for now.
const EN_BRANDS = /OKR\.BEST/;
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
    for (const [key, text] of entries(surface, JSON.parse(read(file)))) {
        checked++;
        const found = text.match(EN_BRANDS);
        if (found) {
            violations.push(`${surface} en  ${key}: ${found[0]} — ${context(text)}`);
        }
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
