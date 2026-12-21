"""okrbest 036 T016: en-decisions.draft.json에 직접 판단을 더해 en-decisions.json을 만든다.

- rebrand: 한국어가 O'talk이다 -> 영문 Mattermost를 O'talk으로 바꾼다(보호 명칭 제외)
- keep: 한국어 예외 키다 -> 그대로 둔다
- manual-*: 아래 MANUAL 표대로 한다
- 보호 명칭(PROTECT)만 Mattermost로 남는 키는 manual-keep이다. 1차에서 ko가 O'talk으로
  잘못 바뀐 경우 ko_fix로 되돌린다
"""
import json
import re

DIR = 'specs/036-otalk-links-en-brand'

# Mattermost가 만든 법적 문서·서비스·다른 회사 제품의 고유 명칭. 이름을 바꾸면 다른 대상을 가리킨다.
PROTECT = {
    'Mattermost Software and Services License Agreement': 'license-agreement',
    'Mattermost Hosted Push Notification Service': 'upstream-service',
    'Mattermost Test Push Notification Service': 'upstream-service',
    'Mattermost Customer Portal': 'upstream-service',
    'Mattermost Security Bulletin': 'upstream-service',
    'GitLab Mattermost': 'upstream-service',
}

# 보호 명칭 때문에 1차에서 잘못 바뀐 ko를 되돌린다.
PROTECT_KO_FIX = {
    'admin.license.trial-request.accept-terms': ("O'talk 소프트웨어 및 서비스 라이선스 계약", 'Mattermost 소프트웨어 및 서비스 라이선스 계약'),
    'admin.email.agreeHPNS': ("O'talk Hosted Push Notification Service", 'Mattermost Hosted Push Notification Service'),
    'api.server.cws.disabled': ("O'talk 고객 포탈", 'Mattermost 고객 포탈'),
    'mattermost.bulletin.subject': ("O'talk 보안 공지", 'Mattermost 보안 공지'),
    'announcement_bar.error.site_url_gitlab.full': ("GitLab O'talk을", 'GitLab Mattermost를'),
}

AGENTS = "brand removed like ko: the plugin's product name is Agents"
MANUAL = {
    # key: (decision, reason, after or None(=기계 치환), ko_fix or None)
    'activity_log.sessionsDescription': ('manual-rebrand', 'product the user signs in to; ko omits the name', None, None),
    'add_command.doneHelp': ('manual-rebrand', "the user's own workspace", None, None),
    'add_outgoing_webhook.doneHelp': ('manual-rebrand', "the user's own workspace", None, None),
    'add_oauth_app.trusted.help': ('manual-rebrand', 'the server the admin runs', None, None),
    'admin.customProfileAttribDesc': ('manual-rebrand', 'users of this product', None, None),
    'admin.email.allowEmailSignInDescription': ('manual-rebrand', 'this product as the subject', None, None),
    'admin.email.allowSignupDescription': ('manual-rebrand', 'this product as the subject', None, None),
    'admin.ldap.enableDesc': ('manual-rebrand', 'this product as the subject', None, None),
    'admin.license.keyRemoveEntry': ('manual-rebrand', "plan name follows the O'talk plan names; ko mistranslated Mattermost as 가장 중요한",
                                     None, ('가장 중요한 항목으로', "O'talk Entry로")),
    'admin.service.listenDescription': ('manual-rebrand', 'the running server; ./bin/mattermost is the binary path and stays',
                                        None, ('를 사용하여 가 잘 알려진', "를 사용하여 O'talk이 잘 알려진")),
    'announcement_bar.cloud_preview.message': ('manual-rebrand', 'ko mistranslated Mattermost as 가장 중요한',
                                               None, ('여기가 가장 중요한 미리보기 환경입니다. 시간이 남았습니다: {timeLeft}', "O'talk 미리보기 환경입니다. 남은 시간: {timeLeft}")),
    'app.agents.bridge.not_available.plugin_not_active': ('manual-rebrand', AGENTS, 'Agents plugin is not active.', None),
    'app.agents.bridge.not_available.plugin_not_registered': ('manual-rebrand', AGENTS, 'Agents plugin is not registered.', None),
    'app.agents.bridge.not_available.plugin_version_too_old': ('manual-rebrand', AGENTS, 'Agents plugin version is too old. Please update to the latest version.', None),
    'app.agents.bridge.unavailable_reason': ('manual-rebrand', AGENTS, 'Agents plugin is unavailable.', None),
    'licensingPage.infoBanner.startTrialTitle': ('manual-keep', 'license-product', None, None),
    'api.templates.license_need_help.info': ('manual-keep', 'license-vendor', None, None),
    'app.export.generate_presigned_url.direct_download.app_error': ('manual-keep', 'upstream-service', None, None),
    'health.reason.rule_panicked': ('manual-rebrand', 'bug reports go to our support', "The check failed unexpectedly and couldn't finish. This is a bug: report it to O'talk support with the server logs from that time.", None),
    'health.rule.cluster_lru_cache.message': ('manual-rebrand', 'product recommendation', None, None),
    'health.rule.cluster_not_licensed.remediation': ('manual-rebrand', 'the running server', None, None),
    'health.rule.es_cjk_plugins_missing.remediation': ('manual-rebrand', 'the running server', None, None),
    'health.rule.log_file_off.message': ('manual-rebrand', 'support for this product is ours', None, None),
    'health.rule.metrics_off.message': ('manual-rebrand', 'support for this product is ours', None, None),
    # 1차 예외였으나 About 링크가 okr.best로 바뀌어 문장이 어긋난다(US1)
    'about.enterpriseEditionLearn': ('manual-rebrand', 'the link after this sentence now opens okr.best',
                                     None, ('Mattermost {planName}', "O'talk {planName}")),
}


