// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// okrbest: open every O'talk link the product shows and report the ones that do not
// answer 200 (specs/036-otalk-links-en-brand/contracts/checks.md 2절).
//
//   node i18n/scripts/check_links.mjs
//
// Run from the repository root. It reads the files check_rebrand.mjs reads, the server
// settings defaults and the server code that renders links (email, unsupported browser
// page, health dashboard rules), collects okr.best and *.okrbest.com addresses outside
// comments, and asks for each once with GET, following redirects. A docs.okrbest.com
// page titled "Redirect" is a stub that forwards to docs.mattermost.com, so it fails even
// with a 200. Exits 1 when any address fails. Not part of CI: the result depends on
// outside sites.
import fs from 'node:fs';
import path from 'node:path';
import {fileURLToPath} from 'node:url';

const ADDRESS = /https?:\/\/(?:[a-z0-9-]+\.)*(?:okr\.best|okrbest\.com)[^\s'"`)<>\]\\]*/gi;
const CATALOGS = [
    'webapp/channels/src/i18n/en.json',
    'webapp/channels/src/i18n/ko.json',
    'server/i18n/en.json',
    'server/i18n/ko.json',
];
const CODE_DIR = 'webapp/channels/src';
const SERVER_FILES = ['server/public/model/config.go'];
const SERVER_DIRS = ['server/channels/app/email', 'server/channels/web', 'server/platform/shared/healthcheck/rules'];
const TEMPLATES = 'server/templates';
const CONCURRENCY = 8;
const TIMEOUT_MS = 15000;

const walk = (root, dir, keep) => {
    if (!fs.existsSync(path.join(root, dir))) {
        return [];
    }
    return fs.readdirSync(path.join(root, dir), {withFileTypes: true}).flatMap((d) => {
        const rel = `${dir}/${d.name}`;
        if (d.isDirectory()) {
            return d.name === 'node_modules' ? [] : walk(root, rel, keep);
        }
        return keep(d.name) ? [rel] : [];
    });
};

// Blank out comments but keep newlines, so line numbers stay true. `//` after a colon is a URL.
const uncomment = (text) => text.
    replace(/\/\*[\s\S]*?\*\//g, (comment) => comment.replace(/[^\n]/g, '')).
    replace(/<!--[\s\S]*?-->/g, (comment) => comment.replace(/[^\n]/g, '')).
    replace(/(^|[^:\\])\/\/.*$/gm, '$1');

// Trailing sentence punctuation and Korean particles are not part of the address.
const clean = (url) => url.split('#')[0].replace(/[.,;:!?가-힣]+$/, '');

export function collect(root) {
    const files = [
        ...CATALOGS.filter((f) => fs.existsSync(path.join(root, f))),
        ...walk(root, CODE_DIR, (n) => (/\.tsx?$/).test(n) && !(/\.test\.tsx?$/).test(n) && !n.endsWith('.d.ts')),
        ...SERVER_FILES.filter((f) => fs.existsSync(path.join(root, f))),
        ...SERVER_DIRS.flatMap((d) => walk(root, d, (n) => n.endsWith('.go') && !n.endsWith('_test.go'))),
        ...walk(root, TEMPLATES, (n) => n.endsWith('.html')),
    ];
    const where = new Map();
    for (const rel of [...new Set(files)].sort()) {
        const raw = fs.readFileSync(path.join(root, rel), 'utf8');
        const lines = (rel.endsWith('.json') ? raw : uncomment(raw)).split('\n');
        lines.forEach((line, i) => {
            for (const found of line.match(ADDRESS) ?? []) {
                const url = clean(found);
                if (!where.has(url)) {
                    where.set(url, `${rel}:${i + 1}`);
                }
            }
        });
    }
    return where;
}

export async function fetchPage(url) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), TIMEOUT_MS);
    try {
        const res = await fetch(url, {redirect: 'follow', signal: controller.signal});
        return {status: res.status, body: await res.text()};
    } catch (err) {
        return {status: err.name === 'AbortError' ? 'timeout' : 'error', body: ''};
    } finally {
        clearTimeout(timer);
    }
}

async function verdict(url, get) {
    const {status, body} = await get(url);
    if (status === 200 && (/^https?:\/\/docs\.okrbest\.com/i).test(url) && (/<title>\s*Redirect\s*<\/title>/i).test(body)) {
        return 'stub';
    }
    return status;
}

export async function run({root = process.cwd(), fetchPage: get = fetchPage, log = console.log} = {}) {
    const where = collect(root);
    const urls = [...where.keys()].sort();
    const results = new Map();
    let next = 0;
    const worker = async () => {
        while (next < urls.length) {
            const url = urls[next++];

            // Each worker takes the next address only after its last one answers: that is the
            // concurrency limit.
            // eslint-disable-next-line no-await-in-loop
            results.set(url, await verdict(url, get));
        }
    };
    await Promise.all(Array.from({length: Math.min(CONCURRENCY, urls.length)}, worker));

    let ok = 0;
    for (const url of urls) {
        const status = results.get(url);
        if (status === 200) {
            ok++;
        }
        log(`${status} ${url}  (${where.get(url)})`);
    }
    log(`링크 ${urls.length}개 중 정상 ${ok}개`);
    return ok === urls.length ? 0 : 1;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
    process.exitCode = await run();
}
