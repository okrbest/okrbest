"""036 링크 대응표 완성 — resolve_links.py가 못 푼 링크를 research R3 규칙으로 채운다(T004).

사용법(저장소 루트):
  python3 specs/036-otalk-links-en-brand/tools/complete_map.py \
      specs/036-otalk-links-en-brand/link-map.draft.json specs/036-otalk-links-en-brand/link-map.json
"""
import json, re, subprocess, sys
from urllib.parse import urlparse

draft, out_path = sys.argv[1], sys.argv[2]
DOCS = 'https://docs.okrbest.com/'
HOME = 'https://okr.best/'

# 확정 표(spec "링크 대상", 2026-12-22 사용자 결정)
DECIDED = {
    'https://mattermost.com/pl/terms-of-use/': 'https://okr.best/terms-of-service',
    'https://mattermost.com/pl/privacy-policy/': 'https://okr.best/privacy-policy',
    'https://mattermost.com/pl/about-mattermost': HOME,
    'https://mattermost.com/pl/help/': 'https://docs.okrbest.com',
    'https://mattermost.com/pl/report-a-bug': 'https://okr.best/contact',
    'https://mattermost.com/pl/download-apps': HOME,
    'https://mattermost.com/pl/android-app/': HOME,
    'https://mattermost.com/pl/ios-app/': HOME,
    'https://okr.best/pl/terms-of-use/': 'https://okr.best/terms-of-service',
    'https://okr.best/pl/privacy-policy/': 'https://okr.best/privacy-policy',
    'https://okr.best/community/': 'https://okr.best/faq',
    'https://okr.best/pl/default-ask-mattermost-community/': 'https://okr.best/faq',
    'https://okr.best/pl/report_a_problem_unlicensed': 'https://okr.best/contact',
    'https://okr.best/contact-sales/': 'https://okr.best/contact',
    'https://mattermost.com/support/': 'https://okr.best/contact',
    'https://mattermost.com/': HOME,
    # 미지원 브라우저 화면의 데스크톱 설치 안내: 같은 이름 페이지(about/desktop)는 개요라 설치 페이지로 보낸다
    'https://docs.mattermost.com/install/desktop.html#mac-os-x-10-9': 'https://docs.okrbest.com/collaborate/install-desktop-app.html',
    'https://docs.mattermost.com/install/desktop.html#windows-10-windows-8-1-windows-7': 'https://docs.okrbest.com/collaborate/install-desktop-app.html',
    'https://mattermost.com/download#desktop': HOME,
    'https://okr.best/download': HOME,
    'https://okr.best/deploy/': HOME,
    'https://mattermost.com/pricing': 'https://okr.best/pricing',
    'https://okr.best/pl/pricing/': 'https://okr.best/pricing',
    'https://okr.best/pl/pricing/#self-hosted': 'https://okr.best/pricing',
    'https://mattermost.com/trial/': 'https://okr.best/pricing',
    'https://okr.best/trial': 'https://okr.best/pricing',
    'https://okr.best/sign-up/': 'https://okr.best/auth/sign-up',
    'https://academy.okr.best/': DOCS + 'guides/use-mattermost.html',
    'https://www.mattermost.com/default-openid-docs': DOCS + 'onboard/sso-openidconnect.html',
    'https://www.mattermost.com/docs-adldap/?utm_medium=product&utm_source=product-feature-discovery&utm_content=adldap': DOCS + 'onboard/ad-ldap.html',
    'https://www.mattermost.com/docs-saml/?utm_medium=product&utm_source=product-feature-discovery&utm_content=saml': DOCS + 'onboard/sso-saml.html',
    'https://mattermost.com/pl/mattermost-academy-search-training': DOCS + 'guides/use-mattermost.html',
    'https://mattermost.com/pl/mattermost-academy-team-training': DOCS + 'guides/use-mattermost.html',
}

