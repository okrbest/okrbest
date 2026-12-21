// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// okrbest: specs/036-otalk-links-en-brand/contracts/checks.md 2절

import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {afterEach, beforeEach, describe, test} from 'node:test';

import {run} from './check_links.mjs';

const json = (body) => JSON.stringify(body, null, 2) + '\n';

describe('check_links.mjs', () => {
    let root;
    let lines;
    let asked;
    const write = (rel, text) => {
        fs.mkdirSync(path.dirname(path.join(root, rel)), {recursive: true});
        fs.writeFileSync(path.join(root, rel), text);
    };
    const pages = {};
    const fetchPage = async (url) => {
        asked.push(url);
        return pages[url] ?? {status: 404, body: ''};
    };
    const check = () => run({root, fetchPage, log: (line) => lines.push(line)});

    beforeEach(() => {
        root = fs.mkdtempSync(path.join(os.tmpdir(), 'check-links-'));
        lines = [];
        asked = [];
        for (const key of Object.keys(pages)) {
            delete pages[key];
        }
        write('webapp/channels/src/i18n/en.json', json({'about.terms': {defaultMessage: 'See https://okr.best/terms-of-service.'}}));
        write('webapp/channels/src/i18n/ko.json', json({'about.terms': 'https://okr.best/terms-of-service 참고'}));
        write('server/i18n/en.json', json([{id: 'api.help', translation: 'Read https://docs.okrbest.com/deploy/a.html#top'}]));
        write('server/i18n/ko.json', json([]));
        write('server/public/model/config.go', 'const SupportSettingsDefaultAboutLink = "https://okr.best/"\n');
        write('webapp/channels/src/utils/constants.tsx', "export const HELP = 'https://docs.okrbest.com';\n");
        pages['https://okr.best/terms-of-service'] = {status: 200, body: '<title>Terms</title>'};
        pages['https://docs.okrbest.com/deploy/a.html'] = {status: 200, body: '<title>Deploy</title>'};
        pages['https://okr.best/'] = {status: 200, body: '<title>OKR</title>'};
        pages['https://docs.okrbest.com'] = {status: 200, body: '<title>Docs</title>'};
    });
    afterEach(() => fs.rmSync(root, {recursive: true, force: true}));

    test('exits 0 when every address answers 200', async () => {
        assert.equal(await check(), 0, lines.join('\n'));
        assert.match(lines.at(-1), /링크 4개 중 정상 4개/);
        assert.ok(lines.some((l) => (/^200 https:\/\/okr\.best\/terms-of-service {2}\(/).test(l)), lines.join('\n'));
    });

    test('exits 1 when one address answers 404, naming where it is used', async () => {
        write('webapp/channels/src/components/help.tsx', "const a = 1;\nconst url = 'https://okr.best/pl/help';\n");
        assert.equal(await check(), 1);
        assert.ok(lines.some((l) => l.startsWith('404 https://okr.best/pl/help  (webapp/channels/src/components/help.tsx:2)')), lines.join('\n'));
        assert.match(lines.at(-1), /링크 5개 중 정상 4개/);
    });

    test('fails a docs.okrbest.com page titled Redirect as a stub', async () => {
        pages['https://docs.okrbest.com/deploy/a.html'] = {status: 200, body: '<html><head><title>Redirect</title></head></html>'};
        assert.equal(await check(), 1);
        assert.ok(lines.some((l) => l.startsWith('stub https://docs.okrbest.com/deploy/a.html')), lines.join('\n'));
    });

    test('does not collect addresses inside comments', async () => {
        write('webapp/channels/src/components/help.tsx', [
            '// https://okr.best/old',
            '/* https://okr.best/older */',
            'const x = 1; // https://okr.best/oldest',
            '',
        ].join('\n'));
        write('server/channels/web/page.go', '// https://okr.best/go-comment\nvar u = "https://okr.best/"\n');
        assert.equal(await check(), 0, lines.join('\n'));
        assert.ok(!asked.some((u) => u.includes('old') || u.includes('go-comment')), asked.join('\n'));
    });

    test('asks for the same address once', async () => {
        write('webapp/channels/src/components/a.tsx', "const a = 'https://okr.best/#x';\nconst b = 'https://okr.best/';\n");
        assert.equal(await check(), 0, lines.join('\n'));
        assert.equal(asked.filter((u) => u === 'https://okr.best/').length, 1);
    });
});
