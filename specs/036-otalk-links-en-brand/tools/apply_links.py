"""036 링크 대응표 적용 — link-map.json의 from을 to로, 주소가 정확히 일치할 때만 바꾼다.

사용법(저장소 루트):
  python3 specs/036-otalk-links-en-brand/tools/apply_links.py --classes user-link,settings-default [--files-like constants.tsx] [--dry-run]

- 주석 줄은 건드리지 않는다(resolve_links.py가 주석 줄의 주소를 모으지 않았다).
- 주소 뒤에 다른 주소 글자가 이어지면(접두사 일치) 바꾸지 않는다.
- i18n 카탈로그(*.json), config.go, email.go는 전용 과제에서 다루므로 기본으로 제외한다.
"""
import argparse, json, re

ap = argparse.ArgumentParser()
ap.add_argument('--classes', required=True)
ap.add_argument('--files-like', default='')
ap.add_argument('--rules', default='')
ap.add_argument('--include-json', action='store_true')
ap.add_argument('--dry-run', action='store_true')
a = ap.parse_args()

classes = set(filter(None, a.classes.split(',')))
rules = set(filter(None, a.rules.split(',')))
entries = [e for e in json.load(open('specs/036-otalk-links-en-brand/link-map.json'))
           if (e['class'] in classes or e['rule'] in rules) and e['to'] and e['to'] != e['from']]
URL = re.compile(r"""https?://[A-Za-z0-9.-]*(?:mattermost\.com|okr\.best|okrbest\.com)[^\s'"`)<>\]\\]*""")
mapping = {e['from']: e['to'] for e in entries}
keep_in = {e['from']: set(e.get('keep_in', [])) for e in entries}
files = sorted({f.rsplit(':', 1)[0] for e in entries for f in e['files']})
skip = ('config.go', 'email.go') + (() if a.include_json else ('.json',))
files = [f for f in files if not f.endswith(skip) and a.files_like in f]

total = 0
for f in files:
    lines = open(f, encoding='utf-8').read().split('\n')
    changed = 0
    for i, line in enumerate(lines):
        s = line.strip()
        if s.startswith(('//', '*', '/*', '{/*')):
            continue

        def rep(m):
            raw = m.group(0)
            url = raw.rstrip('.,;:')
            tail = raw[len(url):]
            if url in mapping and f not in keep_in.get(url, ()):
                return mapping[url] + tail
            return raw

        new = URL.sub(rep, line)
        if new != line:
            changed += 1
            lines[i] = new
    if changed:
        total += changed
        print(f'{changed:3} lines  {f}')
        if not a.dry_run:
            open(f, 'w', encoding='utf-8').write('\n'.join(lines))
print(f'{"(dry-run) " if a.dry_run else ""}changed lines {total} in {len(files)} candidate files')