# 예전 포크가 도메인만 바꿨던 Mattermost 라이선스·서비스 주소 → 원래 주소(revert-upstream)
REVERT = {
    'https://okr.best/enterprise-edition-terms/': ('https://mattermost.com/enterprise-edition-terms/', 'license-agreement'),
    'https://okr.best/pl/software-and-services-license-agreement': ('https://mattermost.com/pl/software-and-services-license-agreement', 'license-agreement'),
    'https://okr.best/security-updates/': ('https://mattermost.com/security-updates/', 'upstream-service'),
    'https://customers.okr.best/signup': ('https://customers.mattermost.com/signup', 'upstream-service'),
    'https://forms.okr.best/UnsubscribePage.html': ('https://forms.mattermost.com/UnsubscribePage.html', 'upstream-service'),
    'https://push-test.okrbest.com': ('https://push-test.mattermost.com', 'functional'),
    'https://docs.okrbest.com/pl/cloud-billing': (DOCS + 'about/cloud-subscriptions.html', None),
    'https://docs.okrbest.com/pl/setup-saml': (DOCS + 'onboard/sso-saml.html', None),
}

# 문서 경로(리다이렉트 결과, .html 없이) → 배포 사이트 실제 페이지
DOC_MAP = {
    'help/settings/theme-colors': 'preferences/customize-your-theme.html',
    'administration-guide/manage/admin/attribute-based-access-control': 'guides/administration-guide.html',
    'administration-guide/manage/admin/autotranslation': 'guides/administration-guide.html',
    'administration/announcement-banner': 'configure/site-configuration-settings.html',
    'administration/config-settings': 'configure/configuration-settings.html',
    'administration/data-retention': 'comply/data-retention-policy.html',
    'cloud/cloud-administration/sso-openid-connect': 'onboard/sso-openidconnect.html',
    'deployment/admin-roles': 'collaborate/learn-about-roles.html',
    'deployment/ldap-group-sync': 'onboard/ad-ldap-groups-synchronization.html',
    'deployment/sso-office': 'onboard/sso-entraid.html',
    'guides/administration': 'guides/administration-guide.html',
    'help/getting-started/creating-teams': 'collaborate/organize-using-teams.html',
    'manage/admin/user-attributes': 'guides/administration-guide.html',
    'messaging/managing-channels': 'collaborate/rename-channels.html',
    'welcome/about-user-roles': 'collaborate/learn-about-roles.html',
    'welcome/manage-custom-groups': 'collaborate/organize-using-custom-user-groups.html',
    'comply/audit-log': 'comply/embedded-json-audit-log-schema.html',
    'administration/compliance': 'comply/compliance-monitoring.html',
    'deployment/sso-ldap': 'onboard/ad-ldap.html',
    'install/desktop-managed-resources': 'deploy/desktop/desktop-app-managed-resources.html',
    'messaging/formatting-text': 'collaborate/format-messages.html',
    'scale/high-availability-cluster': 'scale/high-availability-cluster-based-deployment.html',
    'deployment/auth': 'onboard/multi-factor-authentication.html',
    'deployment/metrics': 'scale/performance-monitoring-metrics.html',
    'deploy/mobile-hpns': 'deploy/mobile/host-your-own-push-proxy-service.html',
    'messaging/sharing-messages': 'collaborate/send-messages.html',
    'install/requirements': 'deploy/software-hardware-requirements.html',
    'install/troubleshooting': 'deploy/server/troubleshooting.html',
    'welcome/about-teams': 'collaborate/organize-using-teams.html',
    'deployment-guide/mobile/configure-microsoft-intune-mam': '',
    'deployment-guide/server/containers/fips-stig': '',
    '': '',
}

