"""036 링크 해석기 — 저장소의 Mattermost·O'talk 링크를 모아 docs.okrbest.com 대응 초안을 만든다.

research R2·R3 방법:
  1. 코드(주석 줄 제외)·번역·템플릿·config.go에서 mattermost.com 주소와 okr.best·okrbest.com 주소를 모은다.
  2. okr.best·okrbest.com 주소는 실접속해 200이면 대상에서 뺀다(이미 정상).
  3. /pl/ 영구 링크는 https://mattermost.com/pl/<slug>의 최종 리다이렉트 주소를 얻는다.
  4. docs 경로면 okrbest-docs master 페이지에서 찾는다: 같은 경로 → feat/ko redirects.py 역추적 → 같은 파일 이름.
  5. 찾은 페이지를 실접속해 200만 채택한다.

사용법(저장소 루트):
  python3 specs/036-otalk-links-en-brand/tools/resolve_links.py \
      --docs ../okrbest-docs --out specs/036-otalk-links-en-brand/link-map.draft.json
출력 항목: from, to(못 풀면 null), class, rule, status, final(리다이렉트 결과), files
"""
import argparse, concurrent.futures as cf, json, os, re, subprocess
from urllib.parse import urlparse

ap = argparse.ArgumentParser()
ap.add_argument('--docs', required=True)
ap.add_argument('--out', required=True)
# 구현 중 추가 감사(T010 뒤): 서버 Go 코드의 사용자·관리자 화면 링크만 따로 해석할 때 쓴다
ap.add_argument('--files', nargs='*', help='scan only these files')
args = ap.parse_args()

URL = re.compile(r"""https?://[A-Za-z0-9.-]*(?:mattermost\.com|okr\.best|okrbest\.com)[^\s'"`)<>\]\\]*""")
CODE_GLOBS = ['webapp/channels/src']
CATALOGS = ['webapp/channels/src/i18n/en.json', 'webapp/channels/src/i18n/ko.json',
            'server/i18n/en.json', 'server/i18n/ko.json']


def sh(*a):
    return subprocess.run(a, capture_output=True, text=True).stdout


def scan():
    hits = {}

    def add(url, where):
        url = url.rstrip('.,;:')
        hits.setdefault(url, []).append(where)

    if args.files:
        for f in args.files:
            for i, line in enumerate(open(f, encoding='utf-8'), 1):
                if line.strip().startswith(('//', '*', '/*')):
                    continue
                for m in URL.finditer(line):
                    add(m.group(0), f'{f}:{i}')
        return hits
    files = sh('git', 'ls-files', *CODE_GLOBS).split()
    files = [f for f in files if f.endswith(('.ts', '.tsx', '.js')) and '.test.' not in f and '/tests/' not in f and '__snapshots__' not in f]
    files += ['server/public/model/config.go', 'server/channels/app/email/email.go']
    files += [f for f in sh('git', 'ls-files', 'server/templates').split() if f.endswith(('.html', '.mjml'))]
    for f in files:
        for i, line in enumerate(open(f, encoding='utf-8'), 1):
            s = line.strip()
            if s.startswith(('//', '*', '/*', '{/*')):
                continue
            for m in URL.finditer(line):
                add(m.group(0), f'{f}:{i}')
    for f in CATALOGS:
        for i, line in enumerate(open(f, encoding='utf-8'), 1):
            for m in URL.finditer(line):
                add(m.group(0), f'{f}:{i}')
    return hits


def curl(url, effective=False):
    fmt = '%{url_effective}' if effective else '%{http_code}'
    code = sh('curl', '-s', '-o', '/dev/null', '-L', '--max-time', '15', '-w', fmt, url).strip()
    # docs.okrbest.com keeps old paths as stub pages titled "Redirect" that send the reader on to
    # docs.mattermost.com; a 200 from one of those is not a page of ours.
    if not effective and code == '200' and 'docs.okrbest.com' in url:
        if '<title>Redirect</title>' in sh('curl', '-s', '-L', '--max-time', '15', url):
            return 'stub'
    return code


def classify(url, files):
    f0 = files[0]
    if 'config.go' in f0:
        return 'settings-default'
    if '/i18n/' in f0:
        return 'i18n-link'
    if re.search(r'/pl/', url):
        return 'permalink'
    if 'unsupported_browser' in f0:
        return 'user-link'
    if 'admin_console' in f0 or 'healthcheck' in f0 or 'docs.' in url:
        return 'admin-doc'
    return 'user-link'


docs_pages = set()
for p in sh('git', '-C', args.docs, 'ls-tree', '-r', '--name-only', 'origin/master', 'source').split():
    if p.endswith(('.rst', '.md')):
        docs_pages.add(re.sub(r'\.(rst|md)$', '.html', p[len('source/'):]))
by_base = {}
for p in docs_pages:
    by_base.setdefault(p.rsplit('/', 1)[-1], []).append(p)
ns = {}
exec(sh('git', '-C', args.docs, 'show', 'origin/feat/ko:source/redirects.py'), ns)
inv = {}
for old, new in ns['redirects_map'].items():
    n = re.sub(r'^https?://docs\.mattermost\.com/', '', new).split('#')[0]
    inv.setdefault(n, []).append(old.split('#')[0])


def pick(path):
    if path and not path.endswith('.html') and not path.endswith('/'):
        path += '.html'
    cands = [(path, 'same-path')]
    for key in (path, path[:-5]):
        cands += [(c, 'redirect-inverse') for c in inv.get(key, [])]
    cands += [(c, 'same-basename') for c in by_base.get(path.rsplit('/', 1)[-1], [])]
    for c, rule in cands:
        c2 = c if c.endswith('.html') else c + '.html'
        if c2 in docs_pages:
            return c2, rule
    return None, None


def resolve(item):
    url, files = item
    entry = {'from': url, 'to': None, 'class': classify(url, files), 'rule': None, 'status': None, 'final': url, 'files': sorted(set(files))}
    host = urlparse(url).netloc
    if host.endswith(('okr.best', 'okrbest.com')) and '/pl/' not in url:
        code = curl(url.split('#')[0])
        if code == '200':
            entry.update(to=url, rule='already-ok', status=200)
            return entry
    final = url
    if '/pl/' in url:
        final = curl('https://mattermost.com/pl/' + url.split('/pl/', 1)[1], effective=True)
        entry['final'] = final
    u = urlparse(final)
    if u.netloc in ('docs.mattermost.com', 'docs.okrbest.com'):
        hit, rule = pick(u.path.lstrip('/'))
        if hit:
            to = f'https://docs.okrbest.com/{hit}' + (f'#{u.fragment}' if u.fragment else '')
            code = curl(to.split('#')[0])
            entry.update(to=to, rule=rule, status=int(code) if code.isdigit() else code)
    return entry


hits = scan()
with cf.ThreadPoolExecutor(8) as ex:
    out = sorted(ex.map(resolve, hits.items()), key=lambda e: e['from'])
json.dump(out, open(args.out, 'w'), indent=1, ensure_ascii=False)
ok = sum(1 for e in out if e['status'] == 200)
print(f'links {len(out)}, resolved 200 {ok}, unresolved {len(out) - ok}')
