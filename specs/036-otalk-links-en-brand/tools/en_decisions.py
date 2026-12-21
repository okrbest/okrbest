"""036 영문 제품명 판정표 초안 — research R5(한국어 판정을 기준으로 쓴다), T016.

사용법(저장소 루트):
  python3 specs/036-otalk-links-en-brand/tools/en_decisions.py > specs/036-otalk-links-en-brand/en-decisions.draft.json
decision: rebrand(ko가 O'talk) · keep(ko 예외 키) · review(ko가 제품명 없이 의역하거나 ko 없음)
"""
import json, re, sys

WORD = re.compile(r'\bMattermost\b')
ex = json.load(open('i18n/rebrand-exceptions.json'))


def wmap(p):
    return {k: (v['defaultMessage'] if isinstance(v, dict) else v) for k, v in json.load(open(p)).items()}


def smap(p):
    out = {}
    for x in json.load(open(p)):
        t = x.get('translation')
        out[x['id']] = t if isinstance(t, (str, dict)) else None
    return out


rows = []
for surface, en, ko, exs in [
    ('webapp', wmap('webapp/channels/src/i18n/en.json'), wmap('webapp/channels/src/i18n/ko.json'), ex['webapp']),
    ('server', smap('server/i18n/en.json'), smap('server/i18n/ko.json'), ex['server']),
]:
    for key, val in en.items():
        texts = val.values() if isinstance(val, dict) else [val]
        if not any(isinstance(t, str) and WORD.search(t.replace(':mattermost:', '')) for t in texts):
            continue
        kv = ko.get(key)
        kv = json.dumps(kv, ensure_ascii=False) if isinstance(kv, dict) else (kv or '')
        if key in exs:
            decision = 'keep'
        elif "O'talk" in kv:
            decision = 'rebrand'
        else:
            decision = 'review'
        rows.append({'surface': surface, 'key': key, 'decision': decision, 'before': val, 'ko': kv})
json.dump(rows, sys.stdout, indent=1, ensure_ascii=False)