# 바꾸지 않는 Mattermost 서비스·기능 주소(정규식, 이유)
KEPT = [
    (r'^https?://([a-z0-9-]+\.)?push(-test)?\.mattermost\.com', 'functional'),
    (r'^https://hpns-de\.mattermost\.com', 'functional'),
    (r'^http://mattermost\.com$', 'functional'),
    (r'^https://(api\.integrations|marketplace\.integrations|integrations|notices|customers|api\.internal\.test\.cloud|portal\.internal\.prod\.cloud|portal\.test\.cloud)\.mattermost\.com', 'upstream-service'),
    (r'^https://customers\.mattermost\.com/', 'upstream-service'),
    (r'^https://(forum|community-daily|support)\.mattermost\.com/', 'upstream-service'),
    (r'^https://api\.mattermost\.com/', 'upstream-service'),
    (r'^https://mattermost\.com/marketplace', 'upstream-service'),
    (r'^https://mattermost\.com/(enterprise-edition-terms|software-evaluation-agreement|data-processing-addendum|hpns-terms)/', 'license-agreement'),
    (r'^https://mattermost\.com/(contact-sales|contact-us|renew)/', 'license-vendor'),
]


def sh(*a):
    return subprocess.run(a, capture_output=True, text=True).stdout


def status(url):
    if url is None:
        return None
    code = sh('curl', '-s', '-o', '/dev/null', '-L', '--max-time', '15', '-w', '%{http_code}', url.split('#')[0]).strip()
    if code == '200' and 'docs.okrbest.com' in url and '<title>Redirect</title>' in sh('curl', '-s', '-L', '--max-time', '15', url.split('#')[0]):
        return 'stub'
    return int(code) if code.isdigit() else code


def doc_path(final):
    m = re.match(r'https?://(www\.)?docs\.(mattermost|okrbest)\.com/?(.*)', final or '')
    if not m:
        return None
    return m.group(3).split('#')[0].replace('.html', '').rstrip('/')


out = []
for e in json.load(open(draft)):
    url, final = e['from'], e['final']
    if e['status'] == 200 and e['rule'] != 'already-ok' and url not in DECIDED:
        out.append(e)
        continue
    if e['rule'] == 'already-ok':
        out.append(e)
        continue
    to, rule, reason = None, None, None
    if url in DECIDED:
        to, rule = DECIDED[url], 'decided'
    elif url in REVERT:
        to, reason = REVERT[url]
        rule = 'revert-upstream' if reason else 'same-basename'
    else:
        for pat, why in KEPT:
            if re.match(pat, url):
                to, rule, reason = url, 'kept', why
                break
    if to is None:
        p = doc_path(final) if final else None
        if p is None:
            p = doc_path(url)
        if p is not None and ('developer' in p):
            # 우리 문서 사이트에 없는 Mattermost 개발자 문서: 원래 Mattermost 주소로
            orig = url if 'mattermost.com' in url else 'https://mattermost.com/pl/' + url.split('/pl/', 1)[1]
            to, rule, reason = orig, ('kept' if orig == url else 'revert-upstream'), 'upstream-service'
        elif p is not None and p in DOC_MAP:
            page = DOC_MAP[p]
            to = DOCS + page if page else 'https://docs.okrbest.com/'
            rule = 'section-index' if page in ('guides/administration-guide.html',) else ('docs-root' if not page else 'same-topic')
    e.update(to=to, rule=rule)
    if reason:
        e['reason'] = reason
    e['status'] = status(to) if rule != 'kept' and not (rule == 'revert-upstream' and 'mattermost.com' in (to or '')) else None
    if rule in ('kept',) or (rule == 'revert-upstream' and 'mattermost.com' in (to or '')):
        e['class'] = 'kept'
    out.append(e)

# push_settings는 Mattermost 공식 앱(호스팅 푸시는 공식 앱에서만 동작)을 가리켜야 한다
for e in out:
    if e['from'] in ('https://mattermost.com/pl/ios-app/', 'https://mattermost.com/pl/android-app/'):
        e['keep_in'] = ['webapp/channels/src/components/admin_console/push_settings.tsx']
json.dump(out, open(out_path, 'w'), indent=1, ensure_ascii=False)
bad = [e for e in out if e['class'] != 'kept' and e['status'] != 200]
print(f'links {len(out)}, kept {sum(e["class"] == "kept" for e in out)}, changed-ok {sum(e["class"] != "kept" and e["status"] == 200 for e in out)}, problems {len(bad)}')
for e in bad:
    print('  PROBLEM', e['status'], e['from'], '->', e['to'])