URL = re.compile(r"""https?://[A-Za-z0-9.-]*(?:mattermost\.com|okr\.best|okrbest\.com)[^\s'"`)<>\]\\]*""")
LINKS = {e['from']: e['to'] for e in json.load(open(f'{DIR}/link-map.json', encoding='utf-8'))
         if e['to'] and e['to'] != e['from']}


def relink(text):
    """link-map.json대로 문구 안의 링크를 바꾼다(코드와 같은 규칙)."""
    return URL.sub(lambda m: LINKS.get(m.group(0), m.group(0)), text)


def rebrand(text):
    keep = {}
    for i, p in enumerate(PROTECT):
        if p in text:
            tok = f'\x00{i}\x00'
            keep[tok] = p
            text = text.replace(p, tok)
    text = re.sub(r'\ba Mattermost\b', "an O'talk", text)
    text = re.sub(r'\bA Mattermost\b', "An O'talk", text)
    text = text.replace('Mattermost Support', "O'talk support")
    text = re.sub(r'\bMattermost\b', "O'talk", text)
    for tok, p in keep.items():
        text = text.replace(tok, p)
    return text


def main():
    draft = json.load(open(f'{DIR}/en-decisions.draft.json', encoding='utf-8'))
    out = []
    for d in draft:
        key, before = d['key'], d['before']
        e = {'surface': d['surface'], 'key': key, 'before': before}
        before = relink(before)
        if key in MANUAL:
            dec, reason, after, ko_fix = MANUAL[key]
            if after is None:
                after = before if dec == 'manual-keep' else rebrand(before)
            e.update(decision=dec, after=after, reason=reason)
            if ko_fix:
                e['ko_fix'] = list(ko_fix)
        elif d['decision'] == 'keep':
            e.update(decision='keep', after=before)
        elif d['decision'] == 'rebrand':
            after = rebrand(before)
            if 'Mattermost' in after and re.sub('|'.join(map(re.escape, PROTECT)), '', after).find('Mattermost') < 0:
                reasons = sorted({r for p, r in PROTECT.items() if p in after})
                e.update(decision='manual-keep' if after == before else 'manual-rebrand', after=after,
                         reason='names ' + ', '.join(p for p in PROTECT if p in after) + ' (' + '/'.join(reasons) + ')')
                if key in PROTECT_KO_FIX:
                    e['ko_fix'] = list(PROTECT_KO_FIX[key])
            else:
                e.update(decision='rebrand', after=after)
        else:
            raise SystemExit(f'undecided: {key}')
        out.append(e)
    json.dump(out, open(f'{DIR}/en-decisions.json', 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
    open(f'{DIR}/en-decisions.json', 'a').write('\n')
    import collections
    print(collections.Counter((e['surface'], e['decision']) for e in out))
    left = [e['key'] for e in out if e['decision'] in ('rebrand', 'manual-rebrand') and
            re.sub('|'.join(map(re.escape, PROTECT)), '', e['after']).count('Mattermost')]
    print('rebrand keys still naming Mattermost:', left)


if __name__ == '__main__':
    main()
