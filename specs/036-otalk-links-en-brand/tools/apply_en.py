"""okrbest 036 T017·T018: en-decisions.json을 카탈로그와 웹앱 코드 기본 문구에 적용한다.

- server/i18n/en.json: translation을 after로 바꾼다
- server/i18n/ko.json, webapp/channels/src/i18n/ko.json: ko_fix(예전 → 새 부분 문자열)를 적용한다
- 웹앱 코드: 키 id 주변의 defaultMessage 리터럴 가운데 값이 before인 것을 after로 바꾼다.
  en.json은 이 스크립트가 고치지 않는다. 적용 뒤 `npm run i18n-extract`로 다시 만든다

사용: python3 specs/036-otalk-links-en-brand/tools/apply_en.py [--dry-run]
"""
import json
import re
import subprocess
import sys

DIR = 'specs/036-otalk-links-en-brand'
sys.path.insert(0, f'{DIR}/tools')
from en_finalize import relink  # noqa: E402
DRY = '--dry-run' in sys.argv
LIT = re.compile(r"""'(?:[^'\\\n]|\\.)*'|"(?:[^"\\\n]|\\.)*"|`(?:[^`\\]|\\.)*`""")
JS_ESC = {'n': '\n', 't': '\t', '\\': '\\', "'": "'", '"': '"', '`': '`'}


def js_unescape(s):
    return re.sub(r'\\(.)', lambda m: JS_ESC.get(m.group(1), m.group(1)), s)


def encode(after, quote, jsx_attr):
    if quote == '`':
        return '`' + after.replace('\\', '\\\\').replace('`', '\\`') + '`'
    if jsx_attr:
        if "'" not in after and '\n' not in after:
            return "'" + after + "'"
        if '"' not in after and '\n' not in after:
            return '"' + after + '"'
        return "{'" + after.replace('\\', '\\\\').replace("'", "\\'").replace('\n', '\\n') + "'}"
    esc = after.replace('\\', '\\\\').replace('\n', '\\n')
    if "'" not in after:
        return "'" + esc + "'"
    if '"' not in after:
        return '"' + esc + '"'
    return "'" + esc.replace("'", "\\'") + "'"


def already(d):
    """웹앱 en.json이 이미 after이면 코드도 적용된 상태로 본다."""
    return WEBAPP_EN.get(d['key'], {}).get('defaultMessage') == d['after']


WEBAPP_EN = json.load(open('webapp/channels/src/i18n/en.json', encoding='utf-8'))


def write_json(path, data):
    if not DRY:
        with open(path, 'w', encoding='utf-8') as f:
            f.write(json.dumps(data, ensure_ascii=False, indent=2) + '\n')


def main():
    decisions = json.load(open(f'{DIR}/en-decisions.json', encoding='utf-8'))
    errors = []

    # server en/ko
    for lang in ('en', 'ko'):
        path = f'server/i18n/{lang}.json'
        data = json.load(open(path, encoding='utf-8'))
        by_id = {e['id']: e for e in data}
        n = 0
        for d in decisions:
            if d['surface'] != 'server':
                continue
            e = by_id.get(d['key'])
            if e is None:
                if lang == 'en' or d.get('ko_fix'):
                    errors.append(f'server {lang}: no key {d["key"]}')
                continue
            if lang == 'en' and d['after'] != d['before'] and e['translation'] != d['after']:
                if e['translation'] != d['before']:
                    errors.append(f'server en: {d["key"]} differs from before')
                    continue
                e['translation'] = d['after']
                n += 1
            if lang == 'ko' and d.get('ko_fix') and d['ko_fix'][1] not in e['translation']:
                old, new = d['ko_fix']
                if old not in e['translation']:
                    errors.append(f'server ko: {d["key"]} lacks {old!r}')
                    continue
                e['translation'] = e['translation'].replace(old, new)
                n += 1
        write_json(path, data)
        print(f'{path}: {n} keys')

    # webapp ko
    path = 'webapp/channels/src/i18n/ko.json'
    ko = json.load(open(path, encoding='utf-8'))
    n = 0
    for d in decisions:
        if d['surface'] == 'webapp' and d.get('ko_fix') and d['ko_fix'][1] not in ko.get(d['key'], ''):
            old, new = d['ko_fix']
            if old not in ko.get(d['key'], ''):
                errors.append(f'webapp ko: {d["key"]} lacks {old!r}')
                continue
            ko[d['key']] = ko[d['key']].replace(old, new)
            n += 1
    write_json(path, ko)
    print(f'{path}: {n} keys')

    # webapp code defaultMessage
    changed_files = {}
    n = 0
    for d in decisions:
        if d['surface'] != 'webapp' or d['after'] == d['before']:
            continue
        key = d['key']
        hits = subprocess.run(['git', 'grep', '-nE', r"""['"]""" + re.escape(key) + r"""['"]""", '--',
                               'webapp/channels/src', 'webapp/platform', ':!*.test.*', ':!*.json', ':!*/__snapshots__/*'],
                              capture_output=True, text=True).stdout.splitlines()
        done = False
        for h in hits:
            hit_done = False
            f, ln, _ = h.split(':', 2)
            lines = changed_files.get(f) or open(f, encoding='utf-8').read().split('\n')
            i0 = int(ln) - 1
            for i in range(max(0, i0 - 4), min(len(lines), i0 + 14)):
                line = lines[i]
                for m in LIT.finditer(line):
                    lit = m.group(0)
                    q, inner = lit[0], lit[1:-1]
                    jsx_attr = line[:m.start()].rstrip().endswith('=') and q != '`'
                    value = inner if (jsx_attr and '\\' not in inner) else js_unescape(inner)
                    if relink(d['before']) not in (value, inner) and d['before'] not in (value, inner):
                        continue
                    lines[i] = line[:m.start()] + encode(d['after'], q, jsx_attr) + line[m.end():]
                    changed_files[f] = lines
                    done = hit_done = True
                    n += 1
                    break
                if hit_done:
                    break
        if not done and not already(d):
            errors.append(f'webapp code: no defaultMessage literal for {key}')
    if not DRY:
        for f, lines in changed_files.items():
            with open(f, 'w', encoding='utf-8') as fh:
                fh.write('\n'.join(lines))
    print(f'webapp code: {n} literals in {len(changed_files)} files')
    for e in errors:
        print('ERROR', e)


if __name__ == '__main__':
    main()
