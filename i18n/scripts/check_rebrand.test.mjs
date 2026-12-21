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
        write('webapp/channels/src/i18n/en.json', json({}));
        write('server/i18n/en.json', json([]));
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

    // okrbest: the retired name OKR.BEST must not come back in the English source either.
    test('reports OKR.BEST in the English catalogs', () => {
        write('webapp/channels/src/i18n/en.json', json({
            'admin.ldap.subtitle': {defaultMessage: 'How OKR.BEST identifies users.'},
        }));
        write('server/i18n/en.json', json([
            {id: 'app.welcome', translation: 'Welcome to OKR.BEST'},
        ]));
        const r = run();
        assert.equal(r.status, 1);
        assert.match(r.output, /webapp en\s+admin\.ldap\.subtitle: OKR\.BEST/);
        assert.match(r.output, /server en\s+app\.welcome: OKR\.BEST/);
    });

    // okrbest: a link to the upstream site is as visible as the name (invite email "Learn more").
    test('reports a mattermost.com link in template markup', () => {
        write('server/templates/invite_body.html', '<p><a href="mattermost.com">더 알아보기</a></p>\n<p>mailto:support@mattermost.com</p>\n');
        const r = run();
        assert.equal(r.status, 1);
        assert.match(r.output, /server\/templates\/invite_body\.html\s+1: mattermost\.com/);
        assert.match(r.output, /server\/templates\/invite_body\.html\s+2: mattermost\.com/);
    });

    // okrbest 036 (specs/036-otalk-links-en-brand/contracts/checks.md 1절): English names the
    // product O'talk too, and no screen or catalog links to the upstream site outside the list.
    describe('English product name and upstream links', () => {
        beforeEach(() => {
            write('i18n/rebrand-exceptions.json', json({
                webapp: {'about.notice': 'oss-notice'},
                server: {},
                webapp_en: {'start_trial.disclaimer': 'license-agreement'},
                server_en: {},
                links: {
                    'https://mattermost.com/software-evaluation-agreement/': 'license-agreement',
                    'https://*.push.mattermost.com': 'functional',
                },
            }));
            write('webapp/channels/src/i18n/en.json', json({
                'start_trial.disclaimer': {defaultMessage: 'I agree to the Mattermost Software Evaluation Agreement at https://mattermost.com/software-evaluation-agreement/.'},
            }));
            write('webapp/channels/src/utils/constants.tsx', "export const PUSH = 'https://us.push.mattermost.com';\n");
        });

        test('1. reports Mattermost in an English value with its key', () => {
            write('server/i18n/en.json', json([
                {id: 'api.welcome', translation: 'Welcome to Mattermost'},
                {id: 'api.emoji', translation: 'Send :mattermost: now'},
            ]));
            const r = run();
            assert.equal(r.status, 1);
            assert.match(r.output, /server en\s+api\.welcome: Mattermost/);
            assert.doesNotMatch(r.output, /api\.emoji/);
        });

        test('2. passes Mattermost in a webapp_en exception key', () => {
            const r = run();
            assert.equal(r.status, 0, r.output);
        });

        test('3. reports a docs.mattermost.com link in a code string with its file and line', () => {
            write('webapp/channels/src/components/help.tsx', "const a = 1;\nconst url = 'https://docs.mattermost.com/configure/x.html';\n");
            const r = run();
            assert.equal(r.status, 1);
            assert.match(r.output, /webapp\/channels\/src\/components\/help\.tsx\s+2: https:\/\/docs\.mattermost\.com\/configure\/x\.html/);
        });

        test('4. ignores mattermost.com inside code comments and test files', () => {
            write('webapp/channels/src/components/help.tsx', [
                '// see https://docs.mattermost.com/a.html',
                '/* https://docs.mattermost.com/b.html',
                ' * https://docs.mattermost.com/c.html */',
                'const x = 1; // https://docs.mattermost.com/d.html',
                '{/* https://docs.mattermost.com/e.html */}',
                '',
            ].join('\n'));
            write('webapp/channels/src/components/help.test.tsx', "const url = 'https://docs.mattermost.com/f.html';\n");
            const r = run();
            assert.equal(r.status, 0, r.output);
        });

        test('5. passes an address that matches a links pattern, a * matching one subdomain', () => {
            write('webapp/channels/src/utils/constants.tsx', "export const PUSH = 'https://us.push.mattermost.com';\nexport const BAD = 'https://a.b.push.mattermost.com';\n");
            const r = run();
            assert.equal(r.status, 1);
            assert.match(r.output, /constants\.tsx\s+2: https:\/\/a\.b\.push\.mattermost\.com/);
            assert.doesNotMatch(r.output, /constants\.tsx\s+1:/);
        });

        test('6. rejects a links pattern used nowhere', () => {
            write('webapp/channels/src/utils/constants.tsx', 'export const A = 1;\n');
            const r = run();
            assert.equal(r.status, 1);
            assert.match(r.output, /낡은 예외 링크: https:\/\/\*\.push\.mattermost\.com/);
        });

        test('7. reports a docs.mattermost.com link in a ko value', () => {
            write('server/i18n/ko.json', json([
                {id: 'api.help', translation: '<a href="https://docs.mattermost.com/deploy.html">문서</a>를 보세요'},
            ]));
            const r = run();
            assert.equal(r.status, 1);
            assert.match(r.output, /server ko\s+api\.help: https:\/\/docs\.mattermost\.com\/deploy\.html/);
        });

        test('rejects a webapp_en exception whose value no longer names Mattermost', () => {
            write('webapp/channels/src/i18n/en.json', json({
                'start_trial.disclaimer': {defaultMessage: "I agree to the O'talk terms at https://mattermost.com/software-evaluation-agreement/."},
            }));
            const r = run();
            assert.equal(r.status, 1);
            assert.match(r.output, /낡은 예외: webapp en start_trial\.disclaimer/);
        });
    });
});
