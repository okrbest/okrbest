// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// okrbest: specs/035-otalk-rebrand-assets/contracts/check-rebrand-cli.md

import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {afterEach, beforeEach, describe, test} from 'node:test';
import {fileURLToPath} from 'node:url';

const script = path.join(path.dirname(fileURLToPath(import.meta.url)), 'check_rebrand.mjs');
const json = (body) => JSON.stringify(body, null, 2) + '\n';

describe('check_rebrand.mjs', () => {
    let root;
    const write = (rel, text) => {
        fs.mkdirSync(path.dirname(path.join(root, rel)), {recursive: true});
        fs.writeFileSync(path.join(root, rel), text);
    };
    const run = () => {
        const r = spawnSync(process.execPath, [script], {cwd: root, encoding: 'utf8'});
        return {...r, output: r.stdout + r.stderr};
    };

    beforeEach(() => {
        root = fs.mkdtempSync(path.join(os.tmpdir(), 'check-rebrand-'));
        write('webapp/channels/src/i18n/ko.json', json({
            'about.notice': "O'talk은 Mattermost에서 제공하는 오픈 소스 소프트웨어로 가능해졌습니다.",
            'channel.title': '채널',
        }));
        write('server/i18n/ko.json', json([
            {id: 'api.templates.email_footer_v2', translation: '© {{ .CurrentYear }} OKR Best Inc.'},
            {id: 'app.post.count', translation: {one: '게시물 {{.Count}}개', other: '게시물 {{.Count}}개'}},
        ]));
        write('server/templates/reset_body.html', '{{define "reset_body"}}<p>O\'talk</p>{{end}}\n');
        write('i18n/rebrand-exceptions.json', json({
            webapp: {'about.notice': 'oss-notice'},
            server: {},
        }));
    });
    afterEach(() => fs.rmSync(root, {recursive: true, force: true}));

    test('passes catalogs without violations', () => {
        const r = run();
        assert.equal(r.status, 0, r.output);
        assert.match(r.stdout, /check-rebrand: OK/);
    });

    test('reports Mattermost in a webapp ko value with its key', () => {
        write('webapp/channels/src/i18n/ko.json', json({
            'about.notice': "O'talk은 Mattermost에서 제공하는 오픈 소스 소프트웨어로 가능해졌습니다.",
            'admin.ldap.subtitle': 'Mattermost가 LDAP 내에서 사용자를 식별합니다.',
        }));
        const r = run();
        assert.equal(r.status, 1);
        assert.match(r.output, /webapp ko\s+admin\.ldap\.subtitle: Mattermost/);
        assert.match(r.output, /브랜드 표기 위반 1건/);
    });

    test('reports OKR.BEST inside a server plural translation', () => {
        write('server/i18n/ko.json', json([
            {id: 'app.post.count', translation: {one: 'OKR.BEST 게시물 {{.Count}}개', other: '게시물 {{.Count}}개'}},
        ]));
        const r = run();
        assert.equal(r.status, 1);
        assert.match(r.output, /server ko\s+app\.post\.count: OKR\.BEST/);
    });

    test('passes a listed exception', () => {
        const r = run();
        assert.equal(r.status, 0, r.output);
        assert.match(r.stdout, /예외 1개/);
    });

    test('ignores the :mattermost: emoji code', () => {
        write('webapp/channels/src/i18n/ko.json', json({
            'about.notice': "O'talk은 Mattermost에서 제공하는 오픈 소스 소프트웨어로 가능해졌습니다.",
            'emoji.sample': ':mattermost: 이모지를 보냅니다',
        }));
        const r = run();
        assert.equal(r.status, 0, r.output);
    });

    test('reports Mattermost in template markup but not in an HTML comment', () => {
        write('server/templates/reset_body.html', '<!-- Copyright (c) 2015-present Mattermost, Inc. -->\n<p>© Mattermost Inc.</p>\n');
        let r = run();
        assert.equal(r.status, 1);
        assert.match(r.output, /server\/templates\/reset_body\.html\s+2: Mattermost/);

        write('server/templates/reset_body.html', '<!-- Copyright (c) 2015-present Mattermost, Inc. -->\n<p>© OKR Best Inc.</p>\n');
        r = run();
        assert.equal(r.status, 0, r.output);
    });

    test('rejects a stale exception and an unknown reason', () => {
        write('i18n/rebrand-exceptions.json', json({
            webapp: {'about.notice': 'because', 'gone.key': 'oss-notice'},
            server: {},
        }));
        const r = run();
        assert.equal(r.status, 1);
        assert.match(r.output, /낡은 예외: webapp ko gone\.key/);
        assert.match(r.output, /예외 이유가 잘못됨: about\.notice "because"/);
    });
});
