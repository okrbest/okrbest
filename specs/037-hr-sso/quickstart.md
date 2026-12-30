# 검증 가이드: 메신저 → 인사 자동 로그인 (okrbest 쪽)

**기능**: [spec.md](spec.md) · **계약**: [contracts/hr-api.md](contracts/hr-api.md)

각 시험은 구현 전에 한 번(실패), 구현 뒤에 한 번(통과) 돌리고 출력을 `evidence/` 에 남긴다.

## 선행 조건

- 작업 브랜치 `feature/hr-sso`
- 서버 시험용 DB: 기존 개발 환경(`make start-docker` 의 PostgreSQL)

## Q1. 서버 시험 (6절 okrbest 시험)

```bash
cd server
go test ./public/model/ -run 'HRIntegration|TestHRSharedSecret|TestHRLink' -count=1
go test ./channels/store/sqlstore/ -run 'TestHRLinkStore|TestMigration000250' -count=1
go test ./config/ -run 'TestGetClientConfigHRIntegration' -count=1
go test ./channels/api4/ -run 'TestHR' -count=1
go test ./channels/app/ -run 'TestHR|TestSaveHRLinkKey|TestPermanentDelete(User|Bot)' -count=1
```

기대: 모두 `ok`. 6절 항목과 시험 이름의 대응은 tasks.md 의 「6절 대응표」에 있다.

## Q2. 웹앱 시험

```bash
cd webapp/channels
npx jest src/actions/hr_integration.test.ts src/components/team_sidebar src/components/mobile_sidebar_right src/components/admin_console/admin_definition
cd ../platform/client && npx jest src/client4.test.ts -t 'HR integration'
```

## Q3. 게이트

```bash
(cd server && make check-style)
(cd webapp && npm run check && npm run check-types)
```

기준선 대비 새 실패가 없어야 한다(`evidence/baseline-*.txt`).

## Q4. 개발 서버 (「함께 확인」용)

실제로 띄워 돌린 결과는 `evidence/t030-quickstart.txt` 에 있다. 개발 서버와 가짜 인사(계획 2절 ①~④ 의 모양만
흉내)로 **API 만** 돌렸다 — 4단계(브라우저에서 메뉴가 보이고 새 탭이 인사로 들어간다)는 「함께 확인」에서 본다.

명령은 모두 저장소 뿌리에서 친다.

1. 빌드하고 웹앱 링크를 만든다. `server/client` 는 저장소에 없다(gitignore) — 없으면 서버는 뜨지만 화면이 나오지 않는다.

   ```bash
   (cd server && go build -o <작업폴더>/mattermost ./cmd/mattermost)
   (cd webapp && npm run build --workspace=channels)
   make -C server client        # server/client → ../webapp/channels/dist
   ```

2. 환경값을 정하고 `server/` 에서 띄운다. 포트는 `:8065` 다.

   | 환경값 | 값 |
   |---|---|
   | `OKRBEST_HR_SHARED_SECRET` | 인사 서버와 같은 비밀. 비어 있으면 연동이 꺼진 것으로 본다 |
   | `MM_SQLSETTINGS_DRIVERNAME` · `MM_SQLSETTINGS_DATASOURCE` | 개발 DB(`make start-docker` 의 PostgreSQL). 다른 작업과 섞이지 않게 전용 DB 를 쓴다 |
   | `MM_SERVICESETTINGS_SITEURL` | `http://localhost:8065` |
   | `MM_EXPERIMENTALAUDITSETTINGS_FILEENABLED` · `MM_EXPERIMENTALAUDITSETTINGS_FILENAME` | 감사 기록(`openHR` · `linkHR`)을 파일로 볼 때 `true` · 경로 |

   ```bash
   (cd server && <작업폴더>/mattermost server --config <작업폴더>/config.json)
   ```

3. 인사 연동을 켠다. 시스템 관리자로 **System Console > 통합(Integrations) > 인사 연동(HR Integration)** 에서
   「사용」을 켜고 인사 주소를 넣는다. 운영 주소는 `https://` 만 받는다(로컬 `http://localhost` · `127.0.0.1` 은 받는다).
   API 로는 `PUT /api/v4/config/patch` 몸 `{"HRIntegrationSettings":{"Enable":true,"SiteURL":"<인사 주소>"}}`.
   환경값(`MM_HRINTEGRATIONSETTINGS_ENABLE` · `MM_HRINTEGRATIONSETTINGS_SITEURL`)으로 정하면 관리 화면에서 바꿀 수 없다.

4. 일반 사용자로 로그인하면 팀 사이드바 레일(좁은 화면은 오른쪽 메뉴)에 「인사」가 보인다. 누르면 새 탭에서
   처음에는 인사 로그인으로, 연결 뒤에는 바로 인사로 들어간다.

주의: SQL 추적(`SqlSettings.Trace`)을 켜면 state · 연결 열쇠가 다른 인증 토큰과 같이 로그에 남는다. 기본값은 꺼짐이다.

## Q5. 처음 판에서 올릴 때 (개발 서버만)

처음 판은 열쇠를 `Systems` 표에 두었다. 새 판은 그 행을 읽지 않으므로 배포한 뒤 지우고, 연결했던 사용자는 다시 연결한다.
옛 서버가 모두 멈춘 뒤에 지운다. 지운 뒤 `count(*)` 이 0 인지 확인한다.

병합 전 판의 `000250` 을 이미 적용한 DB 에는 외래 키가 없고 다시 생기지도 않는다. `mattermost db downgrade 250` 뒤 다시 올린다.

```sql
SELECT count(*) FROM systems WHERE name LIKE 'HRLink\_%';
DELETE FROM systems WHERE name LIKE 'HRLink\_%';
```
