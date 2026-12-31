# adapt로 벌어진 upstream 대비 차이

`/speckit-sync`가 **adapt**로 반영한 커밋 중, 우리 코드가 upstream과 **의도적으로 달라진 채
남는** 지점을 기록한다. 나중에 그 차이를 없앨 조건(선행 커밋 도입, 계보 복원)까지 함께 적는다.

세 문서의 역할이 다르다.

| 문서 | 담는 것 | 갱신 주체 |
|---|---|---|
| `spec-docs/upstream/upstream-master-unmerged-commits.md` | 미반영 커밋 목록 + 제외·spec 전환·비공개 모듈 부록 | `upstream-sync.sh update`가 재생성 (부록 3종만 보존) |
| `spec-docs/upstream/upstream-inert-features.md` | 코드는 들어왔으나 **발동하지 않는** 기능 | 사람이 작성 |
| **이 문서** | 코드가 **동작하지만 upstream과 형태가 다른** 지점 | 사람이 작성 |

**수록 기준.** adapt 커밋 전부를 적지 않는다 (2026-09-03 기준 166건). 우리에게 없는 파일의
훅을 버리는 식의 기계적 처리는 커밋 본문으로 충분하다. 여기에는 **후속 sync에서 충돌·오해를
부를 수 있는 차이**만 적는다 — 함수 구조가 달라졌거나, 제외한 계보에서 일부만 이식했거나,
설정·필드 이름이 upstream과 어긋난 경우.

**시점.** 2026-09-03부터 기록한다. 그 이전 adapt의 사유는 각 커밋 본문
(`git log --grep="adapted for okrbest"`)에 있다.

| 우리 커밋 | upstream | 차이 요약 |
|---|---|---|
| `9551f53f` [MM-69115] 채널이 두 카테고리에 남는 버그 | [3fc5b942](https://github.com/mattermost/mattermost/commit/3fc5b942927dede596ead4ebfec4f40085365f4b) (#36875) | 제외한 계보에서 함수 블록만 부분 이식 — 아래 참조 |
| `da70dcce` Mattermost Blocks | [1c801690](https://github.com/mattermost/mattermost/commit/1c801690a06a39ad5ad467a621196c19229295bb) (#36338) | 제외한 property v2·분류 표시 계보의 문맥을 걷어내고 수용, 선택자·헬퍼 이름은 우리 것 유지 — 아래 참조 |
| `b5236f98` Playwright 1.61 업그레이드 | [d85da5ce](https://github.com/mattermost/mattermost/commit/d85da5ce2c7bf9a8718b2bba620ba0992043ef3d) (#37277) | e2e 기본 설정·워크플로·ABAC 스펙이 우리 쪽에서 갈라져 upstream 훅 넷을 버렸다 — 아래 참조 |
| `020de7a6` ABAC 플래그 기본 활성 | [939afca4](https://github.com/mattermost/mattermost/commit/939afca46faeec7b65bbd02de8b11911935c515e) (#37265) | 플래그 다섯 중 넷만 뒤집었다 — PropertyFieldRank는 우리에게 필드가 없다 — 아래 참조 |
| `41cec566` 공유 채널 플래그 제거 | [9e3d8efc](https://github.com/mattermost/mattermost/commit/9e3d8efc1a62b53e883a5a08ce3552c7c9fc896d) (#37154) | 충돌 넷이 전부 우리 Lexical 개명·자체 프로퍼티에서 왔다 — 아래 참조 |
| `469e1e26` 권한 정책 편집기 Simple 모드 | [be8f7fe0](https://github.com/mattermost/mattermost/commit/be8f7fe02f65a506b1734e13eb68e44902d8bd80) (#37267) | 랭크 연산자 테스트 넷을 버렸다 — 우리 shared.tsx에 랭크 계보가 없다 — 아래 참조 |
| `2bfb351e` 플러그인이 코어 모달을 id로 연다 | [379959ba](https://github.com/mattermost/mattermost/commit/379959ba32abf832be77195e4a72789a923f1f99) (#37339) | squash에 섞인 에디터 공개(#37514)를 뺐다 — Tiptap 에디터가 우리에게 없다 — 아래 참조 |
| `18220d7c` ABAC 렌더 시점 파일 권한 판정 | [c8b1cc00](https://github.com/mattermost/mattermost/commit/c8b1cc0046c9ab53de4cb33804a7b4bc5cd03a83) (#36820) | 제외한 property v2 훅·캐시를 버리고 epoch 무효화를 CPA 경로에 다시 걸었다 — 아래 참조 |
| `666f5d95` 채널 접근 표시 끄기 설정 | [8d10e91d](https://github.com/mattermost/mattermost/commit/8d10e91d3899f35ed8272f1c0d4a88f352ad8be6) (#37519) | `AccessControlSettings`의 세션 속성 필드 둘이 없어 충돌 7파일 — 복원 체크리스트 포함 — 아래 참조 |
| `7f77ce32` 이메일 사용자 프로필 잠금·초대 이름 지정 | [2851af05](https://github.com/mattermost/mattermost/commit/2851af059d62cb3eebe73debdaa812d5fa440a94) (#37458) | 직위는 우리 조직 역할 읽기 전용 유지, 가입 화면의 우리 이름·성 입력칸을 미리 채우고 잠갔다 — 아래 참조 |
| `8b87a1b0` 팀 ABAC 멤버십 동기화·사용자 화면 | [3a820143](https://github.com/mattermost/mattermost/commit/3a820143a1a5384172386a6c728e65825696a1e0) (#37054) | 120파일을 받으며 제외 계보에 걸린 7곳을 우리 트리에 맞췄다. 잡 policy_id 필터 2줄은 버렸다 — 복원 체크리스트 포함 — 아래 참조 |
| `097a9330` Playwright T1434·T4023·T1987 이관 | [f110574b](https://github.com/mattermost/mattermost/commit/f110574b559df9bc121b4239d03f524a9bdb8cd2) (#37533) | 새 스펙이 우리 포크에서 돌지 않는다. 분석 중 db55f9fa43 문구 누락 2건을 찾아 `ad603577`로 복원 — 아래 참조 |
| `a67e917f` ABAC 에디터 플러그인 공개 | [7bc3bbfd](https://github.com/mattermost/mattermost/commit/7bc3bbfd0c94b2a9577f40815d4fb25955c8ea38) (#37510) | 노출·주입 훅은 받고 Session Attributes·native 필드에 묶인 셋을 버렸다. 테스트 파일 하나는 새로 작성 — 아래 참조 |
| `f7c10ac5` e2e 플레이크 안정화 | [10b780cb](https://github.com/mattermost/mattermost/commit/10b780cb097b2ec94ab0f9df7ebcbd5b7850f13f) (#37614) | Cypress 수정과 AI bridge 락 fixture는 받고, 보류 제외한 Scheduled Recaps 스펙 하나를 버렸다 — 아래 참조 |
| `8dab2f66` 포스트 편집이 초안을 만드는 버그 | [0fed2262](https://github.com/mattermost/mattermost/commit/0fed2262813c57bec6f47088efcbfe9e4335b5c4) (#37658) | 수정은 그대로, 신규 테스트의 요소 조회를 Lexical에 맞췄다. 파일 전체 실행에선 여전히 타임아웃 — 아래 참조 |
| `1f79143b` discoverable 비공개 채널 가입 요청 UX (4커밋) | [99bc7bd8](https://github.com/mattermost/mattermost/commit/99bc7bd886c97d33149a839b29a59b8301242d7e) (#37078) | 59파일 +3957을 네 단계로 나눠 받았다. 충돌 9파일에서 제외 계보(MBE 8a/8b/8c·Managed Categories·classification) 부분을 버렸다 — 아래 참조 |
| 팀 ABAC 플래그 기본 활성 | [7130ae59](https://github.com/mattermost/mattermost/commit/7130ae598f8291bd5d5e39473bd2df370b69c3d8) (#37781) | 서버 기본값은 받고 PropertyFieldRank 테스트와 e2e 플래그 한 줄을 버렸다. 비활성 근거에서 플래그가 빠졌다 — 아래 참조 |
| 플러그인 ABAC API | [c7eff700](https://github.com/mattermost/mattermost/commit/c7eff70026ee233a5163fde42f5082134e66b795) (#37509) | API 표면 8개는 받고 네이티브 속성·PSAv2 계보에 걸린 셋을 걷어냈다. 정책 엔진이 없어 비활성 — 아래 참조 |
| UserStore.Get을 request context로 | [9f0ae6a2](https://github.com/mattermost/mattermost/commit/9f0ae6a220f5da8f4303ee80f2237f395ff9bed4) (#37646) | 56파일 중 제외한 Integrated Boards의 `app/board.go` 1줄만 못 받았다. 단독으로는 빌드되지 않아 `523292f0`과 짝으로 받았다 — 아래 참조 |
| 내장 Slack 가져오기 API·CLI 제거 | [f112b9a7](https://github.com/mattermost/mattermost/commit/f112b9a7159b25c630a52b05dc27dfc2f9b5d694) (#37999) | 코드 제거는 전부 받았다. docs mdx 3개는 우리가 지운 파일이라 버렸고(→ 2026-11-11 복원), Cypress 권한 스냅샷은 우리 줄에서 `import_team`만 뺐다. server ko 27키가 orphaned로 남는다 — 아래 참조 |
| atmos/camo 이미지 프록시 제거 | [eb3966e3](https://github.com/mattermost/mattermost/commit/eb3966e30bf4e13a0fdef43bb87429c54a6b7e25) (#37284) | 코드는 그대로 받고 webapp ko 5키를 함께 지웠다. server ko 3키 orphaned·1키 문구 변경이 남는다. 운영 설정이 `atmos/camo`면 기동이 막히던 위험은 `6d0f48dd`로 해소(local로 자동 이전) — 아래 참조 |
| Manage Attributes 삭제 액션 | [5bd5b3b8](https://github.com/mattermost/mattermost/commit/5bd5b3b899f7ce2eb5d981015db2a37077746a8c) (#37875) | 본체(Global Attributes 삭제 모달·표)는 제외 계보라 버리고, 섞인 공용 수정 둘(`getPluginDisplayName`, 고아 필드 훅 이전)만 받았다 — 아래 참조 |
| 다이얼로그 deprecated date/datetime 필드 제거 | [78d12039](https://github.com/mattermost/mattermost/commit/78d120399f1b5e9474e9b453fdc909fabf65801a) (#37759) | 코드는 그대로 받고 우리가 지운 docs 2개의 갱신(업그레이드 노트 포함)을 버렸다(→ 2026-11-11 복원) — 아래 참조 |
| 사용자 입력 표시 설정을 Posts로 승격 | [0bff02c8](https://github.com/mattermost/mattermost/commit/0bff02c8148abbea87f260c28839ae2ab4da3aee) (#38023) | 코드는 그대로, docs 2개는 버렸다(→ 2026-11-11 복원). en id 이동을 따라 ko 5키를 새 id로 옮기고 나뉜 예시 키 1개를 채웠다 — 아래 참조 |
| Channel Viewed 웹소켓 설정을 Web Server로 승격 | [4c6c5a06](https://github.com/mattermost/mattermost/commit/4c6c5a063fefa1ec4484f62e1a209ec79711da13) (#38026) | 코드는 그대로, docs 2개는 버렸고(→ 2026-11-11 복원) ko 2키를 새 id로 옮겼다 — `0bff02c8` 항목과 같은 처리 |
| 계정 비활성화·자리 비움 시간초과를 Users and Teams로 승격 | [82d81775](https://github.com/mattermost/mattermost/commit/82d8177517a5648119ad38e072200a247e3d7dba) (#38025) | docs 3개는 버렸고(→ 2026-11-11 복원) 리브랜드 충돌은 upstream 삭제를 따랐다. ko 5키를 새 id로 옮겼다 — `0bff02c8` 항목과 같은 처리 |
| Hardened Mode를 Web Server로 승격 | [245e311a](https://github.com/mattermost/mattermost/commit/245e311a41a789a282cf13b4685084fe07c89947) (#38022) | 설정 키가 `EnableHardenedMode`로 바뀐다(마이그레이션 포함). 새 en 문구의 "Mattermost"를 OKR.BEST로 바꿨고 ko 2키를 옮겼다 — `0bff02c8` 항목 아래 참조 |
| Email 로그인 버튼 색상 설정 제거 | [925a09a5](https://github.com/mattermost/mattermost/commit/925a09a5f22180b3250c2bd0c2a006cfea65aee5) (#38021) | 코드는 그대로, docs 1개는 버렸고(→ 2026-11-11 복원) webapp ko 6키를 지웠다 — 아래 참조 |
| 신고 메시지 노출 범위 보고서 | [fb87397d](https://github.com/mattermost/mattermost/commit/fb87397dbaeacf2578ab5f9ab69a0ee3860f9e80) (#37809) | 34파일을 받으며 제외한 개명 계보(`f1b9aa05`)에 걸린 id 1개·문구 2줄·테스트 3줄을 우리 용어로 바꾸고, en은 신규 키만 골라 받았다 — 아래 참조 |
| store 메서드에 요청 로거 | [a7c68624](https://github.com/mattermost/mattermost/commit/a7c686249728bf75e6b3da69b2227fd68065181b) (#37648) | `post_store.go` 충돌에서 제외한 CJK 검색 함수 둘을 버리고 `search()` 시그니처에 `logger`만 더했다 — 아래 참조 |
| React Bootstrap·react-overlays 업데이트 | [9127a7d9](https://github.com/mattermost/mattermost/commit/9127a7d9b9c5529d9cc8da1fa5a3f210804400e8) (#37758) | 스냅숏 5개를 포크 렌더링으로 다시 생성했고 lock은 우리 것을 기준으로 `npm install`해 peer churn 3줄을 되돌렸다 — 아래 참조 |
| mlog 필드 키 snake_case 강제 | [ede2edab](https://github.com/mattermost/mattermost/commit/ede2edab4dabc7d5777f02ec3135197a659615ca) (#37998) | 전부 받고, 제외 계보 탓에 남은 옛 CPA 코드 1줄(`"fieldID"`)을 직접 고쳤다 — 아래 참조 |
| ABAC 편집기 아포스트로피 값 Simple 모드 복귀 | [7a06c7ae](https://github.com/mattermost/mattermost/commit/7a06c7ae5263a37e4916149b029619f1d7fd4b67) (#37819) | 판정 정규식을 우리 패턴 7개에만 적용했다. session·rank·네이티브 패턴과 테스트 셋을 버렸다 — 아래 참조 |
| 테마·온보딩 설정을 Customization으로 승격 | [95cabdfb](https://github.com/mattermost/mattermost/commit/95cabdfb3b1380b44ca18e7878244f99fb19d2e5) (#38027) | 옮긴 블록에 포크의 `slate` 옵션·`OKR.BEST` 문구를 되살리고 AllowedThemes 유효 이름에 `slate`를 더했다. ko 16키를 새 id로 옮겼다 — 아래 참조 |
| 플러그인 업로드 드롭존 UX | [7099dac6](https://github.com/mattermost/mattermost/commit/7099dac602f41688b1ffbd60a73a4ad54bbf6970) (#37569) | 코드·스냅숏은 그대로, en에서 지워진 `admin.plugin.choose`·`admin.plugin.upload`를 ko에서도 지웠다(orphaned 방지). 신규 13키 ko는 미번역 |
| UserSettingsModal findDOMNode 제거 | [6707ec44](https://github.com/mattermost/mattermost/commit/6707ec446dcc63d4207353b833bb5a5132f40928) (#38008) | 테스트 파일의 mock 수정분은 제외 계보(`4255e314`)에만 있는 mock이라 버리고 새 접기 테스트만 더했다 — 아래 참조 |
| Postgres 테스트 비밀번호 mostest_password | [752e5d17](https://github.com/mattermost/mattermost/commit/752e5d1755b5f5cc13e024c87eba3ed3622998af) (#38060) | docs 7개를 버리고(→ 2026-11-11 복원) 포크 문서 `DEVELOPMENT.md`의 안내 3곳을 맞추며 기존 컨테이너 전환 명령을 더했다 — 아래 참조 |
| 서버 의존성 업데이트 (MM-70307) | [83113218](https://github.com/mattermost/mattermost/commit/83113218589ebbd3a3bbc37b56b05dc73429d328) (#38086) | `github.com/blang/semver/v4`를 우리 tidy 결정대로 계속 뺐다 — upstream 대비 go.mod 1줄·go.sum 2줄 차이 — 아래 참조 |
| 앱 마이그레이션을 master DB에 고정 | [c5835cd2](https://github.com/mattermost/mattermost/commit/c5835cd2b10e8c0ba0f7b71b9d7035721dbab36e) (#38084) | 잠금 6줄·mock 2줄·새 테스트는 받고, 충돌 문맥에 있던 제외 계보의 setup 마이그레이션 3개와 그 테스트 3개는 버렸다 — 아래 참조 |
| property field 읽기를 request context로 이관 | [a3e171f7](https://github.com/mattermost/mattermost/commit/a3e171f730781dc87e5eb0f36d556f9eb39fc22a) (#37636) | 섞인 일반 정리(deprecated `WithMaster` 헬퍼 삭제) 4파일만 받고, property 본체 27파일은 제외 계보(`3fa87760` Linked Properties)라 버렸다 — 아래 참조 |
| user_agent_platform 세션 속성에 Android 추가 | [5d5d4e27](https://github.com/mattermost/mattermost/commit/5d5d4e27523ed2d7a1fe4ea31210b173414e6d2d) (#38059) | 일반 함수 `getPlatformName`의 Android 판별만 받고, Session Attributes 스키마·SA·마이그레이션 테스트와 스키마 drift guard 테스트는 버렸다 — 아래 참조 |
| 채널 설정이 공백 섞인 저장값에 미저장 경고를 띄우는 버그 | [9b4ab46c](https://github.com/mattermost/mattermost/commit/9b4ab46cc200e8e07fbec8475d2354dce5fcff60) (#38115) | 변경 감지 통합은 받고 Managed Categories 두 줄을 뺐다. 우리 `handleSave`의 저장 후 fallback을 `''`→저장값으로 고쳤고 DM 헤더 테스트 1개는 버렸다 — 아래 참조 |
| Global Relay 사용자 지정 EML 헤더 설정 | [4608b024](https://github.com/mattermost/mattermost/commit/4608b024513c2faaaad978499c395619a9d90861) (#38010) | 설정·검증·콘솔 UI는 받았으나 헤더를 쓰는 EML 작성기가 비공개 모듈이라 비활성(private-module 등재). docs 1개를 버리고(→ 2026-11-11 복원) 새 스냅숏 1개를 포크 렌더링으로 재생성 — 아래 참조 |
| Playwright 1.62 업그레이드 | [85b0227d](https://github.com/mattermost/mattermost/commit/85b0227d1d741e436b7e179cc839820a91279921) (#38014) | docs 3개를 버렸다(→ 2026-11-11 복원). e2e FeatureFlags는 우리 서버에 있는 플래그만 받아 6개를 뺐고, lock은 우리 것을 기준으로 다시 만들었다 — 아래 참조 |
| v12 미사용 설정 필드 제거 | [87c84ef1](https://github.com/mattermost/mattermost/commit/87c84ef1772e85e45c4a338b199a4b668fffb4aa) (#37743) | 11개 모두 받았다. 충돌은 `TeamSettings` 정렬 1곳. 제외·spec 커밋 206개 중 이 필드를 기능적으로 쓰는 커밋은 없다 — 아래 참조 |
| 채널 전환 뒤 이전 채널로 전송되는 버그 | [441e45a9](https://github.com/mattermost/mattermost/commit/441e45a91441f48151337ff991acfbb3af382ec3) (#37928) | 수정은 받고 우리 `draftRef` 즉시 갱신에도 같은 가드를 걸었다(가드 테스트 신규). upstream jest 4건은 Lexical 하네스에서 입력이 안 들어가 red로 남는다 — 아래 참조 |
| App.GetUser·HasPermissionTo를 request context로 이관 | [c57bd5a8](https://github.com/mattermost/mattermost/commit/c57bd5a8466ffb943748b02e8ce27d56f40df569) (#37923) | rctx 치환은 받고, 충돌 블록 8곳과 없는 파일 4개(Scheduled Recaps 한도·property v2 계보)는 버렸다. 포크 전용 호출자 6곳에 rctx를 넘겼다 — 아래 참조 |
| 이메일 알림 설정을 Notifications로 승격 | [dd83cc14](https://github.com/mattermost/mattermost/commit/dd83cc144d2e4bda6768a0ddbbdec3d3711f5138) (#38024) | 코드는 그대로, docs 2개는 버렸고(→ 2026-11-11 복원) en 충돌은 우리 OKR.BEST 문구를 지켰다. ko 8키를 새 id로 옮겼다 — `0bff02c8` 항목과 같은 처리, 버린 docs 내용은 아래 참조 |
| 비영문 번역 파일 변경을 경고로 완화 | [7b21e93e](https://github.com/mattermost/mattermost/commit/7b21e93e0d3d3e084ca0dc203c61f6e21e518ae3) (#38218) | upstream 경고 형태를 받고 우리 ko.json 제외 2줄은 남겼다. 우리 sync 브랜치 예외 `if:`는 버렸다 — 아래 참조 |
| react-transition-group findDOMNode 제거 | [6e36dad9](https://github.com/mattermost/mattermost/commit/6e36dad9ba4210112560d64dc200c78cb7e722f0) (#38236) | 코드 16파일은 그대로, 우리가 지운 product_menu 스냅숏 1개(1290줄 갱신)를 버렸다 — 아래 참조 |
| ABAC 플러그인 정책 self-inclusion·편집기 null 안전성 | [cfab0366](https://github.com/mattermost/mattermost/commit/cfab036615ea572067701083eb64c170a77099e9) (#37926) | server는 전부 받고 gob 테스트 import 1줄을 보탰다. 편집기 null 가드는 우리 인라인 스키마에 이식했고 `buildCELSchemas` 테스트·채널 선택 단계 변경은 버렸다 — 아래 참조 |
| React 19 업그레이드 | [4322d9e9](https://github.com/mattermost/mattermost/commit/4322d9e9a2dbef25b3860ec2279afd6634ceb61f) (#38311) | 의존성·진입점·플러그인 호환·codemod는 받았다. 제외 계보 파일 5개의 변경을 버렸고, 포크 Lexical 편집기·이미지 확대·게시물 목록은 우리 코드에 React 19 ref 타입만 입혔다 — 아래 참조 |
| 콘텐츠 검토자 파일 다운로드 정책 적용 | [012e6dda](https://github.com/mattermost/mattermost/commit/012e6dda5d685760f8e91c1f9fb54b3a9a789079) (#38245) | 서버 코드는 받되 `postReviewerMessage`는 우리 rctx 없는 호출 형태를 유지했다. 세션 속성 테스트 1개를 우리 세션 속성 구조에 맞게 다시 썼고, docs 1개를 버렸다(→ 2026-11-11 복원) — 아래 참조 |
| 게시물 신원 props 기본 제거 후 검증 경로에서 재주입(v12) | [5dd13c95](https://github.com/mattermost/mattermost/commit/5dd13c953b2dcd7534154cc5c473559d5ee6d37a) (#37872) | 서버 코드·테스트 23파일은 그대로 받고, 우리 트리에 없는 문서 3개를 버렸다(→ 2026-11-11 복원) — 아래 참조 |
| 플러그인 HTTP context 전파 | [afc8def8](https://github.com/mattermost/mattermost/commit/afc8def801504c8ec5db8f60f3c42d16dfcc0493) (#38354) | 서버 코드·테스트 9파일은 그대로 받고, 우리가 지운 `docs/develop/` 문서 1개(플러그인 요청 취소 가이드)를 버렸다(→ 2026-11-11 복원) — 아래 참조 |
| 시스템 콘솔 사이드바 헤더 메뉴 잘림 | [bff707df](https://github.com/mattermost/mattermost/commit/bff707dff4e0e4e669b17246f7507784ced7d375) (#38418) | scss·새 스펙은 그대로. Playwright 헤더 POM에는 `menu`·`openMenu()`만 넣고 충돌 문맥의 About 메뉴 항목(제외 계보)은 넣지 않았다 — 아래 참조 |
| 번역 용어집 i18n/glossary | [fa302bf9](https://github.com/mattermost/mattermost/commit/fa302bf9e62335d78c9a4a6f71e8beb19b678be4) (#38410) | 21개 언어 용어집은 그대로 받고 `ko.json`의 브랜드 항목 2개만 리브랜드 기준으로 고쳤다 — 아래 참조 |
| 플러그인 파일 동작 정책 API | [db126654](https://github.com/mattermost/mattermost/commit/db12665463b46b44e161a3fdb69e52fd7dd95acd) (#38321) | 생산 코드·생성 코드는 그대로. 새 테스트의 `SessionAttribute().Refresh` 호출에서 `updatedAt` 인자를 뺐다(제외한 Session Attributes 계보 시그니처) — 아래 참조 |
| React 19 대비 독립 수정 | [786d22bc](https://github.com/mattermost/mattermost/commit/786d22bce34973ab3ea040cb996c66d27364fa26) (#38390) | Card 수정은 우리 형태(`expanded`만)로 옮겼고, 없는 테스트 1개를 버렸다. 우리 파일에서 쓰이지 않게 된 `act` import를 지웠다 — 아래 참조 |
| FileInfo·Channels (CreateAt, Id) 인덱스 | [a40861c4](https://github.com/mattermost/mattermost/commit/a40861c41413c3ce36f549741f9cb4a1a5fe166d) (#38398) | 마이그레이션 000219·000220은 그대로 받았다. `migrations.list` 충돌 문맥의 000218(보류한 전달 감사)은 넣지 않아 번호 공백이 생긴다 — 아래 참조 |
| 서버·웹앱 번역 카탈로그 검사기 | [5e6f509f](https://github.com/mattermost/mattermost/commit/5e6f509f36b6518d8df166c01fa606441629dab4) (#38231) | 검사기·CI·다른 언어 정리는 받고, 우리 ko.json 2개에 대한 upstream 정리(webapp 113키·server 51키)는 버렸다. 검사기 기준 결함은 후속 i18n 작업 — 아래 참조 |
| react-beautiful-dnd → @hello-pangea/dnd | [7eebdb8f](https://github.com/mattermost/mattermost/commit/7eebdb8f9411ae2d4bd11d5a2ae03d65d7b0552f) (#38320) | 교체는 받고, 우리에게 없는 파일 3개(rank 속성 모달·팀 버튼)와 포크가 재작성한 팀 레일 hunk를 버렸다. 포크에만 남은 `list_table.tsx`는 직접 옮겼다 — 아래 참조 |
| React 19 타입 codemod | [80fc4302](https://github.com/mattermost/mattermost/commit/80fc4302ae33a94ee0cd9664d9bb6ac1f6561201) (#38313) | diff를 받지 않고 같은 codemod 3종을 우리 트리 전체에 다시 돌렸다(포크 전용 파일 포함 380파일). 버린 것 없음 — 아래 참조 |
| FileInfo·Channels 대량 색인 쿼리 최적화 | [a66e9c03](https://github.com/mattermost/mattermost/commit/a66e9c034bb00a06984373d12ac6fd8bedd27aa3) (#38206) | 행 비교 최적화는 받고, 충돌 문맥의 보드 채널 타입 필터 1줄(제외 계보)은 넣지 않았다 — 아래 참조 |
| floating-ui·MUI(v5 내)·react-day-picker 업그레이드 | [502cf7e3](https://github.com/mattermost/mattermost/commit/502cf7e3e5379ce054bee24e279ec1779911aa38) (#38337) | 의존성·코드·lock·e2e는 그대로 받고, `sidebar_channel_menu` 스냅숏의 해시 갱신만 버렸다(우리 해시가 달라 기준선 실패 중) — 아래 참조 |
| i18n 원문 4종의 영어 문법 제거 | [43b2ae87](https://github.com/mattermost/mattermost/commit/43b2ae87e06b06abe01f9382ec26899c54c31728) (#38228) | 코드·다른 로캘은 그대로. ko.json은 우리 파일 위에 upstream ko 변경을 다시 적용했고, `admin_definition_helpers.tsx`의 eslint-disable 주석 1줄은 넣지 않았다 — 아래 참조 |
| EnableExperimentalLocales와 실험적 로캘 제거 | [e9379690](https://github.com/mattermost/mattermost/commit/e9379690d5873cbf65049fabaab22f1317696868) (#38219) | 코드·로캘 삭제는 그대로 받고 ko.json에서 지워진 2키를 우리 문구째 지웠다. docs 2개를 버렸다(→ 2026-11-11 복원) — 아래 참조 |
| 외부 링크 검사기 301 추적·GET 재시도·Zendesk 건너뛰기 | [d78e09b9](https://github.com/mattermost/mattermost/commit/d78e09b9a57ed794c32ac0c2c0067ebacc2037c3) (#38319) | 전부 받고, `shouldSkipUrlCheck`의 `FORMS_MATTERMOST_PATTERN` 검사 1줄만 뺐다(제외 계보 상수) — 아래 참조 |
| Cypress·Playwright E2E 스펙 안정화 | [01fd4cfe](https://github.com/mattermost/mattermost/commit/01fd4cfe26b5fdb11f37a6785ebe7fe8594638ba) (#38300) | 19파일은 받고, 제외·spec 계보에 걸린 Playwright 3파일의 변경을 버렸다 — 아래 참조 |
| OpenSearch 플러그인 감지(AWS) 수정 | [0760aee3](https://github.com/mattermost/mattermost/commit/0760aee32b79fe98997a76b9363648e0ea3a5dae) (#38280) | server 8파일은 그대로 받았고, 우리가 지운 `docs/main/` 문서 1개(로그 표 1줄)를 버렸다(→ 2026-11-11 복원) — 아래 참조 |
| React 경고 props·refs·keys 정리 | [f6f27191](https://github.com/mattermost/mattermost/commit/f6f2719165ffb132e351342add570f3b1b6fd07a) (#38238) | Tag forwardRef·suggestion dispatch 제거·워크스페이스 key는 받았다. 채널 헤더 메뉴 `isReadonly` 제거 2파일은 우리가 먼저 지워 버렸다 — 아래 참조 |
| 플러그인 시작 실패가 웹앱을 막지 않게 | [98371929](https://github.com/mattermost/mattermost/commit/98371929edae113a6af7a7f73b964c1a6378168b) (#38486) | 로더·레지스트리 수정은 그대로 받고, `registry.ts`의 제외 계보(MBE 8a~8h·채널 설정 탭) 메서드 충돌 3곳과 `registry.test.ts`의 해당 스위트 8개를 버렸다. 테스트 파일은 lifetime 스위트만 담아 새로 만들었다 — 아래 참조 |
| 플러그인에 호스트 JSX 런타임 노출 | [e97df5b6](https://github.com/mattermost/mattermost/commit/e97df5b6e18a227cf9aa3cf47317f44672d9eaef) (#38489) | 코드 3파일은 그대로 받고 `docs/develop/` 플러그인 개발자 문서 2개(제외한 문서 사이트 계보)를 버렸다(→ 2026-11-11 복원). 포크 플러그인 빌드 설정에 쓸 요지를 남긴다 — 아래 참조 |
| 남은 JS 테스트 TS 이관 | [d1666572](https://github.com/mattermost/mattermost/commit/d16665723616ee8b63a127816cbad2022668354f) (#38493) | 34개 이관은 받고, 제외 계보(Managed Categories·채널 설정 탭)의 테스트 2개와 import 1개를 버렸다. 자동 병합된 포크 전용 테스트 3곳에 타입을 맞췄다 — 아래 참조 |
| Global Relay 발신자 주소 설정 | [69f0f2c2](https://github.com/mattermost/mattermost/commit/69f0f2c22cfb346566bc02ad67347bd65a7cabdf) (#38451) | 설정·검증·콘솔 UI는 그대로 받고 docs/main mdx 1개를 버렸다(→ 2026-11-11 복원). 설정을 쓰는 EML 작성기가 비공개 모듈이라 발동하지 않는다 — 아래 참조 |
| 채널별 입장·퇴장 메시지 끄기 (spec 029) | [5de31f8e](https://github.com/mattermost/mattermost/commit/5de31f8e868f61636ee9d556176cd6ab5f956f2b) (#37314) | sync에서 spec으로 넘겨 반영. 36파일을 upstream 줄 그대로 들이고, 포크 FilterUserIds를 같은 쿼리에 나란히 붙였다. 제외 계보 문맥 8곳을 버렸고 포크 테스트 3개는 포크 전용 새 파일에 뒀다 — 아래 참조 |
| sort → slices 이관 | [68c4bb52](https://github.com/mattermost/mattermost/commit/68c4bb52e5e094d7c26f627f949973040c9c56a7) (#38473) | 이관과 govet `sortSlices`는 받았다. 보류했던 `concurrentIndex` vet 규칙도 Makefile을 upstream과 맞추며 함께 켰다. 제외 계보(CPA v2·property) 2곳을 버리고 우리 CPA v1 정렬 1곳을 직접 옮겼다 — 아래 참조 |
| Health Dashboard PR08 health_findings 저장소 | [579c0bd9](https://github.com/mattermost/mattermost/commit/579c0bd96b61629b83ea379a276859f3d85d2f25) (#38632) | 마이그레이션 000231·000232와 SQL 저장소는 그대로 받았다. 충돌 문맥의 000230(제외 계보)과 mock store의 `View()` 접근자를 버렸고, 000230은 빈 번호로 남는다 — 아래 참조 |
| ABAC 사용자 속성 GetSubject 캐시 | [371582e1](https://github.com/mattermost/mattermost/commit/371582e1674541acef3a80afd5e1790ba8bfb664) (#38691) | 캐시·무효화·클러스터 이벤트는 그대로 받고, localcache `GetSubject`를 우리 property v1 시그니처(대상 유형 인자 없음)로 맞췄다. 채널 대상 통과 분기와 그 테스트를 버렸다 — 아래 참조 |
| en.json 번역자용 description | [47b00703](https://github.com/mattermost/mattermost/commit/47b00703d1cb4853bdb7492f78338b77df1bd0c4) (#38411) | 도구는 그대로 받고 두 en.json은 upstream 본문 대신 우리 키·문구로 새 형식을 재생성했다. 포크 전용 키 399개는 빈 설명. 우리 `check-empty-translations.js`를 새 형식에 맞췄다 — 아래 참조 |
| post-list 스크롤·Global Attributes 메뉴 높이 Playwright 플레이크 | [ef6957a5](https://github.com/mattermost/mattermost/commit/ef6957a5f3a14534932857733cfc91fc311987bd) (#38871) | post_list 초기 스크롤 스펙 2개는 그대로 받고, 제외한 Global Attributes 계보의 `global_attributes_form.spec.ts` 변경(높이 안정화 헬퍼)을 버렸다 — 아래 참조 |
| 아카이브 추출 총량·깊이 상한 (MM-70272) | [73562bd0](https://github.com/mattermost/mattermost/commit/73562bd08c7428bf8a7caab5424e24565a20bd0c) (#38009) | 예산·깊이·항목 상한과 ctx 즉시 해제는 받았다. 오래된 PR 병합이 되돌린 upstream 수정 3건(ctx 오류 단락·로그 파일명 제거·동시성 테스트 플레이크 수정)과 테스트 6건은 우리 쪽을 지켰다 — 아래 참조 |
| Health Dashboard PR02 Support Packet typed struct | [7c457d07](https://github.com/mattermost/mattermost/commit/7c457d07c849ec41486f39bc2291e6e15a0e6c0d) (#38732) | 코드·golden 6개는 그대로 받고, 설정 구조체 모양을 담는 `sanitized_config.json` golden만 우리 `model.Config`·`FeatureFlags`로 다시 생성했다 — 아래 참조 |
| ABAC 게시물 ETag에 세션 속성 epoch | [cbdd84fb](https://github.com/mattermost/mattermost/commit/cbdd84fbfba4ccd6324f0d335a66d07a9cfbf530) (#38821) | ETag 쪽(시그니처 rctx화·세션 epoch·호출부 7곳)은 그대로 받고, `SessionAttributeStore.GetEpoch`는 우리 초기판 store(`Refresh(id, attrs)` 2인자, 키별 timestamp 없음)에 맞게 다시 썼다 — 아래 참조 |
| Attribute Management 목록 권한·분류 게이트·동기화 출처 전파 | [f747d624](https://github.com/mattermost/mattermost/commit/f747d6242a6d32eb9ac406f0b992384bf2f7857d) (#38830) | 본체 12파일(제외한 Global Attributes 계보, `manage_attributes` 링크 포함)은 버리고, 섞인 server en.json description 1줄(`eaeebdc9` 이모지 키)만 받았다 — 아래 참조 |
| ABAC 권한 정책 Burn-on-Read | [91b4450e](https://github.com/mattermost/mattermost/commit/91b4450e49cd6e6b427fac629a71705aed793a75) (#38656) | server 전부(`HasPermissionToChannelAction` 개명 포함)와 webapp 훅·초안·예약·콘솔은 받고, 우리 Lexical ATE에 `isDraftSendable`을 이식했다. docs 4·TipTap 2·없는 list spec 1과 컴파일되지 않는 BoR ABAC e2e 4개를 버렸다. docs 4는 2026-11-11에 되살렸다. PDP가 비공개 모듈이라 비활성(private-module 등재) — 아래 참조 |
| 21개 언어 카탈로그 누락 채우기 | [f5b9b0ed](https://github.com/mattermost/mattermost/commit/f5b9b0ed4742ffac6dba6bb0f20680fe92b93b87) (#38904) | 파일을 통째로 받지 않고, 이 커밋이 추가한 키 중 우리 en에 있고·우리 로캘에 없고·en 원문이 같은 것만 42파일에 더했다. 기존 값은 하나도 바꾸지 않았다. ko 신규 24건은 OKR.BEST로 리브랜드 — 아래 참조 |
| 실험적 언어 8개 복원 | [70c1732d](https://github.com/mattermost/mattermost/commit/70c1732d783fde4cbc7a88632721f4e134a57ec4) (#38944) | 검사기 완화(extra key → 경고)와 테스트 예시 교체 6파일만 받고, 8개 언어 카탈로그·용어집·등록 코드·en description·docs는 버렸다(2026-10-19 사용자 결정, docs는 2026-11-11 복원) — 아래 참조 |
| autotranslation 플레이크·AI Actions 중복 버튼 | [af4c3cfd](https://github.com/mattermost/mattermost/commit/af4c3cfde668e006981efa29ba740791eb03fb13) (#38965) | `ai_actions_menu.tsx`와 `autotranslation.spec.ts`는 그대로 받고, 우리에게 없는 `autotranslation_ui.spec.ts` 수정을 버렸다 — 아래 참조 |
| Playwright 플래그 헬퍼·실패 테스트 수정 | [05a293c6](https://github.com/mattermost/mattermost/commit/05a293c603f9909565a8793148a5f7a08b4d3274) (#38981) | `ensureFeatureFlag` 맵 지원·`skipIfFeatureFlagNotSet` 삭제 등 9파일을 받고, `channel_banner.spec.ts`(우리에게 없는 ChannelAttributes 플래그)·루트 `AGENTS.md`와 제외 계보 스펙 28개를 버렸다 — 아래 참조 |
| Calls 전화 걸기 메뉴 | [e8d7f37e](https://github.com/mattermost/mattermost/commit/e8d7f37e923dc4d3582cdb83aefee751eab7bdba) (#38941) | compass-ui 메뉴 트리거를 일반 버튼으로, `properties_user` import를 `properties`로, `menu.tsx`는 타입 확장만 이식. 기능은 Calls v1.12.5라 비활성 — 아래 참조 |
| 업그레이드 경로 ABAC 시딩 건너뛰기 | [c307d634](https://github.com/mattermost/mattermost/commit/c307d634d6ed9d090385e2b7dc5981c36e233805) (#39084) | 스펙이 `ensureUserAttributes`로 속성을 직접 준비하는 2줄만 받고, 우리에게 없는 업그레이드 하네스 쪽 4파일을 버렸다 — 아래 참조 |
| ServiceNow 플러그인 제외 | [07b79a10](https://github.com/mattermost/mattermost/commit/07b79a1087cdcf654ffa335f29a3394feb318a2a) (#39105) | 번들 목록·설정 마법사·아이콘·en 키 2개 삭제는 받고 ko 키 2개를 함께 지웠다. Makefile은 우리 번들 버전(playbooks v2.11.1 등)을 유지. docs 11파일을 버렸다(→ 2026-11-11 복원) — 아래 참조 |
| WebserverMode `uncompressed` 통일 | [359fc924](https://github.com/mattermost/mattermost/commit/359fc92417a9da2f671b5d6c04c71c202faf7963) (#39116) | 서버 검증·보정·ko 포함 26파일은 받고, 우리에게 없는 실험적 언어 server 카탈로그 7개의 메시지 1줄씩을 버렸다 — 아래 참조 |
| SystemPolicyIndicator 완결 문장화 | [047fffb3](https://github.com/mattermost/mattermost/commit/047fffb3138c394c981c1ceb3bb559e42a1446ce) (#38967) | 컴포넌트·en·21개 언어는 받고, ko는 옛 키 11개(우리가 다듬은 6개 포함)를 지우고 새 키 12개에 upstream ko 번역을 넣었다. 없는 언어 7개를 버렸다 — 아래 참조 |
| webapp 영어 오타·문법 수정 | [6b5a174f](https://github.com/mattermost/mattermost/commit/6b5a174f733f3193f8b532a3259396b6c33d9c94) (#39127) | 리브랜드 줄 충돌은 우리 문구(OKR.BEST) 위에 오타 수정만 옮겼다. 키보드 단축키 콜론 1건과 없는 Playwright 스펙 2개를 버렸다 — 아래 참조 |
| 파일 검색 끄기 설정 노출 | [c205c6c6](https://github.com/mattermost/mattermost/commit/c205c6c6aa4cdf09e6ded827c52c8b0dc5113d98) (#39059) | upstream이 가리는 헤더 Files 버튼이 우리에게 없어, 우리 Slack식 헤더의 Files 탭에 같은 `canSearchFiles` 조건을 걸었다(테스트 동반). docs 2개·옛 헤더 테스트 hunk를 버렸다(docs는 2026-11-11 복원) — 아래 참조 |
| Health Dashboard PR28 Site health 화면 | [85b6fc1a](https://github.com/mattermost/mattermost/commit/85b6fc1ac751261a3c9e3c6ba21072a00e80160f) (#38943) | 화면·redux·서버 렌더 필드는 그대로 받았다. `client4.ts` 충돌 문맥의 delivery tracking 경로·메서드 3개(제외한 `0019ecc5` 계보)를 버렸다 — 아래 참조 |
| Health Dashboard PR30 Site health·Workspace Optimization 택일 | [86b88d6f](https://github.com/mattermost/mattermost/commit/86b88d6f2532aedc18085af23273bdc32adb085c) (#39076) | 제품 코드는 그대로 받았다. 새 `admin_sidebar.test.tsx` 3건이 항상 펼쳐진 사이드바를 전제해, 우리 쪽에서는 Reporting URL에서 렌더하도록 고쳤다 — 아래 참조 |
| server 영어 오타·문법 수정 | [43b5abce](https://github.com/mattermost/mattermost/commit/43b5abce4e03e89a054e54f95f4634e25409686d) (#39144) | 57건 문구를 모두 받았다. 그중 3건은 제외한 개명 계보(`f1b9aa05`) 때문에 우리 `app.content_flagging.*` 키로 옮겼고, 충돌 문맥의 `app.data_spillage.*` 키는 버렸다 — 아래 참조 |
| 철자 틀린 메시지 id 개명 | [8ebb3781](https://github.com/mattermost/mattermost/commit/8ebb3781be0cb424ed191c0a676c9de7d99c0296) (#39145) | 코드와 자동 병합된 언어 카탈로그는 그대로 받았다. 충돌한 en·ko·en-AU 4파일은 upstream 결과 대신 우리 판에서 키 이름만 바꿨고, 지운 언어 7개의 카탈로그 14파일을 버렸다 — 아래 참조 |
| 로그 경로 루트 강제(기능 플래그) | [abf088ca](https://github.com/mattermost/mattermost/commit/abf088ca912c4b1f0969804596eb3820faf56f5a) (#38634) | 서버 코드는 그대로 받았다. 충돌 문맥의 `PostDeliveryTracking`(제외한 `0019ecc5`)과 `TestIsAuditLevelActive`를 버리고, 그 커밋이 넣던 `slices` import를 `config/logger.go`에 직접 추가했다 — 아래 참조 |
| 새·수정 문구 일괄 번역 | [5c246f54](https://github.com/mattermost/mattermost/commit/5c246f54fd761f99828c7320d2d74ce0b1f3b119) (#38945) | `f5b9b0ed` 선례대로 조건부 추가만 받고, "우리 값 = upstream 옛 값"인 수정도 받았다. server ko 3건은 우리 값을 지켰고 ko 신규 2건을 OKR.BEST로 바꿨다 — 아래 참조 |
| 하드코딩 영어 라벨 정리 + pt-BR 보강 | [0d4385d1](https://github.com/mattermost/mattermost/commit/0d4385d1259da280837c6b6826c784bc03468284) (#39113) | 코드는 그대로 받았다. en.json은 우리 판에 새 15키를 넣고, 카탈로그는 `5c246f54` 절의 조건으로 반영했다 — 아래 참조 |
| SAML/OAuth 감사 이벤트 user_created | [678386ea](https://github.com/mattermost/mattermost/commit/678386eaf2023eb7753840dcae089126f59f0b98) (#38006) | 서버 코드는 그대로 받았다. SAML 쪽은 구현체가 비공개 enterprise라 인터페이스만 바뀌고 동작하지 않는다. 감사 로그 스키마 문서를 버렸다(→ 2026-11-11 복원) — 아래 참조 |
| 플러그인 KV 접두어 필터링 | [2b3fb21f](https://github.com/mattermost/mattermost/commit/2b3fb21fe39e6d8178625aabd8b9176596ad4cf5) (#35441) | 코드는 upstream 그대로 받았다. 문서 사이트 계보를 제외해 `best-practices.md`가 없으므로 그 문서 절만 버렸다(→ 2026-11-11 복원). API 주석의 "최소 서버 12.2"와 우리 12.1.0 사이에 차이가 남는다. |
| 서버 로그 실시간 보기 새 항목 | [4028643a](https://github.com/mattermost/mattermost/commit/4028643a0abe570b99fd6103c5cb2a25f67a5092) (#39507) | 기능은 그대로 받았다. compass-ui를 제외해 새 항목 버튼을 포크의 `btn` 클래스 버튼으로 바꿨다. |
| 서버 로그 서버 측 검색 | [d62af319](https://github.com/mattermost/mattermost/commit/d62af319e868519799ab91a6fa2fc201ddf6a549) (#39478) | 기능은 그대로 받았다. compass-ui `SectionNotice`를 포크의 `components/section_notice`로, 일반 텍스트 다운로드 버튼을 포크 `btn` 버튼으로 바꿨다. |
| 봇 토큰 URL 제거 | [9535783e](https://github.com/mattermost/mattermost/commit/9535783ef9d3ab166da83e9ba3b8f7003d6449ca) (#39317) | 토큰 처리는 같다. upstream이 고친 `bot_save_flow.ts`·`bot_attributes.ts`는 제외 계보라 없어서 `add_bot.tsx`에 직접 넣었고, `confirm_integration.tsx`의 경고 배너 코드는 들이지 않았다. |
| 서버 로그 사용자 지정 기간 | [47b81751](https://github.com/mattermost/mattermost/commit/47b81751a4e5c402aa61523e51ecbcf1f33bbfda) (#39509) | 기능은 그대로 받았다. Compass 토큰이 없어 `custom_range_modal.scss`를 고정 값으로 바꿨고, `docs/main` 문서 줄을 버렸다(→ 2026-11-11 복원). |
| Cloud Starter 조건 제거 | [5a9a4dff](https://github.com/mattermost/mattermost/commit/5a9a4dff1085a476f82621367b9ee63484e38f26) (#39531) | 포크에 있는 조건은 그대로 지웠다. `switch_product_menu`가 없어 그 3파일 변경을 버렸고, 제외 계보의 OpenID 항목은 들이지 않았다. |
| recap 인용·프롬프트 강화 | [5f2ab3e2](https://github.com/mattermost/mattermost/commit/5f2ab3e2292d1721d61ec5f96b83b481a3bed03e) (#38204) | 세 가지 방어는 그대로 받았다. 제외 계보의 `SummarizePostsWithInstructions`가 없어 `SummarizePosts`에 맞췄고, 사용자 지시 블록과 그 테스트를 뺐다. |
| 대량 채널 삭제 색인 안내 | [ad8460ad](https://github.com/mattermost/mattermost/commit/ad8460ad4d1d81c47d5d64a996dba7af8f870180) (#39547) | API 문서와 mmctl 안내만 받았다. `docs/main` 4파일은 당시 문서 사이트 계보 제외로 버렸고, 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋). |
| 로그인 전 플러그인 노출 제한 | [e8c7307f](https://github.com/mattermost/mattermost/commit/e8c7307f42a870a545f07fcd68aaff81f1e68346) (#39433) | 보호 기능과 토글은 그대로 받았다. 문서 2파일(→ 2026-11-11 복원)과 업그레이드 스펙 3파일을 버렸고, 제외 계보의 마이그레이션 키와 e2e 헬퍼는 들이지 않았다. 스냅샷은 포크 라디오 마크업으로 재생성했다. |
| 웹소켓 재연결 실패 원인 보고 | [8824cd2f](https://github.com/mattermost/mattermost/commit/8824cd2f9957a8e09a23342fb782242934f3e9c3) (#39388) | 코드·테스트·Grafana 대시보드는 그대로 받았다. `docs/main` 메트릭 문서 1파일은 당시 문서 사이트 계보 제외로 버렸고, 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋). |
| 지원 Chrome·Edge 최소 버전 표기 | [18c8573a](https://github.com/mattermost/mattermost/commit/18c8573aa970b88edc29036ea6cb6cf876fff7dc) (#39641) | `en.json` 라벨은 그대로 받았다. `docs/main` 요구 사항 문서는 당시 문서 사이트 계보 제외로 버렸고, 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋). |
| 팀당 최대 사용자·채널 수 0 허용 | [c57388e7](https://github.com/mattermost/mattermost/commit/c57388e7c1a7751f3b2197766b4da22302362f7f) (#39110) | 코드·테스트·문구는 그대로 받았다. 포크에 없는 Space 채널 조건과 문맥(`EnableChannelCategorySorting`, ChannelAttributes·Space 테스트)을 뺐다. |
| 안 읽은 채널까지 접는 사이드바 설정 | [71bd2fb0](https://github.com/mattermost/mattermost/commit/71bd2fb039327802ddeb2a1f157d7217860f9df1) (#39439) | 기능·테스트·Playwright 스펙은 그대로 받았다. `docs/main` 2파일은 당시 문서 사이트 계보 제외로 버렸다가 2026-11-11 복원에서 되살렸고(`Upstream-docs` 커밋), 제외 계보의 Boards 사이드바 문맥을 뺐다. |
| 코드 블록 구문 강조 처리 | [06ab8d2c](https://github.com/mattermost/mattermost/commit/06ab8d2cffe974ec1595224681e34c360110cb0e) (#38680) | 강조 제한·태스크 분할·취소 처리는 그대로 받았다. spec으로 넘긴 마크다운 토글(`36ebc1f6`) 코드와 그 테스트를 뺐다. |
| 최신 마이너 버전 12.2.0 | [bc15e733](https://github.com/mattermost/mattermost/commit/bc15e733bd58e9e08c2aa04a1bc123c7821856c1) (#39729) | 버전 줄만 받았다. 문맥의 `compass-ui`와 포크보다 앞선 의존성 버전은 들이지 않았다. |
| 메시지 선택 영역 인용 | [caaec8cd](https://github.com/mattermost/mattermost/commit/caaec8cda5e34866ccb2f7a4eb93e9dee585601c) (#39237) | spec 032로 반영. TipTap·Textbox 대신 Lexical 입력창에 `appendQuote`를 만들고, 원문을 그대로 내보내는 노드와 빈 줄 `>` 인용 transformer를 더했다 — 아래 참조 |
| Markdown 미리보기·코드 전환 | [36ebc1f6](https://github.com/mattermost/mattermost/commit/36ebc1f6fc024e0c15d24e5dd925f7daf2ce88ad) (#39378) | spec 032로 반영. compass-ui 대신 `components/compass_shim`, 포크 이미지 확대 코드 유지, 스냅샷 재생성 — 아래 참조 |
| 플러그인 Channel Info·북마크 메뉴 항목 | [1a518841](https://github.com/mattermost/mattermost/commit/1a518841fb48410b0b5e2fcdd9ab892e962aaa17) (#39613) | 확장점 두 개와 테스트는 그대로 받았다. 충돌 문맥으로 섞인 제외 계보(채널 설정 탭·Boards·compass-ui IconButton) 코드를 뺐고, 새 테스트 레이블을 포크 "Bookmarks"에 맞췄다 — 아래 참조 |
| 팀 상세 고급 CEL 편집기 | [60cf157a](https://github.com/mattermost/mattermost/commit/60cf157a9ac10dbf0cd0a47d96f937abc19e9b74) (#39062) | 서버 가드·편집기 전환·잠금은 받았다. 제외 계보 헬퍼 둘(`toCELEditorAttributes`·`referencesResourceAttributes`)을 로컬로 두고, Session Attributes·rank·Boards 문맥과 Compass Switch 토글 방식을 뺐다 — 아래 참조 |
| 플러그인 API GetSharedChannelCursor | [1381b881](https://github.com/mattermost/mattermost/commit/1381b881f4908381a3dd50aa40aa8a1c955bd320) (#39756) | API·store·생성 코드는 그대로 받았다. 제외한 Space 계보가 정의한 `messageChannelTypes`를 sqlstore에 새로 두고, `ChannelTypeSpace` 서브테스트 하나를 뺐다 — 아래 참조 |
| E2E lane 확정 판정 | [86a1d5cd](https://github.com/mattermost/mattermost/commit/86a1d5cd7972c11d764b62787674e2595270c2b7) (#39803) | `e2e-tests/.ci/server.start.sh`만 받았다. 제외한 TSIO 계보의 `.github/` 9파일을 버렸다 — 아래 참조 |
| 웹소켓 바이너리 프레임 디코딩 | [8848564c](https://github.com/mattermost/mattermost/commit/8848564c6fb129d84caa24ebf91c056bd9e11599) (#38790) | 서버 보안 수정·테스트·Cypress 스펙은 받았다. 제외한 Session Attributes 계보의 Playwright 페이지 객체 하나를 버렸다 — 아래 참조 |
| 플러그인 검색 유형 우선순위 | [9ec63888](https://github.com/mattermost/mattermost/commit/9ec63888c24025e8885dda49c53763b17dea3859) (#39217) | 변경은 전부 받았다. `registry.test.ts` 충돌 문맥(제외한 MBE 8a의 `registerChannelTypeOption` 테스트)을 버리고 새 describe 블록만 넣었다 — 아래 참조 |
| 플러그인 iframe 메시지 격리 | [c4e7f8a3](https://github.com/mattermost/mattermost/commit/c4e7f8a369f186b305424df78958006d60b4c4a0) (#39609) | 방화벽과 `isolatedFrames` 공개 API를 받았다. 충돌 문맥의 `editor`·`components` 공개(우리가 빼기로 한 것)를 버렸다 — 아래 참조 |
| Support Packet 옵션 설명 | [565277ba](https://github.com/mattermost/mattermost/commit/565277baadd2fbf1fc2218a66d9d617b8adb5be6) (#39754) | 문구·"What's included"·접근성 속성·en.json은 받았다. compass-ui `Checkbox`·`Button`·`Icon`을 포크 체크박스·shared `Button`·아이콘 폰트로 바꿔 다시 짰다 — 아래 참조 |
| YouTube 임베드 referrer 고정 | [e0bf7e02](https://github.com/mattermost/mattermost/commit/e0bf7e021a8b47a50230b6539dbf204c4dd5c4f0) (#39865) | 변경은 전부 받았다. 콘솔 블록 충돌은 문맥 차이라 블록만 지웠고, en.json에서 빠진 키 2개를 `ko.json`에서도 지웠다 — 아래 참조 |
| webapp 의존성 2026-10 (spec 033) | [4ca793bd](https://github.com/mattermost/mattermost/commit/4ca793bd9e78bc5b6055a7e0e4560849792f7dbe) (#39222) | TipTap 10건·jest-matchmedia-mock override를 건너뛰고, upstream `.snap`을 쓰지 않고 포크에서 다시 만들었다. `channel_header_plug` 툴팁 회귀 테스트를 포크가 더했다 — 아래 참조 |
| webapp 의존성 2026-11 (spec 033) | [20c15b9d](https://github.com/mattermost/mattermost/commit/20c15b9d2be5c7409a16b6831b5979de76812d4f) (#39583) | TipTap 10건을 건너뛰고 `cel_editor/editor.tsx`에 `editContext: false`를 손으로 넣었다 — 아래 참조 |
| webapp TypeScript 7.0 (spec 033) | [a28b09d7](https://github.com/mattermost/mattermost/commit/a28b09d787b0697e294c1efe916f4765002a0636) (#39697) | `rollup.config.js`는 `externals` 유지, `i18n-extract`는 포크 문자열 유지, `styles.d.ts`에서 compass-ui 2줄 제외. TS7이 드러낸 LDAP 마법사 subtitle 결함을 포크에서 고쳤다 — 아래 참조 |
| Support Packet 다운로드 수정·Client4 이동 | [2d2d4e7a](https://github.com/mattermost/mattermost/commit/2d2d4e7a4e7cfa7a45dc2fdf70c98a44da86f4ca) (#39739) | 다운로드 로직·Client4·테스트·en.json은 그대로 받았다. 충돌 문맥의 compass-ui import 4줄과 `__options` 래퍼 div를 버렸다. 테스트 파일을 upstream 것으로 받아 #39754 때 남긴 `baseProps`·스냅샷 차이가 사라졌다 — 아래 참조 |
| 검색 팝아웃 `searchTeamId` 검증 | [9a6b5574](https://github.com/mattermost/mattermost/commit/9a6b557455b8894434eb7e842486fde38ac46587) (#39625) | `ID_PATH_REGEX`와 팝아웃 검증은 받았다. 제외한 멘션 필터 webapp(f98944a8)의 `mention_search.ts` 수정과 테스트의 mention 모드 케이스를 버렸다 — 아래 참조 |
| config-change-checker 기준점 (changelog 묶음) | [14e1f11f](https://github.com/mattermost/mattermost/commit/14e1f11f7e2d7aaeb24aa2fb4f4b864d987d848f) (#39685) | `check_config_changes_ci.py`·테스트·워크플로 1줄은 받았다. 같이 묶인 changelog 생성 자동화 3파일(제외한 53aaf6a4 계보)을 버렸다 — 아래 참조 |
| 로그인 세션의 비활성·봇 거부 | [40d4abaa](https://github.com/mattermost/mattermost/commit/40d4abaa10aac26bfa5ae86e5993b2f6390ebff9) (#39251) | 코드는 그대로 받았다. 새 테스트 `TestCompleteOAuthDeactivatedUser`만 제외한 OIDC 계보(#38939)의 `OAuthAuthorization` 대신 포크 `CompleteOAuth(…, body, props, nil)` 시그니처로 고쳤다 — 아래 참조 |
| 플러그인에서 서버 로그로 연결 | [0ab1ee51](https://github.com/mattermost/mattermost/commit/0ab1ee517228f811b828c62504ed5a03354fb65c) (#39694) | 링크·권한 판정·테스트·en.json은 받았다. 충돌 문맥의 Session Attributes import와 compass-ui `Button`·`Icon`·`Switch` import를 버리고 View logs를 포크 링크 버튼으로 만들었다 — 아래 참조 |
| 게스트 웹소켓의 CPA 값 이벤트 거르기 | [e5fedb1a](https://github.com/mattermost/mattermost/commit/e5fedb1afe01aacfc661bc09607ae63b08eda130) (#37909) | CPA 경로·캐시 검사·SuiteIFace는 받았다. property 시스템 v2(제외한 48f2fd08)의 `WebsocketEventPropertyValuesUpdated` 경로와 그 테스트, 문맥으로 끌려온 api4 테스트 약 1276줄을 버렸다 — 아래 참조 |
| 공유 채널 post sync 생성 단계 정렬 | [3dcc438e](https://github.com/mattermost/mattermost/commit/3dcc438efa148574474bd224157dc094195b33c9) (#39905) | sqlstore 쿼리는 그대로 받았다. 새 storetest 하나가 제외한 Integrated Boards 계보의 `PostTypeCard`·`ExcludedPostTypes`를 써서, 삭제된 purpose change 게시물로 바꿨다 — 아래 참조 |
| `*model.AppError` 반환 차단 vet | [b2ca98da](https://github.com/mattermost/mattermost/commit/b2ca98da90500cbe206b990b14dcffd7cabda47c) (#40085) | 분석기·Makefile은 그대로 받았다. `apperror_baseline.txt`는 upstream 1409줄 대신 `make update-apperror-baseline`으로 포크 트리에서 다시 만들었다(1366줄). 포크 전용 함수 38개(조직도·알림 히스토리·CPA 등)를 더하고, 제외 계보 함수 81개(Scheduled Recaps·Board·property v2·Session Attributes 등)를 뺐다. 이후 baseline을 고치는 upstream 커밋은 충돌 파일을 버리고 같은 타깃으로 재생성한다. 포크 새 함수도 반환형을 `error`로 선언해야 한다 |
| Health check를 `health_check` 잡으로 | [7b6b9c16](https://github.com/mattermost/mattermost/commit/7b6b9c16304eef49caa792111600b6a999631081) (#39549) | 변경은 전부 받았다. `model/job.go` `AllJobTypes` 충돌 문맥에 끼어든 `JobTypeScheduledRecap` 한 줄(제외한 Scheduled Recaps 25f3a75cb7 계보)을 버리고 `JobTypeHealthCheck`만 넣었다 |
| 웹훅 payload 로그 기본 끔 | [0f3c7230](https://github.com/mattermost/mattermost/commit/0f3c7230f41dd96925f8bc0741e7167f92f29b7e) (#39753) | 변경은 전부 받았다. 버린 코드는 없다. `admin_definition.tsx` 도움말 줄 충돌은 db55f9fa43 일부 미반영으로 우리 줄에 없던 `eslint-disable-line formatjs/enforce-placeholders` 주석 차이라 upstream 줄을 그대로 받았다. 기본값만 `false`로 바뀌고 저장된 `true`는 유지된다 |
| NOTICE.txt 갱신 2026-11-17 | [dc2aaa5f](https://github.com/mattermost/mattermost/commit/dc2aaa5ff1d62947d561f5d2158f3ea012ffe461) (#40100) | upstream 새 판을 받고 `@mattermost/compass-ui` 섹션 하나를 버렸다(compass-ui 제외 계보, 라이선스 표기 없음). 이전 갱신과 같은 원칙(upstream 판 − compass-ui)이다. 다음 갱신도 같은 방식으로 푼다 |
| drip: errors.AsType (view·session·post_ack) | [e945ce34](https://github.com/mattermost/mattermost/commit/e945ce3434cb8a68343ceb21abaaa904472c42c5) (#40088) | `session.go`·`post_acknowledgements.go`와 그 분류 테스트 둘은 받았다. 제외한 Views/Board 계보의 `app/view.go` 수정과 새 테스트 파일의 `TestViewStoreErrorClassification`(서브테스트 6개)을 버렸다. 파일명 `session_view_ack_error_classification_test.go`는 upstream과 맞추려 그대로 뒀다 |
| 웹소켓 membership 로드를 hub 밖으로 | [3e4a7839](https://github.com/mattermost/mattermost/commit/3e4a7839146eb63ec81cd02659ded0add43b10f8) (#38994) | hub·conn·service 코드와 새 테스트는 그대로 받았다. 보류성 제외한 0019ecc5(게시물 전달 감사) 계보의 `platform/web_hub_delivery_test.go` 수정(`newHubConnectionIndex` 새 시그니처, `connIndex.Add(wc, channelList{})` 맞춤)을 버렸다. 0019ecc5를 나중에 받으면 그 테스트도 이 시그니처로 고쳐야 한다 |
| drip: AppError → error 56개 | [7a8eeeca](https://github.com/mattermost/mattermost/commit/7a8eeecaaa9b7d289545caab2f688fd66f4e3a23) (#40086) | 56개 중 우리에게 있는 45개를 옮겼다. 자동 병합된 24개 파일은 upstream 그대로다. 충돌한 9개 파일은 우리 판으로 되돌리고 그 안의 대상 함수 15개(`getChannel`·`removeChannelMembership`·`export*` 5개·`extractThreadMembers`·`saveRecapChannelRecord`·`sendTeamEvent` 등) 시그니처만 바꿔 호출부 35곳을 `model.AsAppError`로 감쌌다. 3-way 문맥으로 끌려온 제외 계보 코드(Board·Space 채널 `GetBoardChannel`·`GetChannelOfType`·LeaveTeam Space 정리, 팀·채널 필터 내보내기, SSO 사전 점검 `checkSSOProviderConfig`, 사용자 매칭, property linked field 불변식, recap 한도·쿨다운, 관련 테스트)를 버렸다. 제외 계보 함수 11개(recap 한도·scheduled recap·rank·graph 게이트·`resolveImportedUsers`·Session Attributes)와 그 파일 4개(`recap_limits.go`·`scheduled_recap.go`·`properties/` 2개) 수정, 제외 계보 테스트 수정 3곳도 버렸다. baseline은 재생성해 정확히 45줄이 빠졌다 |
| 끝난 잡의 목록 재조회 중단 | [3f535d17](https://github.com/mattermost/mattermost/commit/3f535d172f4f8e9495798e3e1e60068835000a07) (#40103) | 변경은 전부 받았다. `websocket_actions.ts` import 충돌 문맥에 끼어든 `import DesktopApp from 'utils/desktop_api'` 한 줄(제외한 Session Attributes 684ddb32a9 계보 위치)을 버렸다. 포크는 같은 import를 다른 줄에 이미 갖고 있다 |
| mmctl config history·rollback | [a70cbc03](https://github.com/mattermost/mattermost/commit/a70cbc03f62c929412f8ae7abbf7350eabac2db9) (#39238) | 코드·API·테스트는 전부 받았다. `server/i18n/en.json`은 충돌 문맥(제외한 f1b9aa05의 Content Flagging→Data Spillage 개명 키)을 버리고, upstream이 새로 더한 키 5개만 upstream의 앞 키 뒤에 끼워 넣었다. 새 app 함수 3개가 appErrorReturn 검사를 깨는 것은 upstream도 같았고 dc47b881(#40126)이 고친다 |
| 메시지 입력창 서식 undo | [e3f3c5b4](https://github.com/mattermost/mattermost/commit/e3f3c5b4ebc0a4e72d24b7c253c68a54fcd8d6a4) (#40136) | `utils/exec_commands.ts`의 `replaceTextboxValue`와 예약 게시물 편집·전달 모달 코멘트(포크도 textarea `Textbox`) 적용, 테스트, Playwright 스펙은 받았다. 메인 입력창 `advanced_text_editor.tsx`의 `applyMarkdown` 변경(wysiwyg·textarea 분기 포함)과 그 import를 버렸다. 포크 메인 입력창은 Lexical(spec 032)이라 서식이 `applyLexicalFormatting`으로 들어가고 Lexical history가 undo를 맡는다. Playwright 스펙은 메인 입력창 대상이라 포크에서 돌지 않는다 |
| Let's Encrypt 발급을 Site URL 호스트로 제한 | [5760cb6c](https://github.com/mattermost/mattermost/commit/5760cb6c141abfa7e590df6e4be495886145320b) (#40139) | 코드·새 테스트·문구는 받았다. `server_test.go` 충돌 문맥에 섞인 `TestBuiltinAccessControlPropertyGroupVersion`(제외한 property v3 계보)을 버렸다. 도움말 두 메시지는 upstream 새 문구 전체로 받아, 포크 f0c6b474ea 재추출 때 빠졌던 `\n \n` 줄바꿈도 upstream과 같아졌다 |
| Site health 자동 검사 끄기 | [24c2194e](https://github.com/mattermost/mattermost/commit/24c2194ef700111fc463a6e9a3647e6a298d02f2) (#40365) | 서버·문서·테스트·en.json은 그대로 받았다. compass-ui `Switch`를 `role="switch"` 네이티브 체크박스로 바꿨고, e2e 헬퍼 `ui/components/switch.ts`를 제외한 2400aa0a에서 파일째 들였다 — 아래 참조 |
| 번역 실행 자동화 (translation run) | [fa151da3](https://github.com/mattermost/mattermost/commit/fa151da3c64c912da505decef87a07a2be6ee3b9) (#40379) | 스크립트·CI `check-changes` 잡·`.claude` 에이전트·스킬은 그대로 받았다. 제거한 실험 로캘 용어집 7개 수정을 버리고 README의 okrbest 문단을 지켰다. `baseline.json`은 upstream 커밋을 가리켜 포크 translation run 전에 재설정이 필요하다 — 아래 참조 |
| `cmp.Or` 0값 기본값 치환 | [85de0da4](https://github.com/mattermost/mattermost/commit/85de0da47aa0f635ecd9132bb7ec1337a81425e7) (#40295) | 자동 병합된 87파일은 upstream 그대로다. 제외 계보 파일 6개(entities/card·property_permissions·scheduled_recap)와 충돌 6파일 중 우리에게 없는 패턴 5곳을 버리고, 남은 2곳(`app/user.go` AuthService·mmctl `import.go` maxPostSize)만 우리 판에 치환했다 — 아래 참조 |
| 서버 업그레이더 제거 | [ddd55f3c](https://github.com/mattermost/mattermost/commit/ddd55f3cd00bb2c50f26c54107330e8efbc0801d) (#40447) | 서버·API·OpenAPI·docs 삭제는 그대로 받았다. 라이선스 화면 충돌 7파일은 우리 판을 두고 업그레이드 경로만 지웠다(compass-ui `Button` 대신 shared `Button`·`buttonClassNames`, 포크 i18n 키 유지). 테스트 1개를 더했다 — 아래 참조 |
| 이미지 로드 때 스크롤 튐 수정 | [f745e9cb](https://github.com/mattermost/mattermost/commit/f745e9cbed8831ee5d80f0c7746b3d6b066de7ec) (#40230) | 변경은 전부 받았다. 포크 퍼머링크 중앙 고정 모드(c7f5fb9c91)를 지키려고 PostList 위치 유지에 `!focusedPostId` 가드를 남기고, 새 `_applyResizesFromDataChange` 호출을 중앙 모드에서 건너뛴다. 그 경우의 테스트 1개를 더했다 |
| 채널 대량 색인의 멤버 조회 묶음 | [7dfe3f5d](https://github.com/mattermost/mattermost/commit/7dfe3f5d221c6c19fbc8cc3034ca599d0e25d865) (#40448) | 코드는 그대로 받았다. retrylayer·timerlayer·mocks 충돌은 `make store-layers`·`make store-mocks`(go1.27.3)로 재생성했고(upstream과 같은 +42·+32·+60), storetest 충돌 문맥에 섞인 채널 속성 계보 테스트 5개(`…MissingPropertyValue`·`GetChannelAdminsInfoByChannelIds`)와 그 주석을 버리고 새 테스트 2개만 넣었다(numstat 119/0으로 upstream과 같다) |
| Site Health 간격·대비·문구 | [e7d32f9d](https://github.com/mattermost/mattermost/commit/e7d32f9da03c98eb5b0fce57eb40bc6fa96b2103) (#40433) | 문구·스타일·서버 보고서·docs·테스트는 받았다. compass-ui 두 곳을 바꿨다 — Mute 버튼은 네이티브 `<button>` 유지(upstream이 지운 `&__muteButton` inline-flex 규칙을 되살리고 `--button-fg` 규칙은 뺐다), Export 트리거 스피너는 compass `Spinner` 대신 font-awesome `fa-spinner`(`&__exportSpinner`)로 같은 `aria-busy`·`aria-label` 동작을 냈다. scss 충돌은 우리 switch 블록을 지키고 `&__exportLabel`만 지웠다 |
| CodeRabbit 학습 → vet·AGENTS | [b4b90c06](https://github.com/mattermost/mattermost/commit/b4b90c06bd328e95f9f9d9c75b86724004dca3b3) (#40352) | concurrentIndex vet 강화(`IF [NOT] EXISTS`)와 AGENTS 지침은 받았다. 우리 트리에 없는 `.coderabbit.yaml`(제외한 f7850cc6)·`e2e-tests/playwright/AGENTS.md`·`000236` 마이그레이션(제외한 bcd69221) 수정은 버렸다. `server/AGENTS.md`의 "다른 로캘 파일은 기능 작업에서 고치지 말라" 단락 뒤에 constitution 원칙 V(ko.json 동시 갱신) 주석을 달았다 |
| 서버 의존성 월간 갱신 2026-12 | [04031621](https://github.com/mattermost/mattermost/commit/04031621965d2caf854170294aa330cfc95fee12) (#40508) | `go.mod` 버전은 upstream대로 받고 go.sum·go.mod는 `make modules-tidy`(go1.27.3)로 재생성했다 — 우리 코드가 쓰지 않는 `blang/semver/v4`가 빠지고 `hashicorp/golang-lru/v2`가 indirect로 옮겨 upstream과 2곳 다르다. mmctl 문서는 `make mmctl-docs`로 우리 코드 기준 재생성해, spec으로 넘긴 scoped import 플래그가 없는 `mmctl_export_create`·`mmctl_import_process` 2개만 upstream과 다르다 |
| Support Packet 잡 종류별 요약 | [53f46227](https://github.com/mattermost/mattermost/commit/53f46227a8e8dd079315695e405301dd5c65987b) (#40186) | 변경은 전부 받았다. `store/store.go` 파일 끝 충돌은 포크 `NotificationHistoryStore` 인터페이스와 upstream `JobTypeSummary` 타입을 둘 다 남겨 풀었다. 생성물은 `make store-layers`·`store-mocks` 재생성으로 자동 병합 결과와 같음을 확인했다 |
| 퍼머링크 대상 중앙 유지(hold) | [1b110a8b](https://github.com/mattermost/mattermost/commit/1b110a8badbb0e6cee400f65cfcebcae83ef37ac) (#39094) | 포크 자체 중앙 고정 모드(c7f5fb9c91, `_initScrollWasCentered`·`_getCenteredItemViewportCenter`·`data-item-id`)를 걷어 내고 upstream hold 방식으로 바꿨다. 포크 모드는 늦게 로드되는 이미지가 있을 때 대상 글이 3280px 밀리는 결함을 막지 못했다(2026-12-02 실주행, master도 같음). #40230 adapt에서 넣은 중앙 모드 가드와 `PostListVirtualized`의 `!focusedPostId` 가드(퍼머링크 화면에서 위쪽 글 추가 보정을 영구히 끄던 것)도 지웠다. `index.tsx`·`index.test.tsx`·`list_item.tsx`는 upstream 판과 같다 |
| 플러그인 API GetPublicChannelsByIdsForTeamForUser | [4343eb27](https://github.com/mattermost/mattermost/commit/4343eb271cf8fc1fa906bbad0e0da26a7f9041f3) (#40291) | API·생성 코드·pluginapi·테스트는 받았다(생성물 재생성 diff 0). `GetPublicChannelsByIdsForTeamForUser`는 upstream처럼 `FilterChannelListByReadAccess`로 거르지 않고 그대로 반환한다 — 읽기 접근 정책은 제외한 a0850b9b(비공개 엔진) 계보다. `channel_read_access_test.go`와 `TestPluginAPIGetPublicChannelsByIdsForTeamForUserReadAccess`, 3-way 문맥에 섞인 Managed Categories·Space 테스트를 버렸다 |
| burn-on-read 공개 이벤트 메타데이터 | [c04b4bbf](https://github.com/mattermost/mattermost/commit/c04b4bbfdd4ed731355dbfcb2f1b62ab386340c7) (#39617) | 변경은 전부 받았다. 새 app 테스트가 쓰는 `PlatformService.SetPrePublishHook`이 제외한 a0850b9b(채널 접근 정책) 산물이라, 그 테스트용 훅만 떼어 넣었다 — `prePublishHook` 필드·설정 함수·`Publish` 앞의 nil 확인 호출. 기본값이 nil이라 동작 변화가 없다. a0850b9b를 받을 때 같은 모양이다 |

---

## `addChannelToDefaultCategory` — 제외한 Managed Categories에서 부분 이식

**무엇을 했나.** upstream `3fc5b942`는 `addChannelToDefaultCategory`의 `originalCategory`
탐색·제거 블록을 고치는 커밋인데, **그 블록이 우리 트리에 없었다.** 블록을 넣은 것은
`69fbaece`([MM-68496] Feature flag Managed Categories, #36289)이고 우리는 그 커밋을
제외했다(사유는 ledger 부록 참조 — 제외한 Managed Categories MVF의 후속이라 반영할 토대가
없음). 그래서 고칠 대상이 없는 대신, **블록 자체를 이미 고쳐진 형태로 새로 이식**했다.

**왜 이식했나.** 증상은 우리에게도 있었다. `UpdateSidebarCategories`는 넘겨받은 카테고리의
`SidebarChannels` 행만 지운다 — 스토어 주석이 명시한다: *"moving channels between categories
requires updating both the source and destination categories."* 우리 코드는 목표 카테고리만
넘겨서 원본 카테고리의 행이 남았다. Managed Categories와 무관하게 우리 기능
(`ExperimentalChannelCategorySorting`, 자체 커밋 `25a4839a9e` 계보)에 필요한 규칙이다.

**실제로 깨지던 경로는 upstream과 달랐다.** 조사 결과 세 경로 중 하나만 구멍이었다.

| 경로 | 상태 | 이유 |
|---|---|---|
| 기본 Channels 카테고리에서 이동 | 정상 | `completePopulatingCategoriesT`가 **고아 채널만** 담는다 — 명시적 행이 생기면 저절로 빠진다 |
| 새 카테고리를 만들며 이동 | 정상 | `CreateSidebarCategory`가 이전 카테고리의 행을 스스로 지운다 |
| **이미 존재하는 카테고리로 이동** | **버그** | 이 경로만 `UpdateSidebarCategories`를 타고, 원본 카테고리를 함께 넘기지 않았다 |

수정 전 실패 출력:

```
MovesOutOfPreviousCategory: expected ["Category B"], actual ["Category B", "Category A"]
MovesOutOfFavorites:        expected ["Moved Category"], actual ["Favorites", "Moved Category"]
```

**upstream과 다른 점 세 가지.**

1. **설정 필드.** upstream은 `TeamSettings.EnableChannelCategorySorting`, 우리는
   `ExperimentalSettings.ExperimentalChannelCategorySorting`. upstream이 `69fbaece`에서
   옮기고 개명했는데 우리는 그 커밋을 제외했다.
2. **신규 카테고리 생성 분기에서 조기 반환한다.** `CreateSidebarCategory`가 이전 카테고리를
   스스로 정리하므로 원본 카테고리를 따로 갱신할 필요가 없다. upstream은 이 경우에도 아래로
   흘러 빈 슬라이스로 `UpdateSidebarCategories`를 호출하고, 의미 없는
   `sidebar_category_updated` WS 이벤트를 방송한다.
3. **`slices.Delete` 패닉 수정이 무의미했다.** upstream이 고친 `slices.Delete(s, idx, 1)`
   (두 번째 인자는 개수가 아니라 끝 인덱스라 `idx > 1`이면 패닉) 호출이 우리에겐 없었다.
   이식한 코드에는 처음부터 올바른 `slices.Delete(s, idx, idx+1)`로 넣었다.

**테스트도 다르다.** 우리 `ChannelPatch`에는 `DefaultCategoryName` 필드가 없어서
(`69fbaece` 소산) upstream 테스트를 그대로 못 쓴다. 우리는 `DisplayName`의
`"카테고리 / 이름"` 형식을 `handleChannelCategoryName`이 파싱하는 경로로 재현한다.
회귀 방지 테스트 3개를 `channels/app/channel_test.go`에 뒀다 —
`TestPatchChannelDefaultCategoryMovesOutOfPreviousCategory`,
`...MovesOutOfFavorites`, `...ReapplyIsIdempotent`.

**정렬 조건.** `69fbaece`를 다시 검토하게 되면 세 조각이 함께 들어와야 upstream과 맞는다.

1. `ChannelPatch.DefaultCategoryName` 필드와 `Channel.Patch`의 처리
2. 설정의 `ExperimentalSettings.ExperimentalChannelCategorySorting` →
   `TeamSettings.EnableChannelCategorySorting` 이동·개명
3. Managed Categories 본체

그때 이 이식분은 중복되므로 upstream 형태로 되돌리면 된다. 같은 내용을 ledger 부록의
`69fbaece` 제외 사유에도 남겨 뒀다 — 그쪽에서 이 문서로 오게 된다.

---

## Mattermost Blocks — 제외한 두 계보에서 문맥만 걷어내고 수용

**무엇을 했나.** upstream `1c801690`(Mattermost Blocks, #36338)을 패치 그대로 받았다.
155파일 +20,930/−1,485 규모이나 재설계하지 않았고, 충돌 9곳(126줄)만 우리 트리 사정에
맞게 풀었다. 그중 **지속적 차이로 남는 것이 넷**이다.

**1. `FeatureFlags.SetDefaults`에서 `PropertyFieldRank`를 뺐다.**
upstream은 `f.PropertyFieldRank = false`와 `f.MmBlocksEnabled = true`를 나란히 넣는데,
`PropertyFieldRank`는 제외한 property v2 계보(`48f2fd08` → `9f1fe90b`) 소산이라 우리
`FeatureFlags` 구조체에 **필드 자체가 없다**. 그대로 받으면 없는 필드에 대입해 컴파일이
깨진다. `MmBlocksEnabled`만 취했다.
→ **이 줄은 다음에 건드리는 커밋과 또 충돌한다.** property v2를 도입하면 함께 정리된다.

**2. `feature_flags_test.go`의 `TestFeatureFlagsSetDefaults`에서 `ClassificationMarkings`
서브테스트 둘을 뺐다.** 제외한 분류 표시 계보(`2b7b398a`·`6083cc22`) 소산이라 해당 필드가
없다. `MmBlocksEnabled` 검사만 남겼다.

**3. `post_message_preview/index.ts`의 autotranslation 선택자 이름을 유지했다.**
upstream은 `isChannelAutotranslated` → `isMyChannelAutotranslated` 개명을 반영한 상태지만
그 커밋이 우리에겐 미반영이다. 우리 이름을 지키고 upstream의 `getFeatureFlagValue`만 받았다.
같은 줄을 `7bbb063b9a`(MM-69172)에서 이미 한 번 풀었다 — **세 번째로 또 만날 줄이다.**

**4. `actions/command.ts`가 `localizeMessage`를 계속 쓴다.**
upstream은 이 파일을 `getIntl` 기반으로 이관한 뒤였으나(우리 미반영 선행 커밋) 우리 본문은
여전히 `localizeMessage`를 3곳에서 쓴다. `applyIntegrationGotoLocation`(upstream 신규, 본문
사용)만 더하고 `getIntl`·`getSiteURL`은 미사용이라 넣지 않았다.

**동작 변화 하나 — 첨부 클릭.** upstream이 `makeIsEligibleForClick` 셀렉터에 `.attachment`를
추가한다(결정: 그대로 수용). 우리 첨부 래퍼가 `className={'attachment ...'}`이고 자체 커밋
`152f848078`(봇 슬랙 부분 클릭시 이동 가능하게)이 그 안쪽 `.attachment__container`에 클릭
핸들러를 달아 둔 상태다. 결과:
- `title_link` 있음 → 우리 핸들러가 링크를 열고 `stopPropagation` (변화 없음)
- `title_link` 없음 → 이전엔 게시물 클릭이 발동해 스레드가 열렸으나 **이제 아무 일도 없다**

upstream이 `.attachment`를 넣은 이유가 블록·드롭다운·자동완성이 첨부 안으로 들어오면서
의도치 않은 스레드 열림을 막으려는 것이라, 블록을 도입하는 이상 같은 필요가 우리에게도 있다.
우리 커스터마이즈의 원래 목적(`title_link` 이동)은 그대로 살아 있다.

**차이를 없앨 조건.** (1) property v2 계보를 도입하면 `PropertyFieldRank`와
`ClassificationMarkings`가 함께 들어와 1·2가 해소된다. (2) upstream의
`isMyChannelAutotranslated` 개명 커밋을 반영하면 3이 해소된다. (3) `command.ts`의 `getIntl`
이관 커밋을 반영하면 4가 해소된다.

---

## Playwright e2e — 갈라진 네 갈래에서 upstream 훅을 버렸다

**무엇을 했나.** upstream `d85da5ce`(Playwright 1.61 업그레이드, #37277)는 의존성 범프에
default_config 재생성·ABAC 스펙 수정·Azure 타입 추가가 섞여 있다. 의존성과 타입은 그대로
받았고, 나머지 넷은 **적용 대상이 우리 트리에 없어** 버렸다. 넷 다 다음 sync에서 같은
자리를 또 만난다.

**1. `.github/workflows/e2e-tests-playwright-template.yml` — 우리 워크플로는 자체 버전.**
upstream은 `mcr.microsoft.com/playwright:v1.59.1-noble` → `v1.61.0-noble` 핀을 올리는데,
우리 파일은 upstream 부모와 99/87줄 다르고 **그 이미지 핀 자체가 없다**. 이미지 범프는
`e2e-tests/.ci/server.generate.sh`와 `README.md`에만 적용했다.
→ 부수 효과로 이 커밋은 CODEOWNERS 보호 경로를 건드리지 않는다. upstream이 워크플로에
버전을 더 박아 넣을수록 이 간극은 벌어진다.

**2. `abac/support.ts` — 우리 파일이 110/303줄 다른 옛 계보.**
upstream이 고치는 `waitForPolicySyncJob`(타임아웃 매개변수화)이 **우리에겐 없는 함수**다.
우리 `support.ts`는 `expect.poll` 도입 전 형태이고 `assertAccessControlAutocompleteContains`
같은 우리 쪽 헬퍼를 따로 들고 있다.

**3. ABAC 스펙 3개가 우리에게 없다.**
`ldap/ldap_sync_removal_bidirectional.spec.ts`, `policies/advanced_policies_operators.spec.ts`,
`policy_management/edit_policies_rules.spec.ts`. 해당 스펙을 들여온 upstream 커밋이
미반영이다.

**4. `default_config.ts`의 `FeatureFlags` 블록 — 우리 플래그 집합이 다르다.**
upstream의 재생성분을 받지 않았다. 다만 **우리 블록도 우리 서버와 어긋나 있다.**
`server/public/model/feature_flags.go`의 `SetDefaults()`와 대조한 결과:

| 어긋난 지점 | e2e default_config | 우리 서버 |
|---|---|---|
| `AutoTranslation` | `true` | `false` (비공개 모듈이라 꺼 둠) |
| `PermissionPolicies` | `true` | `false` |
| `MobileEphemeralMode` | `true` | `false` |
| `CJKSearch`, `IntegratedBoards` | 있음 | **구조체에 필드 없음** |
| `AttributeValueMasking`, `ChannelPermissionPolicies`, `PolicySimulation`, `TeamMembershipAccessControl`, `EnableOrgRoleManagement`, `EnableShiftEscapeToMarkAllRead`, `AggregatePluginMetrics`, `SessionAttributes`, `DiscoverableChannels`, `EnableLexicalEditor` | 없음 | 있음 |

이번 커밋 범위를 넘어서므로 손대지 않았다. 파일 주석이 명시한 계약(*"Should be based only
from the generated default config from ./server via `make config-reset`"*)을 지키려면 별도
작업으로 블록 전체를 우리 서버 기준으로 다시 생성해야 한다.

**값 셋은 반대로 upstream 쪽이 옳아서 받았다.** upstream이 자기 서버 기준으로 고친 값 중
셋은 **우리 서버 기본값과도 일치**했다 — 우리 파일이 낡았던 것이다.

| 값 | 고치기 전 | 우리 서버 `SetDefaults()` |
|---|---|---|
| `PasswordSettings.MinimumLength` | 14 | **8** (`config.go:1783`) |
| `ServiceSettings.AllowedUntrustedInternalConnections` | `'localhost,127.0.0.1'` | **`''`** (`config.go:564`) |
| `ElasticsearchSettings.EnableSearchPublicChannelsWithoutMembership` | `false` | **`true`** (`config.go:3403`) |

`AllowedUntrustedInternalConnections`는 기본값에서 빠지면 테스트가 깨지므로 upstream처럼
onPrem 오버라이드(`'localhost 127.0.0.1'`)로 되살렸다.

**버린 값 하나 더 — `EmailSettings.FeedbackName`.** upstream은 onPrem 오버라이드로
`'Mattermost'`를 넣지만 리브랜드 대상 문자열이고, 우리 서버 기본값은 `''`이라 그대로 뒀다.
`FeedbackName`을 검증하는 스펙은 `notifications/system_console.spec.ts` 하나뿐이고
자기 값(`'Mattermost Test Team'`)을 직접 설정한다.

**차이를 없앨 조건.** (1) upstream의 워크플로 계보를 다시 맞추면 1이 해소된다.
(2) ABAC 스펙 계보를 반영하면 2·3이 함께 해소된다. (3) `make config-reset` 기반으로
`FeatureFlags` 블록을 재생성하면 4가 해소된다 — 이건 upstream과 무관한 우리 숙제다.

---

## ABAC 플래그 기본 활성 — 다섯 중 넷만 뒤집었다

**무엇을 했나.** upstream `939afca4`([MM-69528], #37265)는 ABAC 하위 기능 플래그 **다섯**을
기본 활성으로 뒤집는다. 우리는 **넷만** 받았다.

| 플래그 | 우리 기본값 | 상태 |
|---|---|---|
| `AttributeValueMasking` | `true` | 받음 |
| `PermissionPolicies` | `true` | 받음 (우산 플래그) |
| `ChannelPermissionPolicies` | `true` | 받음 |
| `PolicySimulation` | `true` | 받음 |
| **`PropertyFieldRank`** | — | **필드 자체가 없다** |

`PropertyFieldRank`는 제외한 property v2 계보(`48f2fd08` → `9f1fe90b`) 소산이다. 같은 이유로
`da70dcce`(Mattermost Blocks) adapt에서도 이 필드를 뺐다 — 위 항목 1번과 같은 줄이다.
**세 번째로 만난 자리다.**

**그래서 셋을 버렸다.**

1. `feature_flags.go`의 `f.PropertyFieldRank = true`. 없는 필드에 대입하면 컴파일이 깨진다.
2. `server/channels/app/property_field.go`의 `rankPropertyFieldGate` 주석 수정
   (*"which is the default"* 구절 삭제). 우리 파일은 upstream 부모와 **42/385줄** 다르고
   그 함수가 아예 없다 — `propertyFieldOptionsEqual`, `propertyFieldBroadcastParams`,
   `publishPropertyFieldEvent`도 마찬가지다. 3-way 머지가 블록 전체를 되살리려 해 충돌했고
   HEAD 쪽으로 풀었다.
3. `feature_flags_test.go`에 새로 들어온 `TestFeatureFlagsSetDefaults_PropertyFieldRank`.
   테스트 파일은 자동 병합돼 이 함수가 딸려 들어왔고 `flags.PropertyFieldRank`를 참조하므로
   제거했다.

**테스트 파일 둘은 갈라져 있는데도 자동 병합됐다.** `app/access_control_test.go`가 upstream
부모와 **59/182줄** 다른데도 충돌이 없었다 — upstream이 손대는 함수 여섯
(`TestCreateOrUpdateAccessControlPolicy`, `TestDeleteAccessControlPolicy`,
`TestHasPermissionToFileAction`, `TestPublishChannelPolicyEnforcedUpdateHydratesBroadcastPayload`,
`TestUpdateAccessControlPoliciesActive_MaskingGuard`,
`TestMaskPolicyExpressions_FailClosedUsesDenyAllSentinel`)이 우리 파일에 전부 있었기 때문이다.
`api4/access_control_test.go`는 우리 것이 부모와 동일해 그대로 붙었다.

**blast radius를 커밋 전에 실측했다.** 플래그만 뒤집고 돌린 결과:

| 패키지 | 플립만 | upstream 테스트 패치 적용 후 |
|---|---|---|
| `public/model` | 2건 실패 | 0건 |
| `channels/api4` | **20개 서브테스트 실패** | **0건** |
| `channels/app` | 1건 실패 | 0건 |

api4 실패에는 **우리 팀 ABAC 계보 테스트**가 셋 끼어 있었다 —
`TestCreateAccessControlPolicyTeamAdmin`, `TestGetAccessControlPolicyTeamAdmin`,
`TestDeleteAccessControlPolicyTeamAdmin`(자체 커밋 `530f684f`·`cd7d9c32` 계보). 이들도 같은
파일의 `setupTeamAdminABAC` 헬퍼를 공유해서, upstream이 그 헬퍼에 마스킹 끄기와
`SetReadOnlyFF(false)`를 넣자 함께 풀렸다. **우리 팀 ABAC 테스트가 upstream 헬퍼에 묶여 있다는
뜻이므로, 앞으로 그 헬퍼를 건드리는 upstream 커밋은 우리 테스트에도 직접 영향을 준다.**

**동작 영향은 라이선스가 완충한다.** 넷 다 Enterprise Advanced 라이선스 게이트 뒤에 있다
(테스트가 `model.NewTestLicenseSKU(model.LicenseShortSkuEnterpriseAdvanced)`를 심어야 경로가
열린다). 플래그는 허용 층이고 라이선스가 문지기다. 다만 라이선스가 있는 환경에서는
`AttributeValueMasking`이 켜지면서 **마스킹된 값을 가진 호출자의 정책 비활성화를 막는 가드**가
살아난다 — 관리자가 체감하는 변화다.

**차이를 없앨 조건.** property v2 계보를 도입하면 `PropertyFieldRank` 필드와
`rankPropertyFieldGate`가 함께 들어와 셋이 한꺼번에 해소된다. 그때 upstream 형태로 되돌리면 된다.

---

## 공유 채널 플래그 제거 — 충돌 넷이 전부 우리 자체 변경에서 왔다

**무엇을 했나.** upstream `9e3d8efc`(#37154)가 공유 채널 플래그 셋
(`EnableRemoteClusterService`, `EnableSharedChannelsPlugins`,
`EnableSharedChannelsMemberSync`)을 제거한다. 32파일 +76/−452를 그대로 받았고,
충돌 넷만 우리 형태에 맞춰 풀었다. **버린 upstream 코드는 없다** — 네 충돌 모두
"우리 이름/프로퍼티 vs upstream 이름/프로퍼티"였지 기능 취사선택이 아니다.

| 파일 | 우리가 지킨 것 | 왜 충돌했나 |
|---|---|---|
| `advanced_text_editor.tsx` | `lexicalEditorRef` 이름, `useOrientationHandler` 호출 | Lexical 에디터 계보(`9fae0052`)에서 `textboxRef`를 개명했다. upstream 쪽의 `wysiwygRef`는 제외한 TipTap 커밋(`0fa2713b`) 소산이라 받지 않았다 |
| `use_plugin_items.tsx` | `LexicalTextEditorHandle` 타입 임포트 | 같은 계보. upstream은 `TextboxClass`를 쓴다 |
| `channel_header/index.ts` | `showBotMessages` 프로퍼티, `getMyChannelAutotranslation` 이름 | autotranslation 선택자 개명 미반영 |
| `channel_header_menu.tsx` | `getChannelAutotranslation` 이름 | 〃 |

**autotranslation 선택자 이름은 이제 네 번째로 만난 줄이다.** upstream의
`isChannelAutotranslated` → `isMyChannelAutotranslated` 개명 커밋이 미반영이라
계속 우리 이름을 지키고 있다 — 위 "Mattermost Blocks" 항목 3번과 같은 지점이고,
`7bbb063b9a`(MM-69172) → `da70dcce`(Blocks) → 이번이 세 번째·네 번째다.
**그 개명 커밋을 반영하면 한꺼번에 정리된다.**

**동작 영향은 커넥티드 워크스페이스를 켤 때만 드러난다.**

| 플래그 | 우리 기본값 | 제거 전 실제 동작 | 제거 후 |
|---|---|---|---|
| `EnableSharedChannelsPlugins` | `true` | 훅이 `!channel.shared \|\| flag`라 항상 true | 변화 없음 |
| `EnableSharedChannelsMemberSync` | `false` | 멤버 동기화가 **항상 꺼짐** | 원격 클러스터 서비스 유무로만 판정 |
| `EnableRemoteClusterService` | `false` | 관리자가 설정을 켜도 클라이언트엔 **항상 "false"** | `ConnectedWorkspacesSettings`를 그대로 따름 |

뒤 둘은 `ConnectedWorkspacesSettings.EnableSharedChannels`와
`EnableRemoteClusterService`가 모두 기본 `false`라(`config.go:1270`·`1274`)
관리자가 커넥티드 워크스페이스를 켜지 않는 한 잠들어 있다. 켠다면 **설정이 실제로
작동하는 쪽이 옳고**, 그것이 이 커밋의 목적이다.

---

## 권한 정책 편집기 — 랭크 연산자 테스트 넷을 버렸다

**무엇을 했나.** upstream `be8f7fe0`(#37267)은 권한 정책 규칙 편집기가 들고 있던
낡은 `isSimpleExpression` 로컬 복사본을 지우고 공유 헬퍼를 쓰게 한다. 소스 수정은
그대로 받고, **랭크 연산자를 검증하는 테스트 넷을 제거**했다.

- `opens a ranked-operator rule in Simple mode (MM-69527)`
- 표 케이스 셋: `ranked is at most (<=)`, `ranked greater than (>)`,
  `ranked less than (<)`

**왜 버렸나.** 우리 `access_control/editors/shared.tsx`가 upstream 대비 **44줄
부족한데 그게 전부 랭크 계보**다.

| 지점 | upstream | 우리 |
|---|---|---|
| `OPERATOR_CONFIG` | `IS_EXACTLY`·`IS_AT_LEAST`·`IS_GREATER_THAN`·`IS_AT_MOST`·`IS_LESS_THAN` 있음 | **없음** |
| `isSimpleCondition` 첫 정규식 | `(==\|!=\|>=\|<=\|>\|<)` | `(==\|!=)` |

그래서 랭크 표현식(`user.attributes.level >= "Senior"`)이 우리에게서 Advanced
모드로 열리는 것은 **버그가 아니라 정상 동작**이다. 제외한 property v2 /
`PropertyFieldRank` 계보와 같은 뿌리이며, 위 "ABAC 플래그 기본 활성" 항목에 이어
이 격차를 **네 번째**로 만났다.

**랭크 없이도 이 수정은 실익이 있다.** 로컬 복사본이 못 잡던 괄호 multiselect
"has any of" OR 그룹을 우리 공유 헬퍼의 `isMultiselectOrGroup`이 처리하고, 해당
테스트가 통과한다. 로컬 복사본에 있던 `((\[.*?\])||['"]...)` 빈 대안 오타도 함께
사라진다 — 공유 헬퍼 ⊇ 로컬 복사본이고 랭크만 빠진다. 제거 전 12/16이었고
실패 4건이 전부 랭크였다. 제거 후 12/12.

**`AccessControlSettings` 필드 둘도 같이 걸렸다.** upstream이 새로 넣은 테스트가
`accessControlSettings` 리터럴에 `TrustProxyDeviceIdentityHeader`와
`EnforceDeviceIDConsistency`를 심는데, 우리 `AccessControlSettings` 타입에는 **둘 다
없다** — 위 "ABAC 플래그 기본 활성" 항목에서 버린 것과 같은 필드다. jest는 통과하지만
`npm run check-types`가 TS2353으로 잡는다(`permission_policy_details.test.tsx(47,9)`).
두 줄을 지워 기준선 29건을 유지했다. **jest 통과만으로는 이 부류를 못 걸러낸다 —
adapt 후 반드시 check-types를 함께 돌려야 한다.**

**차이를 없앨 조건.** property v2 / 랭크 속성 계보를 도입하면 `shared.tsx`의 44줄이
들어오고, 그때 이 테스트 넷을 upstream 형태로 되살리면 된다. 같은 도입으로
`PropertyFieldRank` 플래그와 `rankPropertyFieldGate`도 함께 해소된다.
`TrustProxyDeviceIdentityHeader`·`EnforceDeviceIDConsistency`가 들어오면 위 테스트
리터럴도 upstream 형태로 되돌린다.

---

## 플러그인 공개 API — 모달은 받고 에디터 공개는 뺐다

**무엇을 했나.** upstream `379959ba`(#37339)는 squash 커밋 하나에 두 기능을 담았다.

| 부분 | 내용 | 처리 |
|---|---|---|
| 모달 공개 (#37339 본체) | `window.WebappUtils.modals.openModalById`·`canOpenModalId`, 허용 목록 모달 5개(`user_settings`·`invitation`·`team_settings`·`team_members`·`leave_team`), 빌드 시 props 계약 가드 | **반영** |
| suggestion 타입 이동 | `SuggestionResults`·`ProviderResults` 등을 `@mattermost/shared/types/global/suggestions.ts`로 옮기고 `suggestion_results.ts`는 re-export | **반영** |
| 에디터 공개 (#37514, MM-69774) | `window.WebappUtils.editor` — WYSIWYG 에디터·FormattingBar·SuggestionList·자동완성 provider 넷 | **제외** |

제외한 파일과 줄:

- `webapp/channels/src/plugins/published_editor.ts` (95줄) — 파일째 뺐다
- `webapp/channels/src/plugins/published_editor.test.tsx` (129줄) — 파일째 뺐다
- `webapp/platform/shared/src/types/global/editor.ts` (135줄) — 파일째 뺐다
- `webapp/channels/src/plugins/export.ts` — `PublishedEditorUtils` import, `publishedEditorUtils` import,
  `WindowWithLibraries.WebappUtils.editor` 필드, `window.WebappUtils.editor` 값 네 줄
- `webapp/platform/shared/src/types/global/index.ts` — `./editor` import·re-export,
  `WindowShared.WebappUtils.editor` 필드 세 줄

원본은 `git show 379959ba -- <경로>`로 언제든 꺼낼 수 있다.

**왜 뺐나.** `published_editor.ts`가
`components/advanced_text_editor/wysiwyg_editor/wysiwyg_editor`를 import하고 그
`WysiwygEditorHandle` 타입으로 빌드 가드를 건다. 이 파일은 upstream `0fa2713b`(MM-67755,
Tiptap WYSIWYG, #36143)가 만들었는데 **우리는 그 커밋을 제외했다** — 메시지 작성창
에디터를 Lexical(`components/lexical_editor/`)로 확정했기 때문이다(ledger 제외 부록 참조).
FormattingBar도 upstream은 `forwardRef`로 `FormattingBarHandle`(`openLinkPopover`)을
노출하지만 우리 `formatting_bar.tsx`에는 handle이 없다. merge-tree는 새 파일 추가라
CLEAN으로 나왔지만 그대로 받으면 webapp 빌드가 깨진다.

**외부 영향.** `window.WebappUtils.editor`를 쓰는 upstream 플러그인은 우리 서버에서
해당 기능이 동작하지 않는다(`undefined` 접근). `canOpenModalId`처럼 기능 탐지 함수가 없으니
플러그인 쪽은 `window.WebappUtils.editor` 존재 여부로 확인해야 한다. 모달 공개는 영향 없다.

**검증.** 반영 후 `npx tsc -b`(channels) 오류가 기준선(직전 커밋, 같은 디렉터리)과 29건
동일 목록 — 모달 계약 가드 성립. jest `export.test`·`published_modals.test`·
`components/suggestion` 통과. suggestion 실패 2건
(`AtMentionProvider should suggest for "@h"`, `SuggestionBox should reset selection…`)은
변경 전 HEAD에서도 똑같이 실패하는 기준선이다.

**되살릴 때.** 두 갈래가 있다.

1. **일부는 Tiptap 없이 바로 가능하다.** provider 넷(`AtMentionProvider`·`ChannelMentionProvider`·
   `CommandProvider`·`EmoticonProvider`)과 `components/suggestion/suggestion_list.tsx`는 우리
   트리에 있다. `editor.ts`의 `SuggestionListProps`·provider 생성자 타입이 우리 실제
   시그니처와 맞는지만 확인하면 `editor.providers`·`editor.SuggestionList`는 먼저 공개할 수 있다.
2. **`WysiwygEditor`·`FormattingBar` 공개는 Lexical 대응 설계가 필요하다.** upstream 계약
   (`PublishedWysiwygEditorHandle`: `insertText`·`focus`·`blur`·`getInputBox`,
   `PublishedFormattingBarHandle`: `openLinkPopover`, `WysiwygEditorProps`의
   `value`·`onChange(markdown)`·`onSubmit`·`channelId`…)을 Lexical 에디터로 구현할지
   정해야 한다. upstream 반영이 아니라 자체 기능이므로 brainstorming → `/speckit-specify`로
   시작한다. 계약 타입을 upstream과 같게 맞추면 upstream 플러그인이 그대로 붙는다.

이후 upstream이 `published_editor.ts`나 `types/global/editor.ts`를 고치는 커밋은
modify/delete 충돌로 나타난다 — 이 항목을 근거로 같은 판단(제외 또는 위 설계 후 수용)을 한다.

**후속 반영.** upstream `9a8021b5`(MM-69812, #37515)가 `webapp/AGENTS.md`에 공개 API 규칙을
더했다. 받으면서 `window.WebappUtils.editor` 항목만 "okrbest에는 공개하지 않음"으로 바꿨다 —
에이전트가 없는 `published_editor.ts`를 찾지 않게 한다. 에디터 공개를 되살리면 이 줄도 upstream
원문으로 돌린다.

---

## `AccessControlSettings` — 세션 속성 필드 둘이 없다

**무엇을 했나.** upstream `8d10e91d`(MM-69798, #37519)는 `AccessControlSettings`에
`EnableChannelPolicyIndicators`(기본 `true`)를 넣는다. 끄면 채널 멤버 RHS·초대 모달이 정책
속성 태그를 숨기고, `GET /channels/{id}/access_control/attributes`도 빈 `{}`를 돌려준다.
기능은 **그대로** 받았다. 충돌 7파일을 풀면서 upstream 문맥에 있던 두 필드를 뺐다.

**빠진 두 필드.**

| 필드 | 태그 | 기본값 | 하는 일 (upstream) |
|---|---|---|---|
| `TrustProxyDeviceIdentityHeader` | `access:"write_restrictable,cloud_restrictable"` | `false` | 켜면 mTLS 리버스 프록시가 넣은 `X-Mattermost-Session-Attribute-Device-Id` 헤더로 **TLS device ID** 세션 속성을 채운다 |
| `EnforceDeviceIDConsistency` | `access:"write_restrictable,cloud_restrictable"` | `false` | 켜면 세션에 캐시된 기기 ID와 들어온 기기 ID가 다를 때 막는다 |

**왜 없나.** 두 필드는 upstream `684ddb32`(Session Attributes MVF - Server-work, #36934)가
들여왔고, **우리는 그 커밋을 제외했다**(ledger 제외 부록 — property 시스템 v2 부재,
48파일 +2153 규모의 신규 개발). 읽는 쪽 코드 `server/channels/app/session_attributes.go`도
우리 트리에 없다. 필드만 넣으면 아무도 읽지 않는 설정이 콘솔에 생긴다.

**이 격차를 만난 자리.** `020de7a6`(ABAC 플래그 기본 활성), `469e1e26`(권한 정책 편집기 —
테스트 리터럴 두 줄 삭제, `okrbest:` 주석 남김)에 이어 이번이 세 번째다. 앞으로도
`AccessControlSettings` 끝에 필드를 붙이는 upstream 커밋은 **같은 자리에서 같은 모양으로**
충돌한다. 풀이는 늘 같다 — 새 필드는 받고 두 필드 줄만 뺀다.

**이번에 뺀 자리 (7파일).**

| 파일 | 뺀 것 |
|---|---|
| `server/public/model/config.go` | 구조체 필드 둘 + `SetDefaults()`의 `nil` 기본값 블록 둘 |
| `webapp/platform/types/src/config.ts` | `AccessControlSettings` 타입 필드 둘 |
| `e2e-tests/playwright/lib/src/server/default_config.ts` | 기본 설정 리터럴 두 줄 |
| `webapp/.../access_control/policy_details/policy_details.test.tsx` | 픽스처 두 줄 |
| `webapp/.../permission_policies/policy_details/permission_policy_details.test.tsx` | 픽스처 두 줄 (`469e1e26` 때 이미 빠져 있음, `okrbest:` 주석 있음) |
| `webapp/.../team_settings/team_access_policies_tab/team_access_policies_tab.test.tsx` | 픽스처 두 줄 |
| `webapp/.../team_settings/team_access_policies_tab/team_policy_editor.test.tsx` | 픽스처 두 줄 |

**검증.** server: `go build ./...` 성공, `TestGetChannelAccessControlAttributes` 서브테스트 2개
·`config` `TestGetClientConfig`·`public/model` Config 테스트 통과. webapp: `tsc -b` 오류가
기준선 29건과 동일 목록. 관련 jest 14스위트 통과. 같은 실행에서 실패한
`selectors/entities/users.test.ts`·`channels.test.ts` 7건은 직전 커밋에서 똑같이 실패하는
기준선이다.

**되살릴 때 — 체크리스트.** 세션 속성 기능을 도입하기로 하면(Session Attributes MVF 계보,
선행으로 property 시스템 v2 `48f2fd08` 계보가 필요하다) 아래를 upstream 형태로 되돌린다.
`git grep -l -E "TrustProxyDeviceIdentityHeader|EnforceDeviceIDConsistency" upstream-master`가
upstream의 전체 사용처를 준다(현재 11파일).

1. **설정 정의** — `server/public/model/config.go` 구조체 필드 둘(태그 포함)과 `SetDefaults()`
   블록 둘. 위치는 `EnableChannelPolicyIndicators` **바로 아래**(upstream 순서).
2. **타입** — `webapp/platform/types/src/config.ts`의 `AccessControlSettings`.
3. **e2e 기본값** — `e2e-tests/playwright/lib/src/server/default_config.ts` (둘 다 `false`).
4. **테스트 픽스처 넷** — 위 표의 테스트 4파일. `permission_policy_details.test.tsx`의
   `okrbest:` 주석도 함께 지운다.
5. **기능 코드** — `server/channels/app/session_attributes.go`(+테스트), `server/channels/api4/user_test.go`.
   이건 필드만이 아니라 세션 속성 기능 전체를 들여올 때 딸려 온다.
6. **시스템 콘솔** — `admin_definition.tsx`의 토글 둘. upstream은
   `FeatureFlags.SessionAttributes`가 꺼져 있거나 Enterprise Advanced 미만이면 숨긴다.
   i18n 키 넷(`admin.accesscontrol.trustProxyDeviceIdentityHeader.title`·`.desc`,
   `admin.accesscontrol.enforceDeviceIdConsistency.title`·`.desc` — `Id` 대소문자 주의)을
   en·ko 양쪽에 넣는다.

1~4만 먼저 넣는 것은 권하지 않는다 — 읽는 코드 없이 설정만 생긴다. 5·6과 함께 넣는다.

---

## Playwright 이관 스펙 — 받았지만 우리 포크에서 돌지 않는다

**무엇을 했나.** upstream `f110574b`(#37533)는 Cypress 테스트 셋을 Playwright로 옮긴다.
MM-T1434(서식 없이 붙여넣기)와 MM-T4023·T1987(마켓플레이스 플러그인 설치·설정·제거)이다.
POM 헬퍼(`pasteHtml`, 마켓플레이스·플러그인 관리 POM)와 Cypress 대기 한 줄도 딸려 온다.
`system_console.ts` 충돌 두 곳은 문맥 충돌이라, upstream 문맥에 있던 두 줄을 빼고 받았다.

| 뺀 것 | 출처 (제외한 커밋) |
|---|---|
| `import BoardAttributes ...` | `076370e6` Board Attributes 화면 (property v2 계보) |
| `gotoNotificationsSettings()` | `b052f346` E2E fullyParallel 전면 개편 |

**왜 돌지 않나.** 제품 코드 결함이 아니라 테스트 기반이 포크와 어긋나서다.

1. **공통 장벽.** 두 스펙 모두 `channelsPage.toBeVisible()`로 시작한다. 이 헬퍼는
   `post_create.ts`에서 `getByTestId('post_textbox')`를 기다린다. 우리 입력창은 자체
   `9fae005295`(Lexical WYSIWYG 에디터 통합, #189)의 contenteditable이고 `id`만 내보낸다.
   같은 세션에 받은 `5bae85c9`(#37530, 교차 팀 검색 스펙)도 여기서 멈춘다.
2. **T1434는 전제가 다르다.** upstream은 textarea에 붙여넣은 HTML 표가 마크다운 텍스트
   (`| foo | bar |`)가 되는지 `toHaveValue`로 본다. 우리는
   `lexical_editor/plugins/markdown_paste_plugin.tsx`가 Lexical 표 노드로 바꾼다.
   contenteditable에는 value가 없다. testid를 달아도 이 스펙은 통과하지 못한다.
3. **T4023·T1987은 1만 넘으면 된다.** 제목 문구 차이가 두 번째 장벽이었는데 아래 복원으로
   풀었다. 원격 마켓플레이스에서 실제로 내려받으므로 인터넷이 필요하다.

**받은 이유.** Cypress 레이스 수정은 바로 유효하다. POM은 뒤따르는 upstream 이관 커밋의
토대다. 빼면 그 커밋들이 연쇄로 충돌한다.

**되살릴 때.** Lexical 에디터에 `data-testid`(`post_textbox`/`reply_textbox`)를 달고
`post_create.ts`의 입력 헬퍼를 contenteditable에 맞추는 별도 과제가 먼저다. T1434는 그
뒤에도 우리 붙여넣기 결과(Lexical 표)에 맞게 기대값을 다시 써야 한다.

### 분석 중 찾은 것 — db55f9fa43 문구 누락

`plugin_management.tsx`가 upstream과 리브랜드 외에 두 줄이 달랐다. 둘 다 upstream
`db55f9fa43`(MM-66653, i18n 추출을 mmjstool에서 @formatjs/cli로 이관, #34498)이 고친 줄이다.

| 키 | 우리 (수정 전) | upstream | 증상 |
|---|---|---|---|
| `admin.plugin.management.title` | `Management` | `Plugin Management` | 영문 제목이 사이드바 메뉴명과 다르다 |
| `admin.plugin.uploadAndPluginDisabledDesc` | `**Enable Plugins**` | `<strong>` + `strong` 렌더러 | 영문 화면에 별표가 그대로 보인다. ko.json은 이미 `<strong>`을 써서 렌더러 부재로 태그가 깨진다 |

`ad603577`로 두 줄을 upstream 형태로 되돌렸다. 키는 그대로라 ko.json은 건드리지 않았다.

**제외한 것을 되살린 것인가 — 아니다.** db55f9fa43은 제외 부록에 없다. 자체 spec
`specs/003-i18n-formatjs-migration`으로 재구현해 **반영됨**으로 차감됐다. 다만 그 spec은
범위를 도구 교체로 한정했다(`spec.md` "번역 내용(문구 자체의 의미) 변경을 목적으로 하지
않으며"). 그래서 upstream 커밋이 함께 고친 영문 문구 정합화가 넘어오지 않았다. 그 뒤
`f0c6b474ea`(en.json 재추출)가 소스 기준으로 en.json을 다시 만들면서 옛 문구가 en.json에도
굳었다. 이번 복원은 **spec 003이 범위에서 뺀 부분을 필요한 곳만 가져온 것**이다. 복원 커밋
본문은 `Upstream:`이 아닌 `Reference:`로 적어 ledger 차감에 끼지 않게 했다.

**같은 유형의 앞선 처리.**

| 커밋 | 처리 |
|---|---|
| `5c8daf5dba` | SSO 체험판 카드 문구 복원 |
| `93ff1a8877` | `setIntl`/`IntlCapture` 복원 (문구가 아닌 코드 누락) |
| `684c8fc154` | 복원하지 않고 스냅샷을 우리 문구에 맞춤 ("Enable Group Mention" 등) |
| `5db785e538` | 복원하지 않고 e2e 정규식을 관용화 (채널 헤더 placeholder) |

**남은 과제.** db55f9fa43은 232파일짜리다. 다른 파일에도 같은 누락이 남았을 수 있다.
upstream이 이 커밋에서 바꾼 `defaultMessage` 중 우리 소스에 옛 값으로 남은 것을 전수
점검하는 일은 sync 범위 밖의 별도 과제다. 점검 출발점:
`git show db55f9fa43 -- 'webapp/channels/src/**/*.tsx' | grep "^-.*defaultMessage"`로 옛 값을
뽑아 우리 트리에서 `git grep -F`한다. 복원 시에는 en.json 값을 함께 바꾸고, ko.json 번역이
새 영문과 맞는지 본다.

---

## 팀 ABAC 멤버십 — 120파일을 받으며 7곳을 우리 트리에 맞췄다

**무엇을 했나.** upstream `3a820143`(MM-69100, #37054)은 팀 ABAC의 멤버 동기화 잡과
최종 사용자 화면(팀 설정 멤버십 탭, 초대 모달 안내, 디렉터리 추천 배지, 시스템 콘솔 팀별
정책 패널, 동기화 잡 상세)을 넣는다. 120파일 +11444/-585이고 DB 마이그레이션은 없다.
뿌리 `46417611`(팀 ABAC 백엔드)을 `cd7d9c322b`로 이미 adapt했으므로 같은 계보로 받았다.

**비활성 조건.** `46417611`과 같다. 정책 평가 엔진이 비공개 모듈
`github.com/mattermost/enterprise/access_control`에만 있고, 팀 ABAC 표면 전체가
`TeamMembershipAccessControlEnabled()` 3중 게이트(기능 스위치 기본 false, Enterprise Advanced
라이선스, `EnableAttributeBasedAccessControl`) 뒤에 있다. ledger 비공개 모듈 표에 기록했다.

**게이트 밖에서 모든 사용자에게 바뀐 것.**

| 화면 | 전 | 후 |
|---|---|---|
| 팀 설정 → 접근 탭 | "이 서버 계정이 있는 누구나 가입 허용" 체크박스 | "공개 팀 / 비공개 팀" 카드(`PublicPrivateSelector`). 저장 값은 그대로 `allow_open_invite` |
| 같은 탭의 허용 도메인 | 항상 표시 | 그룹 동기화 팀에서는 숨김 |
| 설정 모달 저장 버튼(`widgets/modals/components/save_changes_panel.tsx`) | 즉시 반응 | 저장 중 스피너, 중복 클릭 방지 |

### 우리 트리에 맞춘 7곳

| # | 위치 | upstream | 우리 | 이유 |
|---|---|---|---|---|
| 1 | `server/channels/api4/job.go` | policy_id 잡 필터 조건에 `JobTypeAccessControlTeamSync` 추가(2줄) | **버림** | 대상 블록이 우리에게 없다 — 아래 절 참조 |
| 2 | `server/public/model/post.go` | 상수 블록에 새 타입 2개 + `PostTypeCard` | 새 타입 2개만 | `PostTypeCard`는 우리 트리에 없는 상수 |
| 3 | import 6곳(`team_details.tsx`, `team_level_access_rules.tsx`(+test), `team_membership_tab.tsx`(+test), `policy_details.tsx`) | `@mattermost/types/properties_user` | `@mattermost/types/properties` | 그 파일은 제외한 `076370e6`(Board Attributes, property v2 계보)이 만든다. 같은 `UserPropertyField` 타입이 우리 쪽에 있다 |
| 4 | 테스트 픽스처 2곳(`team_level_access_rules.test.tsx`, `team_membership_tab.test.tsx`) | `created_by`, `updated_by`, `object_type` 필드 | 세 필드 삭제 | property v2 필드라 우리 `PropertyField` 타입에 없다(TS2353) |
| 5 | `team_settings/team_access_tab/open_invite.tsx` | `selected={... Constants.OPEN_CHANNEL ...}` | `as ChannelType` 형변환 | upstream은 제외한 `263b3c11`(MBE 채널 타입 옵션) 계보에서 선택기 prop을 `string`으로 넓혔다. 우리 선택기는 `ChannelType` |
| 6 | `searchable_sync_job_team_list.tsx`(신규) | `defaultMessage='No results for "{text}"'` | `'No results for {text}'` | 같은 id `more_channels.noMore`를 쓰는 우리 기존 두 파일(`searchable_channel_list.tsx`, `searchable_sync_job_channel_list.tsx`)이 따옴표 없는 옛 값이다. db55f9fa43 누락 유형이다(아래 "남은 과제") |
| 7 | `invitation_modal.test.tsx` | 기본 props `searchProfiles: jest.fn()` | `jest.fn().mockResolvedValue({data: []})` | 우리 `users_emails_input.tsx`는 자체 커밋 `968f9ee416`(채널 초대 시 초대 가능 멤버 보이게)로 `defaultOptions={true}`다. 마운트 때 빈 검색어로 디바운스 검색을 예약하고, `undefined`를 돌려주는 모의 객체가 upstream이 새로 넣은 비동기 테스트로 새어 `Cannot read properties of undefined (reading 'then')`로 실패했다. 제품 동작은 그대로 둔다 |

**i18n.** en.json 충돌 3곳은 소스 기준으로 풀었다. `general_tab.openInviteDesc`는 우리 소스
문구("When enabled…")를 유지했고(upstream en은 "When allowed…" — 역시 db55f9fa43 유형),
`select_team.private.icon`은 우리 값 "Private team"을 유지했다. upstream이 en에서 삭제한
`general_tab.openInviteText`·`openInviteTitle`은 ko.json에서도 지웠다(orphaned는 CI 차단).
새 키 약 70개는 번역이 없어 **게이트 밖 접근 탭 문구("Discoverability", "Public Team" 등)가
한국어 화면에 영어로 보인다** — 세션 마감 i18n 후속 목록으로 넘긴다.

### 잡 policy_id 필터 — 제외한 커밋에 섞여 있던 서버 코드

`3a820143`의 `api4/job.go` 변경은 이 한 줄이다.

```go
-	} else if policyID != "" && c.Params.JobType == model.JobTypeAccessControlSync {
+	} else if policyID != "" && (c.Params.JobType == model.JobTypeAccessControlSync || c.Params.JobType == model.JobTypeAccessControlTeamSync) {
```

고칠 블록(`GET /api/v4/jobs/type/{type}?policy_id=` — 시스템 관리자만 정책별로 잡 목록을 걸러
보는 23줄)을 들인 것은 upstream `b052f3463a`(E2E/Playwright: balance shard timing by enabling
fullyParallel in CI, #36054)다. 우리는 그 커밋을 "우리가 돌리지 않는 CI 샤딩 개편"으로 제외했는데,
그 안에 이 서버 기능과 테스트(`api4/job_test.go` +202, `app/job_test.go` +95)가 섞여 있었다.
[[sync-exclude-overbroad-bundled-commits]] 유형의 사례다.

**지금 영향.** 새 웹앱(`getJobsByType(..., policyId)`)이 `policy_id`를 보내도 우리 서버는 무시하고
그 타입의 잡을 거르지 않은 채 돌려준다. 채널 동기화 잡도 이미 같은 상태였다. 팀 ABAC이
비활성이라 사용자 영향은 없다.

**되살릴 때 — 체크리스트.** 팀 ABAC이나 채널 ABAC 동기화 잡 상세를 실제로 쓰게 되면:

1. `b052f3463a`의 `server/channels/api4/job.go` 변경(23줄)을 받는다 — `policyID := r.URL.Query().Get("policy_id")`
   와 `else if` 블록, `sort` import.
2. 같은 커밋의 `api4/job_test.go`·`app/job_test.go` 테스트를 받는다. `app.GetJobsByTypeAndData`는
   우리 트리에 있는지 먼저 확인한다.
3. 그 위에 이 절의 2줄(팀 동기화 타입 추가)을 얹는다.
4. `server/scripts/shard-split.js`는 CI 샤딩용이라 받지 않는다.

### 남은 과제 — `more_channels.noMore`

upstream은 세 파일 모두 `'No results for "{text}"'`(따옴표 포함)다. 우리는 두 기존 파일이 옛 값이라
새 파일도 거기에 맞췄다. 세 파일을 upstream 값으로 올리고 en.json을 함께 바꾸는 일은
"Playwright 이관 스펙" 절의 db55f9fa43 전수 점검 과제에 포함한다.

---

## 이메일 사용자 프로필 잠금 — 직위는 우리 것, 가입 화면은 우리 입력칸에 맞췄다

**무엇을 했나.** upstream `2851af05`(#37458)는 두 기능을 넣는다. (1) `TeamSettings.LockProfileFieldsForEmailUsers`
(`none` 기본 / `name_and_username` / `all`)로 이메일·비밀번호 사용자의 사용자명·이름(`all`이면 별명·직위·
프로필 사진까지)을 잠근다. 시스템 관리자와 `edit_other_users` 권한은 예외, 빈 이름은 한 번 채울 수 있다.
(2) 팀 이메일 초대에 받는 사람의 사용자명·이름·성을 미리 정해 두면(`MemberInvite.Profiles`) 가입 때
그 값이 적용된다. 68파일, DB 마이그레이션 없음.

**켜지는 조건.** 둘 다 `MinimumEnterpriseLicense`와 설정값(`none` 아님)이 필요하다. 시스템 콘솔 드롭다운도
Enterprise 미만에서 숨는다. 라이선스가 없으면 비활성이다.

**게이트 밖에서 바뀐 것.** 시스템 콘솔 → 사용자 상세에서 관리자가 이름·성을 편집할 수 있다. 초대 재발송 잡이
채널 없이 보낸 초대에서 실패하던 버그가 고쳐지고, 오류를 잡 상태에 남긴다. 초대 메일 코드는
`email.InviteEmailData` 구조체로 재구성됐다(동작 동일).

### 우리 트리에 맞춘 곳

| # | 위치 | upstream | 우리 | 이유 |
|---|---|---|---|---|
| 1 | `user_settings/general/user_settings_general.tsx` 직위 섹션 | 편집 가능한 직위 입력 + "관리자가 잠금" 분기 | **우리 조직 역할 읽기 전용 행 유지** | 자체 커밋 `d0074256e6`·`82797fe393`·`d95e975b71`이 직위·부서·직책을 팀 관리자 지정 값으로 바꾸고 편집을 없앴다. 잠글 편집칸이 애초에 없다. 서버의 `position` 잠금 검사(`CheckLockedProfileFields`)는 그대로 받았다 — API로 직위를 바꾸는 경로는 막힌다 |
| 2 | 같은 파일 import | `@mattermost/types/properties_user` | `@mattermost/types/properties` | 제외한 `076370e6` 계보. `supportsOptions` import도 쓰지 않아 뺐다 |
| 3 | `signup/signup.tsx` | 사용자명만 미리 채우고 잠금, 이름은 "…으로 가입합니다" 문구로만 표시 | **우리 이름(필수)·성 입력칸에 미리 지정된 값을 채우고 잠금** | 자체 커밋 `7bfd555b77`이 가입 화면에 이름(필수)·성(선택)·표시 이름(선택) 입력칸을 넣었다. 서버(`app/user.go` `CreateUserWithToken`)는 초대 토큰의 이름을 클라이언트 값보다 우선 적용하므로, 그대로 두면 "홍길동으로 가입합니다"라고 보여 주면서 이름을 다시 필수로 요구하고 입력값은 버려진다. 이름·성을 각각 따로 판단한다(하나만 지정되면 그 칸만 잠김). upstream의 안내 문구 줄은 그대로 둔다 |
| 4 | `signup.test.tsx` | "미리 지정된 사용자명이 이미 쓰이면 잘못된 초대 화면" 테스트 | 우리 필수 이름칸을 채우고 제출 | 채우지 않으면 제출 전 검증에서 멈춰 서버 오류 경로에 닿지 않는다. 우리 동작 확인 테스트 2건 추가 |
| 5 | `admin_console/system_user_detail/system_user_detail.tsx` | 주석 "select/multiselect/rank" | "select/multiselect" | 제외한 `017a7102`(rank 필드 타입). 코드는 upstream 그대로 |
| 6 | `docs/main/*.mdx` 3개 | 설정·초대·프로필 문서 갱신 | 버림 → 2026-11-11 복원(`Upstream-docs` 커밋) | 제외한 문서 사이트 계보(`1d3bbc63`) |

**i18n.** webapp 새 키 23개, server 새 키 15개, 삭제 키 없음. 게이트 밖 문구(사용자 상세의 이름·성 편집 등)는
번역 전까지 영어로 보인다 — 세션 마감 i18n 후속 목록으로 넘긴다.

**다시 볼 때.** upstream이 가입 화면에서 이름 입력을 받게 되거나, 우리가 조직 역할 체계를 바꿔 직위를 다시
사용자 편집으로 돌리면 1·3번을 재검토한다.

---

## ABAC 에디터 플러그인 공개 — 노출은 받고 Session Attributes 계보 셋을 버렸다

**무엇을 했나.** upstream `7bc3bbfd`(#37510)는 ABAC 정책 에디터 둘(`TableEditor`·`CELEditor`)을
`window.Components`에 노출해 플러그인이 쓰게 하고, 두 에디터의 네트워크 호출을 플러그인이 주입으로
갈아끼울 수 있게 한다. 8파일 +419/-16.

**받은 것.** 노출 경로 전체와 주입 훅 7개다.

| 받은 것 | 내용 |
|---|---|
| `plugins/access_control_editors.ts` (신규) | `AccessControlTableEditor`·`AccessControlCELEditor`를 `React.lazy`로 내보낸다 (monaco를 main 번들에서 분리) |
| `plugins/export.ts`·`export.test.ts` | 둘을 `window.Components`에 꽂고 타입 인터페이스에 올린다 |
| `TableEditorProps`·`CELEditorProps` | `export`로 승격 — 플러그인이 타입을 쓸 수 있게 |
| `TableEditorProps.actions.searchUsers?` | 내장 `TestResultsModal`의 사용자 검색을 주입으로 대체 (없으면 기존 redux thunk) |
| `CELEditorActions` (신규) + `actions?` prop | `checkExpression?`·`searchUsers?` 주입. 없으면 `Client4.checkAccessControlExpression`·redux thunk 폴백 |

주입은 전부 옵셔널 가드 폴백이라 **아무도 주입하지 않으면 동작이 이전과 같다.**

**왜 받았나.** 우리 포크는 같은 성격의 `window.Components` 노출을 두 번 받았다 —
`cb551237c5`(MBE Phase 12, 채널 모달 노출)와 `fa49f968f4`(MM-69782, 모달 id 공개). 둘 다
"노출은 받고 제외 계보에 묶인 부분만 떼낸다"는 방식이었고 이 커밋도 같은 틀에 맞는다. ledger가
"소비자 부재"로 제외한 MBE 8a/8b/8c(`263b3c11`·`9f7fdadc`·`c5bead3a`)는 배선 파일이
200~388줄 벌어져 손으로 재구성해야 했던 반면, 이 커밋의 주입 지점은 우리 파일에 제자리로 있었다 —
`cel_editor/editor.tsx`의 176·196·452행, `table_editor.tsx`의 556행.

**소비자는 없다.** upstream 전체 이력을 `git log -S`로 훑으면 `AccessControlTableEditor`·
`AccessControlCELEditor`가 이 커밋 하나에만 나온다. 의도된 소비자는 외부 플러그인이고 우리가
번들하는 플러그인 중 ABAC 정책을 편집하는 것은 없다. 즉 지금은 **쓰이지 않는 확장점**이다.

### 버린 셋

| # | 위치 | upstream | 우리 | 이유 |
|---|---|---|---|---|
| 1 | `cel_editor/editor.tsx` `buildCELSchemas` | `objectType === USER_OBJECT_TYPE` 판정을 `!attr.objectType || ...`로 완화 | 훅 자체를 버림 | 우리 `editor.tsx`에는 `buildCELSchemas`도 `CELUserAttribute` 타입도 없다. Monaco 자동완성 스키마를 `{user: ['attributes'], 'user.attributes': [...]}`로 인라인 구성한다. 그 함수를 넣은 것이 Session Attributes MVF(`684ddb32`, 제외) 계보다 |
| 2 | `table_editor.tsx` `isRowValueValid` | 충돌 해결 시 함께 끼어 오려 함 | 버림 | `OPERATOR_CONFIG[...].type === 'native_method'`와 `isValidYoungerThanDaysValue`에 의존한다. 둘 다 우리 `shared.tsx`에 없다 (native 필드 계보 미반영) |
| 3 | `table_editor_channel_admin.test.tsx` `TableEditor - attribute name collision across namespaces` describe | upstream 부모에 이미 있던 테스트 | 버림 | `UserPropertyField.object_type`과 `attrs.managed`로 user/session 동명 속성을 구분해 `user.session.region` 생성을 검증한다. 우리 `PropertyField`에 `object_type`이 없고 session 네임스페이스 자체가 없다 |

### 새로 쓴 파일

`cel_editor/editor.test.tsx`는 **우리에게 없던 파일**이다. upstream 부모의 42줄이 전부
`buildCELSchemas` 테스트였기 때문이다(그 함수가 우리에게 없으니 파일도 없었다). upstream 206줄에서
주입 테스트 5건만 담아 159줄로 새로 만들었다 — `buildCELSchemas` describe 4건
(`treats attributes without an object type`·`offers only user.attributes`·`adds the user.session
bucket`·`drops names with spaces`)은 제외했다.

### 테스트 mock 조정

`table_editor_channel_admin.test.tsx`의 새 describe에서 두 곳을 우리 타입에 맞췄다.

- import 경로 `@mattermost/types/properties_user` → `@mattermost/types/properties`
  (우리 트리에 `properties_user.ts`가 없다 — 제외한 `076370e6` 계보)
- mock에서 `created_by`·`updated_by`·`object_type` 제거 — 우리 `PropertyField`에 없는 필드다
- `fireEvent` import 불필요 (쓰던 describe를 3번에서 버렸다), `userEvent` 추가

### 공개 API 형태

노출하면 prop 타입이 플러그인 공개 API가 되므로 대조했다. `TableEditorProps`는 이 커밋이 넣는
`searchUsers` 한 줄 빼고 우리와 upstream이 **완전히 동일**하다. `CELEditorProps.userAttributes`는
우리가 `Array<{attribute, values}>`, upstream이 `CELUserAttribute[]`(`objectType?`·`isNative?`가
옵셔널로 더 붙음)인데 옵셔널이라 **구조적으로 호환**된다. 차이는 우리가 session·native 속성을
자동완성에 반영하지 않는 **동작 범위**뿐이다 — 플러그인이 그 두 필드를 채워 넘겨도 우리 에디터는
무시한다.

**다시 볼 때.** Session Attributes MVF(`684ddb32`)를 도입하면 1·3번과 새로 쓴 테스트 파일을
upstream 형태로 되돌린다. native 필드 계보를 받으면 2번의 `isRowValueValid`가 따라온다. 이 확장점을
쓸 플러그인을 우리가 만들게 되면 `CELEditorProps.userAttributes`의 동작 범위 차이를 먼저 메워야 한다.

---

## e2e 플레이크 안정화 — Scheduled Recaps 스펙 하나를 버렸다

**무엇을 했나.** upstream `10b780cb`(#37614)는 서로 무관한 플레이크 둘을 고친다. 5파일 +102/-5.

| 받은 것 | 내용 |
|---|---|
| `cypress/.../upload_files_spec.js` (+7/-5) | 포스트 이미지의 `src`를 읽기 전에 `.image-loading__container`가 사라질 때까지 기다리고 `src`에 `data:`가 없음을 단언한다. 로딩 중 data-URI 플레이스홀더가 실제 이미지와 `file thumbnail` aria-label을 공유해 `content-disposition` 없는 URI를 집던 플레이크 |
| `playwright/lib/src/index.ts` (+1) | `export type {ExtendedFixtures} from './test_fixture';` — 신규 fixture가 쓴다 |
| `playwright/specs/.../ai/ai_bridge_fixture.ts` (+93, 신규) | 서버측 AI bridge mock이 프로세스 전역이라 `PW_WORKERS > 1`에서 테스트가 서로를 덮어쓴다. 교차 프로세스 파일 락(`fs.open(path, 'wx')` 단일 원자적 생성)으로 직렬화하고, 락 대기 시간을 테스트 타임아웃에서 차감하지 않게 `testInfo.setTimeout`으로 보정한다. stale 회수 경로는 **의도적으로 없다** — 파일시스템 원시 연산으로 race-free하게 만들 수 없어서, 누수는 조용한 동시 접근이 아니라 4분 획득 타임아웃으로 드러난다 |
| `playwright/specs/.../ai/recaps.spec.ts` (+3/-1) | `{expect, test}`를 `./ai_bridge_fixture`에서 받도록 교체 |

**왜 받았나.** Cypress 수정은 우리 자체 영역에서 비롯된 플레이크다 — 그 플레이스홀더를 넣은 것이
우리가 반영한 `1344890707`(MM-69174 Fix most layout shift caused by images in posts, #37420)이고
`.image-loading__container`가 `webapp/channels/src/components/size_aware_image.tsx:431`에 있다.
AI bridge 락도 우리에게 유효하다 — 우리 `recaps.spec.ts`가 같은 전역 mock을 쓴다
(`setupRecapBridge` 25·99행, `pw.getAIBridgeMock` 73·156행).

### 버린 것

| 위치 | upstream | 우리 | 이유 |
|---|---|---|---|
| `playwright/specs/.../ai/recaps_scheduled.spec.ts` (+3/-1) | import를 `./ai_bridge_fixture`로 교체 | **파일 자체를 버림** | 그 스펙도, 그것이 import하는 `./recaps_helpers`도 우리 트리에 없다. `25f3a75c`([MM-67163] Scheduled Recaps, #35495)를 **보류성 제외**했기 때문이다 — 113파일 +12168, DB 마이그레이션 7개, 신규 권한 생성물 재생성, 게이트 밖 유출 둘(콘솔 설정 화면이 기능 스위치와 무관하게 노출, 기존 수동 요약에 한도 신설) |

merge-tree가 이 파일을 **modify/delete** 충돌로 냈다. "upstream 채택"으로 풀면 보류 제외한 기능의
스펙이 들어오고 그것이 import하는 `./recaps_helpers`가 없어 즉시 깨진다.

### `recaps.spec.ts`를 우리 형태로 유지했다

우리 파일은 **594줄 자체 버전**이고 upstream은 717줄이다. 차이는 헬퍼의 위치다 — 우리는
`setupRecapBridge`를 파일 안(469행)에 직접 정의하고, upstream은 `./recaps_helpers`에서
`createChannelWithManyPosts`·`createRecapAndWaitForStatus`·`createUnreadChannelFixture`·
`markAllCurrentChannelsRead`·`setupRecapBridge`·`waitForRecapStatus`·`waitForRecordedRequestCount`
일곱 개를 import한다. 그 헬퍼 파일이 우리에게 없으므로 import 교체는 `{expect, test}` 한 줄만
적용하고 `@mattermost/client`·`@mattermost/types/channels`·`PlaywrightExtended` 타입 import는
우리 것을 유지했다(import/order 규칙에 맞춰 `@mattermost/*` 그룹 뒤 빈 줄, 그다음 상대 경로).

### 우리 CI는 이 테스트를 돌리지 않는다

워크플로 실측 — 실제 브라우저 실행(`e2e-tests-ci.yml`·`e2e-fulltests-ci.yml`)은 Argo Events
트리거와 `workflow_dispatch`로만 돌고 PR에서 돌지 않는다. PR이 트리거하는 것은
`e2e-tests-check.yml`(경로 `e2e-tests/**`)뿐이고 이건 타입·린트 검사다. 따라서 이 반영의 실효는
CI 신호가 아니라 (1) 디버전스 감소 — 이 영역 후속 커밋의 충돌을 줄인다, (2) 로컬·수동 e2e
실행 시의 정확성이다. 같은 성격의 선례가 `097a9330` 항목("Playwright 이관 스펙 — 받았지만
우리 포크에서 돌지 않는다")이다.

### 검증 중 발견 — playwright tsc 기준선 수치가 잘못 쓰여 왔다

`@mattermost/playwright-lib`는 `package.json`의 `types: "dist/index.d.ts"`로 해석된다.
`lib/dist`는 **gitignore된 미추적 빌드 산출물**(`e2e-tests/playwright/.gitignore:15`)이라
로컬이 낡으면 `lib/src`의 변경이 타입 검사에 반영되지 않고 **오류가 대량으로 부풀려진다**.
낡은 dist로 재면 333건, `cd lib && npm run build` 후 재면 **10건**이다. 10건에 CI `check` 잡을
떨어뜨리는 `display_name_in_selector.spec.ts`의 `managed` 오류 2건이 포함돼 있어 이쪽이
CI와 일치하는 값이다.

**후속 작업 시 주의** — `e2e-tests/playwright`에서 tsc로 기준선을 잴 때는 반드시
`cd lib && npm run build`를 먼저 돌린다. 2026-10-02 이전 세션 보고에 적힌 "playwright tsc
기준선 333건"은 이 이유로 틀린 수치다(결론 자체는 영향 없음 — 접촉 파일 오류 0건은 동일).

**다시 볼 때.** 운영에서 AI Recaps(`EnableAIRecaps`)를 켜기로 해 `25f3a75c`를 반영하면
`recaps_scheduled.spec.ts`와 `recaps_helpers.ts`가 들어오고, 그때 이 커밋의 버린 hunk
(import 교체 한 줄)도 함께 적용한다. 그 시점에 우리 `recaps.spec.ts`의 인라인 헬퍼를
`recaps_helpers.ts`로 옮겨 upstream 형태에 맞출지도 함께 정한다.

---

## 포스트 편집 초안 버그 — 수정은 받았고 테스트는 Lexical 하네스에 막힌다

**무엇을 했나.** upstream `0fed2262`(#37658)는 기존 포스트를 편집할 때 공유
`AdvancedTextEditor`가 작성창과 같은 draft 저장 파이프라인을 타서, unmount / `beforeunload`에
`updateDraft`를 `show: true` + 서버 동기화로 호출해 **실제 채널/스레드 draft를 만들던 버그**를
고친다. 그 draft가 웹소켓으로 돌아와 drafts UI에 유령 항목으로 나타났다. `handleDraftChange`의
`options.show` 분기 앞에 편집 모드 가드를 넣어 편집 내용은 로컬(`edit_draft_*` 키)에만 저장한다.

**이 버그가 우리 트리에 실재했다.** 재현 조건 셋을 실측했다 — (1) 우리 `handleDraftChange`
(227–268행)에 `isInEditMode` 가드가 없었다, (2) `edit_post.tsx:39`가 공유 에디터에
`isInEditMode={true}`를 넘긴다, (3) `AllowSyncedDrafts`가 `server/public/model/config.go:488`에
있고 기본값이 `true`(1018행 `new(true)`)다.

**수정 전후 실측.** 프로덕션 훅을 넣고/빼며 `updateDraft` 호출 인자를 찍었다.

| 상태 | 호출 인자 | 테스트 |
|---|---|---|
| 훅 없음 | 키 `edit_draft_post_id_1`, `show: true`, 서버 upsert `true` | 실패 |
| 훅 적용 | 같은 키, `show: null`, upsert `null` | 통과 |

타이핑도 실제로 등록됐다(메시지 `"original message edited"`). 즉 수정이 정확히 그 경로를 막는다.

### 바꾼 것 — 테스트의 요소 조회 한 줄

upstream은 `screen.getByTestId('edit_textbox')`로 textbox를 찾는다. 우리
`lexical_text_editor.tsx`(244–249행)의 `ContentEditable`은 `id={id}`와 `data-placeholder`만
렌더하고 **`data-testid`를 달지 않는다**(upstream textarea는 둘 다 있었다).
`document.getElementById('edit_textbox')`로 바꿨다 — `AdvancedTextEditorTextboxIds.InEditMode`가
`'edit_textbox'`(`utils/constants.tsx:740`)이므로 id로는 찾을 수 있다.

### 남은 red — 파일 전체 실행에서 타임아웃

| 실행 방식 | 결과 |
|---|---|
| `jest -t "MM-69928"` 격리 | **통과** (206ms) |
| `jest advanced_text_editor.test.tsx` 전체 | **60초 타임아웃** (단언 실패가 아니라 `userEvent.type`이 멈춤) |

`jest.setTimeout(240000)`을 테스트 본문에 넣어도 60초에 걸린다(그 API는 현재 테스트에 적용되지
않는다). 느린 게 아니라 멈추는 것이다.

**원인은 이 파일의 기존 breakage다.** `advanced_text_editor.test.tsx`는 master에서 이미
**10건 실패 / 4건 통과**이고, 실패 전부가 같은 뿌리다 — 우리가 Lexical을 채택해
`getByTestId('post_textbox')`(214행)·`getByTestId('edit_textbox')`(242행)·
`getByPlaceholderText('Write to Test Channel')`(278·287·298·364·445·561행)로 요소를 찾는
upstream 테스트들이 깨졌다. 앞선 10개가 남긴 상태가 Lexical 타이핑을 멈추게 한다.
기준선 대비 테스트 결과 diff를 뜨면 **유일한 차이가 이 새 테스트 1건**이다.

**그대로 red로 두기로 했다** — 같은 뿌리로 깨진 10개 형제 테스트를 저장소가 skip하지 않고
red로 두고 있으므로 그 관행과 맞춘다. `it.skip`을 달면 10개와 처리가 달라져 일관성이 깨지고,
upstream 테스트를 우리가 끈 상태가 된다. webapp jest는 우리 PR CI에서 돌지 않으므로
(`test (channels shard N/4)` 잡이 과거 sync PR에서 전부 skipping) CI 신호에는 영향이 없다.

**다시 볼 때.** Lexical 테스트 하네스를 고치면(`ContentEditable`에 `data-testid`를 달거나
`placeholder` 속성을 실제로 렌더하도록) 이 파일의 11건이 한꺼번에 살아난다. 그 작업을 하면
이 테스트의 `document.getElementById` 조회도 upstream의 `getByTestId`로 되돌릴 수 있다.
우선순위를 매긴다면 `data-testid`를 추가하는 쪽이 11개 테스트를 되살리는 가장 짧은 경로다.

---

## discoverable 비공개 채널 가입 요청 UX — 59파일을 네 단계로, 제외 계보는 버렸다

**무엇을 했나.** upstream `99bc7bd8`(#37078)는 발견 가능한 비공개 채널의 가입 요청 UX 전체를
넣는다(59파일 +3957/-128, server 변경 0). 서버 절반은 `4820fc0a4d`(MM-68763 Discoverable
Private Channels — Server feature complete, #36580)로 이미 보유했고 webapp 쪽에는 타입과
웹소켓 이벤트 이름만 있어 **백엔드가 잠들어 있었다.** 이 커밋이 그 사이를 메운다.

**네 커밋으로 나눴다** — 한 커밋에 59파일을 몰지 않기 위해서다.

| 단계 | 내용 |
|---|---|
| 1/4 redux·platform | Client4 엔드포인트, 웹소켓 메시지, Channel/Config 타입, join request redux 계층(action types·actions·reducer·selectors·initial state·권한 상수) |
| 2/4 신규 컴포넌트 | RequestJoinChannelModal, PendingJoinRequests(RHS 승인·거절), 요청 수 동기화 둘(헤더·사이드바) |
| 3/4 기존 파일 배선 | Browse Channels·채널 스위처·사이드바·채널 헤더·멤버 RHS·새 채널 모달·설정 Info 탭, en.json 35키 |
| 4/4 e2e | Playwright 스펙 + Browse Channels 페이지 객체 |

**기능 플래그.** `FeatureFlags.DiscoverableChannels`는 **upstream도 기본 `false`**다
(`feature_flags.go` — `FEATURE_FLAG_REMOVAL: ... Remove this when the feature is GA`).
우리가 off로 바꾼 것이 아니다 — `d6fd658467`(MM-68762 Server data layer) 반영 때 그 값으로
들어왔고, 저장소에서 켜는 곳은 없다. 따라서 받아도 사용자에게 보이지 않는다.

### 버린 것 — 전부 제외 계보에 속한 부분

merge-tree는 7파일 충돌을 예측했지만 실제 cherry-pick은 **9파일**에서 충돌했고, 더 중요하게는
**59파일 중 30파일이 upstream 부모와 갈라져 있었다.** 충돌이 안 난 파일도 "텍스트로 합쳐졌다"는
뜻일 뿐이어서, `channel_settings_info_tab.tsx`에서는 auto-merge가 **정의 없는 참조**
(`isDMorGroupChannel`)를 들여왔다.

| # | 위치 | 버린 것 | 이유 |
|---|---|---|---|
| 1 | `new_channel_modal.tsx` (우리 -305줄) | upstream 앵커 `pluginOptions`·`showDefaultCategorySelector` 문맥 | MBE Phase 8a(`263b3c11`)·Managed Categories 제외. 삽입 코드 자체는 그 계보를 참조하지 않아(실측 0건) **토글을 type selector 직후에 배치**하는 것만 정하면 됐다. `Toggle` import 추가 |
| 2 | `channel_settings_info_tab.tsx` (-218줄, 충돌 8블록) | Managed Categories 절(`defaultCategoryName`·`managedCategoryName`·`server*`) | 그 필드가 우리에게 없다. deps 배열과 unsaved-changes 비교식에는 `discoverable`만 덧붙였다 |
| 3 | `searchable_channel_list.tsx` | upstream의 `<ChannelIcon channel={...}/>` | `components/channel_type_icon`이 우리에게 없다(MBE Phase 8b/8c 제외). 우리 `getChannelIconComponent` 팩토리를 유지했다 |
| 4 | `en.json` | `channel_settings.classification.*` 3키 | 이 커밋의 추가분이 아니라 **문맥 줄**이다 — 우리에게 없는 기존 upstream 키(MBE classification 제외). 받으면 죽은 i18n이 된다 |
| 5 | `new_channel_modal.scss` | `.new-channel-modal-classification` 블록(약 60줄) | 같은 이유(문맥 줄, 제외 계보). `.Input_subheading`·`.new-channel-modal-discoverable`만 받았다 |
| 6 | `channel_settings_modal.scss` | upstream의 `.Input_subheading { 0.75 }` | 선택자를 넓히고 투명도를 바꿔 **모달의 기존 부제 전부를 재스타일링**한다. 우리 `label.Input_subheading { 0.64 }`를 유지했고, 그 선택자도 신규 섹션의 `<label>`에 적용된다 |

### 직접 써넣은 것

- **`isDMorGroupChannel` 정의** — auto-merge가 참조만(`canManageDiscoverability`,
  `showDiscoverableToggle`) 들여왔다. upstream 부모는 `isDirect || isGroup`으로 파생하는데
  `isPrivate`·`isDirect`·`isGroup` 셋이 우리 파일에 없다(우리 -218줄의 일부). `channel.type`에서
  직접 계산하는 1줄로 넣었다.
- **`channel_header/index.ts`** — 우리 `getMyChannelAutotranslation` 이름(upstream은
  `isMyChannelAutotranslated`로 개명)과 우리 `showBotMessages` prop을 유지하고
  `getPendingJoinRequestsCount`·`hasPendingJoinRequests`만 더했다.
- **`channel_members_rhs`** — 우리 멤버 필터 props(`setMemberFilterUserIds`·`filterUserIds`)를
  유지하고 join request props를 더했다.
- **`searchable_channel_list.tsx`의 상단 `ariaLabel` 제거** — upstream이 아래쪽
  pending-request 인식 버전으로 대체하므로 중복 선언이 됐다(TS2451). upstream 버전의 else
  분기가 우리 기존 문자열과 글자까지 같다.

### 동작을 upstream에 맞춘 한 곳

`channel_settings_info_tab.tsx`의 `patchChannel` 호출을 **"변경된 필드만 전송"**으로 바꿨다.
우리는 4필드를 항상 통째로 보내고 있었고(우리 테스트가 그걸 고정), upstream 부모는 이미
선택적이었다. 이 커밋의 신규 테스트가 `toHaveBeenCalledWith('channel1', {discoverable: true})`와
`{header: 'New header text'}`로 payload 모양을 단언해서 통째 전송으로는 통과할 수 없다.
우리 테스트 기대값 2곳에서 변경되지 않은 `name` 필드를 제거했다.

### 검증

- webapp `tsc` **30건** (master 기준선 29) — **+1건**은 `channel_header.test.tsx`가 18→19로
  늘어난 것이다. upstream이 추가한 render 호출이 우리 필수 prop `showBotMessages`를 넘기지
  않는데, 이는 기존 18건과 **동일한 결함**이다(우리 포크가 required prop을 더하면서 테스트
  기본 props를 갱신하지 않았다). 이 커밋 범위 밖이라 그대로 두었다 — 기본 props에 한 줄
  더하면 19건이 한꺼번에 사라진다
- eslint 변경 파일 전체 **clean**
- jest 접촉 영역 21 스위트 **288개 전부 통과**(신규 리듀서 테스트 262줄·컴포넌트 테스트 314줄 포함)
- en.json 신규 38키·제거 0 → orphaned 없음, `i18n-check-empty` exit 0

### 남은 일

- **ko 번역 38키** — 전부 미번역이다(세션 마감 i18n 후속 목록)
- **플래그 켠 실주행 검증** — `MM_FEATUREFLAGS_DiscoverableChannels=true`로 서버를 띄우고
  요청→승인 흐름을 걸어봐야 신규 경로가 실제로 실행된다. e2e 스펙이
  `pw.skipIfFeatureFlagNotSet('DiscoverableChannels', true)`로 스스로 건너뛰므로 플래그를
  주지 않으면 아무것도 돌지 않는다. upstream도 e2e 기본 설정에서 플래그를 false로 두므로
  같은 방식이다
- **MBE 8a 묶음과의 관계** — ledger의 `263b3c11` 제외 기록이 "8a~12e를 한 묶음으로 spec
  전환해 재검토한다"고 예고해 두었고, 그 작업은 `new_channel_modal.tsx`를 다시 건드린다.
  이번에 토글을 type selector 직후에 둔 선택을 그때 재검토한다

**다시 볼 때.** MBE Phase 8a를 도입하면 1번(앵커)과 토글 배치를, Managed Categories를
도입하면 2·5번을, MBE 8b/8c를 도입하면 3번을, classification을 도입하면 4번을 되돌린다.
`FeatureFlags.DiscoverableChannels`를 켜기로 하면 그 시점에 실주행 검증을 한다.

---

## E2E testcontainers 스택 — 서버 이미지 가드를 더하고 워크플로는 버렸다

**upstream**: [`a8c2307b`](https://github.com/mattermost/mattermost/commit/a8c2307bee9bd60a3a0f72a658f32599b44cab0b)
(E2E/Playwright: Add testcontainers to playwright-lib, #37570)
**우리 커밋**: `252fa6dbd6` + `711f3cbd0e` (rebase 병합으로 SHA가 바뀐다 — 상단 upstream 링크로 찾는다)
**명세**: `specs/013-e2e-testcontainers-stack/`

84파일을 git 상태로 갈라 처리했다 — 신규 추가 56(충돌 0건), 우리가 upstream parent와
**동일한** 수정 19, **갈라진** 수정 7, 우리 트리에 없는 1. 앞의 75개는 upstream 그대로
받았고 갈라진 7개만 훅별로 판단했다.

대부분이 부딪히지 않은 이유는 upstream이 전체를 `PW_USE_TESTCONTAINERS`(기본 `false`)
안에 가뒀기 때문이다. 기존 `external` 모드 동작이 한 줄도 바뀌지 않는다.

### 1. 서버 이미지 가드 — 우리가 더한 유일한 코드

upstream `test_config.ts`는 이렇게 폴백한다.

```ts
this.serverImage = process.env.SERVER_IMAGE || MATTERMOST_SERVER_IMAGE;
// MATTERMOST_SERVER_IMAGE = 'mattermostdevelopment/mattermost-enterprise-edition:master'
```

그대로 두면 `SERVER_IMAGE` 없이 돌릴 때 **upstream 서버를 테스트한다**. 테스트는
초록인데 okrbest를 보지 않는다 — 가장 찾기 어려운 실패 양상이다. 그래서 대입부에서
던지도록 바꿨다(4줄 + 주석).

`lib/src/containers/default_images.ts`는 **바이트 단위로 upstream 그대로** 뒀다. 그 파일은
upstream이 이미지 버전을 올릴 때마다 충돌을 주는 자리라, 손대지 않으면 이후 sync가 공짜다.

**되돌릴 조건**: okrbest가 서버 이미지를 레지스트리에 발행하면, 그 이미지를 기본값으로
두는 upstream 형태(`||` 폴백)로 되돌린다.

### 2. 워크플로 미반영

`.github/workflows/e2e-tests-playwright-template.yml`의 upstream 훅(+21/-14)을 적용하지
않았다. 우리 파일이 **+471/-243**으로 갈라져 있고(`91de3d23` SEC-10179 adapt에서 워크플로
757줄 미반영), CODEOWNERS 보호 경로이며, 브라우저 테스트가 PR에서 돌지 않는다
(Argo Events·`workflow_dispatch` 전용). 적용해도 돌지 않는 코드를 넣고 갈라짐만 키운다.

**되돌릴 조건**: 원격 CI로 testcontainers 모드를 돌리기로 하면, 1번의 레지스트리 발행과
묶어서 워크플로를 함께 다룬다.

### 3. `post_height.spec.ts` — 훅 둘을 갈라 받았다

| 위치 | upstream | 우리 |
|---|---|---|
| ~36행 | `AllowedUntrustedInternalConnections`에 `${new URL(fileServerUrl).hostname}` 추가 | **받았다** (testcontainers 모드에 필요) |
| ~280행대 | `skipProjects: ['firefox']` + TODO | **우리 것 유지** — `['chrome','firefox','ipad']` + MM-67372 SVG DoS 근거 주석 |

280행대를 upstream 훅으로 덮으면 MM-67372 완화 조치의 skip 범위와 근거가 되돌아간다.

### 4. 그 밖에 우리 것을 지킨 자리

- **`lib/src/server/default_config.ts`** — upstream이 바꾸는 건 `ServiceSettings.SiteURL`
  **한 줄**(`baseURL` → `internalBaseURL`)뿐이다. 우리 피처 플래그(`IntegratedBoards: false`,
  `CJKSearch: false`, `MobileEphemeralMode: true`, `PermissionPolicies: true`)와
  `TeammateNameDisplay: 'nickname_full_name'`는 전부 그대로다. 그 한 줄은 설정 취향이
  아니라 기능이 요구하는 기계적 변경이고, `external` 모드에서는 두 값이 같아 동작이 안 바뀐다.
- **`lib/src/index.ts`** — upstream 추가분(+28줄)만 받고 우리가 제거한 export 5건
  (`WysiwygEditor`, `wysiwyg_helpers` 전체, `TextInputSetting`,
  `ensureAutotranslationPermissions`, `licenseTier`)은 되살리지 않았다. 되살리면 없는
  모듈을 export해 `tsc -b`가 깨진다.
- **`package.json`의 `tsc` 스크립트 순서** — 우리 `tsc -b && npm run tsc --workspaces`를
  유지했다(upstream은 역순). 이번 훅이 그 줄을 건드리지 않는다.
- **`package-lock.json`** — upstream 훅(+2589/-268)을 붙이지 않고 `npm install`로 재생성했다.

### 5. 서버 이미지 조달 — 우리만 쓰는 스크립트

`e2e-tests/playwright/script/build_server_image.sh`를 새로 넣었다. upstream에 없는 파일이다.
`server/build/Dockerfile`을 돌리는 데 함정이 넷 있어 손으로 반복하면 틀린다.

1. 빌드 컨텍스트의 `dist/server`·`dist/client`를 저장소가 만들어 주지 않는다
2. `MM_PACKAGE`의 `curl`은 빌드 컨테이너 안에서 돌아 `file://`이 통하지 않는다 → 로컬 HTTP
3. macOS BSD tar 산출물을 컨테이너의 GNU tar가 거부한다(`Member name contains '..'`, AppleDouble)
4. 최종 이미지가 distroless라 셸이 없어 `sh -c`로 검사할 수 없다

이미지는 **amd64**로 만든다. 호스트가 arm64여도 그렇다 — `mattermost_container.ts:80`과
`mmctl_container.ts:97`이 `.withPlatform('linux/amd64')`로 고정하기 때문이다. 그 두 파일은
후속 커밋(`fe9a36e8` rolling upgrade, `67c177a4` SSO 인프라)이 건드릴 자리라 고정을 풀지
않고 이미지를 맞췄다.

### 6. 곁다리로 고친 기존 결함 하나

`server/build/Dockerfile`의 `COPY dist/client/* /mattermost/client`가 와일드카드라
하위 디렉터리를 평탄화했다. `files/` 안 171개가 최상위로 쏟아져 `/static/files/...`가 전부
404가 된다. 와일드카드를 빼서 고쳤다(이미지의 `client/files/` 항목: 0개 → 172개).

okrbest 자체 추가 블록(upstream에 없는 14줄)의 결함이고, 저장소의 어떤 절차도
`server/build/dist`를 만들지 않아 실행된 적이 없어 드러나지 않았다.

### 남은 일

브라우저 스펙은 아직 통과하지 못한다. 막는 것이 둘 더 있고 **둘 다 이 커밋 범위 밖**이다.

- **웹앱 프로덕션 번들** — `@mattermost/shared`가 `parcel build --no-optimize`로 빌드돼
  `jsxDEV` 호출이 dist에 남는데(12파일), React 18.2의 프로덕션 JSX dev 런타임은
  `exports.jsxDEV = void 0`다. 프로덕션 번들에서 반드시 터지고 화면이 백지가 된다.
  `--no-optimize`를 빼고 다시 빌드하면 `jsxDEV`가 0파일이 되는 것까지 실험으로 확인했으나,
  제품 전체에 영향을 주므로 **별도 작업으로 넘긴다**. upstream도 같은 설정이지만 우리는
  보고하지 않고 자체 수정한다.
- **스펙 선택자 vs Lexical** — upstream 스펙이 `getByTestId('post_textbox')`를 찾는데 우리
  `lexical_text_editor.tsx:245-249`의 `ContentEditable`은 `id`와 `data-placeholder`만
  내보내고 `data-testid`가 없다. 의도된 포크 갈라짐이다.

**다시 볼 때.** 레지스트리 발행을 하면 1·2번을, 위 두 결함을 고치면 브라우저 스펙 판정을,
MM-67372를 재검토하면 3번을 다시 본다.

---

## 팀 ABAC 플래그 기본 활성 — 서버는 받고 충돌 두 곳은 버렸다

**upstream**: [`7130ae59`](https://github.com/mattermost/mattermost/commit/7130ae598f8291bd5d5e39473bd2df370b69c3d8)
(MM-70054 - Enable Team Membership ABAC feature flag by default, #37781)

`FeatureFlags.TeamMembershipAccessControl` 기본값을 `false`에서 `true`로 뒤집는다. 서버 쪽
세 파일(`feature_flags.go`, `team_membership_access_control_test.go`,
`team_membership_enforcement_test.go`)은 그대로 받았다. 충돌한 두 파일에서 upstream 몫을
버렸다.

### 버린 것

| 파일 | upstream 변경 | 우리 처리 | 이유 |
|---|---|---|---|
| `server/public/model/feature_flags_test.go` | 문맥에 딸려 온 `TestFeatureFlagsSetDefaults_PropertyFieldRank` | **버림** (팀 ABAC 테스트만 받음) | `PropertyFieldRank` 필드가 우리에게 없다. 제외한 property v2 계보(`48f2fd08` → `9f1fe90b`) 소산이다 — 위 "ABAC 플래그 기본 활성" 항목 3번과 같은 자리, **네 번째로 만났다** |
| `e2e-tests/playwright/lib/src/server/default_config.ts` | `TeamMembershipAccessControl: false → true` (1줄) | **우리 블록 유지** | 우리 FeatureFlags 블록에는 이 키가 아예 없다. upstream 재생성 블록과 갈라진 상태다 — 위 "Playwright e2e" 항목 4번. 이 한 줄을 받으려면 upstream 블록 전체(`AggregatePluginMetrics`, `ManagedChannelCategories`, `SessionAttributes`, `DiscoverableChannels`, `PropertyFieldRank` 등)가 딸려 온다 |

e2e 블록을 버려도 동작은 같다. 서버가 FeatureFlags를 런타임 읽기 전용으로 다루므로 e2e
기본 설정의 플래그 값은 서버 기본값을 바꾸지 못한다.

### 비활성 근거가 하나 줄었다

ledger의 비공개 모듈 부록(`46417611`, `3a820143`)은 팀 ABAC가 비활성인 근거로 **3중 게이트**
(`TeamMembershipAccessControlEnabled()`)를 든다. 이 커밋으로 그중 플래그가 기본 활성이 됐다.
남은 근거는 셋이다.

1. `MinimumEnterpriseAdvancedLicense` — EA 라이선스가 없으면 꺼진다
2. `AccessControlSettings.EnableAttributeBasedAccessControl` — 기본 `false`
3. 정책 엔진 `Channels().AccessControl`이 nil — 평가는 거부(fail-closed)로 끝나고
   (`team_directory_visibility.go`의 `evaluateTeamMembership`, `team.go`의 가입 게이트 403),
   정책 저장 경로도 막혀 정책이 걸린 팀이 생기지 않는다

**웹앱은 라이선스를 보지 않는다.** `selectors/general.ts`의 `isTeamMembershipAccessControlEnabled`는
ABAC 설정과 플래그만 확인한다. 관리자가 ABAC 설정을 켜면 팀 설정 모달에 팀 접근·멤버십 탭이
나타나지만 엔진이 없어 실제로 동작하지 않는다. 채널 ABAC도 같은 조건에서 같은 상태다.

### 되돌릴 조건

- property v2 계보를 도입하면 `PropertyFieldRank` 테스트를 되살린다.
- e2e `default_config.ts`의 FeatureFlags 블록을 우리 서버 기준으로 다시 생성할 때
  `TeamMembershipAccessControl: true`를 함께 넣는다.
- `AccessControlServiceInterface`를 자체 구현하면 웹앱 게이트에 라이선스 확인이 빠진 점을
  다시 본다.

---

## 플러그인 ABAC API — 표면은 전부 받고 제외 계보 셋을 걷어냈다

**upstream**: [`c7eff700`](https://github.com/mattermost/mattermost/commit/c7eff70026ee233a5163fde42f5082134e66b795)
(ABAC: plugin-keyed resource types, trusted plugin PAP/CEL APIs, and AuthZEN-style decision API, #37509)

17파일 +2995줄 중 15파일을 받았다. 플러그인 API 메서드 8개, 구현(`plugin_access_control.go`),
리소스 타입 레지스트리, `AccessDecision.IsNoPolicy()`, 서버 i18n 9키, 감사 이벤트 3개가
그대로 들어왔다. **기능은 비활성이다** — `pluginAccessControlAvailable()`이 정책 엔진
(`Channels().AccessControl`) nil에서 거짓을 돌려줘, 플러그인 호출은 전부 "사용 불가"로
끝난다. ledger 비공개 모듈 부록에 같은 해시로 올렸다.

### 버린 것과 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `model/native_attributes.go`·테스트 | 네이티브 속성 select 옵션을 gob 안전 타입으로 교체 | **파일째 버림** | 우리에게 없는 파일이다. 제외한 ABAC 고유 속성 Phase 5(`84a554b2`) 소산 |
| `app/plugin_api.go` | ABAC 메서드 8개 + 문맥의 `Upsert/DeletePropertyValue*WithOptions` | **ABAC 메서드 8개(32줄)만** 붙임 | 문맥 메서드는 제외한 PSAv2 계보(`9f1fe90b`) 것 |
| `plugin/client_rpc_generated.go` | +248줄 | `go generate ./plugin`으로 **재생성** | 결과 diff가 upstream과 줄 단위로 같다 |
| `plugin_access_control_test.go` "subject build failure" | `model.AccessControlPropertyGroupName` 조회를 깨뜨림 | `CustomProfileAttributesPropertyGroupName`으로 교체 | 그 상수는 제외한 `9f1fe90b`에 있다. 우리 `BuildAccessControlSubject`는 CPA 그룹을 읽는다 |
| `plugin_access_control_gob_test.go` 하위 테스트 "fields autocomplete response including native attribute fields" | 네이티브 bool-select 옵션의 gob 회귀 검증 | **버림** | 검증 대상(네이티브 속성)이 없다. 나머지 gob 하위 테스트는 받았다 |
| `plugin_access_control_test.go` "autocomplete requires only a valid acting user" | 첫 페이지가 비어 있지 않음을 단언 | 성공 경로만 검사 | 비어 있지 않은 근거가 네이티브 속성 필드다 |

### 검증

- `go build ./...` 통과, `go generate ./plugin` 재실행해도 변경 없음
- `channels/app` 플러그인 ABAC 테스트 87개(하위 포함) 통과
- `sqlstore` `TestAccessControlPolicyStore`의 새 하위 테스트(`PluginPolicy`, `TypeImmutableOnSave`) 통과
- `public/model`, `public/plugin` 패키지 테스트 통과

### 되돌릴 조건

- ABAC 고유 속성 Phase 5(`84a554b2`)를 도입하면 `native_attributes.go`의 gob 수정과 버린
  하위 테스트·단언 둘을 되살린다.
- property v2 계보(`9f1fe90b`)를 도입하면 테스트 상수를 upstream 것으로 되돌린다.
- `AccessControlServiceInterface`를 자체 구현하면 이 API가 바로 켜진다. 그때 플러그인 리소스
  타입 접두어 검사와 404 통합 동작을 실주행으로 확인한다.

## UserStore.Get request context 이관 — board.go 1줄을 못 받았다

**upstream**: [`9f0ae6a2`](https://github.com/mattermost/mattermost/commit/9f0ae6a220f5da8f4303ee80f2237f395ff9bed4)
([MM-70222] Migrate UserStore Get to request context, #37646) + 후속
[`523292f0`](https://github.com/mattermost/mattermost/commit/523292f0)(#37921, 남은 `"context"` import 제거)

`UserStore`의 `Get`·`PromoteGuestToUser`·`DemoteUserToGuest` 첫 인자를 `request.CTX`로 바꾸는
기계적 이관이다. 56파일 중 55파일을 그대로 받았다. 우리 고유 호출처는 없다 — 패턴 검색에
걸린 9파일은 같은 이름의 App·Client 메서드였고, 컴파일러로도 확인했다.

### 못 받은 것

| 자리 | upstream 변경 | 우리 처리 | 이유 |
|---|---|---|---|
| `server/channels/app/board.go` `CreateBoardChannel` | `User().Get(rctx.Context(), channel.CreatorId)` → `User().Get(rctx, channel.CreatorId)` | **파일째 없음** (modify/delete) | 파일이 제외한 Integrated Boards 계보 `323841e9`(#35887, board channel types BO/BP)의 소산이다. 뿌리 `48f2fd08` 제외 사유는 ledger 부록 — 우리는 자체 Boards 플러그인을 쓴다 |

### 같이 알아 둘 것

- **두 커밋은 짝이다.** `9f0ae6a2`만 적용하면 `mocks/UserStore.go`의 `"context" imported and not used`로
  빌드가 깨진다. upstream도 두 PR 사이 같은 상태였다. 우리 이력에서도 `[MM-70222]` 커밋은 단독으로
  빌드되지 않고 바로 다음 커밋(523292f0 반영분)에서 복구된다 — `git bisect` 때 이 커밋은 건너뛴다.
- **DB 라우팅이 조금 달라졌다.** 예전 호출처 46곳이 `context.Background()`(→ replica)를 넘겼는데
  이제 요청 rctx를 넘긴다. rctx에 `RequestContextWithMaster` 표시가 있으면 사용자 조회가 master로
  간다. 더 최신 데이터를 읽는 쪽이라 정확성 위험은 없고, read replica 환경에서 부하가 조금
  옮겨갈 수 있다. upstream과 같은 동작이다.

### 검증

- `9f0ae6a2`+`523292f0` 적용 후 `go build ./...`, `go vet ./channels/... ./platform/... ./cmd/...` 통과
- `make store-layers`·`make store-mocks` 재생성 결과 diff 0
- user·team store(PostgreSQL), sharedchannel, app(Promote·Demote·GetUser·UpdateUser·CreateUser·팀
  합류·초대·SharedChannel·지속 알림), api4(Promote·Demote·GetUser·PatchUser·UpdateUserRoles) 통과.
  localcachelayer `TestRoleStore/BackfillSchemeId` 실패는 master 기준선과 같다

### 되돌릴 조건

- Integrated Boards 계보(`48f2fd08` → `323841e9`)를 도입하면, `board.go`를 받는 자리에서
  `CreateBoardChannel`의 `User().Get` 인자를 `rctx`로 맞춘다. 맞추지 않으면 컴파일 오류로 바로 드러난다.

## ABAC 편집기 아포스트로피 값 — 우리 패턴 7개만 고쳤다

**upstream**: [`7a06c7ae`](https://github.com/mattermost/mattermost/commit/7a06c7ae5263a37e4916149b029619f1d7fd4b67)
([MM-64357] Fix ABAC policy editor unable to switch back to Simple Mode when a value contains an apostrophe, #37819)

**버그는 우리에게도 있었다.** 우리 `celStringLiteral`(`table_editor.tsx`)이 값을 `"Matt's Department"`처럼
큰따옴표로 감싸 내보내는데, `isSimpleCondition`·`isMultiselectOrGroup`의 `['"][^'"]*['"]`가 값 안의
`'`에서 문자열을 끊어 복잡한 식으로 분류했다. 그래서 Advanced → Simple 전환이 막혔다. 수정 전
아포스트로피 테스트 13개가 실패하는 것을 확인한 뒤 고쳤다.

### 버린 것과 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `editors/shared.tsx` 판정 패턴 | `user.(attributes\|session)` 6개 + rank 연산자 `>= <= > <` + 네이티브 속성 6개(`verified`·`isbot`·`email`·`createat`) | **`user.attributes` 6개 + multiselect 1개만** `CEL_STRING`·`CEL_STRING_LIST`로 다시 씀 | 우리 `shared.tsx`가 그 이전 형태다. session은 제외한 `684ddb32`, rank는 `017a7102`, 네이티브는 `84a554b2` 계보 |
| `shared.tsx` 충돌 문맥 | `isRankOperator`·`isNativeMethodOperator`·`isNativeField`·`hasControlledAttributeValues`·`celPathFor` 등 | **버림** | 같은 제외 계보의 헬퍼다. 이 커밋의 수정 대상이 아니다 |
| `table_editor.test.tsx` | 'ranked comparison operators…', 'session attribute equality…', 'native email equality…' | **버림** | 검증 대상 패턴이 우리에게 없다 |
| `table_editor.test.tsx` in-list 경계 단언 3줄 | `user.email in [...]` | `user.attributes.email in [...]`로 바꿈 | 검증하려는 것은 리스트 파싱 규칙(닫히지 않은 문자열, 이스케이프 안 된 큰따옴표)이다. `user.email` 그대로면 우리 쪽에서는 늘 거짓이라 아무것도 검증하지 못한다 |
| `permission_policy_details.test.tsx` | `userEvent` 사용(import는 앞선 upstream 커밋에 있음) | import 한 줄 추가 | 우리 파일엔 그 import가 없었다 |

### 검증

- 수정 전 RED 13개 → 수정 후 access_control·permission_policies·channel_settings_modal·team_settings jest 553개 통과
- eslint 통과

### 되돌릴 조건

- rank(`017a7102`)·Session Attributes(`684ddb32`)·ABAC 고유 속성 Phase 5(`84a554b2`) 계보를 들이면
  `SIMPLE_CONDITION_PATTERNS`에 upstream의 나머지 패턴을 같은 `CEL_STRING` 형태로 더하고, 버린 테스트
  셋과 원래 `user.email` 단언을 되살린다. 같은 파일의 앞선 기록(`469e1e26`, 랭크 연산자 테스트 넷)과
  함께 처리한다.

## 내장 Slack 가져오기 API·CLI 제거 — 코드는 다 받고 문서·스냅샷·번역에서 빠진 것

**upstream**: [`f112b9a7`](https://github.com/mattermost/mattermost/commit/f112b9a7159b25c630a52b05dc27dfc2f9b5d694)
(Remove deprecated built-in Slack import API and CLI, #37999) — 34파일 +16/-3711, 2026-10-07 반영

**받은 것.** 서버·webapp 코드 제거는 upstream 그대로다. `POST /api/v4/teams/{team_id}/import`,
`app/slack.go`, `platform/services/slackimport/` 패키지, `mattermost import slack` CLI,
`Client4.ImportTeam`, `server/tests/slack-import-*.json` 픽스처 6개, `import_team` 권한(모델·기본
team_admin 역할·webapp 상수·권한 화면 문구)을 지웠다. 권한 변환 마이그레이션
`removeImportTeamPermissionMigration`(Systems 키 `remove_import_team_permission`)도 받았다. 서버 시작 시
1회 돌며 **모든 역할**에서 `import_team`을 뺀다. 포크는 이 기능을 쓰지 않았다 — webapp에 Slack 가져오기
UI가 없고, 관련 파일 이력은 전부 upstream 커밋이며, `spec-docs/`·`specs/`에도 쓰는 계획이 없다.

### 버린 것과 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `docs/main/administration-guide/comply/embedded-json-audit-log-schema.mdx` | `importTeam` 감사 이벤트 스키마 8줄 삭제 | **버림 → 2026-11-11 복원**(`Upstream-docs` 커밋) | 포크가 `docs/main/` 트리를 지웠다 (modify/delete) |
| `docs/main/administration-guide/manage/command-line-tools.mdx` | `mattermost import slack` 명령 설명 18줄 삭제 | **버림 → 2026-11-11 복원**(`Upstream-docs` 커밋) | 같은 이유 |
| `docs/main/administration-guide/onboard/advanced-permissions-backend-infrastructure.mdx` | `import_team` 권한 설명 8줄 삭제 | **버림 → 2026-11-11 복원**(`Upstream-docs` 커밋) | 같은 이유 |
| `e2e-tests/cypress/tests/support/api/default_roles_permissions.js` | upstream 스냅샷 줄로 교체 (`system_admin`·`team_admin`) | **우리 줄에서 `import_team` 단어만 삭제** | upstream 부모 스냅샷에는 `sysconsole_read_ai_recaps`·`sysconsole_write_ai_recaps`가 있고 우리에겐 없다. upstream 줄을 그대로 받으면 우리에게 없는 권한 둘이 끼어든다. 단어 집합 diff로 `import_team` 2개만 빠진 것을 확인했다 |
| `webapp/channels/src/i18n/ko.json` | (커밋에 없음) | `admin.permissions.permission.import_team.{name,description}` 2키 **삭제** | en에서 지워진 키라 ko에 남으면 webapp orphaned가 생겨 `i18n-check-empty`가 CI를 막는다. 번역 추가가 아니라 삭제 추종이다 |
| `server/i18n/ko.json` | (커밋에 없음) | **손대지 않음** — 27키 orphaned로 남음 | server orphaned는 CI 판정 대상이 아니다(기준선 59키). 아래 목록 참조 |

**server ko에 남은 orphaned 27키.** en에서 지운 31키 중 ko에 번역이 있던 것이다.
- `api.slackimport.*` 19키: `slack_add_bot_user.unable_import`, `slack_add_channels.{added,failed_to_add_user,import_failed,merge}`,
  `slack_add_users.{created,merge_existing,merge_existing_failed,missing_email_address,unable_import}`,
  `slack_import.{log,note1,note2,note3,notes,open.app_error,team_fail,zip.app_error,zip.file_too_large}`
- `api.team.import_team.*` 8키: `array`, `integer`, `no_file`, `no_import_from`, `open`, `parse`, `unavailable`,
  `unknown_import_from` (모두 `.app_error`)

### 되돌릴 조건

- 2026-11-11 문서 사이트 계보 복원에서 위 mdx 3개의 upstream 삭제분(Slack CLI 설명, `importTeam` 감사 이벤트,
  `import_team` 권한 설명)을 함께 반영했다(`Upstream-docs` 커밋).
- `ai_recaps` 권한 계보를 반영하면 Cypress 스냅샷을 upstream 줄과 맞춘다. 그때 `import_team`이 다시 들어오지
  않았는지 확인한다.
- server ko orphaned를 일괄 정리할 때 위 27키를 함께 지운다.

## atmos/camo 이미지 프록시 제거 — 코드는 다 받고 ko 정리와 운영 주의점이 남았다

**upstream**: [`eb3966e3`](https://github.com/mattermost/mattermost/commit/eb3966e30bf4e13a0fdef43bb87429c54a6b7e25)
(Remove atmos/camo image proxy support, #37284) — 17파일 +42/-540, 2026-10-07 반영

**받은 것.** 코드 충돌이 없어 upstream 그대로다. `imageproxy/atmos_camo.go`와 테스트, 설정 필드
`ImageProxySettings.RemoteImageProxyURL`·`RemoteImageProxyOptions`(model·webapp 타입·Playwright 기본 설정),
시스템 콘솔 입력칸 2개와 `atmos/camo` 선택지를 지웠다. 상수는 `ImageProxyTypeAtmosCamo` →
`ImageProxyTypeLegacyAtmosCamo`로 이름이 바뀌었다.

**운영 주의 — 기동 차단 검증.** 새 `ImageProxySettings.isValid()`는 `ImageProxyType == "atmos/camo"`이면
`Enable` 값과 상관없이 `model.config.is_valid.atmos_camo_image_proxy_removed.app_error`를 낸다. 운영
`config.json`(또는 DB 설정)에 이 값이 남아 있으면 이 커밋을 배포한 서버가 설정 검증에서 기동하지 못한다.
배포 전에 `local`로 바꾸거나 확인한다. 로컬 개발 `server/config/config.json`(git 미추적)은 `local`이다.

**해소(2026-10-19).** upstream `6d0f48dd`(#38926)를 받아 이 위험이 사라졌다. `isValid()`는 프록시가 **켜져 있을 때만**
atmos/camo를 거부하고, 설정을 읽을 때 `fixConfig`의 `fixLegacyImageProxyType`이 atmos/camo를 `local`로 바꾸고 경고 로그를 남긴다.
같은 커밋의 `fixRetiredFeatureFlags`는 은퇴한 `AppsEnabled`·`MoveThreadsEnabled`가 켜져 있으면(환경변수 포함) 기동을 막지 않고 끈다.

### 버린 것과 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `webapp/channels/src/i18n/ko.json` | (커밋에 없음) | `admin.image.proxyOptions`, `admin.image.proxyOptionsDescription`, `admin.image.proxyURL`, `admin.image.proxyURLDescription`, `atmos/camo` 5키 **삭제** | en에서 지워진 키라 ko에 남으면 webapp orphaned가 생겨 `i18n-check-empty`가 CI를 막는다 |
| `server/i18n/ko.json` | (커밋에 없음) | **손대지 않음** | server ko는 CI 판정 밖이다. 남은 일: orphaned 3키 `model.config.is_valid.atmos_camo_image_proxy_{options,options_length,url}.app_error`, 신규 1키 `model.config.is_valid.atmos_camo_image_proxy_removed.app_error` 번역(문구의 "Mattermost v12.0" 리브랜드 판단 포함), 문구가 바뀐 `model.config.is_valid.image_proxy_type.app_error`("Must be 'local'.") 번역 재검토 |
| Cypress `on_prem_default_config.json`·`cloud_default_config.json`·`markdown_text_spec.js` | 손대지 않음 | 그대로 | upstream도 `RemoteImageProxy*` 키를 남겼다. 설정 로딩은 모르는 키를 무시한다 |

### 되돌릴 조건

- server ko를 정리할 때 위 3키를 지우고, 신규·변경 2키를 번역한다.

## Manage Attributes 삭제 액션 — 본체는 버리고 섞인 공용 수정 둘만 받았다

**upstream**: [`5bd5b3b8`](https://github.com/mattermost/mattermost/commit/5bd5b3b899f7ce2eb5d981015db2a37077746a8c)
([MM-69865] Add Delete row action to Manage Attributes, #37875) — 16파일 +1047/-49, 2026-10-07 반영

**왜 쪼갰나.** 커밋 본체는 Global Attributes("Manage Attributes") 표의 Delete 메뉴를 확인 모달과
property-field DELETE API에 연결하는 기능이다. 그 화면(`admin_console/global_attributes/`)은 우리 트리에
없다 — 계보 뿌리 `38b66d22`(#37580)를 property 시스템 v2(`48f2fd08`) 부재로 제외했고, ledger에 후속
커밋도 연쇄 제외 대상이라고 적어 두었다. 그런데 이 커밋에는 우리에게도 있는 화면에 작용하는 공용 수정
둘이 섞여 있어, 통째로 제외하면 일반 수정까지 잃는다.

### 받은 것

| 자리 | 내용 |
|---|---|
| `selectors/plugins.ts` `getPluginDisplayName` | `state.plugins.plugins`(웹앱 번들 등록 플러그인)에 이름이 없으면 `entities.admin.pluginStatuses`의 이름을 쓴 뒤에야 원시 ID로 떨어진다. 서버 전용 플러그인 이름이 봇 목록·사용자 상세·사용자 설정·CPA 화면에서 ID 대신 보인다 |
| `components/common/hooks/use_field_orphaned.ts` (신설) | `useInstalledPluginIds()`가 `admin.plugins`와 `admin.pluginStatuses`를 합쳐 설치 목록으로 삼는다. `useIsFieldOrphaned()`는 그 위에서 판정한다 |
| `utils/properties.ts` `isFieldOrphaned` + 테스트 4개 | 판정 함수를 공용 유틸로 옮겼다. 규칙은 이전과 같다(protected + source_plugin_id + 미설치) |
| `system_properties/orphaned_fields_utils.ts` | 삭제. `user_properties_table.tsx`·`user_properties_values.tsx`의 import를 새 훅으로 바꿨다 |

### 버린 것과 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `admin_console/global_attributes/` 5파일 (삭제 모달·표·utils·테스트) | 삭제 기능 본체 ~720줄 | **버림** | 디렉터리가 없다. 제외한 `38b66d22` 계보 |
| Playwright `system_console/global_attributes/` 스펙·헬퍼 | +230줄 | **버림** | 같은 이유 |
| `webapp/channels/src/i18n/en.json` | `admin.global_attributes.confirm.delete.*` 5키, `table.actions.plugin_managed` 1키 추가 | **버림** | 쓰는 코드를 받지 않았다. ko 영향 없음 |
| `utils/constants.tsx` | `ModalIdentifiers.GLOBAL_ATTRIBUTE_FIELD_DELETE` | **버림** | 삭제 모달 전용 |
| `utils/properties.ts` import | `PropertyField`(`@mattermost/types/properties`), `UserPropertyField`(`properties_user`) | 둘 다 `@mattermost/types/properties`에서 가져옴 | 우리는 `properties_user.ts`가 없다(제외한 `076370e6` 소산). 기존 파일도 이 경로를 썼다 |
| `user_properties_values.tsx` import 위치 | upstream 문맥(랭크 import 포함) | 우리 문맥에 같은 import 한 줄만 넣음 | 랭크 계보(`017a7102`) 제외로 주변 import가 다르다 |

### 검증

- `isFieldOrphaned` 구현 전 `utils/properties.test.ts` 4건 RED(`is not a function`) → 구현 후 GREEN
- properties·system_properties·bots·selectors/plugins·custom_profile_attributes jest 14 suites 225개 통과, eslint 에러 0

### 되돌릴 조건

- property 시스템 v2와 Global Attributes 계보(`48f2fd08` → `38b66d22` → …)를 도입하면 이 커밋의 본체
  (버린 5+2파일, en 6키, ModalIdentifiers 1줄)를 그대로 가져온다. 공용 수정 둘은 이미 들어와 있다.

## 다이얼로그 deprecated date/datetime 필드 제거 — 문서 갱신 2건을 버렸다

**upstream**: [`78d12039`](https://github.com/mattermost/mattermost/commit/78d120399f1b5e9474e9b453fdc909fabf65801a)
(MM-68396: Remove deprecated dialog date/datetime fields for v12.0, #37759) — 19파일 +231/-699, 2026-10-07 반영

**받은 것.** 서버 `DialogElement`의 최상위 `MinDate`·`MaxDate`·`TimeInterval`과
`DialogDateTimeConfig.AllowManualTimeEntry`, webapp 타입·변환·폼 컴포넌트의 같은 필드 처리를 upstream대로
지웠다. 이제 이 키만 보내는 연동은 에러 없이 **날짜 범위·시간 간격·수동 입력 제약이 무시된다**.
`datetime_config`(수동 입력은 `manual_time_entry`)로 옮겨야 한다. 포크 서버·webapp과 포크 Boards·Agents
플러그인에는 사용처가 없음을 확인했다.

### 버린 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `docs/develop/integrate/plugins/interactive-dialogs/index.md` | date·datetime 필드 표에서 deprecated 행 삭제 | **버림 → 2026-11-11 복원**(`Upstream-docs` 커밋) | 포크가 `docs/develop/`를 지웠다 (modify/delete) |
| `docs/main/administration-guide/upgrade/important-upgrade-notes.mdx` | v12.0 업그레이드 노트 1행 추가 — 위 "무시된다" 경고와 같은 내용 | **버림 → 2026-11-11 복원**(`Upstream-docs` 커밋) | 포크가 `docs/main/`을 지웠다. 운영자 공지가 필요하면 위 문단을 쓴다 |

### 되돌릴 조건

- 2026-11-11 문서 사이트 계보 복원에서 위 두 갱신을 함께 넣었다(`Upstream-docs` 커밋).

## 사용자 입력 표시 설정을 Posts로 승격 — ko 키를 지우지 않고 옮겼다

**upstream**: [`0bff02c8`](https://github.com/mattermost/mattermost/commit/0bff02c8148abbea87f260c28839ae2ab4da3aee)
(Graduate user typing settings to Site Configuration > Posts, #38023) — 6파일 +79/-68, 2026-10-07 반영

**받은 것.** `ServiceSettings.EnableUserTypingMessages`·`TimeBetweenUserTypingUpdatesMilliseconds`가
시스템 콘솔 Experimental > Features에서 Site Configuration > Posts(Performance & Limits)로 옮겨졌다.
`access` 태그가 `experimental_features` → `site_posts`로 바뀌어 위임 관리 역할의 콘솔 권한 범위도 같이 바뀐다.
설정 키·기본값·런타임 동작은 그대로다.

### 버린 것과 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `docs/main/administration-guide/configure/experimental-configuration-settings.mdx`·`site-configuration-settings.mdx` | 설정 설명을 Experimental 문서에서 Site Configuration 문서로 이동 | **버림 → 2026-11-11 복원**(`Upstream-docs` 커밋) | 포크가 `docs/main/`을 지웠다 (modify/delete) |
| `webapp/channels/src/i18n/ko.json` | (커밋에 없음) | `admin.experimental.{enableUserTypingMessages.desc,enableUserTypingMessages.title,timeBetweenUserTypingUpdatesMilliseconds.desc,.example,.title}` 5키를 `admin.posts.*`로 **이름만 옮김** | 지우면 orphaned는 풀리지만 옮겨진 설정이 한국어 UI에서 영어로 보인다. 번역 추가가 아니라 id 변경 추종이다 |
| 같은 파일 `admin.posts.timeBetweenUserTypingUpdatesMilliseconds.title` | en이 "User Typing Timeout:" → "User Typing Timeout (milliseconds):" | "사용자 입력 시간초과 :" → "사용자 입력 시간초과 (밀리초) :" | en의 단위 추가를 최소한으로 따랐다 |
| 같은 파일 `admin.experimental.UsersStatusAndProfileFetchingPollIntervalMilliseconds.example` (신규) | en이 공유하던 예시 키를 설정별로 나눔 | 기존 공유 번역 "예시: \"5000\""을 넣음 | 이 키가 없으면 해당 예시가 영어로 보인다 |

키는 en 순서를 기준으로 기존 줄 사이에 끼워 넣었다. ko.json은 사전식 정렬이 아니므로 전체를 재정렬하면
안 된다(한 번 해 보니 810줄이 움직였다).

### 되돌릴 조건

- 없음. 이후 upstream이 같은 키를 다시 옮기면 같은 방식으로 ko id를 따라 옮긴다.

**같은 처리 — `4c6c5a06`** (Graduate Enable Channel Viewed WebSocket Messages to Environment > Web Server, #38026,
2026-10-08 반영): `ServiceSettings.EnableChannelViewedMessages`가 Experimental에서 Environment > Web Server로 옮겨지고
`access` 태그가 `environment_web_server`로 바뀌었다. 우리가 지운 `docs/main/.../environment-configuration-settings.mdx`·
`experimental-configuration-settings.mdx` 갱신은 당시 버렸고, 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋). ko는 `admin.experimental.enableChannelViewedMessages.{title,desc}`를
`admin.service.enableChannelViewedMessages{,Description}`로 문구 변경 없이 옮겼다. 새 `admin_definition_channel_viewed_messages`
테스트 통과. `admin_console_index` 2건은 기준선 실패라 그 안의 새 검색 단언은 검증되지 않았다.

**같은 처리 — `82d81775`** (Graduate account deactivation and user status away timeout to Site Configuration > Users and Teams,
#38025, 2026-10-09 반영): `TeamSettings.EnableUserDeactivation`·`UserStatusAwayTimeout`이 Experimental에서 Users and Teams로
옮겨지고 `access` 태그가 `site_users_and_teams`로 바뀌었다. 우리가 지운 `docs/main/` mdx 3개 갱신은 당시 버렸고, 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋).
충돌 2곳(`admin_definition.tsx`·`en.json`)은 옛 자리 비움 설명의 리브랜드 문구("away from OKR.BEST")가 삭제 블록과 겹친 것이다.
upstream 삭제를 따랐다. 새 en 문구에는 제품명이 없다. ko는 5키를 새 id로 옮겼다.

| 옛 id | 새 id | ko 처리 |
|---|---|---|
| `admin.experimental.enableUserDeactivation.{title,desc}` | `admin.team.enableUserDeactivation{Title,Description}` | 문구 유지. en 끝에 붙은 "Only available to users who sign in with an email address and password."는 미번역(`changed` 후속) |
| `admin.experimental.userStatusAwayTimeout.title` | `admin.team.userStatusAwayTimeoutTitle` | "사용자 상태 자리 비움 시간초과 (초) :" — en의 단위 추가만 따름 |
| `admin.experimental.userStatusAwayTimeout.{desc,example}` | `admin.team.userStatusAwayTimeout{Description,Example}` | 문구 유지. desc는 en이 다시 쓰였고 ko에는 "OKR.BEST에서"가 남아 있다(`changed` 후속) |

검증: `admin_definition_*` jest 11 suites 통과, `admin_console_index` 2건은 같은 기준선 실패(새 `deactivation`·`away` 검색 단언 미검증),
`go test ./public/model/ ./config/`·api4 `TestGetConfig`·`TestUpdateConfig`·`TestPatchConfig` 통과.
`i18n-check-empty`가 orphaned 8개로 실패하지만 8개 모두 master에서 이미 orphaned다(team 버튼·사이드바 계열, 이 커밋과 무관).
이 커밋이 새로 만든 orphaned는 0개다.

**같은 처리 + 리브랜드 — `245e311a`** ([MM-57807] Graduate Hardened Mode out of Experimental Features, #38022, 2026-10-09 반영):
Hardened Mode가 Experimental에서 Environment > Web Server로 옮겨지고 `access` 태그가 `environment_web_server`로 바뀌었다.
**설정 키 이름이 바뀐다** — `ServiceSettings.ExperimentalEnableHardenedMode` → `EnableHardenedMode`. 옛 필드는 deprecated(`json:",omitempty"`)로
남고 `SetDefaults`가 새 키가 nil일 때 옛 값을 옮긴다(`TestServiceSettingsHardenedModeMigration` 4개 통과). 옛 키를 읽던 서버 3곳은 upstream이
모두 바꿨고, 포크에만 있는 사용처는 없다. 우리가 지운 `docs/main/` mdx 2개는 당시 버렸고, 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋).

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `admin_definition.tsx`·`en.json` 충돌 | 옛 블록 삭제 | 삭제를 따름 | 옛 설명의 리브랜드 문구("hardened mode for OKR.BEST")가 삭제 블록과 겹쳤다 |
| 새 `admin.service.hardenedModeDesc` (tsx `defaultMessage`·en.json) | "Enables a hardened mode for **Mattermost** that…" | "…for **OKR.BEST** that…" | **`82d81775`와 달리 새 문구에 제품명이 있다.** 원칙 IV 리브랜드 |
| `ko.json` | (커밋에 없음) | `admin.experimental.experimentalEnableHardenedMode.{title,desc}` → `admin.service.hardenedMode{Title,Desc}`, 문구 그대로 | ko 설명에 이미 "OKR.BEST"가 있다 |

되돌릴 때 주의: 이 커밋 이후 콘솔에서 저장하면 config에는 `EnableHardenedMode`만 남는다. revert하면 서버가 옛 키를 다시 읽으므로 켜 둔 값이 `false`로 돌아간다.
검증: `go test ./public/model/ ./config/ ./channels/web/`, api4 `TestCreatePost`·`TestCreatePostWithOAuthClient`·`TestUpdatePost`·`TestPatchPost`,
app `HardenedMode`·`TestCreatePost` 통과. `admin_definition_*` 11 suites 통과, `admin_console_index` 2건은 같은 기준선 실패.
eslint 오류 0(경고: 새 줄의 upstream `eslint-disable-line formatjs/enforce-placeholders`가 쓰이지 않음 — upstream 그대로 둠).

**같은 처리 — `dd83cc14`** (Graduate email notification settings to Site Configuration > Notifications, #38024,
2026-10-12 반영): `EmailSettings.EmailBatchingBufferSize`·`EmailBatchingInterval`·`UseChannelInEmailNotifications`가
Experimental에서 Site Configuration > Notifications로 옮겨지고 `access` 태그가 `site_notifications`로 바뀌었다. 설정 키·기본값·서버 동작은
그대로다. 배칭 두 항목은 "Enable Email Batching" 바로 아래에서 같은 비활성 조건(이메일 알림 꺼짐·배칭 꺼짐·HA·Site URL 없음)을 상속하고
Cloud에서 숨는다. 포크 코드에서 옛 `sysconsole_*_experimental_features` 권한으로 이 세 설정을 다루는 곳은 없다.

`en.json` 충돌 1곳: 새 `emailBatching*` 키 6개가 들어갈 자리 바로 뒤 `admin.environment.notifications.enable.help`가
우리 리브랜드 문구("When true, **OKR.BEST** attempts…")라서 upstream 원문("Mattermost")과 겹쳤다. 새 키 6개는 받고 `enable.help`는 우리 문구를 지켰다.
`admin_definition.tsx`는 자동 병합됐고 옮긴 블록에 제품명이 없다.

| 옛 id | 새 id | ko 처리 |
|---|---|---|
| `admin.experimental.emailBatchingBufferSize.{title,desc,example}` | `admin.environment.notifications.emailBatchingBufferSize.{label,help,placeholder}` | 문구 유지 ("전자우편 일괄처리 버퍼 크기:" 표기 혼용도 그대로) |
| `admin.experimental.emailBatchingInterval.{title,desc,example}` | `admin.environment.notifications.emailBatchingInterval.{label,help,placeholder}` | 문구 유지 |
| `admin.experimental.useChannelInEmailNotifications.{title,desc}` | `admin.environment.notifications.useChannelInEmailNotifications.{label,help}` | 문구 유지 |

**버린 docs 내용** (우리가 지운 `docs/main/` 경로, 1d3bbc63 문서 사이트 계보 제외). 2026-11-11 문서 사이트 계보 복원에서 아래를 모두 다시 반영했다(`Upstream-docs` 커밋).

| 파일 | upstream 변경 | 버린 내용 요지 |
|---|---|---|
| `docs/main/administration-guide/configure/experimental-configuration-settings.mdx` (+3/-65) | 세 설정 절 삭제, 상단 jq 예시 교체 | `### Email batching buffer size`·`### Email batching interval`·`### Use channel name in email notifications` 절(설명·Note·`config.json` 표)을 지웠다. 페이지 머리의 jq 예시 `jq '.EmailSettings.EmailBatchingBufferSize'`를 남은 설정 `jq '.ExperimentalSettings.LinkMetadataTimeoutMilliseconds'`로 바꿨다 |
| `docs/main/administration-guide/configure/site-configuration-settings.mdx` (+63) | Notifications 절에 세 설정 추가 | 2열 표(설명·기본값 \| System Config 경로 `Site Configuration > Notifications`·`config.json` 키) 형식으로 세 절을 새로 썼다. Note에 "Cloud admins can't modify", "email batching이 켜졌을 때만 적용"을 더했다. **문서 오류 정정 포함** — 옛 문서의 "큐가 배칭 간격을 넘으면 즉시 발송", "버퍼가 차면 간격을 줄이라"를 "수신 버퍼가 차면 즉시 발송되니 Email batching buffer size를 늘리라"로 고쳤다(서버 동작 기준) |

검증: `go test ./public/model/ ./config/` 통과. `admin_definition_*` jest 11 suites 통과, `admin_console_index` 2건은 같은 기준선 실패라
새 검색 단언(`Email Batching Buffer Size`·`Use Channel Name in Email Notifications`)은 검증되지 않았다.

## 비영문 번역 파일 검사를 경고로 완화 — ko.json 제외는 남기고 sync 브랜치 예외는 버렸다

**upstream**: [`7b21e93e`](https://github.com/mattermost/mattermost/commit/7b21e93e0d3d3e084ca0dc203c61f6e21e518ae3)
(Allow direct modifications to non-English translation files, #38218) — `.github/workflows/i18n-ci-template.yml` +6/-4, 2026-10-12 반영

**받은 것.** job 이름 "Report non-English translation file changes", 상단 설명 주석, 변경 감지 시 `::error` + `exit 1` 대신 `::warning`만 남기고 통과.
master ruleset에 필수 상태 체크가 없어 job 이름 변경이 병합을 막지 않는다(2026-10-12 `gh api .../rulesets` 확인).

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| job `if:` | weblate 계정 예외 삭제 | **삭제를 따랐다 — 우리 22cb424b74의 sync 브랜치 예외도 함께 버렸다.** 버린 코드: `if: >- github.event.pull_request.user.login != 'weblate' && !startsWith(github.head_ref, 'sync/upstream-')`와 그 설명 주석 3줄 | 검사가 실패하지 않으므로 sync PR을 뺄 이유가 없다 |
| `files:` 제외 목록 | `!server/i18n/en.json`·`!webapp/.../en.json`만 | `!server/i18n/ko.json`·`!webapp/channels/src/i18n/ko.json` 2줄 **유지** | 우리는 ko 번역을 저장소에서 직접 고친다. 남기지 않으면 ko를 고치는 PR마다 경고가 뜬다 |

되돌릴 조건: ko 경고를 허용하기로 하면 제외 2줄을 지워 upstream과 같게 만든다.

## react-transition-group findDOMNode 제거 — 지운 product_menu의 스냅숏 갱신을 버렸다

**upstream**: [`6e36dad9`](https://github.com/mattermost/mattermost/commit/6e36dad9ba4210112560d64dc200c78cb7e722f0)
(Stop react-transition-group from calling findDOMNode, #38236) — 17파일 +826/-740, 2026-10-12 반영

**받은 것.** `CSSTransition`·`Transition` 사용처 15파일에 `nodeRef`를 넘기는 코드 전부와 `actions_menu` 스냅숏 갱신.
`MenuWrapperAnimation`·`mobile_sidebar_right`는 ref를 걸 래퍼 `<div>`가 새로 생긴다. 우리 CSS 중 `MenuWrapperAnimation`의 직계
자식을 가정하는 선택자는 없다(`.MenuWrapper > a`는 트리거). MenuWrapper 사용처 28개 디렉터리 jest에서 래퍼 때문에 바뀐 우리 스냅숏은 0개였다.

### 버린 것

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/src/components/global_header/left_controls/product_menu/__snapshots__/product_menu.test.tsx.snap` | +650/-640 — 제품 메뉴 드롭다운 스냅숏 전체에 `MenuWrapperAnimation` 래퍼 `<div>` 한 겹이 끼면서 들여쓰기가 한 단계씩 밀린 갱신. 내용 변화는 래퍼 div 추가뿐 | 우리 `f95ba5a8d7`(좌측 네비게이션 Slack식 재구성 — 기능 버튼 레일 + 팀 드롭다운)이 `global_header/left_controls/product_menu/` 디렉터리를 통째로 지웠다(merge-tree modify/delete) | 제품 메뉴를 upstream 형태로 되살리면 스냅숏을 새로 생성한다. 손으로 옮길 필요 없다 |

검증: 바뀐 컴포넌트와 MenuWrapper 사용처 jest 243 suites 중 실패 5개는 모두 이 커밋과 무관하다.
`invite_members` 스냅숏 1건은 이 커밋의 `invite_members.tsx` 변경을 되돌려도 똑같이 실패한다(react-select 로딩 안내 렌더링, 기준선).
나머지 4개(`user_utils`·`local_storage`·`markdown`·`admin_console_index`)는 이 커밋이 건드리지 않은 utils 테스트다.

## ABAC 플러그인 정책 self-inclusion·편집기 null 안전성 — 편집기 가드를 우리 형태에 이식했다

**upstream**: [`cfab0366`](https://github.com/mattermost/mattermost/commit/cfab036615ea572067701083eb64c170a77099e9)
(ABAC: plugin policy self-inclusion and editor/test robustness, #37926) — 13파일 +384/-90, 2026-10-12 반영

**받은 것.** server 8파일 전부 — `enforceAccessControlPolicyWriteGuards` 추출(채널·팀·플러그인 정책 저장이 같은 가드를 씀),
비 sysadmin 저장 시 self-inclusion 상시 검사, 플러그인 쿼리 빈 users 정규화, 신규 `plugin_access_control_save_test.go`.
우리 빌드는 `ch.AccessControl`이 nil(비공개 PDP)이라 저장 경로가 비활성이다 — 코드 정합 목적. webapp `entry.tsx`의 ResizeObserver 경고 무시 확장,
`test_modal.tsx`의 `result.data.users ?? []`와 그 테스트도 받았다.

### 바꾼 것과 버린 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `server/channels/app/plugin_access_control_gob_test.go` import | (upstream 파일엔 이미 있음) | `einterfaces/mocks` import 1줄 **추가** | 우리가 `b6f879d2e6` adapt에서 mocks를 쓰지 않는 형태로 받아 import가 없었다. 새 테스트가 `mocks`를 써서 컴파일이 깨졌다 |
| `cel_editor/editor.tsx` 스키마 | `buildCELSchemas()` 안의 `cleanNames`에 `typeof name === 'string'` 가드, `CELUserAttribute.attribute?: string \| null` | **같은 가드를 우리 인라인 `schemas` 필터(`map(attr => attr.attribute).filter(...)`)에 이식**, Props `userAttributes[].attribute`를 `string \| null` 선택 필드로 | 우리 편집기에는 `buildCELSchemas`가 없다 — 그 함수는 제외한 세션 속성(684ddb32)·네이티브 속성(84a554b2) 계보에서 생겼다. 크래시 지점(`attr.includes`)은 우리에게도 있었다 |
| `cel_editor/editor.test.tsx` | `buildCELSchemas` 단위 테스트 1개(null/undefined 이름 건너뜀, `objectType`·`isNative` 필드 사용) | **버렸다.** 대신 null·undefined 이름 행으로 `CELEditor`를 렌더해 'Valid'까지 가는 우리 테스트 1개를 새로 썼다(수정 전 `TypeError: Cannot read properties of null (reading 'includes')`로 실패 확인) | 대상 함수가 없고 `objectType`·`isNative`도 우리 타입에 없다 |
| `test_modal.tsx` 채널 선택 단계 | `handleChannelSelected`에서 `fetchUsers('', '')` → `fetchUsers(term, '', true)` | **버렸다** | `requireChannel`·채널 선택 단계는 우리 test_modal에 없다(채널 속성 계보) |

되살릴 조건: 세션·네이티브 속성 계보를 도입해 `buildCELSchemas`가 생기면 upstream 테스트를 그대로 받고 우리 인라인 가드는 지운다.

## React 경고 props·refs·keys 정리 — 채널 헤더 메뉴 hunk는 이미 같은 상태라 버렸다

**upstream**: [`f6f27191`](https://github.com/mattermost/mattermost/commit/f6f2719165ffb132e351342add570f3b1b6fd07a)
(Fix props, refs and keys that React was warning about, #38238) — 5파일 +15/-9, 2026-10-12 반영

**받은 것.** `widgets/tag/tag.tsx` forwardRef(WithTooltip 위치 기준), `suggestion/suggestion.tsx`의 connect 주입 `dispatch` 제거,
`add_workspace_dropdown.tsx`의 key·id를 `remote_id-name`으로(같은 remote_id 중복 key). 이 id를 참조하는 테스트·e2e 선택자는 없다.

### 버린 것

| 파일 | upstream 변경 | 버린 이유 |
|---|---|---|
| `channel_header_menu/channel_header_menu.tsx` (-3) | `const isReadonly = false;`와 `isReadonly={isReadonly}` prop 전달 삭제 | 우리 `b1914c9d66`(Slack식 채널 헤더 재구성)이 이미 지웠다(우리 트리 `isReadonly` 0건). 충돌은 그 근처 upstream 문맥(`getIsChannelBookmarksEnabled`·`isChannelAutotranslatedSelector`)이 우리와 달라 생긴 것이고 우리 파일을 그대로 두었다 |
| `channel_header_menu/channel_header_menu_items/channel_header_public_private_menu.tsx` (-1) | Props의 `isReadonly: boolean;` 삭제 | 같은 이유로 우리 파일에 그 줄이 없어 병합 결과가 변화 없음 |

검증: tag·suggestion·channel_header_menu·share_channel_with_workspaces·plugin_marketplace jest 43 suites 중 실패 2건은
suggestion 기준선 실패(`at_mention_provider` '@h', `suggestion_box` reset selection)다.

## Email 로그인 버튼 색상 설정 제거 — docs를 버리고 ko 6키를 지웠다

**upstream**: [`925a09a5`](https://github.com/mattermost/mattermost/commit/925a09a5f22180b3250c2bd0c2a006cfea65aee5)
(Remove dead Email login button color settings, #38021) — 11파일 +6/-121, 2026-10-07 반영

**받은 것.** `EmailSettings.LoginButtonColor`·`LoginButtonBorderColor`·`LoginButtonTextColor`와 클라이언트 props
`EmailLoginButton{,Border,Text}Color`, 콘솔 Experimental 항목 3개, 설정 fixture의 같은 키를 지웠다. 포크 코드에서
이 값을 읽는 곳은 없었다(LDAP·SAML 버튼 색상 제거 #37855·#37857은 앞서 반영). 운영 `config.json`에 남은 값은
로딩 시 무시된다.

### 버린 것과 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `docs/main/administration-guide/configure/experimental-configuration-settings.mdx` | 색상 설정 3개 설명 삭제 | **버림 → 2026-11-11 복원**(`Upstream-docs` 커밋) | 포크가 `docs/main/`을 지웠다 (modify/delete) |
| `webapp/channels/src/i18n/ko.json` | (커밋에 없음) | `admin.experimental.emailSettingsLoginButton{,Border,Text}Color.{desc,title}` 6키 **삭제** | en에서 지워진 키라 남기면 webapp orphaned로 CI가 막힌다. 설정이 없어져 옮길 곳이 없다 |

## mlog 필드 키 snake_case 강제 — 우리에게만 남은 1줄을 고쳤다

**upstream**: [`ede2edab`](https://github.com/mattermost/mattermost/commit/ede2edab4dabc7d5777f02ec3135197a659615ca)
(Enforce snake_case for mlog field keys, #37998) — 50파일 +731/-143, 2026-10-07 반영

**받은 것.** `tools/mattermost-govet/mlogFieldNaming` 분석기, `server/Makefile` `vet` 타깃(일반·enterprise)의
`-mlogFieldNaming`, 서버 전역 로그 필드 키 일괄 수정(예: `userId` → `user_id`) 전부. `check-style`이 이 vet를
돌리므로 이후 snake_case가 아닌 `mlog` 키는 게이트에서 막힌다.

### 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `server/channels/app/custom_profile_attributes.go` `mlog.String("fieldID", …)` (필드 수정 시 값 삭제 실패 로그) | (커밋에 없음 — upstream 부모에는 이 줄이 없다) | `"field_id"`로 고침 | 이 줄은 #34408(`ef16fcfad2`) 코드다. upstream은 이후 property 시스템 v2 계보에서 이 함수를 다시 썼고 우리는 그 계보를 제외해 옛 코드가 남았다. 고치지 않으면 새 분석기에 걸려 `make vet`·`check-style`이 실패한다 |

### 검증

- 고치기 전 `go vet -mlogFieldNaming ./...` 위반 1건(RED) → 고친 뒤 `make vet` 전체 exit 0
- `tools/mattermost-govet/mlogFieldNaming` 분석기 테스트 통과, `go build ./...` 통과
- 커밋 전 임시 worktree 실측으로 포크 자체 코드(조직 역할·알림 이력 등)의 위반이 0건임을 확인했다

### 되돌릴 조건

- property 시스템 v2 계보로 `custom_profile_attributes.go`를 upstream 형태로 바꾸면 이 줄은 사라진다.
- 로그 수집·대시보드에서 바뀐 키 이름(camelCase → snake_case)으로 검색 조건을 맞춰야 할 수 있다.

## 신고 메시지 노출 범위 보고서 — 개명 계보에 걸린 네 곳을 우리 용어로 바꿨다

**upstream**: [`fb87397d`](https://github.com/mattermost/mattermost/commit/fb87397dbaeacf2578ab5f9ab69a0ee3860f9e80)
(Data spillage exposure radius report generation, #37809) — 34파일 +2379/-33, 2026-10-07 반영

**받은 것.** 신고된 메시지가 올라온 시점부터 신고 시점까지 그 메시지를 볼 수 있었던 사용자 목록을
계산하는 기능 전체다. `app/content_flagging_exposure_report.go`, `ChannelStore.GetMembersWithLastViewedAtSince`
(sqlstore·retry·timer layer·mocks, DB 마이그레이션 없음), 노출 보고서 CSV API, 증거 ZIP의
`exposure_report.csv`, 신고 카드의 "Exposure report" 행과 다운로드 버튼(`data_spillage_exposure_report/`),
client4·helpers 다운로드 함수, 상태 확인 로직 추출(`CheckFlaggedPostActionable`).

**왜 거의 그대로 들어왔나.** 이 영역은 spec 011(`specs/011-data-spillage-report-ui`)이 upstream `f0360a83`의
서버 계약을 그대로 받아 구현했다. 그래서 신고 카드와 서버 보고서 코드가 upstream 부모와 각각 2줄만 달랐다.
차이는 전부 제외한 개명 커밋 `f1b9aa05`(Content Flagging → Data Spillage Handling, "quarantine" 용어)에서 온다.

### 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `app/content_flagging.go` `CheckFlaggedPostActionable` | 에러 id `api.data_spillage.error.post_not_in_progress` | `api.content_flagging.error.post_not_in_progress` | 개명 계보 제외로 우리 id 체계가 `api.content_flagging.*`다. 추출 전 두 호출부(Permanently Remove·Keep)도 원래 이 id였다 |
| `app/content_flagging_report.go` 검토자 알림 2곳 | "…generated a report for the quarantined message." / "…downloaded an exposure report for the quarantined message." | "flagged message"로 바꿈 | spec 011 용어 정리(FR-022)로 우리는 "flagged"를 쓴다. 기존 가드 테스트(`notification uses flagged-message wording, not quarantine`)가 이 drift를 막는다 |
| `app/content_flagging_report_test.go` 신규 테스트 3줄 | 위 "quarantined" 문구를 기대 | "flagged"로 바꿈 | 같은 이유. 바꾸기 전 2건 실패를 확인했다 |
| `server/i18n/en.json`·`webapp/channels/src/i18n/en.json` | 개명 계보 키(`api.data_spillage.error.*`, keep/remove 버튼 등)가 문맥에 섞인 충돌 | 우리 파일을 기준으로 **이 커밋이 새로 만든 키만** upstream 위치에 끼워 넣음(server 29키, webapp 4키) | 개명 계보 키를 받으면 제외한 용어가 되살아난다 |

내부 id의 `data_spillage`(예: `app.data_spillage.exposure.*`)는 그대로 두었다. 사용자에게 보이지 않고,
포크에도 `app.data_spillage.report.zip_create.app_error` 같은 id가 이미 있다. 새 사용자 노출 문구에는
"quarantine"·"Data Spillage"가 없음을 확인했다.

### 검증

- `make store-layers`·`make store-mocks`(mockery go1.26.4 고정) 재생성 결과가 커밋과 일치 (diff 0)
- app(Exposure·ContentFlagging·FlaggedPost·Report·NotifyReviewers), api4(ContentFlagging·Report·Exposure),
  sqlstore `TestChannelStore` 688개(신규 `GetMembersWithLastViewedAtSince` 포함) 통과
- webapp `data_spillage_report`·`commercial_support_modal` 23개, platform/client `client4`·`helpers` 58개 통과,
  `i18n-check-empty` exit 0

### 남은 일

- server ko 29키 번역. 특히 `app.data_spillage.exposure.column.*`·`meta.*`·`value.*`는 내려받는 CSV 열 제목과
  값이라, 번역 전까지 한국어 환경에서도 영어로 나온다. webapp ko 4키(노출 보고서 버튼·행 라벨)도 같다.

### 되돌릴 조건

- 개명 계보(`f1b9aa05`)를 도입하기로 하면 위 네 곳을 upstream 형태로 되돌린다.

## store 메서드에 요청 로거 — post_store.go에서 CJK 검색 함수를 버렸다

**upstream**: [`a7c68624`](https://github.com/mattermost/mattermost/commit/a7c686249728bf75e6b3da69b2227fd68065181b)
([MM-70221] Use request loggers in store methods, #37648) — 28파일 +294/-284, 2026-10-07 반영

**받은 것.** `ScheduledPostStore`·`ReactionStore`·`ChannelMemberHistoryStore` 메서드의 `rctx` 인자 추가와
호출부·layer·mocks·테스트, `SqlPostStore.search`의 요청 로거 사용, store 가이드 문서 전부.

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `store/sqlstore/post_store.go` `search()` 앞 충돌 | 문맥에 `splitCJKSearchTerms`·`buildCJKSearchClause` 함수 두 개가 있음 | **버리고** `search()` 시그니처에 `logger mlog.LoggerIFace`만 더함 | 두 함수는 제외한 `60fbce7d`(#35260, CJK Post 검색)의 산물이다. 포크는 `6eecf5ee32`로 한국어 검색을 자체 구현했다 |

검증: 커밋 전 임시 worktree에서 빌드·`go vet ./channels/... ./cmd/...` 통과(포크 자체 호출부 깨짐 0). 반영 후
`make store-layers`·`store-mocks` diff 0, `make vet` exit 0, sqlstore(ScheduledPost·Reaction·ChannelMemberHistory·Post)·
localcachelayer(Reaction)·app(ScheduledPost·Emoji·UpdateUser·GuardedHook) 테스트 통과.

되돌릴 조건: CJK 검색 계보(`60fbce7d`)를 들이면 두 함수가 `search()` 앞에 다시 들어온다.

## React Bootstrap·react-overlays 업데이트 — 스냅숏과 lock을 우리 기준으로 다시 만들었다

**upstream**: [`9127a7d9`](https://github.com/mattermost/mattermost/commit/9127a7d9b9c5529d9cc8da1fa5a3f210804400e8)
(MM-69835 Update React Bootstrap to support React 19, #37758) — 44파일 +11261/-11271, 2026-10-07 반영

**받은 것.** `react-bootstrap`(mattermost 포크) `05559f4c` → `c1770156`, `react-overlays` 0.9.3 → 5.2.1,
`@types/react-overlays` 제거, `patches/react-overlays+5.2.1.patch`(ESC가 `preventDefault`돼도 모달을 닫게 함),
`channel_header_plug.tsx`의 새 `RootCloseWrapper`·Dropdown ref 대응, 모달 스냅숏 갱신. 모달과 배경을 감싸던
`<div role="none">`이 사라진다. 포크 모달 CSS(`sass/okrbest/_overrides.scss`의 `.app__body .modal .modal-content`)는
자손 선택자라 영향이 없고, `role="none"`을 겨냥한 포크 코드·CSS도 없다.

### 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| 스냅숏 4개 (`add_users_to_team_modal`, `manage_tokens_modal`, `add_users_to_role_modal`, `more_direct_channels`) | upstream 렌더링 기준 스냅숏 | 충돌 → 새 의존성 설치 후 `jest -u`로 **포크 렌더링 기준 재생성** | 포크 문구·구성이 upstream과 달라 텍스트 충돌 |
| `start_trial_form_modal` 스냅숏 | upstream 스냅숏(개인정보 링크 `mattermost.com/pl/privacy-policy/?utm_…`) | 재생성 → `https://okr.best/pl/privacy-policy/` | 자동 병합이 파일을 통째로 upstream 것으로 덮어 우리 리브랜드 링크가 빠졌다. **HEAD 스냅숏도 이미 mattermost.com 링크라 이 테스트는 반영 전부터 실패하던 것**이었고, 재생성으로 함께 바로잡혔다 |
| `webapp/package-lock.json` | upstream lock diff | 충돌 → **우리 lock을 기준으로 `npm install`**. 그 결과 중 `@floating-ui/dom`·`@types/react-dom`·`highlight.js`의 `"peer": true` 삭제 3줄은 되돌림 | 새 의존성과 무관한 npm peer churn이다 |

### 검증

- `node_modules/react-overlays` 5.2.1 설치, patch-package `react-overlays@5.2.1 ✔`, `cjs/Modal.js` ESC 분기에서 `defaultPrevented` 조건이 빠진 것 확인
- 커밋이 다루는 jest 38 suites 256개 + `channel_header_plug`, platform/components `generic_modal` 13개 통과
- 브라우저에서 ESC로 모달 닫힘은 jest로 확인할 수 없어 실주행 검증은 하지 않았다

### 되돌릴 조건

- 없음. 이후 React 19 계열 커밋은 이 버전을 전제한다.

## 테마·온보딩 설정 Customization 승격 — slate 옵션과 리브랜드 문구를 옮긴 자리에 되살렸다

**upstream**: [`95cabdfb`](https://github.com/mattermost/mattermost/commit/95cabdfb3b1380b44ca18e7878244f99fb19d2e5)
(Graduate theme and onboarding settings to Site Configuration > Customization, #38027) — 9파일 +566/-198, 2026-10-08 반영(`e76e91fb76`)

**받은 것.** `ThemeSettings.EnableThemeSelection`·`AllowCustomThemes`·`DefaultTheme`, `ServiceSettings.EnableTutorial`·
`EnableOnboardingFlow`의 실험 > 기능 → 사이트 구성 > 사용자 지정 이동과 `access` 태그 `site_customization` 변경,
`ThemeSettings.AllowedThemes` 콘솔 노출, i18n id `admin.experimental.*` → `admin.customization.*`, 테스트 4개.

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `admin_definition.tsx` `ThemeSettings.DefaultTheme` 옵션 | denim·sapphire·quartz·indigo·onyx | 맨 앞에 `slate`(`admin.customization.defaultTheme.options.slate`) 유지 | 포크 기본 테마(`64e2cc958a`, spec 014). upstream 블록을 그대로 옮기면 사라진다 |
| `admin.customization.allowedThemesDesc` | 유효 이름 5개 나열 | `slate`를 더해 6개 | 같은 이유 — `Preferences.THEMES` 키에 slate가 있다 |
| `admin.customization.enableTutorialDesc` | "open Mattermost" | "open OKR.BEST" | 리브랜드(원칙 IV). 옛 id에 있던 우리 문구를 새 id로 옮겼다 |
| `ko.json` | (upstream은 en만 바꿈) | 옛 id 16개를 새 id로 이동(slate 포함, 문구 그대로) | en만 바꾸면 orphaned로 CI가 막힌다. `0bff02c8`·`4c6c5a06` 항목과 같은 처리 |
| `docs/main/.../experimental-·site-configuration-settings.mdx` | 설정 설명 이동 | 버림 → 2026-11-11 복원(`Upstream-docs` 커밋) | 우리가 지운 문서 사이트(`1d3bbc63`) 경로 |

ko 미번역: 새 키 `admin.customization.allowedThemes{Title,Desc,Placeholder}` 3개.
검증: 관련 jest 19 suites 99개, `public/model`, api4 `TestGetConfig|TestUpdateConfig|TestPatchConfig` 통과.

되돌릴 조건: 없음. upstream이 이 블록(옵션 목록·설명)을 다시 고치면 slate 줄과 OKR.BEST 문구에서 충돌한다 — 그때 둘을 보존한다.

## UserSettingsModal findDOMNode 제거 — 제외 계보의 mock 수정은 버렸다

**upstream**: [`6707ec44`](https://github.com/mattermost/mattermost/commit/6707ec446dcc63d4207353b833bb5a5132f40928)
(MM-50202 Remove redundant findDOMNode from UserSettingsModal, #38008) — 8파일 +110/-109, 2026-10-08 반영(`ab6485b38a`)

**받은 것.** `handleCollapse`의 `findDOMNode` 제거, `setting_mobile_header`의 뒤로 아이콘 `<button>` 래핑, 스냅숏 4개,
새 테스트 "collapsing the settings pane on mobile", `utils/test_helper.ts`의 `getUserMock` 기본 `locale` `''`→`'en'`.

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `user_settings_modal.test.tsx` mock 블록 | `utils/url` mock에 `...jest.requireActual` 추가, `utils/utils`·`components/user_settings` mock 수정·삭제 | 버림 — 우리 파일에 그 mock이 없다 | 그 mock과 테스트 2개("retains the plugin preferences heading…", "prefixes root-relative icon paths…")는 제외한 `4255e314`(#35591 pluggable channel settings tabs)가 넣은 것이다 |

검증: `user_settings/` jest 31 suites 293개 통과. `test_helper` locale 변경의 파급은 `getUserMock` 계열 171 suites를
HEAD·master에서 각각 돌려 실패 목록이 같음(22 suites·121종, 전부 master 기준선)으로 확인했다.

되돌릴 조건: `4255e314`를 들이면 이 커밋의 mock 수정분도 함께 다시 적용한다.

## Postgres 테스트 비밀번호 — 포크 문서와 로컬 환경까지 맞췄다

**upstream**: [`752e5d17`](https://github.com/mattermost/mattermost/commit/752e5d1755b5f5cc13e024c87eba3ed3622998af)
(MM-70307: Change Postgres test password to mostest_password, #38060) — 48파일 ±96, 2026-10-08 반영(`773ff55bed`)

**받은 것.** 코드·설정·CI·e2e의 `mostest` → `mostest_password` 41파일 전부(FIPS OpenSSL의 112비트 최소 길이 대응).

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `docs/develop/**`·`docs/main/**` 7개 | 비밀번호 문자열 치환 | 버림 → 2026-11-11 복원(`Upstream-docs` 커밋) | 우리가 지운 문서 사이트 경로 |
| `DEVELOPMENT.md`(포크 문서) | — | Postgres 안내 3곳(`CREATE ROLE`, DSN 예시, 기본값 설명)을 `mostest_password`로 고치고, 기존 컨테이너를 `docker exec -e PGPASSWORD=mostest … ALTER ROLE`로 전환하는 방법을 더했다. MySQL DSN 예시는 `mostest` 그대로 | upstream이 모르는 우리 문서. MySQL은 이 커밋(Postgres·lib/pq) 범위 밖 |

로컬 환경: `mattermost-postgres`의 `mmuser` 비밀번호를 같은 날 `ALTER ROLE`로 바꾸고 git 추적 밖의 `server/config/config.json`
DSN도 맞췄다(사용자 승인). 컨테이너 env의 `POSTGRES_PASSWORD=mostest`는 볼륨 초기화 때만 쓰여 실제 값이 아니다.

되돌릴 조건: 없음.

## 서버 의존성 업데이트 — blang/semver/v4는 우리 tidy 결정대로 계속 뺐다

**upstream**: [`83113218`](https://github.com/mattermost/mattermost/commit/83113218589ebbd3a3bbc37b56b05dc73429d328)
(MM-70307: Update dependencies, #38086) — 9파일 +324/-407, 2026-10-08 반영(`6a4f23bc5a`)

**받은 것.** `server/go.mod`·`go.sum`·`public/go.mod`·`public/go.sum`의 의존성 갱신 전부(aws-sdk-go-v2, `golang.org/x/*`,
testify 1.12, grpc 1.83 등)와 opensearch-go 클라이언트 API 변경 대응(`enterprise/elasticsearch/opensearch/` 5파일).

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `server/go.mod` 직접 의존 블록 | `github.com/blang/semver/v4 v4.0.0` 유지 | 빼고 나머지는 upstream 버전. `go.sum`의 그 모듈 2줄도 없다 | 포크 `ec08e964fb`(2026-09-08 `go mod tidy`)가 직접 임포트하는 코드가 없어 뺐다. 반영 후 `make modules-tidy` 재실행 결과 무변경 |

upstream 결과물과의 차이는 이 모듈의 go.mod 1줄·go.sum 2줄뿐이다. 이후 upstream 의존성 커밋이 이 줄 근처를 고치면
go.mod가 다시 충돌한다 — 그때도 upstream 버전을 받고 blang/semver만 빼면 된다.

검증 한계: OpenSearch 연동 테스트 8건은 로컬에 OpenSearch가 없어 변경 전후 모두 같은 이유(`127.0.0.1:9201 connection refused`)로
실패했다. 클라이언트 API 변경은 실서버로 검증하지 못했다(CI OpenSearch 잡도 러너 부재로 queued).

되돌릴 조건: 우리 코드가 `blang/semver/v4`를 직접 임포트하게 되면 tidy가 그 줄을 되살린다.

## 앱 마이그레이션 master DB 고정 — 제외 계보의 setup 마이그레이션 3개는 버렸다

**upstream**: [`c5835cd2`](https://github.com/mattermost/mattermost/commit/c5835cd2b10e8c0ba0f7b71b9d7035721dbab36e)
([MM-70290] Run app migrations locked to the master DB, #38084) — 3파일 +65, 2026-10-08 반영

**받은 것.** `doAppMigrations` 맨 앞의 `s.Store().LockToMaster()` / `defer UnlockFromMaster()`와 주석,
`testlib.GetMockStoreForSetupFunctions`의 `LockToMaster`·`UnlockFromMaster` mock 2줄, 새 테스트
`TestDoAppMigrationsRunsLockedToMaster`(spy store 포함). 우리 diff도 upstream과 같은 +65다.

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `app/migrations.go` `doAppMigrations` 머리 | `rctx := request.EmptyContext(...)`를 잠금보다 **먼저** 선언 | 잠금 6줄만 넣고 `rctx` 줄은 버렸다. 우리 함수는 `rctx`를 `type migration` **뒤**에 선언한다 | 선언 위치가 갈라져 생긴 충돌이다. 동작 차이는 없다 |
| `app/migrations.go` 마이그레이션 목록 | `doSetupBoardsProperties`·`doSetupManagedCategoryProperties`·`doSetupSessionAttributesProperties` 포함(우리보다 371줄 많음) | 받지 않음 — 이번 커밋이 건드린 것도 아니다 | 각각 제외한 `323841e9`(#35887 Integrated Boards), `69fbaece`(#36289 Managed Categories), `684ddb32`(#36934 Session Attributes)의 산물이다 |
| `app/migrations_test.go` 충돌 구간 | 위 셋의 테스트 `TestDoSetupBoardsProperties`·`TestDoSetupManagedCategoryProperties`·`TestDoSetupSessionAttributesProperties`(약 450줄) | 우리 파일을 유지하고 새 테스트와 `store` import만 덧붙였다 | 같은 제외 계보다 |

검증: 잠금을 뺀 상태에서 새 테스트가 `migrations must lock to master before touching the store`로 실패하고,
넣으면 통과(RED→GREEN). 기존 마이그레이션 테스트 8개, mock store를 쓰는 app·app/email·app/platform·api4
setup 계열 테스트 통과. 로컬 PG에 read replica가 없어 실제 복제 지연 상황은 재현하지 못했다(upstream 테스트 주석도 같은 한계를 밝힌다).

되돌릴 조건: 위 세 계보 중 하나를 들이면 그 setup 마이그레이션과 테스트가 이 함수·파일에 다시 들어온다.
그때 잠금 6줄은 함수 머리에 그대로 두면 된다.

## property field 읽기 request context 이관 — WithMaster 정리만 받고 property 본체는 버렸다

**upstream**: [`a3e171f7`](https://github.com/mattermost/mattermost/commit/a3e171f730781dc87e5eb0f36d556f9eb39fc22a)
([MM-70224] Migrate property field reads to request context, #37636) — 31파일 +388/-416, 2026-10-08 반영

**받은 것.** 섞여 들어온 일반 정리 — deprecated `store.WithMaster`·`sqlstore.WithMaster` 삭제,
`RequestContextWithMaster`에 로직 인라인, 두 `TestContextMaster` 삭제(`store/context.go`·`context_test.go`,
`store/sqlstore/context.go`·`context_test.go`). 우리 저장소에 `WithMaster` 호출부가 없어 동작 차이는 없다.

**버린 것.** 아래 27파일 전부. 이 커밋의 본체는 `PropertyFieldStore` 읽기 메서드 5개
(`Get`·`GetMany`·`GetFieldByName`·`GetFieldByNameForObjectType`·`GetForGroup`)의 `ctx context.Context`를
`rctx request.CTX`로 바꾸고 호출부를 따라 고치는 것이다. 그런데 **우리 `PropertyFieldStore`에는 `ctx` 인자가 처음부터 없다**
(`Get(groupID, id)`). 그 인자를 넣은 것은 제외한 `3fa87760`(#35808 Linked Properties, property 시스템 v2·`48f2fd08`
계보)이고, `GetFieldByNameForObjectType`·`GetForGroup`·`CountLinkedFields`·`CheckPropertyNameConflict`·`Update`의
`expectedUpdateAts`도 같은 계보라 우리에게 없다.

| 묶음 | 파일 (`server/channels/` 기준) | 우리 처리 |
|---|---|---|
| store 인터페이스·구현·레이어·mock·storetest | `store/store.go`, `store/sqlstore/property_field_store.go`, `store/retrylayer/retrylayer.go`, `store/timerlayer/timerlayer.go`, `store/storetest/mocks/PropertyFieldStore.go`, `store/storetest/property_field_store.go` | 버림 — 바꿀 `ctx` 인자가 없다 |
| localcachelayer | `store/localcachelayer/property_field_layer.go`·`_test.go`(우리에게 없음), `store/localcachelayer/main_test.go` | 버림 — property 캐시 레이어가 제외 계보다 |
| 레이어 템플릿 | `store/layer_generators/retry_layer.go.tmpl`·`timer_layer.go.tmpl` | 버림 — 우리 템플릿·생성물에는 원래 `"context"` import가 없다 |
| property 서비스 | `app/properties/property_field.go`·`property_value.go`·`access_control.go`, `access_control_attribute_validation.go`·`session_attributes.go`·`_test.go`(우리에게 없음) | 버림 — 호출부 `ctx`→`rctx` 치환과 Session Attributes(`684ddb32`)·속성 검증 계보 |
| app·api4 호출부 | `app/content_flagging.go`·`_test.go`, `app/content_flagging_report.go`·`_test.go`, `app/content_flagging_exposure_report.go`, `app/access_control.go`, `app/session_attributes.go`, `app/migrations.go`·`_test.go`, `api4/content_flagging.go` | 버림 — 넘길 `rctx` 인자가 받는 쪽에 없다 |

검증: `go build ./...`, `go vet ./channels/store/ ./channels/store/sqlstore/`, `store` 패키지 테스트,
`sqlstore`의 `TestRequestContextWithMaster`·`TestGetReplica` 통과.

되돌릴 조건: property 시스템 v2(`48f2fd08`·`3fa87760` 계보)를 들이면 `PropertyFieldStore`에 `ctx`가 생긴다.
그때 이 커밋의 property 본체를 다시 적용해야 한다(그 시점엔 `ctx`→`rctx` 치환이 그대로 맞는다).

## user_agent_platform에 Android 추가 — getPlatformName만 받고 Session Attributes 스키마는 버렸다

**upstream**: [`5d5d4e27`](https://github.com/mattermost/mattermost/commit/5d5d4e27523ed2d7a1fe4ea31210b173414e6d2d)
([MM-70389] Add Android to the user_agent_platform session attribute values, #38059) — 6파일 +179/-8, 2026-10-08 반영

**받은 것.** `app/user_agent.go`의 `getPlatformName` 수정 — OS가 Android이거나 Mattermost 모바일 앱이 iOS가 아니면
`"Android"`를 돌려준다(전에는 `"Linux"`). `app/user_agent_test.go`의 기대값 7곳 갱신과 Chrome OS·Linux 데스크톱·
Linux Desktop App 케이스 3개. **우리에게도 동작 변화가 있다** — `login.go:197`이 이 함수로 세션 `platform` 속성을 기록하므로
Android 기기 세션이 `"Android"`로 남는다. 활동 기록 모달(`activity_log.tsx`)은 Android를 `os`로 판별해 표시는 그대로다.

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `public/model/session_attributes.go` | `user_agent_platform` 선택지에 `{"name": "Android"}` 추가 | 버림 — 파일이 우리에게 없다 | Session Attributes 스키마는 제외한 `684ddb32`(#36934)의 산물이다. 우리가 받은 `bf53cd3345`(#36511)는 app 계층(`app/session_attributes.go`)뿐이다 |
| `public/model/session_attributes_test.go` | 선택지 테스트 | 버림 — 같은 이유 | 같은 계보 |
| `app/user_agent_test.go` `TestPlatformNamesAreSelectableSessionAttributeValues` | 파생 플랫폼 이름과 스키마 선택지의 drift guard | **이 테스트와 그것만 쓰던 `require`·`model` import를 뺐다** | `model.SessionAttributeSystemFields`·`IsValidSessionAttributeValue`가 우리에게 없어 빌드가 깨진다 |
| `app/session_attributes_test.go` | Android 세션이 `"Android"`로 저장되는지 확인 | 버림 | `ProcessSessionAttributesRequest`·`enableSessionAttributesCollection` 등 제외 계보 헬퍼를 쓴다(patch도 안 붙는다) |
| `app/migrations_test.go` | 이미 시드된 select에 새 선택지가 붙는지 확인 | 버림 | `doSetupSessionAttributesProperties`가 우리에게 없다 — 오늘 `c5835cd2` 항목과 같은 계보 |

검증: 수정 전 코드로는 `TestGetPlatformName`의 Android 기대값에서 실패(RED), 수정 후 통과(GREEN). `TestGetOSName`·
`TestGetBrowser*`·`TestLoginByIntune_*`·`TestRefreshRequestProvidedSessionAttributesIfNeeded` 통과, `go vet ./channels/app/` 통과.

되돌릴 조건: Session Attributes 계보(`684ddb32`)를 들이면 스키마 선택지 Android와 drift guard·SA·마이그레이션 테스트를
이 커밋에서 다시 가져온다. 그때 drift guard가 `getPlatformName`과 스키마의 일치를 지켜 준다.

## 채널 설정 미저장 경고 버그 — Managed Categories를 빼고 우리 handleSave fallback을 고쳤다

**upstream**: [`9b4ab46c`](https://github.com/mattermost/mattermost/commit/9b4ab46cc200e8e07fbec8475d2354dce5fcff60)
([MM-70402] Fix Channel Settings showing unsaved changes on open for channels with untidy stored text, #38115) —
6파일 +391/-45, 2026-10-08 반영

**받은 것.** `channel_settings_info_tab.tsx`의 `hasTextChanged`(원본끼리 비교, trim은 저장 payload에서만), 부모 알림과
SaveChangesPanel 표시를 하나로 합친 `hasUnsavedChanges`·`shouldShowPanel`, `channel_name_form_field`의 blur 검증 수정,
jest 테스트, Playwright 스펙 `unsaved_changes_on_open.spec.ts`. 통합 덕분에 우리 쪽에 있던 두 계산의 불일치
(부모용은 `discoverable`을 `showDiscoverableToggle`로 거르지 않았고 DM/GM 분기도 없었다)가 함께 사라졌다.

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `channel_settings_info_tab.tsx` `hasUnsavedChanges` | `defaultCategoryName`·`managedCategoryName` 비교 2줄 + 의존성 4개 | 빼고 나머지는 upstream 그대로 | 제외한 `69fbaece`(#36289 Managed Categories) 계보다 |
| 같은 파일 `handleSave` 저장 후 로컬 상태 재설정 | (이 커밋은 안 건드림) upstream은 이미 `?? channel.<field>` + `isDMorGroupChannel` 분기 | **fallback만** `?? ''` → `?? channel.<field>`로 고쳤다. DM/GM 분기는 넣지 않았다 | 새 테스트 "detects and saves an edit made on untidy stored text"가 patch 응답이 부분적일 때(`data: {}`) 손대지 않은 헤더가 `''`로 비워져 실패했다. 운영에선 서버가 채널 전체를 돌려줘 드러나지 않던 결함이다. upstream의 fallback은 제외한 `a8dc8baa`(#35255 DM/GM 자동번역, 비공개 모듈)에서, DM/GM 분기는 제외한 `3c792a05`(#36213)에서 왔다 |
| `channel_settings_info_tab.test.tsx` "reports no unsaved changes on a DM whose header ends in a newline" | DM 픽스처 `mockDirectMessageChannel` 사용 | 버림 | 픽스처와 채널 설정의 DM/GM 경로가 제외한 `3c792a05` 계보라 우리 테스트 파일에 없다 |
| Playwright `info_settings.ts` | `purposeInput = getByPlaceholder('Enter a purpose for this channel (optional)')`, 헤더도 전체 문구 | 우리 헤더 정규식(`/^Enter a header/`) 유지, `purposeInput`도 `/^Enter a purpose/`로. `saveChangesPanel`·`updatePurpose()`는 그대로 | 우리 placeholder가 `"Enter a purpose for this channel"`(괄호 없음)·다른 헤더 문구라 upstream 문자열이 맞지 않는다 |

검증: `channel_settings_modal/`·`channel_name_form_field/` jest 207개 통과(fallback 수정 전에는 2개 실패 — 위 두 행),
접촉 파일 eslint 오류 0, Playwright tsc 기준선과 동일(3건), prettier 통과. 새 Playwright 스펙은 메모상 우리 포크에서
채널 스펙이 돌지 않아 실행하지 않았다.

되돌릴 조건: Managed Categories(`69fbaece`)를 들이면 두 줄이 돌아온다. DM/GM 채널 설정 계보(`a8dc8baa`·`3c792a05`)를
들이면 `handleSave`의 DM/GM 분기와 DM 헤더 테스트가 돌아온다.

## Global Relay 사용자 지정 EML 헤더 — 설정만 들어오고 헤더는 붙지 않는다

**upstream**: [`4608b024`](https://github.com/mattermost/mattermost/commit/4608b024513c2faaaad978499c395619a9d90861)
([MM-70291] Add Global Relay custom EML header setting, #38010) — 12파일 +1037/-12, 2026-10-08 반영

**받은 것.** `GlobalRelayMessageExportSettings.CustomHeaderName`·`CustomHeaderValue`와 기본값, 검증(둘 다 있거나 둘 다
없음, `httpguts` 유효 헤더 이름, 예약 헤더 13종 금지, 값의 제어문자 금지 — 헤더 주입 방지), `IsGlobalRelayReservedHeader`,
시스템 콘솔 Message Export 입력란, `types/config.ts`, server en 4키·webapp en 6키, Cypress·Playwright 기본 설정, 테스트.

**발동하지 않는 이유.** 이 값을 읽어 EML에 헤더를 쓰는 곳은 `github.com/mattermost/enterprise/message_export/global_relay_export`
(비공개, `server/enterprise/external_imports.go:48`)뿐이다. 최신 upstream의 공개 코드에도 `CustomHeaderName`을 읽는 곳이 없다.
우리 포크에서는 설정 저장·검증까지만 동작한다. ledger "Mattermost 비공개 사설 모듈 커밋" 표에 등재했다.

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `docs/main/.../compliance-configuration-settings.mdx` | 설정 설명 30줄 | 버림 → 2026-11-11 복원(`Upstream-docs` 커밋) | 우리가 지운 문서 사이트(`1d3bbc63`) 경로 |
| `message_export_settings.test.tsx.snap`의 새 스냅숏 "enabled, globalrelay, custom customer type" | upstream 렌더링(`mattermost.com/pl/compliance-export?utm_…` 링크, 라벨 `Global Relay EML`) | `jest -u`로 **포크 렌더링 기준 재생성** — 링크 `https://okr.best/pl/compliance-export`, 라벨 `GlobalRelay EML`. 차이는 이 두 줄뿐 | 링크는 리브랜드. 라벨은 아래 후속 항목 |

**후속(이 커밋과 무관하게 발견).** `admin.complianceExport.exportFormat.globalrelay`의 문구가 우리는 `GlobalRelay EML`,
upstream은 `Global Relay EML`이다. upstream이 `db55f9fa43`(MM-66653, i18n 추출 도구 이관)에서 고친 줄인데 우리에게 반영되지 않았다 —
`1409fd4be0`이 복원한 두 건과 같은 종류의 누락이다. tsx `defaultMessage`·en.json·스냅숏을 함께 고치는 별도 작업이 필요하다.

검증: `public/model` Message Export·Global Relay 검증 테스트, `config` 패키지 테스트, `message_export_settings` jest 13개
(스냅숏 재생성 1, 나머지 4 통과), 리브랜드 대상 문구 없음.

되돌릴 조건: 없음. 비공개 모듈을 대체하는 자체 Global Relay 작성기를 만들면 이 설정을 그대로 쓰면 된다.

## Playwright 1.62 업그레이드 — docs를 버리고 e2e 기본 설정은 우리 서버 플래그에 맞췄다

**upstream**: [`85b0227d`](https://github.com/mattermost/mattermost/commit/85b0227d1d741e436b7e179cc839820a91279921)
(E2E/Playwright: Upgrade playwright@1.62 and its deps, #38014) — 26파일 +801/-2820, 2026-10-09 반영

**받은 것.** `@playwright/test` 1.61.1 → 1.62.1과 lib·루트 의존성 버전 올림, Docker 이미지 `v1.62.0-noble`,
테스트 Postgres 이미지 14 → 15, `resolveMattermostBootEnv` 분리와 기동 로그의 서버 env 요약(비밀값 마스킹),
제거된 `MM_FEATUREFLAGS_ENABLEREMOTECLUSTERSERVICE` env 정리와 `MM_FEATUREFLAGS_ENABLECONCURRENTREACT` baseline 추가,
MoveThreads Cypress 스펙 4개 삭제(우리도 `6086676938`에서 플래그를 막았다), 접근성 스펙 3건 수정,
`AccessControlSettings` 타입의 `SyncJobIntervalSeconds`·`AttributeRefreshIntervalSeconds`와 jest fixture 4개.
서버 필드는 이미 있었고([config.go](../server/public/model/config.go)) webapp 타입만 비어 있었다.

### 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `docs/main/.../abac-channel-access-rules.mdx`, `abac-team-channel-policies.mdx`, `abac-team-membership.mdx` | ABAC 문서에 사용자 속성 갱신 주기(`AttributeRefreshIntervalSeconds`) 설명 추가 | 버림 → 2026-11-11 복원(`Upstream-docs` 커밋) | 우리가 지운 문서 사이트(`1d3bbc63`) 경로 |
| `e2e-tests/playwright/lib/src/server/default_config.ts` FeatureFlags 충돌 3곳 | v11.11 서버 기준 플래그 목록으로 교체 | 우리 `server/public/model/feature_flags.go`에 **있는** 플래그만 받고 값은 우리 `SetDefaults` 기본값을 썼다 | 이 파일은 "서버 `make config-reset` 결과"를 본뜬다. 기준은 upstream 서버가 아니라 우리 서버다 |
| 같은 파일, 버린 플래그 | `ClassificationMarkings: true`, `GlobalAttributes: false`, `EnableDocs: false`, `ManagedChannelCategories: false`, `PostAttributes: false`, `PropertyFieldRank: true` | 넣지 않음 | 우리 서버에 없는 플래그다(분류 표시·Global Attributes·Managed Categories·property 계보를 제외) |
| 같은 파일, 받은 플래그 | `AttributeValueMasking`·`ChannelPermissionPolicies`·`PolicySimulation`·`TeamMembershipAccessControl` (true), `AggregatePluginMetrics`·`SessionAttributes`·`DiscoverableChannels` (false) | 그대로 받음 | 우리 서버에 있고 기본값도 같다 |
| 같은 파일, 우리 값 유지 | `CJKSearch: true`, `MobileEphemeralMode: false` | 우리 값 `CJKSearch: false`, `MobileEphemeralMode: true` 유지 | 반영 전부터 갈라져 있던 줄이다. 이 커밋에서 손대지 않았다 |
| `e2e-tests/playwright/package-lock.json` | upstream lock diff | 충돌 → **우리 lock을 기준으로** Node v24에서 `npm install --package-lock-only --ignore-scripts` 재생성 | `743c479dea`에서 `npm ci`가 받도록 직접 다시 만든 lock이라 텍스트 병합이 안 된다. 바뀐 `"peer": true` 3줄은 모두 버전이 바뀐 패키지 항목이다(churn 아님) |

### 검증

- 새 lock으로 `npm ci --dry-run`과 `npm ci` 통과. `@playwright/test` 1.62.1, `testcontainers` 12.1.0, `chalk` 6.0.0 설치 확인
- playwright `npm run tsc`: 반영 전후 같은 3건(`apostrophe_values.spec.ts`의 `@mattermost/types/properties_user`,
  `display_name_in_selector.spec.ts`의 `managed` 2건) — 제외한 ABAC 계보 스펙의 기존 오류이고 새 오류는 없다
- 변경한 playwright 파일 eslint 오류 0(경고 2: `default_config.ts` max-lines, 기존 TODO 주석), prettier 통과
- webapp jest `policy_details`·`permission_policy_details`·`team_access_policies_tab/` 5 suites 50개 통과
- e2e 실주행은 하지 않았다. 우리 포크에서 Playwright 채널 스펙이 원래 돌지 않는다

### 되돌릴 조건

- 제외한 계보(분류 표시·Global Attributes·Managed Categories·property)를 들이면 해당 플래그를 `default_config.ts`에 더한다.
- 다음 Playwright 업그레이드 커밋도 lock은 같은 방식(우리 lock 기준 재생성)으로 처리한다.

## v12 미사용 설정 필드 제거 — 11개 모두 받았고 제외 계보와 엮이지 않는다

**upstream**: [`87c84ef1`](https://github.com/mattermost/mattermost/commit/87c84ef1772e85e45c4a338b199a4b668fffb4aa)
(MM-70018: Remove unused config fields for v12, #37743) — 23파일 +93/-178, 2026-10-09 반영

**받은 것.** config 필드 11개 제거와 그 검증·기본값·diff·sanitize·테스트 정리, api4 ES 연결 테스트 핸들러의 nil 우회,
server en 3키, webapp 타입 3필드, e2e 기본 설정, 새 테스트 `TestFileStoreUnknownConfigKeys`(옛 키는 로드 때 무시하고 저장 때 지운다).

| 필드 | upstream 근거 |
|---|---|
| `ElasticsearchSettings.BulkIndexingTimeWindowSeconds` | v8.0 제거 예정 |
| `ClusterSettings.EnableExperimentalGossipEncryption` | `EnableGossipEncryption`으로 대체 |
| `ExperimentalSettings.ClientSideCertEnable` | 인증서 인증 제거 뒤 항상 false |
| `TeamSettings.ExperimentalViewArchivedChannels` | 항상 true |
| `CloudSettings.CWSMock` | 읽는 곳 없음 |
| `PluginSettings.ChimeraOAuthProxyURL` | v8.0부터 미사용 |
| `DataRetentionSettings.EnableBoardsDeletion`·`BoardsRetentionDays` | #24231에서 deprecated |
| `SqlSettings.AtRestEncryptKey` | 생성·검증만 하고 암호화에 쓰지 않음 |
| `NativeAppSettings.EnableIntuneMAM` | `IntuneSettings.Enable`로 대체 |
| `GuestAccountsSettings.AllowEmailAccounts` | 테스트만 씀 |

### 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `server/public/model/config.go` `TeamSettings` 구조체 | `ExperimentalViewArchivedChannels` 삭제 + 정렬 | 우리 블록에서 그 필드와 Deprecated 주석만 지우고 gofmt | 우리는 `EnableChannelCategorySorting`을 `ExperimentalSettings.ExperimentalChannelCategorySorting`으로 옮겨 정렬 공백이 달랐다. 의미 차이 없음 |

upstream도 e2e 기본 설정(Cypress JSON 2개, Playwright `default_config.ts`)과 webapp 타입에 `ClientSideCertEnable`·
`EnableBoardsDeletion`·`BoardsRetentionDays`·`ChimeraOAuthProxyURL`·`CWSMock`을 남겼다. 우리도 똑같이 남겼다.
`server/config/client.go`의 `props["CWSMock"]`와 `selectors/cloud.ts`의 `isCwsMockMode`는 빌드 상수 `model.MockCWS`에서
오는 클라이언트 prop이라 이번에 지운 필드와 다르다. upstream 최신 master에도 남아 있다.

### 제외·spec 계보와 엮이는가?

ledger 제외·spec 전환 부록의 커밋 206개 diff에서 11개 필드를 찾았다. 6개가 걸렸고 **기능적으로 쓰는 커밋은 없다.**

| 커밋 | 부록 | 필드와의 관계 |
|---|---|---|
| `1d3bbc63`·`6417c934`·`eee6722e`·`f091e95e` | 제외 | `docs/` 문서 사이트가 필드 이름을 언급할 뿐이다. 당시 우리는 그 문서 사이트가 없었다(2026-11-11 복원) |
| `2ada8d76` 공개 채널 메시지 검색 | spec | ES 구조체 정렬이 바뀌며 `BulkIndexingTimeWindowSeconds` 줄이 같이 움직였다. 기능은 이 필드를 쓰지 않는다 |
| `e3fbf871` Go 1.26.2 | spec(010, 이행 완료) | `NewPointer(x)`→`new(x)` 기계적 치환이 이 필드 줄에도 걸렸다 |

나중에 이 커밋을 받으면 이미 지운 줄을 고치려다 충돌이 난다. 해소는 그 줄을 지우는 것으로 끝난다.
필드를 남겨 두는 쪽이 불리하다. 이후 upstream 커밋은 필드가 없다는 전제로 `config.go`·테스트·타입을 고치기 때문이다.

### 검증

- 남은 참조: upstream과 같은 e2e·타입 5필드 외에 없다(`git grep`)
- `go build ./...`, 접촉 패키지 `go vet` 통과
- `go test ./public/model/ ./config/ ./scripts/config_generator/` 통과, `TestFileStoreUnknownConfigKeys` 2개 하위 테스트 통과
- api4 `TestElasticsearch*`·`TestGetConfig`·`TestUpdateConfig`·`TestPatchConfig`·`TestCreateChannel`·`TestGetPublicChannelsByIdsForTeam`·
  `TestCreateUser`·`TestCreateUserWebSocketEvent`, app `TestPluginAPIGetConfig`·`TestPluginAPIGetUnsanitizedConfig` 통과
- `webapp/platform/types` 빌드 통과. webapp 소스에서 지운 타입 필드를 쓰는 곳 없음

### i18n 후속

server en에서 지운 3키 중 `model.config.is_valid.encrypt_sql.app_error` 하나가 server `ko.json`에 남아 orphaned다.
나머지 2키(`client_side_cert_enable`, `experimental_view_archived_channels`)는 ko에 원래 없었다.

### 되돌릴 조건

- 없음. 제외 계보를 들일 때 위 표의 충돌만 처리한다.

## 채널 전환 뒤 이전 채널로 전송되는 버그 — 우리 draftRef에도 같은 가드를 걸었다

**upstream**: [`441e45a9`](https://github.com/mattermost/mattermost/commit/441e45a91441f48151337ff991acfbb3af382ec3)
([MM-63470] Fix messages being sent to the previous channel after /msg or Cmd+K, #37928) — 7파일 +564/-14, 2026-10-09 반영

**받은 것.** 세 갈래 수정을 그대로 받았다.
1. `onSubmit(channelId, rootId, draft, …)` — 전송 대상을 draft가 아니라 에디터 prop에서 받는다.
2. `handleDraftChange`의 `setDraft`를 함수형 업데이터로 바꿨다. 다른 채널/스레드의 늦은 콜백(느린 전송, 업로드 완료)이 화면 draft를 덮지 않는다.
3. 채널 전환 시 draft 리셋을 `useEffect`에서 렌더 시점(`if (draft.channelId !== channelId …) setDraft(draftFromStore)`)으로 옮겼다.

`create_comment.test.jsx`·`use_submit.test.tsx` 변경과 Playwright 스펙 `draft_channel_switch.spec.ts`(신규)도 받았다.

### 바꾼 것

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| `advanced_text_editor.tsx` 리셋 블록 위치 | `handleShowPreview` 위에 삽입 | 리셋 블록만 넣음 | 우리는 Lexical 통합(`9fae005295`)에서 미리보기 토글을 지웠다 |
| `use_submit.tsx` 전송 호출 | `onSubmit(channelId, rootId, submittingDraft, …)` | `onSubmit(channelId, rootId, draftForApi, …)` | 우리 markdown 변환(`73f763f5c2`, GFM 표 정규화·URL 밑줄)을 유지했다 |
| `handleDraftChange`의 `draftRef.current = draftToChange` | (upstream에 없음) | `draftRef.current`와 channelId·rootId가 같을 때만 갱신 | **의미 충돌.** 멘션 개선(`c60016e92d`)이 넣은 즉시 갱신이다. 전송 base가 `draftRef`라서, 가드가 없으면 늦은 콜백이 이전 채널 draft를 남긴다. 그러면 새 채널 전송에 그 draft(빈 첨부 등)가 실려 간다 |

**가드 테스트 (포크 신규).** `should not submit the previous channel draft as the base after a late submit resolves`.
A 채널 전송이 대기 중일 때 B로 옮긴다. 그다음 전송을 끝내고 B에서 다시 전송한다. B draft의 첨부가 실려야 한다.
- 가드 없음(RED): `onSubmit("other_channel_id", "", {channelId: "current_channel_id", fileInfos: []…})`. 대상은 B인데 내용은 A의 빈 draft다.
- 가드 적용(GREEN): 통과(단독·파일 전체 실행 모두).

### 남은 red — upstream 신규 jest 4건

4건 모두 upstream 원형 그대로 두었다. 우리 하네스로 옮길 수 없다.

- `getByPlaceholderText`·`toHaveValue`·`fireEvent.input`은 textarea 전용이다. upstream 기본 작성창은 `<Textbox>`(textarea)이고, WYSIWYG는 `WysiwygEditor` 플래그(기본 false) 뒤의 Tiptap이다. 우리는 Lexical을 조건 없이 쓴다.
- id로 찾아 `userEvent.type`을 해도 **jsdom에서 Lexical에 입력이 들어가지 않는다.** 실측 결과 `textContent: ""`, `updateDraft` 호출 0회였다. 3·4번(전송이 전환 뒤에 끝나는 경우)을 id 조회로 옮겨 봤지만 같은 이유로 실패해서 되돌렸다.
- 앞선 `0fed2262` 절의 "`MM-69928` 격리 실행 통과"는 입력이 실제로 들어가서가 아니라, 확인할 호출이 없어서 단언이 그냥 통과한 것으로 보인다. 이 테스트는 파일 전체 실행에서 순서에 따라 통과와 실패가 바뀐다.

기준선 대비 실패 목록 diff는 이렇다. 기준선 11건, 반영 후 14건이다. 추가된 것은 upstream 신규 4건이고, `MM-69928`은 이번 실행에서 통과했다. `advanced_text_editor/` 디렉터리의 나머지 suite와 `create_comment` suite는 통과했다.

### 관찰 — jsdom에서만 확인, 실제 앱 미확인

`lexical_text_editor.tsx`의 `ValueSyncPlugin`은 외부 `value`를 두 경우에만 반영한다. 처음 마운트될 때와 값이 비워질 때다.
jsdom 탐침에서 두 채널 모두 비어 있지 않은 draft를 둔 채 A→B로 옮기면, 에디터에 A의 텍스트가 남았다(반영 전후 같음).
실제 앱에서는 문제를 겪은 적이 없다고 사용자가 확인했다. 그래서 수정하지 않았다.
재현 절차: A에 입력하고 보내지 않은 채 B로 이동 → B에도 입력하고 보내지 않은 채 A로 복귀 → 에디터에 B의 글이 남아 있는지 본다.

### 검증

- 위 가드 테스트 RED→GREEN, 에디터 suite 기준선 diff(위)
- 접촉 파일 eslint: 새 오류 0(기존 4건은 HEAD에서도 같음)
- playwright `tsc` 오류가 기준선과 같은 3건, 새 스펙 eslint·prettier 통과. 우리 포크에서 Playwright 채널 스펙은 돌지 않는다(`post_textbox` testid 부재)

### 되돌릴 조건

- Lexical 테스트 하네스가 입력을 받게 되면 upstream 4건을 id·`textContent` 조회로 옮겨 살린다.
- `draftRef` 즉시 갱신(`c60016e92d`)을 없애면 가드도 함께 지운다.
---

## ABAC 렌더 시점 파일 권한 판정 — property v2 훅은 버리고 CPA 경로에 다시 걸었다

**upstream**: [`c8b1cc00`](https://github.com/mattermost/mattermost/commit/c8b1cc0046c9ab53de4cb33804a7b4bc5cd03a83)
(MM-68283 - Add render-time ABAC permission decisions for file upload/download, #36820) — 79파일 +4695/-710, 2026-10-11 반영

**받은 것.** 기능 본체는 그대로 받았다.
- 결정 API `POST /api/v4/access_control/decisions/actions/search`, `app/access_control_decision.go`, `model/access_control_decision.go`
- 게시물·스레드·고정 게시물 ETag에 정책 epoch·사용자 속성 epoch를 붙이는 `AppendABACEtag`, `GetPostsEtag(channelID, userID, …)` 시그니처 변경
- localcache epoch 캐시 2종(`AccessControlPolicyEtag`·`UserPropertyValuesEpoch`)과 클러스터 이벤트 2종, sqlstore `GetEtagEpoch`·`GetUserPropertyValuesEpoch`
- `attributeBasedAccessControlEnabled()` 술어, ABAC 토글 시 캐시를 비우는 설정 리스너, `invalidateAttributeViewCache`와 `attributeViewNeedsRefresh`
- 웹앱 render_permissions 스토어·`useRenderPermission`·업로드 버튼 `aria-disabled`·WS 이벤트, e2e 스펙 재편(`render`·`live_updates`·`edge_cases` 3개 신설, `download`·`upload_combined` 삭제)

**엔진이 없어 발동하지 않는다.** 우리 빌드는 `ch.AccessControl == nil`이라 결정 API가 언제나
`DefaultWhenInactive: true`(허용)를 돌려준다. `EnableAttributeBasedAccessControl` 기본값이 꺼져 있어
ETag도 기존 값 그대로다. 웹앱은 `FeatureFlagPermissionPolicies`(기본 true)일 때 채널마다 결정 API를
한 번 부른다 — 응답은 항상 허용이라 화면은 바뀌지 않고 요청만 1회 는다. 비공개 모듈 부록에 같은 사유로 올렸다.

### 버린 것 — 제외한 계보의 코드라 받을 자리가 없다

| upstream 자리 | 버린 내용 | 이유 |
|---|---|---|
| `app/property_field.go` `UpdatePropertyFields`·`DeletePropertyField`의 훅, `anyUserObjectType` | 필드 수정·삭제 시 `invalidateAllUserAttributeCaches()` | property v2(48f2fd08 → 9f1fe90b) 시그니처다. 우리 `UpdatePropertyField`는 얇은 래퍼라 `bypassProtectedCheck`·`clearedIDs`·`ObjectType`이 없다. 대신 CPA 경로에 걸었다(아래) |
| `app/property_value.go` `resolveValueBroadcastParams`와 WS 브로드캐스트 블록 | 값 변경 WS 이벤트 | 같은 계보의 PSAv2 브로드캐스트다. 훅 호출 줄만 받았다 |
| `localcachelayer/layer.go` PropertyField 캐시 일습 | 상수·필드·생성·클러스터 핸들러·`PropertyField()`·`Invalidate` 줄 | 같은 계보의 캐시다. epoch 캐시 2종만 받았다 |
| `localcachelayer/main_test.go` `mockPropertyFieldStore` | PropertyField 목 | 위와 같다 |
| `app/access_control.go` `ResourceAttributesInPoliciesEnabled` | 채널 속성 정책 플래그 술어 | 미반영 커밋의 문맥이다. 이번 커밋의 변경분이 아니다 |
| `app/access_control_test.go` `TestGetAccessControlFieldsAutocompleteNativeAttributes` | 고유 속성 자동완성 테스트 | 제외한 Phase 5(84a554b2)의 테스트다 |
| `app/post_test.go` `TestGetPostsForView` | 게시물 조회 테스트 | 우리에게 없는 `GetPostsForView` 대상이다. 충돌 블록에 문맥으로 딸려 왔다 |
| `metrics.go` 클러스터 이벤트 목록 | `ClusterEventUpdateSessionAttributes`·`ClusterEventInvalidateCacheForPropertyFields` | 우리 model에 없는 이벤트다. 신규 epoch 이벤트 2종만 넣었다 |
| `api/v4/source/definitions.yaml` | Recap 계열 스키마 6종 | 충돌 블록에 딸려 온 미반영 커밋 문맥이다. ABAC 스키마 7종만 받았다 |
| `e2e-tests/playwright/lib/src/index.ts` | `wysiwyg_helpers`·`TextInputSetting` export | 이번 커밋 변경분은 `expectFilesVisible`·`expectFilesRedacted` 한 줄이다. `TextInputSetting`은 이미 있다 |
| 웹앱 `store.ts`·`initial_state.ts`·`reducers/entities/index.ts` | `properties` 상태, `ScheduledRecap`·`RecapLimitStatus` 타입 | 충돌 블록 문맥이다. `renderPermissions`만 넣었다 |
| `websocket_actions.ts` import | `getFeatureFlagValue` | 우리 파일에서 쓰지 않는다 |

### 바꾼 것 — 우리 트리에 맞춰 다시 걸었다

| 자리 | upstream | 우리 처리 | 이유 |
|---|---|---|---|
| 필드 변경 무효화 | `UpdatePropertyFields`·`DeletePropertyField`에서 `ObjectType == user`일 때 | `PatchCPAField`(갱신 성공 직후)·`DeleteCPAField`(삭제 성공 직후)에서 무조건 | 우리 트리의 사용자 속성은 CPA 그룹뿐이고 필드에 `ObjectType`이 없다. CPA 필드 = 사용자 속성 필드다 |
| `invalidateUserPropertyValuesEpoch(s)`의 대상 판정 | `model.PropertyFieldObjectTypeUser` | `model.PropertyValueTargetTypeUser` | 상수가 v2에만 있다. 값은 둘 다 `"user"`라 의미가 같다 |
| `DeletePropertyValue` 무효화 | 지운 값의 `TargetType`·`TargetID`로 한 사용자만 | `invalidateAllUserAttributeCaches()`로 전체 | 우리 함수는 `valueID`만 받는다. upstream은 v2 코드에서 값을 먼저 읽어 둔다. 호출자가 플러그인 API 하나뿐이라 조회 쿼리를 늘리지 않고 넓게 비운다 |
| `UpsertPropertyValues` 무효화 인자 | `result` | `upsertedValues` | 변수명만 다르다 |
| `property_value_test.go` | 기존 파일에 테스트 추가 | 파일 신설, `TestInvalidateUserPropertyValuesEpochs_GatedOnABAC`만 담음 | 우리 트리에는 이 테스트 파일이 없었다. 상수는 위와 같이 바꿨다 |
| e2e `file_permissions.spec.ts` | (upstream은 이미 `file_permissions_download.spec.ts`로 나눈 뒤 이번에 삭제) | 우리 단일 스위트를 지우고 upstream 3개 스펙 + `helpers.ts`를 받았다 | upstream이 스위트를 다시 짰다. 신규 스펙의 의존(`enableABAC`·`support.ts` 함수·CPA 헬퍼)은 전부 우리 트리에 있다 |

**가드 테스트 (포크 신규).** `TestCPAFieldMutationsMarkAttributeViewStale`는 `PatchCPAField`·`DeleteCPAField`가 AttributeView를 stale로 표시하는지 확인한다.
- 훅 없음(RED): 두 서브테스트 모두 `Should be true` 실패
- 훅 적용(GREEN): 통과

### 검증

- 서버 대상 테스트 통과: app의 신규 ABAC 테스트 6종 + CPA 가드 + `TestPatchCPAField`·`TestDeleteCPAField`, sqlstore `GetEtagEpoch` 4건, localcache epoch 캐시 6건, api4의 결정 API·파일·게시물 ETag 경로
- localcache 패키지 전체 통과(기준선 실패 `BackfillSchemeId` 제외)
- `make migrations-extract`·`make store-layers`·`make mocks` 재실행 후 변경 0건
- 웹앱 jest 7개 suite 209건 통과. `check-types` 11건은 모두 기준선 파일(ldap 마법사·lexical·post_view)이다. 접촉 파일 eslint 오류 0건
- e2e 신규 스펙은 실행하지 않았다. ABAC 엔진이 없어 정책 판정 자체가 일어나지 않는다

### 되돌릴 조건

- property v2 계보를 들이면 CPA 경로의 훅 2개를 지우고 upstream의 `UpdatePropertyFields`·`DeletePropertyField` 훅으로 옮긴다. 같이 PropertyField 캐시도 받는다.
- `DeletePropertyValue`가 값을 미리 읽게 되면 대상 사용자 한 명만 비우도록 바꾼다.
- 자체 ABAC 엔진을 `RegisterAccessControlServiceInterface`로 등록하면 결정 API·ETag·업로드 버튼이 그대로 발동한다. 그때 e2e 3개 스펙을 돌려 확인한다.
---

## App.GetUser request context 이관 — 제외 계보의 충돌 블록을 버리고 포크 호출자 6곳을 고쳤다

**upstream**: [`c57bd5a8`](https://github.com/mattermost/mattermost/commit/c57bd5a8466ffb943748b02e8ce27d56f40df569)
([MM-70230] Migrate App.GetUser to request context, #37923) — 99파일 +503/-499, 2026-10-11 반영

**받은 것.** MM-56633 store-context 캠페인의 기계적 치환을 그대로 받았다.
- `App.GetUser`·`App.HasPermissionTo` 첫 인자에 `rctx request.CTX` 추가
- 이를 부르던 `SessionHasPermissionToUser`, `ValidateDesktopToken`, `GenerateMfaSecret`·`ActivateMfa`·`DeactivateMfa`,
  `UpdateHashedPasswordByUserId`, `VerifyUserEmail`, `CreateTermsOfService`, `GetCustomStatus` 등에도 rctx 추가
- 플러그인 API `GetUser`·`GetUserCustomStatus`·`HasPermissionTo`는 공개 시그니처를 유지하고 `PluginAPI.ctx`를 넘긴다
- app·api4·slashcommands·mmctl·테스트 헬퍼(`getUserFromDB`)의 호출자 치환

### 버린 것 — 제외한 계보의 코드라 받을 자리가 없다

충돌 블록의 upstream 쪽은 전부 이 커밋의 변경분이 아니라 문맥으로 딸려 온 제외 계보 코드였다. HEAD 쪽을
남겼고, 같은 파일의 자동 병합분(rctx 치환)은 유지했다.

| upstream 자리 | 버린 내용 | 이유 |
|---|---|---|
| `app/recap_limits.go`, `app/scheduled_recap.go` (우리에게 없음) | 파일 전체의 rctx 치환 | 제외한 25f3a75c(Scheduled Recaps, #35495)가 만든 파일이다 |
| `app/recap.go` 충돌 4곳 | `SaveRecapIfUnderDailyLimit` 분기, `RegenerateRecap` 한도·쿨다운 검사, `getRemainingPostsForRecap` 호출, 한도 오류·쿨다운·토큰 추정 헬퍼 일습 | 같은 25f3a75c의 Recap 한도 기능이다. 우리 `fetchPostsForRecap`의 `GetUser` 치환 1줄만 받았다 |
| `api4/recap.go` 충돌 1곳 | `getRecapLimitStatus` 핸들러 | 같은 계보다. upstream 변경은 이 핸들러 안의 1줄이었다 |
| `app/properties/access_control_attribute_validation(_test).go` (우리에게 없음) | `PermissionChecker` 타입에 rctx 추가 | 제외한 property v2 계보(9f1fe90b → 3b64a2ac)의 파일이다 |
| `app/authorization.go` 충돌 1곳 | `SessionHasPermissionToEditPropertyField` 외 property field 권한 함수 11개 | 같은 property v2 계보(e8632bd4 admin 권한 레벨 등)다 |
| `app/server.go` 충돌 1곳 | CPA 훅 등록 블록(라이선스·접근 제어·속성 검증·값 감사·필드 한도·세션 속성·타입 변경 정리) | 같은 계보다. upstream 변경은 이 안의 `permChecker` 2줄이었다 |

### 바꾼 것 — 포크 전용 호출자에 rctx를 넘겼다

upstream에 없는 코드라 커밋이 치환하지 못했다. 모두 rctx가 이미 스코프에 있어 그대로 넘겼다.

| 자리 | 우리 처리 | 출처 |
|---|---|---|
| `app/org_role.go` `syncUserOrgProfileToProps` | `a.GetUser(rctx, item.UserID)` | 포크 조직 역할 기능 |
| `app/org_role_test.go` 2곳 | `th.App.GetUser(th.Context, …)` | 같은 기능의 테스트 |
| `app/post.go` `GetRecentMentionsForUser` | `a.GetUser(rctx, userID)` | 포크 최근 멘션(888f6d7837, #203) |
| `api4/post.go` `getRecentMentionsForUser` | `SessionHasPermissionToUser(c.AppContext, …)` | 같은 기능 |
| `api4/custom_profile_attributes.go` `patchCPAValues`·`patchCPAValuesForUser` | `SessionHasPermissionToUser(c.AppContext, …)` | upstream은 property v2 계보에서 이 검사를 `SessionHasPermissionToSetPropertyFieldValues`로 바꿨다. 우리는 그 계보를 제외해 옛 검사가 남아 있다 |

### 검증

- `go build ./...`·`go vet ./...` 통과. 포크 호출자 6곳은 이 두 명령으로 찾았다
- app 대상 테스트 통과: `GetUser`·`HasPermissionTo`·`SessionHasPermissionToUser`·MFA·`VerifyUserEmail`·약관·커스텀 상태·조직 역할·최근 멘션·데스크톱 토큰·Recap 계열(`-run` 정규식)
- api4 대상 테스트 통과: 위 계열 + CPA 핸들러
- `app/slashcommands` 패키지 전체 통과

### 되돌릴 조건

- Scheduled Recaps(25f3a75c)를 들이면 버린 Recap 한도 코드가 그 커밋과 함께 들어온다. 이 커밋을 다시 볼 필요는 없다 — 그 시점 우리 트리의 `GetUser`가 이미 rctx 시그니처라 25f3a75c adapt 때 호출만 맞추면 된다.
- property v2 계보를 들이면 `api4/custom_profile_attributes.go`의 `SessionHasPermissionToUser` 검사가 upstream의 property field 권한 검사로 바뀐다.

## OpenSearch 플러그인 감지(AWS) 수정 — server는 그대로 받고 docs 1개를 버렸다

**upstream**: [`0760aee3`](https://github.com/mattermost/mattermost/commit/0760aee32b79fe98997a76b9363648e0ea3a5dae)
([MM-70529] Fix OpenSearch plugin discovery on AWS, #38280) — 9파일 +69/-118, 2026-10-13 반영

**받은 것.** server 8파일 전부.

- ES·OpenSearch `fetchServerInfo`가 플러그인 목록을 `_nodes/plugins` 대신 `_cat/plugins`로 받는다. AWS OpenSearch는 nodes API가 플러그인 목록을 제대로 주지 않아, ICU가 있어도 시작을 거부했다.
- 노드별 analysis-icu 사전 검사와 `ent.elasticsearch.analysis_icu_required` 오류를 없앴다. ICU 부재는 posts 인덱스 템플릿 생성 실패(`icu_tokenizer`)로 드러나고, 그 오류 문구에 "모든 노드에 analysis-icu 설치 확인" 안내를 붙였다.
- 검색 엔진 watcher의 `Start() failed, will retry` 로그를 Warn에서 Error로 올렸다.

선행 커밋 929a2e9e(#37873)는 이미 `2ff56a0ba5`로 반영돼 있어 서버 쪽은 자동 병합됐다. ko.json에는 지워진 `analysis_icu_required` 키가 원래 없어 orphaned가 생기지 않는다.
`create_template_posts_if_not_exists.template_create_failed`는 영문 원문이 길어졌는데 ko는 옛 문구 그대로다(i18n 후속 대상).

**버린 docs 내용** (우리가 지운 `docs/main/` 경로, 1d3bbc63 문서 사이트 계보 제외). 2026-11-11 문서 사이트 계보 복원에서 아래를 모두 다시 반영했다(`Upstream-docs` 커밋).

| 파일 | upstream 변경 | 버린 내용 요지 |
|---|---|---|
| `docs/main/deployment-guide/scale/enterprise-search.mdx` (+1/-1) | 장애 시 로그 메시지 표의 1행 수준 변경 | `Search engine watcher: Start() failed, will retry` 행의 수준을 `Warn`에서 `Error`로 고쳤다. 설명(`next_backoff` 필드로 다음 재시도까지 시간 표시)은 그대로다. 위 watcher 코드 변경과 짝을 이루는 문서 수정이다 |

**검증.** `go build ./...`, `go vet ./enterprise/elasticsearch/... ./channels/app/platform` 통과.
httptest 기반 `TestStart*`·`TestCJK*`·`TestWrap*`(ES·OpenSearch)와 `TestRunSearchEngineWatcher` 통과.
실제 ES가 필요한 suite 98건은 로컬에 ES·OpenSearch 컨테이너가 없어 `connection refused`로 실패한다. 반영 전 HEAD에서도 같은 98건이 실패해 목록 diff가 비었다.

### 되돌릴 조건

- 2026-11-11 문서 사이트 계보 복원에서 위 docs 1행을 다시 반영했다(`Upstream-docs` 커밋).

## Cypress·Playwright E2E 스펙 안정화 — 제외·spec 계보에 걸린 3파일은 버렸다

**upstream**: [`01fd4cfe`](https://github.com/mattermost/mattermost/commit/01fd4cfe26b5fdb11f37a6785ebe7fe8594638ba)
(Stabilize flaky Cypress and Playwright E2E specs, #38300) — 22파일 +375/-283, 2026-10-13 반영

**받은 것.** 자동 병합된 19파일(Cypress 10, Playwright 9). 고정 timeout을 준비 상태 단언으로 바꾸고,
비밀번호 재설정 메뉴 타깃팅·멘션 배지 격리·이미지 비율 fixture·BoR·ABAC 메뉴 대기를 고쳤다. Cypress는 smtp·DB URL을 환경변수에서 읽는다.

**버린 것** (충돌 3파일 모두 우리 쪽 유지).

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `playwright/lib/src/ui/components/channels/post_create.ts` | `postMessage`의 첨부를 `filechooser` 대신 `input[type=file]`에 `setInputFiles`로 넣고, 업로드 API 응답(`uploadResponsePromise`)을 미리보기 확인 **전에** 기다린다. `waitUntilFilePreviewContains`를 `waitUntil` 폴링에서 `expect(...).toHaveCount`로 바꾸고 `duration`·`waitUntil` import를 지웠다. `toggleBurnOnRead`는 `toBeVisible` 대신 `toBeAttached`+`toBeEnabled`로 기다린다 | `uploadResponsePromise`는 제외한 `b052f346`(#36054 E2E 샤딩 전면 개편)에서 들어온 코드라 우리 파일에 없다. 우리는 옛 `filechooser` 방식 그대로다 | `b052f346`을 들이거나 첨부 업로드 flake가 실제로 문제 되면 위 세 변경을 직접 이식한다(업로드 응답 대기는 `page.waitForResponse('/api/v4/files' POST 2xx)`) |
| `playwright/specs/functional/channels/content_flagging/deletion-report/deletion-report.spec.ts` | 플래그된 게시물 제거를 API(`removeFlaggedPost`) 대신 UI 흐름(`setReportCardByPostID`→`openViewDetails`→`clickRemoveMessage`→`enterConfirmationComment`→`confirmRemoveWithoutReport`)으로 바꾸고, 마지막 첨부 파일명 단언을 지웠다. 주석을 `// #` 형식으로 맞췄다 | `confirmRemoveWithoutReport`는 spec 전환한 `f0360a83`(#36340 Data spillage report UI)의 메서드라 우리 lib에 없다(받으면 tsc 실패). 우리 테스트는 `test.fixme`로 꺼져 있다 | `f0360a83` spec 구현 때 upstream 형태로 교체한다 |
| `playwright/specs/functional/system_console/single_channel_guests.spec.ts` | 다중 채널 게스트 테스트에서 카운트를 읽는 `readGuestCount`(게스트 설정 patch→reload→숫자 추출)를 만들고 `expect.poll`(최대 180초)로 기준값과 +1 증가를 기다린다 | 우리 파일은 원본 `461db711` 버전이라 이후 upstream 구조 개편(358줄 추가/434줄 삭제 규모 차이)을 받지 않았다. 해당 테스트 블록의 위치·헬퍼가 달라 hunk가 붙지 않는다 | 이 스펙을 upstream 구조로 다시 맞추는 커밋을 들일 때 함께 반영한다. 카운트 지연 flake가 보이면 `expect.poll` 패턴만 이식한다 |

**검증.** Playwright lib 재빌드 후 `tsc -b`(루트+workspaces) 오류 목록이 반영 전과 같다(11건, 전부 기존). Cypress `tsc -b` 오류 목록도 같다(10건).
변경 19파일 eslint 오류 0(경고 1 — `popover_fields.spec.ts`의 기존 TODO 주석). 새 Cypress fixture 참조(`image-small-height.png`·`image-small-width.png`)는 모두 있다.
E2E 실주행은 하지 않았다(Cypress는 로컬 미운영, Playwright 채널 스펙은 포크 격차로 기준선 실패).

### 되돌릴 조건

- 위 표의 "되살릴 조건" 참조.

## React 19 업그레이드 — 포크 편집기는 우리 코드에 타입만 입혔다

**upstream**: [`4322d9e9`](https://github.com/mattermost/mattermost/commit/4322d9e9a2dbef25b3860ec2279afd6634ceb61f)
(Update the web app to React 19, #38311) — 154파일 +530/-458, 2026-10-14 반영

**받은 것.** react·react-dom·react-is·@types 19.2.8(webapp 루트에도 고정해 사본 하나), @mui·@floating-ui·react-day-picker 상향,
`@types/react-bootstrap` 패치, `createRoot` 단일 진입(webapp 쪽 `EnableConcurrentReact` 분기 제거), 플러그인용 `window.ReactDOM`에
react-dom과 react-dom/client를 합친 객체 노출, 툴팁 자식 ref를 `props.ref`로 읽기, `useThreadRouting.clear()` 가드, codemod 잔여분, 스냅샷 재기록, E2E 안정화.

**버린 것** (제외한 계보의 파일이라 우리 트리에 없다).

| 파일 | upstream 변경 | 출처 계보 | 되살릴 조건 |
|---|---|---|---|
| `admin_console/global_attributes/attribute_details/attribute_plugin_source.tsx` | `__ownedIds` → `ownedIds` | Global Attributes·property v2(38b66d22·48f2fd08) | 계보 도입 시 |
| `admin_console/global_attributes/classification_attribute/classification_attribute.tsx` | `import React, {type JSX}` | 채널 속성 표시(75a26632) | 계보 도입 시 |
| `advanced_text_editor/wysiwyg_editor/wysiwyg_suggestion_list.tsx` | `type JSX` import, `inputRef`를 `RefObject<HTMLDivElement \| null>`로 | TipTap WYSIWYG(0fa2713b) — 우리는 Lexical | 없음(우리 편집기로 대체) |
| `platform/shared/src/types/global/editor.ts` | `inputRef?: RefObject<HTMLDivElement \| null>` | 379959ba adapt에서 버린 에디터 공개 | 에디터 공개 도입 시 |
| `e2e-tests/playwright/.../abac/policies/ranked_operators.spec.ts` | 주석 1줄 삭제 | rank 속성(017a7102) | 계보 도입 시 |

**우리 코드를 유지하고 React 19 타입만 입힌 곳.**

| 파일 | upstream | 우리 |
|---|---|---|
| `advanced_text_editor/advanced_text_editor.tsx` | `textboxRef`·`wysiwygRef`·`formattingBarRef` | `lexicalEditorRef` 유지, timeout ref만 `useRef(undefined)` |
| `advanced_text_editor/use_{key_handler,plugin_items,rewrite,textbox_focus,upload_files}.tsx` | `RefObject<TextboxClass \| null>` 등 | `RefObject<LexicalTextEditorHandle \| null>` |
| `advanced_text_editor/use_{orientation_handler,editor_emoji_picker}.tsx` (충돌 없음, tsc가 잡음) | — | 같은 타입 보정 |
| `file_preview_modal/image_preview.tsx` | `<a>`·`<span>` 래퍼 ref 타입 | 우리 끌기·휠·키보드 확대 구현(36df58b028) 그대로 |
| `post_view/post_list_virtualized/post_list_virtualized.tsx` | ref 2개 `\| null` | 우리 `postListContentRef`까지 3개 `\| null` |

**포크 전용 코드 보정** (React 19 `useRef` 인자 필수·`RefObject` null 포함 때문).
`admin_console/org_role_management/org_role_management_body.tsx`의 타이머 ref 2개를 `useRef<number | undefined>(undefined)`로,
`file_preview_modal/file_preview_modal.test.tsx`의 키보드 확대 helper 인자를 `RefObject<FilePreviewModal | null>`로.

**그 밖.** `package.json`은 우리 `lexical` 고정과 upstream `react`·`react-dom` 고정을 둘 다 두고, `package-lock.json`은 upstream 것에서 `npm install`로 다시 만들었다.
`sidebar_category` 스냅샷은 우리 미읽음 뱃지(025) 때문에 충돌해 jest로 다시 기록했다(useId 형식 `:r0:` → `_r_0_`).
포크 전용 코드에서 React 19가 없앤 API(함수형 `defaultProps`, `ReactDOM.render`, `findDOMNode`, legacy context, 문자열 ref, `react-dom/test-utils`)는 0건이다.
`suggestion_box.jsx`의 `propTypes`는 React 19가 무시할 뿐 동작은 같다.

**운영 주의.** 동시성 렌더링이 항상 켜진다. 비상 스위치였던 `EnableConcurrentReact`가 webapp에서 사라졌다.
포크 플러그인(Boards·Agents)은 React 18로 빌드됐으므로 `window.ReactDOM` 호환 경로에 기댄다 — 배포 전 플러그인을 켜고 확인한다.

**검증.** `npm ls`로 react·react-dom이 19.2.8 하나만 해석됨을 확인. `@lexical/react` 0.40의 peer는 `>=17.x`.
webapp tsc는 기준선 13건과 같다(보정 전 신규 17건은 모두 위 포크 전용 타입). 접촉 디렉터리 108곳의 jest(1062 스위트)를
React 18 HEAD와 같은 범위로 돌려 실패 목록을 diff했다 — 양쪽 다 118건, 차이 0. 바뀐 파일의 eslint 오류 6건은 HEAD에서도 같다.

## 콘텐츠 검토자 파일 다운로드 정책 — 세션 속성 테스트를 다시 썼다

**upstream**: [`012e6dda`](https://github.com/mattermost/mattermost/commit/012e6dda5d685760f8e91c1f9fb54b3a9a789079)
(File download policy enforcement for content reviewers, #38245) — 8파일 +690/-59, 2026-10-14 반영

**받은 것.** 데이터 유출 보고서 생성 때 검토자에게도 채널 파일 다운로드 정책(ABAC)을 적용한다 — 정책에 막히면 첨부를 빼고 `ATTACHMENTS_OMITTED.txt`를 넣으며,
그 검토자에게만 안내를 보낸다(`postReviewerMessage`에 `targetReviewerId` 인자). api4·app 코드와 테스트, server en.json 6키. 콘텐츠 플래깅은 EA 라이선스 기능이라 우리 환경에선 비활성이다.

**충돌 해결.** `app/content_flagging.go` `postReviewerMessage` — upstream은 `GetContentFlaggingMappedFields(rctx, groupId)`를 부르는데 우리 함수엔 `rctx` 인자가 없다
(`a3e171f7` property field 읽기 rctx 이관 중 property 본체를 받지 않음). 우리 호출 형태를 두고 새 인자 `targetReviewerId`만 더했다.

**다시 쓴 테스트.** `api4/content_flagging_report_test.go` `TestGenerateFlaggedPostReportEvaluatesSessionAttributes`.

| 항목 | upstream | 우리 | 이유 |
|---|---|---|---|
| 세션 속성 키 | `SessionAttributesPropertyFieldVPNActive`("true"/"false") | `SessionAttributesPropertyFieldIPAddress` | `vpn_active`와 3인자 `SessionAttribute().Refresh`는 제외한 `684ddb32`(Session Attributes MVF) 소산이라 컴파일되지 않는다 |
| 값 주입 | 테스트가 `Refresh`로 미리 기록 | 기록하지 않고 보고서 요청 자체의 IP를 쓴다 | 우리 세션 속성은 모두 요청에서 수집되는 값(user_agent_*, ip_address)이라 인증 요청마다 실제 요청 값으로 덮어써진다. 미리 넣은 값은 판정 시점에 사라진다 |
| 정책 mock | `vpn_active == "true"`이면 허용 | 허용 조건을 하위 테스트마다 넘긴다 — 포함 케이스는 `ip_address`가 비어 있지 않으면, 제외 케이스는 `ip_address == "198.51.100.7"`(실제 요청 IP와 다름)이면 허용 | 세션 속성이 PDP 판정 대상에 실려야만 포함 케이스가 통과한다는 원래 의도를 유지 |

대조 실험: 이 테스트의 `cfg.FeatureFlags.SessionAttributes`를 false로 바꾸면 포함 케이스가 실패한다(세션 속성이 판정 대상에 실리지 않음) — 테스트가 실제로 세션 속성 전달을 검증한다.

**버린 docs 내용** (우리 트리에 없는 `docs/main/`, 제외한 문서 사이트 계보 1d3bbc63). 2026-11-11 문서 사이트 계보 복원에서 아래를 다시 반영했다(`Upstream-docs` 커밋).

| 파일 | upstream 변경 | 버린 내용 요지 |
|---|---|---|
| `docs/main/administration-guide/manage/admin/content-flagging.mdx` (+28/-1) | "File attachments and download policies" 절 추가 등 | 채널·시스템 권한 정책으로 파일 다운로드를 제한한 배포에서는 보고서 생성 전에 요청한 검토자를 격리된 메시지의 채널에 대해 파일 다운로드 동작으로 평가한다. 막혀도 보고서 생성은 막지 않아 메시지와 검토 기록은 남길 수 있다. 첨부를 뺐다는 사실을 세 곳에서 알린다(보고서 안 `ATTACHMENTS_OMITTED.txt`, Data Spillage Bot 알림 문구 등). 아카이브 구조도에 `ATTACHMENTS_OMITTED.txt` 추가. Note: 권한 정책은 Enterprise Advanced 라이선스와 `PermissionPolicies` 플래그가 필요하고, 쓰지 않는 곳에선 이 절이 적용되지 않는다 |

**검증.** `go build ./...`, `go vet ./channels/app ./channels/api4` 통과. app `ContentFlagging|FlaggedPost|DeletionReport|ReviewerMessage`와 api4 `ContentFlagging|FlaggedPost` 통과(다시 쓴 테스트의 두 하위 케이스 포함).

## 게시물 신원 props 보호 — 문서 3개를 버렸다

**upstream**: [`5dd13c95`](https://github.com/mattermost/mattermost/commit/5dd13c953b2dcd7534154cc5c473559d5ee6d37a)
(MM-69223: V12 - Default-strip post identity props and reinject under verified authority, #37872) — 26파일 +1466/-132, 2026-10-14 반영

**받은 것.** `Post.SanitizeProps()`가 `from_webhook`·`from_bot`·`from_oauth_app`·`from_plugin`·`override_username`·`override_icon_url`·`override_icon_emoji`·`webhook_display_name`을
무조건 지우고, `app.CreatePost`가 작성자·세션 종류(from_*)와 `FromIncomingWebhook`(override_*)에 따라 다시 넣는다. 수정 시엔 저장된 신원 props를 유지한다.
읽기 경로용 `SanitizeNonIdentityProps()`, 슬래시 명령·웹훅·알림·채널·사용자·sharedchannel 수신 경로 조정, 플러그인 API `CreatePost`·`UpdatePost`(플러그인이 넣은 override_*도 제거).
PAT로 `from_webhook`+`override_username`을 위조해 다른 사람처럼 보이게 하던 경로가 막힌다. 포크 전용 코드에는 이 키를 쓰는 곳이 없다(grep 확인).

**버린 docs 내용** (우리 트리에 없는 `docs/develop/`·`docs/main/`, 제외한 문서 사이트 계보 1d3bbc63). 2026-11-11 문서 사이트 계보 복원에서 아래를 다시 반영했다(`Upstream-docs` 커밋).

| 파일 | upstream 변경 | 버린 내용 요지 |
|---|---|---|
| `docs/develop/integrate/slash-commands/custom/index.md` (+1/-1) | 응답 `props` 설명 | 예약 키를 "ignored if supplied"에서 "서버가 관리 — 클라이언트 값은 지우고 슬래시 명령·수신 웹훅 같은 신뢰 경로만 설정"으로 바꾸고, `override_*`는 "Enable integrations to override usernames / profile picture icons" 설정을 함께 따른다고 덧붙였다 |
| `docs/develop/integrate/webhooks/incoming/index.md` (+1/-1) | 요청 `props` 설명 | 같은 문구 변경(신뢰 경로 예시는 수신 웹훅) |
| `docs/main/administration-guide/configure/environment-configuration-settings.mdx` (+2/-1) | Hardened mode 절 | "신원·표시 덮어쓰기 props는 비통합 작성자의 생성·수정 요청에서 항상 제거되고 검증된 통합 경로에서만 다시 적용된다. 수정 때는 저장된 값이 유지돼 일반 편집이 봇·웹훅 신원을 지우거나 바꾸지 못한다. Hardened mode와 무관하다"는 문단 추가 |

**검증.** `go build ./...`, `go vet`(model·app·api4·sharedchannel·slashcommands) 통과. model Post/Sanitize, app CreatePost·UpdatePost·Webhook·Command·Notification·PluginAPI 계열,
slashcommands 전체, sharedchannel 전체, api4 `TestCreatePost`·`TestUpdatePost`·`TestPatchPost` 통과.

## 플러그인 HTTP context 전파 — 개발자 문서 1개를 버렸다

**upstream**: [`afc8def8`](https://github.com/mattermost/mattermost/commit/afc8def801504c8ec5db8f60f3c42d16dfcc0493)
([MM-70573] Propagate context through plugin HTTP, #38354) — 10파일 +1936/-94, 2026-10-14 반영

**받은 것.** 서버→플러그인(`ServeHTTP`)·플러그인 간(`PluginHTTP`) 요청의 deadline과 명시적 취소를 RPC로 전달한다.
새 `public/plugin/context_rpc.go`(deadline 메타데이터 + 취소 신호 스트림, context 값은 전달하지 않음), `client_rpc.go`·`app/plugin_api.go`·`response_transfer.go`(스트림 정리·응답 writer 종료 동기화),
`plugin/api.go`·`pluginapi/plugins.go` 주석, 테스트(`context_rpc_test.go`·`response_transfer_test.go`·`plugin_api_test.go`).
대상 플러그인이 옛 런타임으로 빌드됐으면 legacy 동작(context 미전달)을 유지한다 — 우리 Boards·Agents 포크 플러그인은 재빌드 전까지 이 경로다.

**버린 docs 내용** (우리 트리에 없는 `docs/develop/`, 제외한 문서 사이트 계보 1d3bbc63). 2026-11-11 문서 사이트 계보 복원에서 아래를 다시 반영했다(`Upstream-docs` 커밋).

| 파일 | upstream 변경 | 버린 내용 요지 |
|---|---|---|
| `docs/develop/integrate/plugins/components/server/best-practices.md` (+8) | "How should plugins handle request cancellation?" 절 추가 | 오래 걸리는 `ServeHTTP` 핸들러는 `r.Context()`를 하위 작업에 넘기고 취소되면 멈춘다. v12.0 이상은 context-aware 런타임으로 빌드된 대상 플러그인에 deadline·취소를 전달한다. 플러그인 간 호출은 `http.NewRequestWithContext`·`req.WithContext`로 참여하고, 헤더 도착 전에 취소되면 `PluginHTTP`가 `nil`을 돌려주며(`request.Context().Err()`로 확인), 도착 후면 본문 읽기가 `context.Canceled`·`DeadlineExceeded`를 낸다. 응답 본문은 평소처럼 닫는다. context 값은 전달되지 않으니 헤더나 `plugin.Context`를 쓴다. 끝까지 취소가 필요한 플러그인은 최소 서버 버전을 v12.0으로 선언한다 |

**검증.** `go build ./...`, `go vet ./public/plugin ./channels/app` 통과. `go test ./public/plugin/...` 통과(context_rpc_test 포함).
app `PluginHTTP|ServePluginRequest|ResponseTransfer|TestPluginAPI` 통과. `make pluginapi` 재생성 diff 없음.

## 시스템 콘솔 사이드바 헤더 메뉴 — POM에 About 항목은 넣지 않았다

**upstream**: [`bff707df`](https://github.com/mattermost/mattermost/commit/bff707dff4e0e4e669b17246f7507784ced7d375)
([MM-70614] Stop the System Console sidebar from clipping its header menu scroll bar, #38418) — 3파일 +145/-4, 2026-10-14 반영

**받은 것.** `_admin-console.scss`의 `.admin-sidebar` `overflow: clip` → `overflow-x: visible; overflow-y: clip`(헤더 드롭다운이 220px 사이드바 밖으로 그려진다),
새 Playwright 스펙 `system_console/sidebar_header_menu.spec.ts`, POM `sidebar_header.ts`의 `menu` locator와 `openMenu()`.

**넣지 않은 것.** POM 충돌 문맥에 있던 About 메뉴 부분이다. 이 커밋의 변경이 아니라 제외한 `fe9a36e8`(#38367 E2E 롤링 업그레이드 하네스)이 넣은 코드라 우리 파일에 없다.

| 위치 | upstream 코드 | 넣지 않은 이유 | 되살릴 조건 |
|---|---|---|---|
| `playwright/lib/src/ui/components/system_console/sidebar_header.ts` | `readonly aboutMenuItem: Locator`, `this.aboutMenuItem = container.page().getByRole('menuitem', {name: /^About /})`와 주석 "Rendered in a portal at the page level once the menu is open.", `openAbout(): Promise<AboutBuildModal>`(메뉴를 열고 About을 눌러 `about_build_modal` POM 반환) | `fe9a36e8` 소산이고 `about_build_modal.ts` POM도 우리에게 없다. 새 스펙은 `openMenu()`만 쓴다 | `fe9a36e8`을 들이거나 About 모달 E2E가 필요할 때 함께 이식 |

**검증.** Playwright lib 재빌드 후 tsc 오류 목록이 기준선과 같다(11건). 변경 2파일 eslint 오류 0. `_admin-console.scss` stylelint 통과.

## 번역 용어집 — ko 브랜드 항목만 OKR.BEST로 바꿨다

**upstream**: [`fa302bf9`](https://github.com/mattermost/mattermost/commit/fa302bf9e62335d78c9a4a6f71e8beb19b678be4)
(Add i18n/glossary: core terminology for 21 supported locales, #38410) — 23파일 +10140, 2026-10-14 반영

**받은 것.** `i18n/glossary/`(README, 용어 인벤토리 `en.json`, 21개 언어 `<locale>.json`) — 핵심 제품 용어 123개의 정의·품사·번역 금지 여부와 언어별 번역어·주의점.
AI 번역 프롬프트용 참고 자료라 빌드·런타임에 연결되지 않는다. 우리 ko 번역 후속 작업(카탈로그 결함 정리·누락 번역)의 용어 기준으로 쓸 수 있다.

**바꾼 것.**

| 위치 | upstream 값 | 우리 값 | 이유 |
|---|---|---|---|
| `ko.json` `Mattermost` | target `Mattermost` | target `OKR.BEST` + note(제품명은 OKR.BEST, 저작권 표기·회사 고유명사는 원문 유지) | 원칙 IV 리브랜드. 그대로 두면 번역 프롬프트가 ko 문장에 "Mattermost"를 퍼뜨린다 |
| `ko.json` `Mattermost Cloud` | target `Mattermost Cloud` | target 유지 + note(Mattermost 운영 서비스 고유명사, 우리 제품을 가리키면 OKR.BEST) | 서비스 고유명사는 원문, 우리 제품 지칭은 리브랜드 |
| `README.md` | — | 위 변경을 알리는 okrbest 한 줄 추가 | 용어집을 쓰는 사람이 차이를 알도록 |

`en.json`(용어 인벤토리)과 ko 외 20개 언어는 upstream 그대로다(`Mattermost` 번역 금지 정의 포함 — 우리가 관리하지 않는 언어).
upstream이 용어집을 갱신하면 위 ko 두 항목에서 충돌할 수 있다. 그때 우리 값을 지킨다.

## 플러그인 파일 동작 정책 API — 테스트의 store 호출 인자 하나만 맞췄다

**upstream**: [`db126654`](https://github.com/mattermost/mattermost/commit/db12665463b46b44e161a3fdb69e52fd7dd95acd)
(MM-70203: add plugin file action policy API, #38321) — 6파일 +206, 2026-10-14 반영

**받은 것.** `PluginAPI.HasPermissionToFileAction(sessionID, fileID, action) bool`과 `plugin.API` 인터페이스·timer layer·RPC 생성 코드·`plugintest` mock, 새 테스트 `TestPluginAPIHasPermissionToFileAction`.
전제(`App.HasPermissionToFileAction` — c8b7bc61 #36820, `model.IsPermissionAction`, `Server.getFileInfo`)는 이미 있다.

**바꾼 것.** 새 테스트(`plugin_api_test.go`)가 `Store().SessionAttribute().Refresh(sessionID, attrs, model.GetMillis())`로 인자 3개를 넘긴다.
세 번째 `updatedAt`은 제외한 `684ddb32`(#36934 Session Attributes MVF)가 넣은 시그니처라 우리 store는 `Refresh(sessionID, attrs)` 2인자다.
그대로 두면 `channels/app` 테스트 패키지 전체가 빌드 실패하므로 그 인자만 뺐다. cherry-pick은 텍스트 충돌 없이 됐고 `go vet ./channels/app`에서 드러났다.

| 위치 | upstream 코드 | 우리 코드 | 되살릴 조건 |
|---|---|---|---|
| `channels/app/plugin_api_test.go` `TestPluginAPIHasPermissionToFileAction` | `Refresh(activeSession.Id, map[string]any{…IPAddress: "192.0.2.10"}, model.GetMillis())` | `Refresh(activeSession.Id, map[string]any{…IPAddress: "192.0.2.10"})` | `684ddb32`를 들이면 upstream 형태로 되돌린다 |

**검증.** `go build ./...`, `go vet ./channels/app` 통과. `TestPluginAPIHasPermissionToFileAction` 8개 하위 테스트 PASS(세션 속성 IP가 판정 요청에 실리는 `policy_allow_with_session_attributes` 포함).
`go test ./public/plugin/...` 통과, `make pluginapi` 재생성 결과 diff 없음.

## React 19 대비 독립 수정 — Card는 우리 형태로 옮기고 없는 테스트는 버렸다

**upstream**: [`786d22bc`](https://github.com/mattermost/mattermost/commit/786d22bce34973ab3ea040cb996c66d27364fa26)
(Land the React 19 fixes that stand on their own, ahead of the upgrade, #38390) — 44파일 +315/-222, 2026-10-14 반영

**받은 것.** `webapp/patches/react-intl+7.1.14.patch`(react-intl 8의 keyed Fragment 수정 백포트, `postinstall`의 patch-package로 적용),
`avatar.tsx`의 빈 url → `BotDefaultIcon`, `brand_image_setting.tsx`의 state 기반 미리보기, Jest 이미지 mock `""` → `"test-file-stub"`과 스냅숏 17개, 테스트의 중첩 act 제거·렌더 결과 기준 대기 20여 개.

**바꿔 넣은 것.** `components/card/card.tsx` — 우리 Card는 `disableExpandAnimation` prop이 없는 옛 형태다(그 prop을 넣은 upstream 커밋을 받지 않았다).
upstream의 핵심인 "`CardHeader`·`CardBody`에만 전달" 조건만 넣고 전달 prop은 우리 그대로 `{expanded}`만 둔다. 포크 전용 Card 사용처는 없다(grep 확인).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `admin_console/classification_markings/classification_markings.test.tsx` | 중첩 act 제거·렌더 결과 대기로 테스트 수정(+18) | 우리 트리에 없는 파일 — 제외한 분류 표시 계보(2b7b398a·6083cc22 등) | 그 계보를 들일 때 upstream 최신 형태로 |

**추가로 고친 것.** `new_channel_modal.test.tsx` — upstream은 `act(` 사용처 하나를 지웠지만 다른 사용처가 남아 import를 유지했다.
우리 파일에서는 그 하나가 유일한 사용처라 `act` import가 미사용이 되어 지웠다(eslint `no-unused-vars` 오류 방지).

**검증.** `npx patch-package`로 react-intl@7.1.14 패치 적용 확인. 바뀐 테스트·스냅숏 40 suites: 실패 15건(`advanced_text_editor` 기준선)이 반영 전과 이름까지 같고 스냅숏 85개 통과.
webapp tsc 오류 파일 목록이 기준선과 같다(13건). 변경 파일 eslint 오류 0.

## (CreateAt, Id) 인덱스 — 마이그레이션 번호 000216·000218이 비어 있다

**upstream**: [`a40861c4`](https://github.com/mattermost/mattermost/commit/a40861c41413c3ce36f549741f9cb4a1a5fe166d)
(MM-70511: Add (CreateAt, Id) indices on FileInfo, Channels, #38398) — 6파일 +14/-1, 2026-10-14 반영

**받은 것.** `000219_add_fileinfo_createat_id_index`·`000220_add_channels_createat_id_index`(둘 다 `CREATE INDEX CONCURRENTLY IF NOT EXISTS`, nontransactional),
`schema_dump_test.go`의 Channels 인덱스 기대값 13 → 14. 09-08에 받은 `a66e9c03`(행 비교 쿼리)이 이 인덱스로 범위 탐색한다.

**충돌 해결.** `migrations.list`의 upstream 문맥에 `000218_create_post_delivery_tracking_channels`가 있다 — 보류성 제외한 `0019ecc5`(#37882 게시물 전달 감사)의 마이그레이션이다.
우리 목록 끝(000217)에 000219·000220 네 줄만 더했고 `make migrations-extract`로 다시 만든 결과와 같다.

**번호 공백 주의.** 우리 마이그레이션은 000216(제외 계보)과 000218(보류)이 비어 있다.
`0019ecc5`를 나중에 들이면 000218이 이미 적용된 000219·000220보다 낮은 번호로 뒤늦게 들어온다 — 그때 morph가 미적용 하위 버전을 적용하는지 로컬 PG로 먼저 확인한다.

**검증.** `go build ./...`, `TestGetSchemaDefinition`(로컬 PG에 마이그레이션 적용 후 Channels 인덱스 14개·`idx_channels_create_at_id` 정의 확인), `TestMigratorPreMigrate`·`TestMigration*` 통과.

## 번역 카탈로그 검사기 — 도구만 받고 우리 ko는 그대로 두었다

**upstream**: [`5e6f509f`](https://github.com/mattermost/mattermost/commit/5e6f509f36b6518d8df166c01fa606441629dab4)
(Add deterministic i18n checkers for the server and webapp locale catalogs, #38231) — 52파일 +1558/-7857, 2026-10-14 반영

**받은 것.** 웹앱 `scripts/check_icu.mjs`·`check_icu.test.js`(`i18n-verify-translations` 스크립트 교체), 서버 `mmgotool i18n verify`·`i18n_verify_test.go`·go.mod(go-i18n),
`make i18n-verify`, `i18n-ci-template.yml`의 `buildenv`·`verify-webapp`·`verify-server` 잡과 `i18n-ci-pr.yml` 경로 필터, ko 외 20개 언어 카탈로그 정리(upstream Weblate 소유).
`verify-webapp` 잡의 `webapp-setup` 호출에서 `with: read-only: "true"`를 뺐다 — 우리 `webapp-setup` 액션에는 입력이 없다(`read-only`는 제외한 c3726ccb 캐시 계보 소산).
`webapp/channels/package.json` 충돌은 우리 i18n 스크립트 줄(따옴표·`localizeAndFormatMessage`·`i18n-sync-report`)을 유지하고 `i18n-verify-translations`만 새 명령으로 바꿨다.

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/src/i18n/ko.json` | 검사기에 걸린 ko 113키 정리(108키 삭제·5키 수정) | 우리 ko는 OKR.BEST 리브랜드·자체 번역으로 갈라져 113키 중 18키만 upstream 기존 값과 같았다. 원칙 V대로 우리 문자열을 지켰다 | 후속 i18n 작업에서 검사기 결과를 기준으로 우리 문장을 고친다 |
| `server/i18n/ko.json` | ko 51키 삭제 | 51키 중 23키만 같고 9키는 우리에게 없었다. 같은 이유 | 위와 같음 |

**우리 카탈로그 검사 결과(2026-10-14, 반영 직후).** 새 CI 잡 2개는 이 결함이 정리될 때까지 실패한다(필수 체크 아님).

| | 웹앱(`node scripts/check_icu.mjs src/i18n --warn-missing-keys`) | 서버(`make i18n-verify`) |
|---|---|---|
| 21개 언어 합계 | 1,404건 | 806건 |
| en.json에 없는 남은 키 | 1,160 | 760 |
| 원문에 없는 변수·태그 / 빠진 변수 | 130 / 104 | 템플릿 토큰 6 |
| 기타 | plural 격하 6, ICU 따옴표 함정 3, 파싱 실패 1 | 해당 언어에 없는 plural 범주 7 |
| ko | 77(남은 키 8 포함) | 102(남은 키 89, plural 범주 7, 템플릿 토큰 6) |

남은 키는 우리가 받지 않았거나 지운 기능의 키가 다른 언어에 남은 것이라 기계적으로 지우면 된다. 실제 번역 결함(웹앱 244·서버 13)은 렌더링 예외·링크 누락을 일으킬 수 있다.

**검증.** `tools/mmgotool` build·vet·test 통과, 웹앱 `check_icu.test.js` 38 tests 통과. 웹앱에서 파서가 hoist된 2.4.0으로 잡히지만(커밋 메시지의 2.11.4 고정은 최종 diff에 없다) 자체 테스트는 통과한다.

## react-beautiful-dnd 교체 — 없는 파일과 팀 레일 hunk는 버리고 list_table은 직접 옮겼다

**upstream**: [`7eebdb8f`](https://github.com/mattermost/mattermost/commit/7eebdb8f9411ae2d4bd11d5a2ae03d65d7b0552f)
(Migrate from react-beautiful-dnd to @hello-pangea/dnd, #38320) — 21파일 +134/-249, 2026-10-14 반영

**받은 것.** `@hello-pangea/dnd` 18.0.1로 교체(channels package.json·package-lock), 루트 `package.json`의 `react-beautiful-dnd` → `react-redux` override 삭제,
`patches/react-beautiful-dnd+13.1.1.patch`(109줄) 삭제, 사이드바 6파일 import 교체, `sidebar_list.tsx`의 DOM 셀렉터 `data-rbd-*` → `data-rfd-*`와
실제 DOM으로 onBeforeCapture·onDragStart를 검증하는 새 테스트, `webpack.config.js` module federation 공유 이름, `_sidebar-left.scss` 주석, Cypress 셀렉터 2스펙.
`sidebar_list` 스냅숏은 자동 병합, `sidebar_category` 스냅숏은 우리 스냅숏(포크 사이드바 아이콘 등 반영본)을 기준으로 이 스위트만 `-u`로 재생성했다 —
차이는 라이브러리가 붙이는 id 값 형식(`rbd-hidden-text-0-…` → `rfd-hidden-text-:r0:-…`, context id)뿐이다.

**포크에서 직접 바꾼 것.** `admin_console/list_table/list_table.tsx`(CPA 속성 순서 드래그)는 아직 `react-beautiful-dnd`를 썼다.
upstream은 이 파일을 pragmatic-dnd 훅(`use_list_table_dnd`)으로 옮겼는데 그 커밋 `076370e6`(#36518 Board Attributes, 48f2fd08 계보)을 제외해 이 커밋에 해당 hunk가 없다.
패키지를 지우면 빌드가 깨지므로 import 두 줄을 `@hello-pangea/dnd`로 바꾸고 import 순서를 맞췄다(API 동일).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `admin_console/system_properties/ranked_schema_modal.tsx` | `DropResult`·`DragDropContext`·`Draggable`·`Droppable` import를 `@hello-pangea/dnd`로 교체 | 우리 트리에 없는 파일 — 제외한 `017a7102`(#36809 Add rank property field type, property v2 계보)이 만든 rank 속성 정렬 모달 | `017a7102`를 들이면 그때 `@hello-pangea/dnd`로 들인다 |
| `admin_console/system_properties/ranked_schema_modal.scss` | 주석의 `react-beautiful-dnd` → `@hello-pangea/dnd` | 위와 같음 | 위와 같음 |
| `team_sidebar/components/team_button.tsx` | `Draggable` import 교체 | 포크가 `f95ba5a8`(좌측 네비게이션 Slack식 재구성)에서 지운 파일 — 팀 레일은 `rail_team_button`으로 바뀌었고 드래그 정렬이 없다 | 팀 레일에 드래그 정렬을 다시 넣을 때 `@hello-pangea/dnd`로 구현 |
| `team_sidebar/team_sidebar.tsx` | `DragDropContext`·`Droppable`·`DroppableProvided`·`DropResult` import 교체 | 포크 재작성본에는 dnd 사용이 없다. 충돌(react-intl import 문맥)도 이 때문이라 우리 파일을 그대로 유지했다 | 위와 같음 |

**검증.** 설치 후 `@hello-pangea/dnd` 18.0.1, `node_modules/react-beautiful-dnd` 없음, 소스·설정에 `react-beautiful-dnd` import 0(주석 출처 링크만 남음).
lock은 upstream 반영본 그대로(npm install의 `"peer": true` churn은 버림).
jest sidebar·list_table·team_sidebar·system_properties·channel_sidebar 36 suites: 실패 10건(`sidebar_channel_menu` 기준선)이 반영 전과 이름까지 같고 새 DOM 드래그 테스트 포함 264 통과.
webapp tsc 기준선 동일, 변경 파일 eslint 오류 0. 사이드바·CPA 속성 드래그 수동 확인은 하지 않았다.
CODEOWNERS 보호 경로(`webapp/package.json`·`webapp/channels/package.json`·`webapp/package-lock.json`) 접촉 — PR 병합에 `--admin` 필요.

## React 19 타입 codemod — upstream diff 대신 codemod를 우리 트리에 다시 돌렸다

**upstream**: [`80fc4302`](https://github.com/mattermost/mattermost/commit/80fc4302ae33a94ee0cd9664d9bb6ac1f6561201)
(Apply React 19 type codemods ahead of the upgrade, #38313) — 393파일 +418/-406, 2026-10-13 반영

**왜 diff를 받지 않았나.** cherry-pick은 충돌 28파일·MISSING 18파일이었고, 무엇보다 포크 전용 컴포넌트가 빠진다.
반영 전 우리 웹앱에서 전역 `JSX.*`를 쓰는 파일이 344개였다. upstream diff만 받으면 React 19 업그레이드 때 포크 파일만 깨진다.

**한 일.** upstream 커밋 메시지의 명령을 `types-react-codemod@3.5.3`으로 `./channels/src ./platform`에 그대로 실행했다 —
`scoped-jsx`(337파일), `react-element-default-any-props`(32), `deprecated-react-node-array`(16). 결과 380파일 +401/-397.
후처리도 upstream과 같게 맞췄다.
- 바뀐 줄에 한해 react import 중괄호 간격 제거, `ReadonlyArray<T>` → `readonly T[]`, 큰따옴표 import 3줄 → 작은따옴표.
- react import 중복(`import/no-duplicates`) 40파일: `type JSX`를 값 import에서 빼 기존 `import type {…} from 'react'`에 알파벳 위치로 합쳤다(upstream이 손으로 한 방식).
- import 순서 3파일(`admin_console/types.ts`·`plugins/export.ts`·`utils/admin_console_index.tsx`)과 `core_menu_options.tsx`의 `Array<React.ReactElement<any>>`는 upstream 결과와 같은 위치·형태로 고쳤다.
- `eslint --fix` 일괄 적용은 쓰지 않았다 — codemod와 무관한 삼항 줄바꿈 71줄까지 바꿔 되돌렸다.

**남은 `React.JSX.*`** 5파일(`audit_logging/index.tsx`, `permission_group.tsx`, `permission_row.tsx`, `create_user_groups_modal.test.tsx`, `types/store/plugins.ts`)은 이미 scoped 형태라 손대지 않았다.

**검증.** 전역 `JSX.*` 사용 0. webapp tsc 오류 목록이 반영 전과 같다(13건). platform types·client·components·shared·mattermost-redux tsc 0.
바뀐 380파일의 eslint 오류 목록이 HEAD와 같다(61건 — lexical_editor `no-underscore-dangle` 60, `license_settings.tsx` 미사용 `useIntl` 1).
jest 샘플(header·user_list_row·send_button·plugins/export·menu_items) 15 suites 93 tests 통과.

## 대량 색인 쿼리 최적화 — 보드 채널 타입 필터는 넣지 않았다

**upstream**: [`a66e9c03`](https://github.com/mattermost/mattermost/commit/a66e9c034bb00a06984373d12ac6fd8bedd27aa3)
(MM-70511: Optimize FileInfo and Channels bulk-indexing queries, #38206) — 2파일 +2/-14, 2026-10-13 반영

**받은 것.** `GetChannelsBatchForIndexing`·`GetFilesBatchForIndexing`의 페이지 조건을
`CreateAt > t OR (CreateAt = t AND Id > id)`에서 행 비교 `(CreateAt, Id) > (?, ?)`로 바꿨다. 결과는 같고 PostgreSQL이 복합 인덱스로 범위 탐색할 수 있다.
`file_info_store.go`는 자동 병합, `channel_store.go`는 우리 함수에 같은 치환을 직접 적용했다.

**넣지 않은 것.**

| 위치 | upstream 코드 | 넣지 않은 이유 | 되살릴 조건 |
|---|---|---|---|
| `sqlstore/channel_store.go` `GetChannelsBatchForIndexing` | 행 비교 바로 뒤의 `Where(sq.Eq{"Type": messageChannelTypes})` — 메시지 채널 타입(O·P·D·G)만 색인 | 이 커밋의 변경이 아니라 충돌 문맥이다. 제외한 `323841e9`(#35887 Add board channel types BO/BP for Integrated Boards, 48f2fd08 계보)가 넣은 줄이라 우리 트리에 없고, 우리에겐 보드 채널 타입이 없어 걸러 낼 대상도 없다 | Integrated Boards 계보(48f2fd08·323841e9)를 들이면 그 커밋과 함께 들어온다 |

**검증.** `go build ./channels/store/...` 통과, `TestChannelStore/PostgreSQL/GetChannelsBatchForIndexing`·`TestFileInfoStore/PostgreSQL/GetFilesBatchForIndexing` PASS.

## floating-ui·MUI·react-day-picker 업그레이드 — 스냅숏 해시 갱신만 버렸다

**upstream**: [`502cf7e3`](https://github.com/mattermost/mattermost/commit/502cf7e3e5379ce054bee24e279ec1779911aa38)
(Bump @floating-ui/react, MUI (within v5) and react-day-picker for React 19 support, #38337) — 13파일 +245/-276, 2026-10-13 반영

**받은 것.** `@floating-ui/react` 0.26.6→0.27.20(channels·platform/shared), `@mui/material` 5.11.16→5.18.0, `@mui/base` 5.0.0-alpha.127→beta.70,
`@mui/styled-engine-sc` 5.11.11→5.14.12, `react-day-picker` 8.3.6→8.10.2와 package-lock. `menu.tsx` Popover backdrop slotProps 새 구조(+`@ts-expect-error` 제거),
`session_attribute_editor.tsx` React 내장 `useId`, `drafts_and_schedule_posts.scss` `MuiBadge-badge`→`base-Badge-badge`, Playwright `day_picker.ts` 헬퍼와 예약 모달·검색 박스, Cypress 커스텀 상태 만료 스펙 2개.
lock은 upstream 반영본 그대로다 — `npm install`로 맞춰 보니 바뀐 것이 `"peer": true` 3줄 삭제(churn)뿐이라 버렸다.

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `sidebar_channel_menu/__snapshots__/sidebar_channel_menu.test.tsx.snap` | styled-components 해시 갱신 2종(`MuiDivider-root-ermPAM jKcMpH`→`dEdkzM` 38곳, `MuiPopover-paper-mFrfA diqnhj`→`kbkePd` 10곳) | 우리 스냅숏은 포크 스타일 차이로 해시부터 다르다(`MuiDivider-root-erLDeF cViEdA`, `MuiPopover-paper-neeJt dhYXvw`). 치환할 대상이 없고, 이 스위트 10건은 master에서도 실패하는 기준선이다 | 이 스냅숏 기준선 실패를 정리할 때 `-u`로 우리 트리 기준 재생성 |

**포크 SCSS 주의.** `widgets/team_list_menu/team_list_menu.scss`(`.MuiMenuItem-root`)와 `sass/okrbest/_overrides.scss`(`.MuiPopover-root`·`.MuiModal-root`·`.MuiPaper-root`·`.MuiMenuItem-root`)는
`@mui/material` 클래스 이름에 기댄다. v5 안 업그레이드라 이름은 유지되지만 시각 확인은 하지 않았다 — 팀 목록 메뉴·메뉴 팝오버 수동 점검 권장.

**검증.** 설치 버전 5종 모두 목표 버전 확인. jest(menu·sidebar_channel_menu·session_attribute_editor·drafts·date_picker·custom_status·schedule_post·datetime) 25 suites:
실패 10건(전부 `sidebar_channel_menu` 스냅숏)이 반영 전과 이름까지 같다. MUI 클래스가 든 스냅숏 스위트(2개) 결과도 같다.
webapp tsc 오류 목록 동일(11건), platform/shared tsc 0, eslint 규칙 위반은 `menu.tsx`에서 1건 줄었다(나머지 동일), stylelint 통과, Playwright·Cypress tsc 목록 동일.
CODEOWNERS 보호 경로(package.json 2·package-lock) 접촉 — PR 병합에 `--admin` 필요.

## i18n 원문 4종의 영어 문법 제거 — ko.json은 우리 파일 위에 다시 적용했다

**upstream**: [`43b2ae87`](https://github.com/mattermost/mattermost/commit/43b2ae87e06b06abe01f9382ec26899c54c31728)
(Stop encoding English grammar in four i18n source strings, #38228) — 28파일 +41/-107, 2026-10-13 반영

**받은 것.** 코드 5파일(관리자 콘솔 툴팁의 `{article}` 제거와 `LicenseSkus` import 삭제, compliance export 3문구 ICU plural화,
LDAP 그룹 속성 테스트 문구의 `#` 통합, 사용자 제거 버튼에 숫자 표시), en.json, 다른 로캘 카탈로그, Cypress MM-T1168 단언("1 message exported.").

**ko.json 충돌.** 고칠 키 주변에 우리 리브랜드 문자열(`admin.cluster.version_mismatch_warning`의 "OKR.BEST" 등)이 있고 키 배치 순서도 달라 hunk가 붙지 않았다.
우리 ko.json(HEAD)을 기준으로 upstream ko 변경을 그대로 다시 적용했다. 해당 6키의 우리 값은 upstream ko와 글자까지 같았다.

| 키 | 처리 |
|---|---|
| `admin.complianceExport.messagesExportedCount`, `warningCount`, `warningCount.globalrelay` | 기존 한국어 문장을 `{count, plural, other {# …}}`로 감쌌다(렌더링 동일) |
| `admin.ldap.groupAttributeTestSuccess`, `admin.sidebar.restricted_indicator.tooltip.message.blocked` | upstream처럼 삭제 — 새 원문 구조에 맞지 않는 번역이라 영어로 표시된다. **i18n 후속(missing) 대상** |
| `admin.team_channel_settings.removeConfirmModal.remove` | upstream도 ko를 건드리지 않아 그대로(숫자 없는 기존 문구) |

**버린 것.** `admin_definition_helpers.tsx`의 `// eslint-disable-next-line formatjs/enforce-placeholders -- Placeholders provided in RestrictedIndicator` 주석 1줄.
우리 파일에는 원래 이 주석이 없었고(충돌 원인), 넣지 않아도 eslint 결과가 반영 전과 같다. 새 문구(`This feature requires …`)만 받았다.

**검증.** jest `message_export_settings`·`restricted_indicator`·`remove_confirm_modal`·`ldap_text_setting`·`ldap_wizard`·`admin_definition` 13 suites 78 tests, 스냅샷 5 통과.
webapp tsc 오류 목록이 반영 전과 같다(11건). 변경 5파일 eslint 규칙 위반 목록이 파일별로 반영 전과 같다. `i18n-extract:check` 통과.
`i18n-check-empty` orphaned는 기존 8건 그대로, missing은 725→727(위 2키).

## 실험적 로캘 제거 — ko.json 2키를 지우고 docs 2개를 버렸다

**upstream**: [`e9379690`](https://github.com/mattermost/mattermost/commit/e9379690d5873cbf65049fabaab22f1317696868)
(Remove EnableExperimentalLocales and the experimental locales, #38219) — 101파일 +39/-125154, 2026-10-13 반영

**받은 것.** 지원 22개 언어 밖의 로캘 카탈로그 삭제(webapp 42·server 33개 — 남은 카탈로그는 각 22개, ko 포함).
`LocalizationSettings.EnableExperimentalLocales` 필드·기본값·client prop·TS 타입·콘솔 토글·playwright 기본 설정 제거.
`getAllLanguages()` 무인자화, `getLanguageInfo`가 지원 언어 맵을 직접 읽음, `langIDs`·`langLabels`·`webapp/scripts/langmap.mjs` 삭제, `imports.ts` 재생성.
커밋 메시지 앞부분(비영문 번역 파일 검사 완화)은 이미 `7b21e93e`(#38218)로 받았고 이 커밋 diff에는 없다.

**충돌 해결.** `webapp/channels/src/i18n/ko.json` — upstream이 지운 `admin.general.localization.enableExperimentalLocales{Description,Title}`의
우리 번역 문구("참으로 설정하면 사용자가 실험적인(예: 개발 중인) 언어를 선택할 수 있습니다", "실험적 언어 활성화")가 upstream ko와 달라 충돌했다.
두 키를 지웠다(남기면 orphaned). 다른 ko 문자열은 건드리지 않았다.

**버린 docs 내용** (우리가 지운 `docs/main/` 경로, 1d3bbc63 문서 사이트 계보 제외). 2026-11-11 문서 사이트 계보 복원에서 아래를 모두 다시 반영했다(`Upstream-docs` 커밋).

| 파일 | upstream 변경 | 버린 내용 요지 |
|---|---|---|
| `docs/main/administration-guide/configure/site-configuration-settings.mdx` (-26) | `### Enable experimental locales` 절 삭제 | 설명("진행 중 언어를 켜 번역 공백 확인"), true/false 표(System Config `Site Configuration > Localization`, `config.json` `LocalizationSettings > EnableExperimentalLocales > false`, 환경변수 `MM_LOCALIZATIONETTINGS_ENABLEEXPERIMENTALLOCALES` — 원문 오타 그대로), Note 4개(Cloud는 Account Manager 요청, 미번역은 US English 표시, web·desktop 문자열만 영향, 언어 설정 문서 링크)를 지웠다 |
| `docs/main/administration-guide/manage/admin/autotranslation.mdx` (+1/-1) | Languages allowed 설명 문단에서 한 문장 삭제 | "The `EnableExperimentalLocales` setting can make additional locale codes available." 문장만 뺐다. 나머지(AvailableLocales가 비면 전체 지원 언어, zh-Hans 베타 안내)는 그대로 |

**검증.** server `go build ./...`, `go test ./config ./public/model -run 'Client|Localization|Config'` 통과.
`npm run gen-lang-imports`로 다시 만든 `imports.ts`가 커밋본과 같다. jest `src/i18n`(6) + `schema_admin_settings`·`auto_translation`·`localization`·`admin_definition` 13 suites 94 tests 통과.
webapp tsc 오류 목록이 반영 전과 같다(11건, 전부 기존). 변경 파일 eslint 오류 0.
`i18n-check-empty`는 orphaned 8건으로 실패하지만 반영 전 HEAD도 같은 8건이다(`product_menu_item.open_in_new_tab`, `team.button.*` 등 — 이번 변경 무관).
`/webapp/scripts`가 CODEOWNERS 보호 경로라 PR 병합에 `--admin`이 필요하다.

## 외부 링크 검사기 개선 — forms.mattermost.com 건너뛰기만 뺐다

**upstream**: [`d78e09b9`](https://github.com/mattermost/mattermost/commit/d78e09b9a57ed794c32ac0c2c0067ebacc2037c3)
(fix(check-external-links): follow 301s, route GET-fallback through the loop, skip Zendesk, #38319) — `webapp/scripts/check-external-links.mjs` +43/-22, 2026-10-13 반영

**받은 것.** 301도 최종 목적지까지 따라간다(리다이렉트 끝의 404를 잡는다). HEAD 405/403 뒤 GET 재시도 응답도 같은 리다이렉트 루프를 탄다.
응답 본문을 `try/finally`로 매번 `cancel()`해 소켓을 풀어 준다. `UNCRAWLABLE_HOSTS`(`support.mattermost.com`)를 새로 두고 건너뛴다.

**버린 것.**

| 위치 | upstream 코드 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `shouldSkipUrlCheck()` 첫 조건 | `PUSH_SERVER_PATTERN.test(url) \|\| FORMS_MATTERMOST_PATTERN.test(url)` | `FORMS_MATTERMOST_PATTERN`(`/^https?:\/\/forms\.mattermost\.com\//i`, 마케팅 폼은 느리거나 봇 UA를 막아 CI에서 확인 불가)은 제외한 `b052f346`(#36054 E2E 샤딩 전면 개편)이 넣은 상수라 우리 파일에 없다. 그대로 받으면 ReferenceError. 우리는 `PUSH_SERVER_PATTERN.test(url)`만 남겼다 | 우리 웹앱 링크 중 forms.mattermost.com이 거짓 실패를 내면 상수 정의와 이 조건을 함께 이식한다 |

**검증.** `node --check` 통과. 반영 전·후 스크립트를 실제로 돌렸다(2026-10-13, 웹앱 고유 URL 86개). 둘 다 exit 0·깨진 링크 0.
검사 대상이 80개에서 78개로 줄었는데 빠진 2개가 `support.mattermost.com` URL(`hc/en-us/articles/4413183568276`, `hc/en-us/requests/new`)이다.
301 체인을 끝까지 따라가도 새로 깨진 링크는 없다. 비permalink 경고 58개는 반영 전과 같다.

참고: 우리 `webapp-ci.yml`의 `check-external-links` 잡은 `needs: check-lint`라 check-lint가 구조적으로 실패하는 동안 CI에서 돌지 않는다. 로컬 `npm run check-external-links`에서만 의미가 있다.
`/webapp/scripts`는 CODEOWNERS 보호 경로라 이 커밋이 든 PR은 `--admin` 병합이 필요하다.
---

## 플러그인 시작 실패 격리 — 제외 계보의 레지스트리 메서드와 테스트 스위트를 버렸다

**upstream**: [`98371929`](https://github.com/mattermost/mattermost/commit/98371929edae113a6af7a7f73b964c1a6378168b)
([MM-70678] Prevent plugin startup failures from blocking the web app, #38486) — `webapp/channels/src/plugins/` 6파일 +780/-160, 2026-10-15 반영

**받은 것.** `plugins/index.ts`·`plugins/actions.ts`는 그대로 받았다.
- 30초 타임아웃을 둔다. `window` error 이벤트로 번들 실행 오류를 잡는다. async `initialize()`를 await한다.
- 실패한 플러그인은 `failedPlugins`에 넣는다. 새로고침 전까지 늦게 온 `registerPlugin`이 다시 살리지 못한다.
- `removePlugin`은 try/finally로 정리를 끝까지 한다.
- 실패를 5% 샘플링해 `logPluginLoadFailure`로 서버 client log에 남긴다.

`plugins/registry.ts`의 수정도 우리에게 있는 메서드에는 전부 적용했다.
- 생성자가 `isActive` 콜백을 받는다.
- 모듈 함수 `dispatchPluginComponentAction`/`WithData`를 private 메서드로 옮겼다.
- `this.dispatch`·`guardAction`으로 실패한 뒤에 늦게 온 등록을 무시한다.

해소한 `registry.ts`는 upstream 결과본에서 줄을 빼기만 한 형태다(`diff`의 추가 줄 0). 우리만 가진 메서드가 옛 모듈 함수를 부르는 곳은 없었다.

**버린 것.**

| 위치 | upstream 코드 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `registry.ts` import | `import type {ChannelSettingsTab} from 'types/plugins/channel_settings';` | 우리 트리에 채널 설정 탭 플러그인 확장점이 없다. 같은 hunk의 `import type {ActionFunc, MMAction} from 'types/store';`는 살렸다 | 채널 설정 탭 확장점 계보를 받을 때 |
| `registry.ts` 메서드 | `registerChannelSettingsTab`(선언형 `sections`+`onSave` 또는 커스텀 `component`, `RECEIVED_PLUGIN_CHANNEL_SETTINGS_TAB` 디스패치). 이 커밋은 `store.dispatch` → `this.dispatch`로만 바꿨다 | 확장점 자체가 우리에게 없어 충돌 쪽이 비어 있었다 | 위와 같음. 받을 때 `this.dispatch` 형태로 넣는다 |
| `registry.ts` 메서드 묶음 | `registerChannelTypeOption`·`registerChannelIconOverride`(`isActive()`일 때만 `clearLoggedMatcherErrors`)·`registerChannelComposerBannerComponent`·`registerChannelIntro`·`registerPostHeaderComponent`·`registerProductSwitcherMenuItem`·`registerComposerPlaceholder`와 관련 import 4줄·타입 5개, `registerProduct`의 `isTeamScoped` | 제외한 MBE 8a~8h(`263b3c11`·`9f7fdadc`·`c5bead3a`·`79c7fe62`·`52f30c33`·`8e409c48`·`3a74d876`)와 team-scoped product(`922276c1`) 계보. 이 커밋은 그 메서드들의 디스패치를 `this.dispatchPluginComponent*`로 바꾸고 일부에 `isActive()` 가드를 넣었다 | MBE 계보를 spec으로 받을 때. 이 커밋 이후 형태(`this.` 디스패치와 `isActive()` 가드)로 넣어야 한다 |
| `registry.test.ts` 전체 | upstream 파일(+95)은 MBE 8a가 만든 파일 위의 수정이다. 스위트 9개 중 8개(`registerChannelTypeOption`·`registerChannelIconOverride`·`registerChannelComposerBannerComponent`·`registerChannelIntro`·`registerPostHeaderComponent`·`registerProductSwitcherMenuItem`·`registerComposerPlaceholder`·`registerProduct`)가 제외 계보의 기능을 시험한다 | 우리 트리에 파일이 없었다(modify/delete 충돌). 우리는 mock 헤더와 이 커밋이 추가한 `PluginRegistry lifetime` 스위트 3개만 담아 새로 만들었다. `ProductComponent` import는 `registerProduct` 스위트 전용이라 뺐다 | MBE·team-scoped product 계보를 받을 때 upstream 파일로 교체한다 |

**검증.** 2026-10-15, Node 24 기준.
- 구현 전: 새 `registry.test.ts`를 반영 전 `registry.ts`로 돌리면 3건 모두 실패한다.
- 구현 전: 새 `index.test.ts`를 반영 전 `index.ts`로 돌리면 async `initialize` 실패가 처리되지 않은 rejection(`Async initialization failed`)이 된다. 이 rejection이 jest 워커를 죽여 스위트가 끝나지 않는다(240초 시간 제한으로 끊었다). 이 커밋이 고치는 증상 그대로다.
- 반영 후: `src/plugins/`와 `websocket_actions.test.jsx`를 돌리면 14스위트 193건 중 192건이 통과한다.
- 남은 1건 `access_control_editors.test.tsx`의 `AccessControlTableEditor lazily resolves and renders`는 lazy 청크 변환이 10초를 넘겨 "loading"에 머무는 실패다. 반영 전 3파일로 되돌려도 똑같이 실패하는 기준선 실패다.
- 바뀐 6파일 eslint: 오류 0, 경고 9(`any`·`max-lines`, upstream과 같다).
---

## 호스트 JSX 런타임 노출 — 플러그인 개발자 문서 2개를 버렸다

**upstream**: [`e97df5b6`](https://github.com/mattermost/mattermost/commit/e97df5b6e18a227cf9aa3cf47317f44672d9eaef)
([MM-70687] Expose host JSX runtimes to web app plugins, #38489) — 5파일 +123/-1, 2026-10-15 반영

**받은 것.** `webapp/channels/src/plugins/export.ts`가 `window.ReactJSXRuntime`·`window.ReactJSXDevRuntime`을 노출한다.
production React 19에는 `jsxDEV`가 없어서, 그 자리를 `jsx`/`jsxs`로 대신하는 폴백(key 보존)을 넣었다. `export.test.ts` +38과 신규 `export.production.test.ts`도 그대로 받았다.

**버린 것.**

| 위치 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `docs/develop/integrate/plugins/components/webapp/index.md` | 끝에 "React and JSX runtime compatibility" 절 추가(아래 문서로 연결, Mattermost 12.0 이상 요구) | 제외한 `1d3bbc63`(#37330 문서 사이트 이관) 계보라 파일이 없다(modify/delete). 원칙 IV | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |
| `docs/develop/integrate/plugins/components/webapp/react-jsx-runtime.md` (신규 41줄) | 플러그인 개발자용 React 19 호환 안내 | 같은 계보. 요지는 아래에 남긴다 | 같음 |

**버린 문서의 요지 — 포크 플러그인(Playbooks·Boards 등)을 React 19 호스트에 맞출 때 쓴다.**
1. 매니페스트에 `"min_server_version": "12.0.0"`을 둔다. 더 높은 값이 이미 있으면 그대로 둔다.
2. 플러그인 webpack `externals`에 다섯 줄을 모두 넣는다. `react`만 빼면 옛 JSX 런타임이 번들에 남아 `ReactCurrentOwner`나 incompatible-element 오류가 난다.
   ```js
   externals: {
       react: 'React',
       'react-dom': 'ReactDOM',
       'react-dom/client': 'ReactDOM',
       'react/jsx-runtime': 'ReactJSXRuntime',
       'react/jsx-dev-runtime': 'ReactJSXDevRuntime',
   },
   ```
   `react-dom/client`도 넣는다. 의존성이 직접 import할 수 있다.
3. 재빌드해서 배포한다. 이미 배포한 번들은 호스트 노출만으로는 바뀌지 않는다.
4. 의존성 코드 안에 박힌 JSX 런타임은 externals로 바꿀 수 없다. 런타임을 따로 import하는 버전으로 올린다.
5. 모달·메뉴·설정처럼 시작 뒤에 뜨는 UI까지 확인한다. production 빌드와 development 빌드를 모두 시험하고, production 호스트에서 development 플러그인도 돌려 본다(이때 dev 전용 JSX 진단은 나오지 않는다).
6. 공유 런타임이 React 19에서 지워진 API까지 되살리지는 않는다. `findDOMNode`는 DOM ref로, 옛 `ReactDOM.render`는 root API로 바꾼다.

**검증.** 2026-10-15, Node 24. 새 테스트를 반영 전 `export.ts`로 돌리면 21건 중 4건이 실패한다(런타임 노출 테스트).
반영 후 `export.test.ts`·`export.production.test.ts`·`react_dom_compatibility.test.ts`는 39건이 모두 통과한다.
---

## 남은 JS 테스트 TS 이관 — 제외 계보 테스트를 버리고 포크 테스트에 타입을 맞췄다

**upstream**: [`d1666572`](https://github.com/mattermost/mattermost/commit/d16665723616ee8b63a127816cbad2022668354f)
([MM-70679] Migrate remaining JS test files to TypeScript, #38493) — webapp 테스트 37파일 +1079/-960, 2026-10-15 반영

**받은 것.** `.test.js`/`.jsx` 34개를 `.ts`/`.tsx`로 옮겼다. `mattermost-redux/test/test_store.js`도 `.ts`가 됐다.
기존 `.ts` 테스트 6개(channels·posts·preferences·teams·users actions)의 타입 보정도 받았다. 제품 코드는 바뀌지 않는다.
우리 포크 전용 테스트(테마 일괄 적용 `f35a1449a9`, 멘션 필터 `mentionFilter`)는 rename과 함께 자동 병합됐다.

**버린 것.**

| 위치 | upstream 코드 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `mattermost-redux/src/actions/channel_categories.test.ts` | `should not add channel to Channels category when default_category_name is set` 테스트 1개 | `Channel.default_category_name`은 제외한 Managed Categories 계보(`69fbaece`·`01219efb`) 소산이라 우리 `addChannelToInitialCategory`가 이 필드를 보지 않는다 | Managed Categories 계보를 받을 때 |
| `mattermost-redux/src/reducers/entities/channel_categories.test.ts` import | `ChannelCategoryTypes`(action_types) | 이 파일에서 import 말고는 쓰이지 않는다(upstream에서도 제외 계보 케이스용 잔재). 타입 import 3개(`ChannelCategory`·`DeepPartial`·`IDMappedObjects`)는 받았다 | 같음 |
| `selectors/plugins.test.ts` | `getChannelSettingsTabs` describe 블록(68줄)과 `ChannelSettingsTabComponent`·`getChannelSettingsTabs` import | upstream은 제외한 `4255e314`(#35591 채널 설정 탭)가 만든 `.ts`에 `.js` 내용을 합쳤다. 우리 `.js`는 upstream 직전 `.js`와 같아서 upstream 결과본에서 이 블록만 뺐다 | 채널 설정 탭 확장점을 받을 때 upstream 파일로 교체 |

**포크 테스트에 맞춘 것(upstream에 없는 줄).**
- `actions/websocket_actions.test.ts` — `handleThemeAppliedToAllEvent` 테스트 인자를 같은 파일의 `wsMessage<WebSocketMessages.ThemeAppliedToAll>(...)`로 감쌌다.
- `reducers/views/rhs.test.ts` — `mentionFilter` 기본값 테스트의 `rhsReducer({}, {})`를 `{} as AnyAction`으로 바꿨다. `SUPPRESS_RHS` 상태 객체의 `mentionFilter`에 `as const`를 붙였다. 둘 다 JS 시절엔 드러나지 않던 타입 오류다.

**검증.** 2026-10-15, Node 24.
- 접촉 테스트 34스위트: 726건 중 712건 통과.
- 실패 14건은 `actions/views/channel.test.ts` 10건(channel view actions의 loadUnreads·prefetchChannelPosts·syncPostsInChannel 등)과 `mattermost-redux/src/actions/channel_categories.test.ts` 4건(moveChannel(s)ToCategory optimistic update)이다. 반영 전 `.js` 두 파일을 꺼내 돌려도 똑같이 14건이 실패하는 기준선 실패다.
- 타입을 고친 두 파일은 121건 모두 통과한다.
- `tsc --noEmit` (TS 이관): 반영 직후 16건 중 3건이 이 커밋 파일(위 포크 테스트 3곳)에서 나왔고, 고친 뒤 13건이 남았다. 13건은 모두 이 커밋이 건드리지 않은 파일(`admin_definition_ldap_wizard.tsx` 6, `emoji_node.test.ts` 2, `markdown_paste_plugin.tsx` 1, `post_view.test.tsx` 2, `resizable_lhs/index.tsx` 2)에 있다.
---

## Global Relay 발신자 주소 — docs/main 1개를 버렸고 기능은 비공개 모듈에 묶인다

**upstream**: [`69f0f2c2`](https://github.com/mattermost/mattermost/commit/69f0f2c22cfb346566bc02ad67347bd65a7cabdf)
([MM-70642] Add Global Relay SenderAddress config setting, #38451) — 12파일 +285/-6, 2026-10-15 반영

**받은 것.** `GlobalRelayMessageExportSettings.SenderAddress`(기본 `""`)를 추가하고, 값이 있으면 `IsValidEmail`로 검증한다.
시스템 콘솔 `message_export_settings.tsx`의 "Sender Address" 입력칸, server·webapp en.json 키, 테스트·스냅숏, e2e 기본 설정 3개도 받았다.
스냅숏은 재생성 없이 통과했다.

**발동하지 않는다.** 이 값을 From과 SMTP envelope sender로 쓰는 EML 작성기는 비공개 `github.com/mattermost/enterprise/message_export/global_relay_export`(`server/enterprise/external_imports.go`)에만 있다.
우리 포크에서는 설정 저장과 검증만 동작한다. 같은 구조인 `4608b024`(#38010 사용자 지정 헤더, 우리 `96235b5b15`)와 같다. ledger 비공개 모듈 표에 등재했다.

**버린 것.**

| 위치 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/administration-guide/configure/compliance-configuration-settings.mdx` | "Global Relay sender address" 절 추가. 요지: 내보내는 모든 EML의 From과 SMTP envelope sender로 쓰는 고정 주소이고, 비우면(기본) 첫 채널 참여자의 username으로 From을 정한다. 참여자 이메일은 To 헤더에 남아 아카이브가 참여자를 색인할 수 있다. 설정 키는 `.MessageExportSettings.GlobalRelaySettings.SenderAddress`(문자열) | 제외한 `1d3bbc63`(#37330 문서 사이트 이관) 계보라 파일이 없다(modify/delete). 원칙 IV | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

**검증.** 2026-10-15. `go test ./public/model -run 'Config|GlobalRelay|MessageExport'` 통과.
webapp `message_export_settings.test.tsx`(Node 24)는 14건과 스냅숏 5개가 모두 통과했다.
---

## ABAC GetSubject 캐시 — 우리 v1 시그니처로 맞췄다

**upstream**: [`371582e1`](https://github.com/mattermost/mattermost/commit/371582e1674541acef3a80afd5e1790ba8bfb664)
(Implement cache for GetSubject to cache CPA user attributes, #38691) — 13파일 +226, 2026-10-17 반영

**받은 것.** localcache 레이어의 사용자 속성 Subject 캐시(사용자 ID 키, 복사본 반환, not-found 미캐시), `InvalidateUserAttributes`·`ClearUserAttributesCache`와 `property_value.go`의 무효화 호출, 클러스터 이벤트 `inv_user_attributes`, 메트릭, store 인터페이스·생성 레이어·mock.
우리 CPA v1 경로도 새 무효화를 모두 거친다. 값 변경은 `PatchCPAValue(s)`→`UpsertPropertyValues`, 값 삭제는 `DeleteCPAValues`→`DeletePropertyValuesForTarget`, 필드 변경은 `invalidateAllUserAttributeCaches`를 탄다.

**맞춘 것과 버린 것.**

| 위치 | upstream | 우리 | 이유 | 되살릴 조건 |
|---|---|---|---|---|
| `localcachelayer/attributes_layer.go` `GetSubject` | `(rctx, ID, groupID, objectType string)`, `objectType != model.PropertyFieldObjectTypeUser`면 캐시 없이 통과 | `(rctx, ID, groupID string)`, 분기 없음 | 우리 `AttributesStore.GetSubject`는 property v1 시그니처(대상 유형 인자 없음)이고 `PropertyFieldObjectType*` 상수가 없다(제외한 property v2 계보). 호출처는 사용자 대상인 `BuildAccessControlSubject` 하나뿐이라 분기가 필요 없다 | property v2를 받을 때 upstream 원형으로 교체 |
| `attributes_layer_test.go` | "GetSubject not cached for channel object type" 하위 테스트와 `model` import, 다른 하위 테스트의 `model.PropertyFieldObjectTypeUser` 인자 | 하위 테스트·import 삭제, 인자 3개로 | 같음 | 같음 |
| `main_test.go` mock | `GetSubject` mock 2줄(user·channel, objectType 인자)과 `fakeChannelSubject` | user mock 1줄(인자 3개)만 | 같음 | 같음 |

**검증.** 2026-10-17. `go build ./...`, `go vet`, localcachelayer `TestAttributesStoreCache`(7건)와 app `PropertyValue|CPA|CustomProfileAttribute|AccessControl` 통과.
캐시 저장 줄을 지운 변형에서는 "cached on second call"과 "returns a clone" 2건이 실패한다. 생성물을 다시 만들어도 추가 변경이 없다.

**후속 — 빈 subject 캐시.** [`53a9536f`](https://github.com/mattermost/mattermost/commit/53a9536f81c5288392e74a340f1209bb803680e0)
(Cache a blank subject for users without attributes, #38744) — 2026-10-18 반영. store의 `ErrNotFound`를 빈 subject로 바꿔 캐시한다(위 "not-found 미캐시"를 뒤집음).
우리 시그니처를 유지해 같은 방식으로 맞췄다. 빈 subject의 `Type`은 `PropertyFieldObjectTypeUser` 상수가 없어 호출처 `BuildAccessControlSubject`와 같은 `"user"` 문자열로 썼고,
테스트·mock은 인자 3개로 옮겼다. upstream 문맥의 채널 대상 테스트·mock은 위와 같은 이유로 다시 버렸다.
호출처는 이미 not-found를 같은 빈 subject로 처리하므로 판정은 그대로다. 검증: 구현 전 새 하위 테스트 실패 확인 → 구현 후 `TestAttributesStoreCache` 8건, app `AccessControl|Attribute|CPA|Subject` 통과.
---

## Health Dashboard PR08 — 000230 빈 번호와 mock View 접근자

**upstream**: [`579c0bd9`](https://github.com/mattermost/mattermost/commit/579c0bd96b61629b83ea379a276859f3d85d2f25)
([MM-70785] Health Dashboard PR08: health_findings migration + SQL FindingStore, #38632) — 21파일 +1188/-68, 2026-10-17 반영. 연작 전체 반영 결정(A)의 한 편.

**받은 것.** 마이그레이션 `000231_create_health_findings`·`000232_create_healthfindings_lastseenat_index`, `sqlstore/health_finding_store.go`, store 인터페이스·레이어·mock(생성기로 재생성), 메모리 저장소 테스트 정리.

**버린 것.**

| 위치 | upstream 충돌 문맥 | 이유 | 되살릴 조건 |
|---|---|---|---|
| `server/channels/db/migrations/migrations.list` | `000230_add_creator_to_permission_level` up/down 2줄 | 09-21에 제외한 `b2a68c93`(#38129, property v2 계보)의 마이그레이션이라 파일이 없다. 목록은 `make migrations-extract`로 다시 만들었고 **000230은 빈 번호**로 남는다(000216·000218과 같은 처지) | property v2 계보를 받을 때 |
| `server/channels/store/storetest/store.go` | `func (s *Store) View() store.ViewStore` | 우리에게 `ViewStore`가 없다(제외한 Integrated Boards 뷰 계보). `HealthFinding()` 접근자만 넣었다 | 같은 계보를 받을 때 |

**검증.** `go build ./...`, `go vet ./channels/store/... ./platform/shared/healthcheck/...` 통과. `TestHealthFindingStore`, `TestMigration000231`, `TestMigration000232`, healthcheck 패키지 통과. 보호 경로(마이그레이션)라 PR 병합에 `--admin`이 필요하다.
---

## sort → slices 이관 — CPA v1 정렬을 직접 옮기고 concurrentIndex 규칙을 켰다

**upstream**: [`68c4bb52`](https://github.com/mattermost/mattermost/commit/68c4bb52e5e094d7c26f627f949973040c9c56a7)
(MM-70626: Migrate sort to slices, #38473) — 58파일 +477/-204, 2026-10-15 반영

**받은 것.** `sort.Slice`·`sort.Strings`·`sort.Ints`를 `slices.Sort`/`SortFunc`로 바꾼 호출 전부와 govet 분석기 `tools/mattermost-govet/sortSlices/`, `make vet`의 `-sortSlices`(엔터프라이즈 줄 포함).

**Makefile — 보류했던 규칙을 함께 켰다.** 충돌 문맥이던 `-concurrentIndex`·`.path`·`.minMigration=166` 3줄을 upstream 그대로 넣었다.
이 규칙은 `71fe83ae`(#35809)를 `6a9bc3f3f3`으로 반영할 때 govet 외부 리비전 문제로 보류했는데, govet이 저장소에 인라인된 뒤에도 켜지지 않은 채 남아 있었다.
적용 전 실측으로 우리 마이그레이션 위반 0건을 확인했다. 이제 vet 대상이 upstream과 같다.

**버린 것과 바꾼 것.**

| 위치 | upstream 변경 | 처리 | 이유 |
|---|---|---|---|
| `server/channels/app/properties/access_control_attribute_validation.go` | 정렬 이관 | 버림 | 제외 계보(property v2·CPA v2 `9f1fe90b`) 파일이라 우리에게 없다(modify/delete) |
| `server/public/model/custom_profile_attributes.go` | v2 정렬 함수의 `sort.Slice` → `slices.SortFunc`와 `cmp`·`slices` import | 버림(우리 파일 유지) | 우리는 CPA v1을 유지해 그 함수가 없다 |
| `server/channels/app/custom_profile_attributes.go` `ListCPAFields` | (upstream에 없음 — upstream은 이 정렬을 v2 model로 옮겼다) | 포크가 직접 `slices.SortFunc` + `cmp.Compare(SortOrder)`로 바꿈 | 새 `sortSlices` 검사가 이 `sort.Slice` 1건을 잡는다. 비교 키는 그대로라 동작이 같다 |
| `server/channels/store/storetest/channel_store.go` | `slices` 사용 | 포크가 `"slices"` import 1줄 추가 | upstream 쪽 파일에는 이미 있던 import(우리가 받지 않은 다른 커밋)라 텍스트 병합 뒤 `undefined: slices`로 컴파일이 깨졌다 |

**검증.** `go build ./...`, `make vet`(sortSlices·concurrentIndex 포함) 통과. 접촉 패키지 테스트는 커밋 직후 기록.
---

## 채널별 입장·퇴장 메시지 끄기 — upstream 줄을 그대로 두고 포크 필터를 끝에 붙였다

**upstream**: [`5de31f8e`](https://github.com/mattermost/mattermost/commit/5de31f8e868f61636ee9d556176cd6ab5f956f2b)
(MM-68909: Add per-channel setting to disable join/leave system messages, #37314) — 36파일 +2220/-229, 2026-10-15 반영. `/speckit-sync`에서 spec으로 넘겼고 `specs/029-join-leave-toggle/`에서 구현했다.

**방침.** 나중 sync에서 충돌이 나지 않게 upstream 줄을 글자 그대로 두고, 포크 코드는 그 **뒤에** 붙였다.
- `model.GetPostsOptions`·`GetPostsSinceOptions`: upstream 필드 블록을 그대로 쓰고 포크 `FilterUserIds`를 블록 끝 한 줄로 옮겼다(gofmt 정렬도 upstream과 같다).
- `post_store.go`의 `getRootPosts`·`getParentsPosts`: upstream 시그니처 뒤에 `filterUserIds []string`을 붙였다. SQL 문자열은 upstream 절(`membershipExcludeP` 등) 뒤에 포크 `userIdCondition`을 잇는다. 포크의 `params` 구성은 손대지 않았다.
- `GetPostsSince` 원시 SQL: `membershipExcludeClause + userIdFilter` 순서.
- `getPostsAround`: upstream이 `conditions` 변수를 `query.Where` 체인으로 바꿨다. 텍스트 병합 뒤 포크 FilterUserIds 블록이 `undefined: conditions`로 컴파일에 실패해, 같은 체인 형태로 옮겼다.
- 마이그레이션은 upstream과 같은 번호·이름 `000221_add_disable_join_leave_messages_to_channels`. `migrations.list`·store layers·mocks는 생성기로 다시 만들었다.

**버린 것 — 전부 제외 계보의 충돌 문맥이다.**

| 위치 | upstream 코드 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `server/public/model/channel.go` `ChannelPatch`·`ChannelPatch.Auditable()` | `ManagedCategoryName`·`DefaultCategoryName` patch 필드와 감사 키 | Managed Categories(`69fbaece`·`01219efb`) 제외 | 그 계보를 받을 때 |
| `server/channels/api4/channel.go` `patchChannel` | 빈 patch 조건의 `!updatingManagedCategory &&` | 같음 | 같음 |
| `server/channels/app/post.go` | `GetPostsForView` 함수 전체 | Integrated Boards(`48f2fd08`) 제외 — 함수가 없다 | 그 계보를 받을 때. `populateGetPostsOptionsMembershipFilter` 호출을 함께 넣는다 |
| `server/channels/store/sqlstore/post_store.go` 상단 | `quotedStringsRegex`·`wildCardRegex` 선언 | 포크 LIKE 검색(`6eecf5ee32`)이 지웠고 쓰는 곳이 없다 | 없음 |
| `server/channels/store/storetest/post_store.go` 등록 목록 | `GetPostsSinceForSyncExcludedPostTypes` 줄 | Integrated Boards 제외 — 함수가 없다 | 그 계보를 받을 때 |
| `webapp/platform/types/src/channels.ts` | `property_values` 필드와 주석 | 채널 속성(`75a26632`) 제외 | 그 계보를 받을 때 |
| `webapp/.../channel_settings_configuration_tab.tsx` | Classification 조건(`hasClassificationChanges`·`canManageClassification`·`selectedClassificationId`·분류 배너 덮어쓰기 블록·의존성 `initialClassificationState`·`initialIsChannelAutotranslated`) | Classification Markings(`2b7b398a`·`6083cc22`) 제외 | 그 계보를 받을 때 |
| `e2e-tests/playwright/lib/.../configuration_settings.ts` | 배너 토큰 편집기 헬퍼 묶음 | 채널 속성 배너(`75a26632`) 제외 | 같음 |

**포크 테스트(upstream 파일 밖).** upstream 테스트 파일에는 upstream hunk만 넣었다.
- `server/channels/store/sqlstore/post_store_filter_user_ids_membership_test.go` — FilterUserIds × 숨김 결합(CRT 경로)
- `server/channels/app/notification_history_join_leave_test.go` — 숨김 채널의 포크 알림 히스토리(#167) 기록 규칙
- `webapp/.../reducers/entities/posts_bot_filter_boundary.test.ts` — 봇 필터로 빈 페이지가 와도 경계 플래그를 세우지 않음

**함께 찾은 포크 기존 버그(이번 변경과 무관, 고치지 않음).** CRT를 끈 채 사용자 필터로 첫 페이지를 부르면 `getParentsPosts`가 `pq: invalid input syntax for type bigint`로 실패한다. `params` 순서가 SQL 플레이스홀더 순서와 다르다. 같은 경로의 `getRootPosts`(`skipFetchThreads=false`)는 별칭 없는 `FROM Posts`에 `p.UserId` 조건을 붙인다.
---

## spec 014 — Slack 디자인 벤치마킹 (포크 자체 기능, 2026-10-06)

adapt 커밋이 아니라 포크 고유 설계 변경이다. upstream 파일을 인라인으로 고친
지점이 있어 후속 sync 충돌에 대비해 적는다. 정본 명세는
`specs/014-slack-design-benchmark/`.

### 인라인으로 고친 upstream 파일

| 파일 | 바꾼 것 | sync 충돌 시 지킬 것 |
|---|---|---|
| `mattermost-redux/constants/preferences.ts` | `slate` 프리셋 추가(첫 항목), 기존 5종의 활성 반전 짝·의미색 교정 | 색 값은 `theme_presets_contrast.test.ts`·`theme_slate.test.ts`가 고정한다. upstream이 값을 되돌리면 테스트가 깨진다 |
| `mattermost-redux/selectors/entities/preferences.ts` | `ThemeKey`·`ThemeType`에 slate, 기본 폴백 denim→slate (L181 부근) | 폴백은 slate 유지 |
| `mattermost-redux/utils/theme_utils.ts` | `themeTypeMap`에 `Slate: 'slate'` | 매핑 유지 |
| `sass/layout/_sidebar-left.scss` | ① 글자 알파 0.64 → 불투명 12곳 ② 활성 항목 완전 반전(배경=active-border, 글자=active-color)·8% 알파 배경과 좌측 4px 바 제거 ③ 폭 `clamp(180px, 19vw, 440px)`·단계식 max-width 통합 ④ 채널명 15px ⑤ Open Sans 스택에 Noto 추가 | 반전·폭 정책이 핵심. upstream이 활성 스타일을 고치면 반전 쪽을 유지 |
| `sass/layout/_headers.scss` | 채널 제목 16/600/16 → 18/900/24, 토픽 12→13px | — |
| `sass/components/_post.scss` | 작성자 이름 600→900 | — |
| `sass/base/_typography.scss` | 폰트 스택에 Noto Sans KR, `@font-face` 5종 추가(Metropolis Black 900, Open Sans 800→900 슬롯, Noto 400/600/900) | — |
| `sass/base/_css_variables.scss` | FOUC 정적 폴백을 slate 값으로 | applyTheme 이전 첫 페인트 색. slate와 함께 움직인다 |
| `components/global_header/global_header.tsx` | 글자 `rgba(sidebar-text, 0.64)` → `var(--sidebar-header-text-color)` | — |
| `components/lexical_editor/lexical_text_editor.scss` | 작성창 14→15px | — |
| `components/{drafts,threading,recaps_link}` SCSS | 사이드바 계열 글자 알파 제거, drafts 활성 뱃지 색 반전 추종 | — |
| `components/admin_console/admin_definition.tsx` + `i18n/{en,ko}.json` | DefaultTheme 드롭다운에 slate 옵션 | i18n 키 `admin.experimental.defaultTheme.options.slate` |
| `components/new_search/new_search.tsx` | 헤더 검색 글자 알파 0.64/0.88 → 불투명 `var(--sidebar-text)` | SC-001 교정 (3.04 → 6.87) |

### 포크 전용 신설 (sync 충돌 없음)

- `sass/okrbest/_overrides.scss` — 포크 스타일 레이어. `styles.scss` **마지막**
  import를 유지해야 한다. 모션 토큰(`--okr-anim-*`), 모달 마감, 활성 보조 규칙,
  본문 15px 기준이 들어 있다.
- `mattermost-redux/utils/wcag_contrast.ts` — 대비 회귀 테스트용 헬퍼.
- 폰트 7파일 (`fonts/README.md`에 라이선스 고지).

### 되돌릴 조건

없다 — 이 차이는 포크의 디자인 정체성이다. upstream이 자체적으로 테마 모델을
바꾸면(예: 활성 배경 필드 신설) R3의 재해석(active-border=배경)을 그 모델로
옮기고 반전 테스트를 유지한다.

---

## spec 015 — 읽지 않은 항목 모아보기 (포크 자체 기능, 2026-10-07)

Slack Unreads 벤치마크 전용 화면. 정본 명세는 `specs/015-unreads-view/`.
신규 코드는 디렉터리 2곳에 격리했고, upstream 파일 수정은 아래 7곳의
삽입뿐이다 (contracts/ui-contract.md §5).

### 인라인으로 고친 upstream 파일

| 파일 | 바꾼 것 | sync 충돌 시 지킬 것 |
|---|---|---|
| `components/channel_layout/center_channel/center_channel.tsx` | `/:team/unreads` Route + UnreadsView lazy 선언 삽입 | Route는 recaps 아래, Redirect 위 |
| `components/root/root.tsx` | `doesRouteBelongToTeamControllerRoutes` 정규식에 `unreads` | `root.test.tsx`의 unreads 케이스가 고정한다 |
| `components/sidebar/sidebar_list/sidebar_list.tsx` | static 영역 최상단에 `<UnreadsLink/>` 삽입 | 순서: Unreads → Threads → Drafts. 스냅샷 갱신됨 |
| `types/store/lhs.ts` + `selectors/lhs.ts` | `LhsPage.Unreads`, `getVisibleStaticPages`에 unreads 상시 항목 | id `unreads`는 URL 세그먼트와 일치해야 Alt+↑/↓ 이동이 동작 |
| `components/unreads_status_handler/` | `inUnreads` 분기 — 탭 제목 `unreads.title` | — |
| `components/mobile_channel_header/` | `inUnreads` 분기 — 모바일 제목 | — |
| `components/sidebar/sidebar_mentions_link·sidebar_saved_posts_link` (포크 커스텀) | `matchPath`를 `(threads\|drafts\|unreads)`로 | 이 두 파일 자체가 포크 전용 |

### 포크 전용 신설 (sync 충돌 없음)

- `components/unreads_view/` — 화면 본체(스냅샷 훅·그룹 카드·배너·테스트).
  `PostList`를 쓰지 않는다 — 마운트 자동 `markChannelAsRead` 때문(FR-007).
- `components/sidebar/unreads_link/` — 사이드바 메뉴.
- `sass/okrbest/_overrides.scss`에 `.SidebarUnreads` 활성 아이콘 규칙 1곳 추가.
- i18n `unreads.*` 키 14쌍 (en/ko).

### 되돌릴 조건

upstream이 자체 Unreads 전역 뷰를 도입하면 이 화면과 비교해 흡수·대체를
결정한다. 그 전에는 유지.

---

## 프로필 버튼 사이드바 하단 이동 (포크 자체 커스텀, 2026-10-07 — #175 계열)

Slack 벤치마크: 계정·상태 관리 버튼을 글로벌 헤더 우측 상단에서 채널 사이드바
좌측 하단으로 이동. 둥근 사각 아바타(32px, r6) + 레일색 링 상태 점, 메뉴는 위로.

| 파일 | 바꾼 것 | sync 충돌 시 지킬 것 |
|---|---|---|
| `components/global_header/right_controls/right_controls.tsx` | `<UserAccountMenu/>` 제거 (SettingsButton은 유지) | 헤더에 계정 버튼을 되살리지 않는다 |
| `components/user_account_menu/user_account_menu.tsx` | 선택 prop `openUp` — 메뉴 앵커를 위/왼쪽으로 뒤집는 분기 | prop 유지 |
| `components/sidebar/sidebar.tsx` | `<SidebarFooter/>` 삽입 (SidebarList 아래) | ~~삽입 유지~~ → 후속 커스텀에서 팀 레일 하단으로 재이동 (아래 항목) |

포크 전용 신설: `components/sidebar/sidebar_footer/`, `_overrides.scss`의
`.SidebarFooter` 블록. 참고: 온보딩 체크리스트 FAB(신규 사용자 한정, 해제 가능)가
좌측 하단에 떠서 일시적으로 겹칠 수 있다 — 온보딩 종료 시 사라지는 요소라 수용.

---

## 팀 레일 상시 표시 + 프로필 버튼 레일 하단 + 설정 메뉴 항목 (포크 자체 커스텀, 2026-10-07)

위 "프로필 버튼 사이드바 하단 이동" 항목의 후속 — 레일 상주 버튼 거치대 확보.

| 파일 | 바꾼 것 | sync 충돌 시 지킬 것 |
|---|---|---|
| `components/team_sidebar/team_sidebar.tsx` | `myTeams.length <= 1 → return null` 제거(레일 상시 표시, root에 multi-teams 상시 부여), Scrollbars 아래 `<SidebarFooter/>` 삽입 | 상시 표시·footer 유지. `team_sidebar.test.tsx`가 고정 |
| `components/sidebar/sidebar.tsx` | 직전 커스텀의 SidebarFooter 삽입을 제거(레일로 이동) | 채널 사이드바에 footer를 되살리지 않는다 |
| `components/global_header/right_controls/right_controls.tsx` | `SettingsButton` + CustomizeYourExperience 투어 블록 제거 | 설정 진입은 프로필 메뉴 항목이 대체. 온보딩 '경험 맞춤' 투어 단계는 앵커가 없어져 비표시 — 수용 |
| `components/user_account_menu/user_account_menu.tsx` | 프로필 항목 아래 `<UserAccountSettingsMenuItem/>` 삽입 | 항목 유지 |

포크 전용 신설: `user_account_settings_menuitem.tsx`(+테스트),
`team_sidebar.test.tsx`. i18n `userAccountMenu.settingsMenuItem.label` (en/ko).
참고: showTeamSidebar=false인 별도 product 화면에서는 레일이 숨어 프로필
버튼도 함께 숨는다 — channels 전용 포크라 수용.

---

## 상단 검색 바 폭 확대 (포크 자체 커스텀, 2026-10-07 — Slack 벤치마크)

Slack 실측(2873px 창에서 검색 바 1512px = 52.6vw) 기준. 변경 후 실측
1024/1280/1920 전부 52.0vw, 우측 컨트롤 겹침 없음.

| 파일 | 바꾼 것 | sync 충돌 시 지킬 것 |
|---|---|---|
| `components/global_header/center_controls/global_search_nav/global_search_nav.css` | `max-width: 432px` → `52vw` | 52vw 유지 |
| `components/global_header/left_controls/left_controls.tsx` | `flex-basis: 30%` → `flex: 0 0 auto` (사이드 영역 내용 폭) | 사이드가 빈 공간을 예약하면 검색 바가 못 넓어진다 |
| `components/global_header/right_controls/right_controls.tsx` | 동일 | 동일 |
| `components/new_search/new_search.tsx` | SearchBoxContainer에 `width: 52vw` 추가 (바닥 `min-width: 600px` 유지) — 검색 팝업을 바와 같은 폭으로 | 팝업 폭 = 바 폭. 실측: 1920에서 998px/998px, 좌우 오차 0 |

시각 치수 변경이라 단위 테스트 불가 — Playwright 실측이 판정 (원칙 III 사유).

---

## 채널 사이드바 표시/숨기기 토글 + 레일 호버 임시 공개 (포크 자체 커스텀, 2026-10-07)

사이드바 헤더의 "채널 둘러보기/만들기" 우측 토글로 채널 사이드바를 접는다.
기본은 펼침(숨기기 모드). 접힌 상태에서 팀 레일 호버 시 사이드바가 본문 위
오버레이(peek)로 임시 공개되고, 토글은 "표시" 모드로 고정 복귀를 맡는다.
상태는 사용자별 localStorage 보존.

| 파일 | 바꾼 것 | sync 충돌 시 지킬 것 |
|---|---|---|
| `utils/constants.tsx` | ActionTypes 2종(SET_CHANNEL_SIDEBAR_COLLAPSED/PEEK) | — |
| `types/store/lhs.ts`·`reducers/views/lhs.ts`(+기존 테스트 기대 보강)·`actions/views/lhs.ts`·`selectors/lhs.ts` | collapsed/peek 상태 배선. 접기 변경 시 peek 초기화 | 리듀서 테스트가 고정 |
| `components/sidebar/sidebar.tsx` + `index.ts` | 클래스 2종(channel-sidebar--hidden/--peek) + 마우스 enter/leave 핸들러 | peek 유지는 사이드바 자신 호버에도 걸린다 |
| `components/sidebar/sidebar_header/sidebar_header.tsx` | `<ChannelSidebarToggle/>` 삽입 (우측 끝) | — |
| `components/team_sidebar/team_sidebar.tsx` + `index.ts` | 레일 호버 핸들러(150ms 유예 + :hover 재확인으로 레일→사이드바 이동 허용) | 타이밍 가드 유지 |

포크 전용 신설: `components/sidebar/channel_sidebar_toggle/`(+테스트),
`_overrides.scss`의 토글·hidden(display:none — 센터 자연 확장)·peek
(.main-wrapper 기준 absolute — 공지 배너 유무와 무관하게 정렬) 블록.
주의: spec 014가 데스크톱 폭에서 `#SidebarContainer`의 배경을 none으로
두므로, peek 오버레이는 `background: var(--sidebar-bg)`를 반드시 되살린다
— 빠지면 본문이 비쳐 보인다 (2026-10-07 수정).
i18n `sidebar.channelSidebarToggle.{hide,show}` (en/ko).

---

## Playwright testcontainers lib — 업그레이드 하네스 없이 SSO 인프라만 받았다

**무엇을 했나.** upstream `67c177a4`(#38509)는 OpenID·SAML·LDAP e2e 스펙이 기댈 인프라를
깐다. Keycloak 헬퍼(`generateKeycloakUser`·`suspendKeycloakUser`·`openidServerConfig`·
`ensureKeycloakOpenId`·`keycloakSamlDescriptorUrl`), `KeycloakLoginPage`, `LoginPage`의 SSO
locator, `pw.ensureServerEnv()`·`pw.ensureSiteUrl()`(신규 `server/server_env.ts`), Mattermost
컨테이너 고정 호스트 포트 8055, SiteURL을 `env_baseline.ts`의 재정의 가능 단계로 이동,
피처 플래그 기본값 제거를 **그대로** 받았다. 우리 lib은 spec 013으로 직접 세운 것이라 충돌
5파일(`constants.ts`·`env_baseline.ts`·`mattermost_container.ts`·`server/index.ts`·
`test_fixture.ts`)은 손으로 옮겼다.

**버린 것.**

| 버린 것 | 이유 |
|---|---|
| `constants.ts`·`mattermost_container.ts`의 주석 축약 hunk 다수 | 대상 주석(`MATTERMOST_DATA_DIR` 바인드 마운트, Postgres DSN config, 업그레이드 대기 전략·reuse 분기)이 제외한 롤링 업그레이드 하네스 `fe9a36e8` 산물이라 우리 파일에 없다 |
| `test_fixture.ts`의 import·필드 알파벳 재정렬 | 기능 무관 정렬. 새 항목만 기존 순서 뒤에 붙였다 |
| `wysiwyg_editor/*.spec.ts` 7개의 `ensureFeatureFlag('WysiwygEditor')` 추가 | 제외한 TipTap WYSIWYG(`0fa2713b`·`b56f4332`) 스펙이라 우리 트리에 없다 |
| `abac/resource_attributes/*.spec.ts` 5개의 플래그·호출 수정 | 제외한 `9ef79330`(graph 속성·ABAC 리소스 속성) 스펙이라 우리 트리에 없다 |

**동작 차이.** `env_baseline.ts`는 upstream 최종본과 같다 — 우리에게만 없던
`MM_FEATUREFLAGS_RESOURCEATTRIBUTESINPOLICIES`를 포함해 피처 플래그 줄이 모두 빠졌다.
`channel_perm_rules_v0_4.spec.ts`는 `skipIfFeatureFlagNotSet('PermissionPolicies')`라서
플래그가 꺼진 서버에선 건너뛴다. upstream도 같은 상태로 남겨 두었다.

**다음에 만날 자리.** 업그레이드 하네스 관련 코드(`upgrade_env`, `upgradeServerImage`,
`saveUpgradePhaseLogs`, `MATTERMOST_DATA_DIR`)를 건드리는 upstream e2e 커밋은 같은 파일에서
같은 모양으로 충돌한다. 풀이도 같다 — 하네스 hunk는 버리고 나머지를 옮긴다.

---

## ABAC 자동 추가를 멤버십 규칙으로 — graph 속성 마이그레이션 없이 000227~000229만

**무엇을 했나.** upstream `d4d4e42a`(MM-70020, #37756)는 ABAC 정책의 자동 멤버 추가 여부를
`Active` 플래그에서 멤버십 규칙 메타데이터(`auto_add`)로 옮긴다. 정책 모델(`SetAutoAddMode`)·
store의 `PolicyAutoAdd` 도출·API·UI와 마이그레이션 `000227`(Active → 규칙 `auto_add` 데이터 이전)·
`000228`·`000229`(rules·imports 포함 검색 인덱스)를 **그대로** 받았다.

**버린 것.**

| 버린 것 | 이유 |
|---|---|
| `migrations.list`의 `000222`~`000226` 줄 | 제외한 `9ef79330`(graph 속성·PropertyOptions 테이블) 마이그레이션이다. upstream 문맥에 섞여 있었을 뿐 이 커밋 소속이 아니다 |
| `storetest/channel_store.go`의 `SaveBoardChannel`·`SaveRejectsBoardTypes` 등록 2줄 | 제외한 Integrated Boards 계보(`48f2fd08`) 테스트라 함수가 우리 트리에 없다 |
| webapp 테스트의 `@mattermost/types/properties_user` import 경로 | 제외 계보 산물 경로다. 우리 경로 `@mattermost/types/properties`를 유지했다 |
| e2e `abac/resource_attributes/{helpers.ts,membership_sync.spec.ts,multiselect_sync.spec.ts}` 수정 | 제외한 `9ef79330` 스펙이라 우리 트리에 없다 |

**마이그레이션 번호 공백.** 우리 목록은 `000221` 다음이 바로 `000227`이다. `000216`·`000218` 공백과
같은 성격이고 `TestMigration000227`이 이 상태에서 통과했다. graph 속성 계보를 나중에 들이면
`000222`~`000226`이 적용 순서상 뒤늦게 들어오게 되니 그때 순서 의존을 따로 확인한다.

**다음에 만날 자리.** `migrations.list` 끝에 줄을 붙이는 upstream 커밋은 같은 자리에서 같은
모양으로 충돌한다 — `000222`~`000226`은 빼고 그 커밋 소속 줄만 받는다.

---

## ABAC 멤버십 감사 로그 — Space 채널 정리 블록 없이

**무엇을 했나.** upstream `de7a2dc7`(MM-69614, #37771)의 사용자별 ABAC 멤버십 감사 로그
(`access_control_membership.go`·`access_control_membership_audit.go`, 감사 이벤트 상수 3개,
`LeaveTeam`의 정책 기인 제거·연쇄 채널 제거 감사)를 **그대로** 받았다.

**버린 것.** `app/team.go`의 `LeaveTeam`에서 Space 백킹 채널 멤버십을 따로 지우는 블록
(`GetTeamSpaceChannelsForUser` 호출 + 연쇄 제거 감사 1줄). 제외한 `5f7f967a`(ChannelTypeSpace,
Docs 플러그인) 산물이라 store 메서드도 채널 타입도 우리 트리에 없다.

**알아 둘 점.** 채널용 `Add/RemoveChannelMemberByAccessPolicy`와 `RemoveTeamMemberByAccessPolicy`는
공개 트리에 호출처가 없다 — upstream에선 비공개 `enterprise/access_control` 동기화 잡이 부른다.
우리 빌드에선 이 감사 경로가 실행되지 않는다.

**다음에 만날 자리.** `LeaveTeam`·채널 목록 순회 근처를 고치는 upstream 커밋은 Space 블록 문맥으로
같은 모양의 충돌을 낸다 — Space 블록만 빼고 받는다.

---

## SVG 미리보기 크기 — 우리 확대 구조(image_preview) 위에 조건만 옮겼다

**무엇을 했나.** upstream `2a25e948`(MM-62407, #38560)의 서버 `imaging/svg.go` 치수 파싱 수정
(절대 width·height 우선, 쉼표 viewBox 허용, NaN·무한대·int 범위 밖 거부)과
`single_image_view`·`size_aware_image`의 "폭이 있을 때만 SVG 크기 지정"은 **그대로** 받았다.

**손으로 옮긴 것.** `file_preview_modal/image_preview.tsx`는 우리 자체 커밋 `36df58b0`(끌기·휠·키보드
조작)이 다시 쓴 컴포넌트다 — upstream은 `transform: scale()`로 확대하지만 우리는 `baseSize × zoomRatio`로
실제 width·height를 바꾼다. 그래서 upstream 구조는 버리고 두 조건만 옮겼다.

1. SVG 크기 지정에 `fileInfo.width > 0` 조건 추가 (치수 없는 SVG가 폭 0으로 찌그러지던 버그)
2. `!canDownloadFiles` 분기의 `<img>`에도 같은 SVG 크기 적용

**버린 것.** upstream 테스트 `should apply both transform and SVG sizing together` 1건 —
우리 확대는 transform을 쓰지 않는다. 나머지 SVG 테스트 4건(5케이스)은 받았고, 수정 전 3건 실패를
확인한 뒤 통과시켰다.

---

## Playwright MM-T468 — GM 멤버 추가는 같은 대화를 유지한다 (포크 기능 a6e6c0bd)

**무엇을 했나.** upstream `3aa8aa2c`(#37455, Cypress → Playwright 이전 2차)를 받으면서 새 스펙
`direct_messages_modal/group_message_membership.spec.ts`의 MM-T468을 **우리 동작에 맞게 다시 썼다.**
upstream은 기존 GM에 멤버를 추가하면 새 GM을 만들어 이력이 사라지지만, 우리는 자체 기능
`a6e6c0bd`(그룹 메시지 멤버 관리, `addUsersToGroupMessage` API)로 같은 GM에 멤버를 넣고 이력을 유지한다.

| 자리 | upstream | okrbest |
|---|---|---|
| POM `direct_channels_modal.ts`의 `newConversationWarning` 문구 | "This will start a new conversation. …" | "Newly added members will be able to view the existing conversation history. …" (`more_direct_channels.new_convo_note`) |
| 추가 후 이력 | `toNotContainText('historical')` + "This is the start of your group message history" 인트로 | `centerView.container`가 `historical`을 **포함** |
| 헤더 제목 `toHaveTitle(newMember.username)` | 있음 | 뺐다 — 같은 GM의 표시 이름 갱신 방식을 실측하지 않았다 |
| 멤버 목록에 기존+신규 전원 | 있음 | 유지 |

같은 이유로 우리가 고쳐 두었던 Cypress `gm_add_user_spec.js`의 MM-T468은 upstream처럼 삭제했다
(검증은 위 Playwright 스펙으로 옮겨졌다). `gm_header_spec.js`도 upstream대로 삭제 — 우리 쪽 placeholder
문구('Edit the Channel Header...')는 실제 UI('Enter the Channel Header')와 어긋난 낡은 상태였다.

**검증 한계.** 우리 Playwright 환경은 채널 스펙 다수가 기존 격차로 실패해 이 스펙을 실브라우저로
돌리지 않았다. tsc(master 기준선 동일)·eslint·prettier만 통과를 확인했다.

**다음에 만날 자리.** GM 멤버 추가·`more_direct_channels`를 다루는 upstream e2e·UI 커밋은 같은 차이로
충돌하거나 반대 동작을 단언한다 — 우리 GM 유지 동작을 기준으로 맞춘다.

---

## en.json 번역자용 description — 카탈로그를 재생성했다

**upstream**: [`47b00703`](https://github.com/mattermost/mattermost/commit/47b00703d1cb4853bdb7492f78338b77df1bd0c4)
(Give every en.json entry a translator-facing description, #38411) — 10파일 +41440/-12150, 2026-10-18 반영

**받은 것.** `formatter.js`(설명 이어붙이기·비리터럴 defaultMessage 거부), `check_icu.mjs`(+테스트), `tools/mmgotool` `Translation.Description`(+`i18n_extract_test.go`),
`commercial_support_modal.tsx`(런타임 라벨을 FormattedMessage에서 꺼냄), `server/AGENTS.md`·`CLAUDE.OPTIONAL.md` 안내 문단.

**맞춘 것과 버린 것.**

| 위치 | upstream | 우리 | 이유 | 되살릴 조건 |
|---|---|---|---|---|
| `webapp/channels/src/i18n/en.json`·`server/i18n/en.json` 본문 | upstream 카탈로그 전체(설명 포함) | 우리 키·문구를 그대로 두고 새 형식으로 재생성. 설명은 같은 id의 upstream 설명을 가져오고(webapp 7,697·server 3,308), 포크 전용 키(webapp 295·server 104)는 `""` | upstream 본문에는 제외한 기능 키가 있고 우리 포크 키·리브랜드 문구가 없다. 병합 대신 재생성이 안전하다 | 해당 없음 — 이후는 추출기가 설명을 이어붙인다 |
| `webapp/channels/scripts/check-empty-translations.js` (우리 도구) | — | `normalizeCatalog`가 `{defaultMessage, description}`도 평면으로 편다 | 그대로 두면 `--since`의 changed 판정이 문자열과 객체를 비교해 번역된 키 전부를 잘못 보고한다. 설명만 바뀐 키도 changed로 세지 않는다 | — |

**검증.** 2026-10-18. `i18n-extract:check` 통과(재생성본 = 추출기 출력). 도구 jest 58건(새 3건은 수정 전 실패 확인), `go test ./tools/mmgotool/...`, server `i18n clean-empty --check` 통과.
변경 전과 출력이 같은 기존 실패: `i18n-verify-translations`(다른 언어 누락 51,832건), server `i18n verify`(806건), `i18n-check-empty`(ko orphaned 8건), server `i18n extract` 재실행 시 키 164개 삭제·30개 추가 차이(enterprise 키 등, 변경 전 HEAD와 동일).

---

## post-list 스크롤 Playwright 플레이크 — Global Attributes 스펙 변경은 버렸다

**upstream**: [`ef6957a5`](https://github.com/mattermost/mattermost/commit/ef6957a5f3a14534932857733cfc91fc311987bd)
(Fix flaky post-list scroll and Global Attributes menu-height Playwright specs, #38871) — 3파일 +68/-4, 2026-10-19 반영

**받은 것.** `specs/functional/channels/post_list/initial_scroll_read.spec.ts`·`initial_scroll_unread.spec.ts`.
'with multiple pages of post previews' 케이스에서 마지막 게시물의 `postPreview`가 뜰 때까지 기다린 뒤 watcher를 `reset()`한다
(`settleAfterPermalinkPreviewsLoad`). 퍼머링크 미리보기가 비동기로 렌더되며 생기는 정상적인 높이 변화를 예상 밖 스크롤로 세지 않는다.

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `playwright/specs/functional/system_console/global_attributes/global_attributes_form.spec.ts` | `Locator` 타입 import 추가. 부모 속성 pane 높이를 `getBoundingClientRect()` 한 번 읽기 대신 `waitForStableRectHeight`(연속 두 번 같은 값이 나올 때까지 `expect.poll`, timeout 2초, 간격 50·100·150·300ms)로 읽어 grow 전환·포커스 전환 도중 값을 재지 않게 했다. 헬퍼는 파일 끝에 새로 정의 | 파일이 HEAD에 없다(modify/delete 충돌). Global Attributes(Attribute Management) 계보 전체를 제외했다 — 뿌리 `38b66d22`(#37580), 목록 페이지 `4ec0fe9c`(#37608) 등, 기반인 property 시스템 v2(`48f2fd08`) 미도입. 받으면 존재하지 않는 UI를 검사하는 스펙이 되살아난다 | property 시스템 v2와 Global Attributes 계보를 들일 때 upstream 최신 스펙째 받는다. 다른 스펙에서 전환 중 높이 측정 flake가 보이면 `waitForStableRectHeight` 헬퍼만 이식한다 |

**검증.** Playwright `npm run tsc` 오류 목록이 반영 전후 같다(393건, 전부 기존 — 두 스펙의 `createTestPost` 기준선 오류 포함).
변경 2파일 eslint·prettier 통과. E2E 실주행은 하지 않았다(Playwright 채널 스펙은 포크 격차로 기준선 실패).

---

## 아카이브 추출 총량·깊이 상한 — upstream이 되돌린 반영분 3건을 지켰다

**upstream**: [`73562bd0`](https://github.com/mattermost/mattermost/commit/73562bd08c7428bf8a7caab5424e24565a20bd0c)
(MM-70272: Add aggregate size and depth limits to archive and Slack import extraction, #38009) — 13파일 +339/-272, 2026-10-19 반영

**받은 것.** `ExtractionBudget`(중첩 아카이브 전체가 바이트 예산 1MB를 나눠 쓴다)과 `Extractor.Extract`의 `budget` 인자, 깊이 상한
`defaultMaxArchiveDepth`(5)와 `ExtractSettings.MaxArchiveDepth`, 단계별 항목 상한 `maxArchiveEntries`(1000), 크기 초과 항목을
잘라서 쓰고 예산을 소진하는 처리, `Ctx`만 있어도(Timeout 없이) 취소 즉시 호출자를 푸는 `extractWithTimeout`, 새 테스트
(`TestArchiveExtractorEntryLimit`·`BudgetLimit`·`DepthLimit`, `TestExtractContextCancellation`), ABAC 파일 권한 e2e의 퍼머링크 미리보기 대기.
제목의 Slack 가져오기 500MB 상한은 diff에 없다(내장 Slack 가져오기는 `f112b9a7`로 이미 제거).

**왜 adapt인가.** 이 PR은 오래된 브랜치에서 병합돼, squash diff가 그 사이 upstream이 넣은 코드를 **지운다**. merge-tree는 CLEAN이지만
의미 충돌이다. `git log -S`로 각 코드의 도입 커밋과 이 커밋에서의 삭제를 확인했다. upstream-master(2026-10-18)에는 docextractor
후속 커밋이 없다 — upstream은 아직 이 회귀를 고치지 않았다.

| 지킨 것 | 도입한 upstream 커밋 (우리 반영) | upstream이 이 커밋에서 한 일 | 우리 처리 |
|---|---|---|---|
| `combineExtractor`가 `context.Canceled`·`DeadlineExceeded`를 받으면 다음 추출기로 넘어가지 않고 반환 | `9230eb6f` MM-69725 (#37579, 우리 `6ae6909fc1`) | 단락 삭제 | 복원. 새 테스트 `TestCombineExtractorStopsOnContextError` |
| `archiveExtractor`가 하위 추출의 ctx 오류를 `error extracting archive entry: %w`로 전파 | `2021503f` (#37987, 우리 `8238ba6c70`) | 전파 삭제 — 취소돼도 다음 항목을 계속 걷는다 | 새 예산 로직 앞에 복원 |
| `combine.go` Warn 로그에 파일명을 남기지 않음 | `2021503f` (#37987) | `mlog.String("file_name", filename)` 재도입 | 뺐다. 새 테스트 `TestCombineExtractorWarnOmitsFileName` |
| `TestExtractConcurrency`의 `waitForExtractionSlotsIdle` | `0b034ca9` (#37527, 우리 `8570895ef3`) | 헬퍼·호출 삭제, 서브테스트 앞 `resetExtractionConcurrencyForTest(1)`로 대체 | 우리 판 유지(테스트 자체는 MM-70109로 skip 상태) |
| `ExtractSettings.Ctx`·`Timeout`, `extractWithTimeout` 주석 | `9230eb6f` | "converter는 context를 모른다"는 옛 설명으로 되돌림 | 현재 동작(PDF 추출기는 취소를 따른다, 자식 context는 반환 시 취소)으로 다시 썼다 |

**되살린 테스트.** `TestPdfCancelledContext`, `TestExtractWithTimeout`(2), `TestExtractWithExtraExtractors`의 취소 서브테스트 2개,
`TestArchiveExtractorErrorOmitsEntryName`의 ctx 오류 서브테스트 2개 — 모두 `budget` 인자만 더했다.
`TestArchiveExtractorErrorOmitsEntryName`의 "entry read failure" 서브테스트는 버렸다. 크기 초과가 오류라는 전제인데,
upstream이 크기 초과를 의도적으로 "잘라서 계속"으로 바꿨다(이제 오류가 나지 않는다).

**검증.** 2026-10-19. 되살린·새 테스트를 먼저 넣고 실패를 확인했다 — `TestArchiveExtractorErrorOmitsEntryName` 2건,
`TestCombineExtractorStopsOnContextError` 2건, `TestCombineExtractorWarnOmitsFileName`(로그에 `"file_name":"confidential-customer-list.txt"`).
복원 후 `go test -race ./platform/services/docextractor/...` 통과, `go build ./...`·`go vet` 통과, `go test ./channels/app -run 'Extract|ContentExtraction|FileInfo'` 통과.
Playwright tsc 오류 목록은 반영 전과 같다(e2e 스펙의 기존 `adminClient` 오류 4건이 행 번호만 +7).

**다음에 만날 자리.** upstream이 같은 회귀를 고치는 커밋을 내면 우리에게는 no-op이거나 문맥 충돌이다 — 우리 쪽이 이미 그 형태다.
docextractor를 건드리는 후속 커밋은 위 4곳 문맥이 upstream과 다르다는 점을 감안한다.

---

## Health Dashboard PR02 — `sanitized_config.json` golden을 우리 구조체로 다시 만들었다

**upstream**: [`7c457d07`](https://github.com/mattermost/mattermost/commit/7c457d07c849ec41486f39bc2291e6e15a0e6c0d)
(Health Dashboard PR02: support packet collectors return typed structs, #38732) — 11파일 +1513/-190, 2026-10-19 반영

**받은 것.** 수집기가 typed struct를 반환하고 섹션별 직렬화 함수(`supportPacketDiagnosticsFile`·`supportPacketConfigFile` 등)를 쓰는
리팩터 4파일, golden 6개(`platform/testdata/support_packet/diagnostics.yaml`, `app/testdata/support_packet/` jobs·metadata·permissions·plugins·stats).

**바꾼 것.** `server/channels/app/platform/testdata/support_packet/sanitized_config.json`(`TestSupportPacketMarshalGolden/config`).
이 golden은 거의 빈 `model.Config`·`FeatureFlags`를 통째로 직렬화한 것이라 **설정 구조체의 필드 목록** 자체를 담는다.
테스트와 같은 입력으로 `supportPacketConfigFile`을 호출해 나온 출력을 그대로 기록했다(+4/-32). 차이는 구조체 차이뿐이다.

| 구분 | 필드 |
|---|---|
| upstream에만 (제외·보류 계보) | `DeliveryTrackingSettings`(Enable·EnableForAllChannels), `AIRecapSettings`(9필드), `TrustProxyDeviceIdentityHeader`·`EnforceDeviceIDConsistency`, 플래그 `NotificationMonitoring`·`ClassificationMarkings`·`IntegratedBoards`·`EnableDocs`·`CJKSearch`·`ManagedChannelCategories`·`PostAttributes`·`PropertyFieldRank`·`PropertyFieldGraph`·`ChannelAttributes`·`ChannelAttributesRequired`·`ResourceAttributesInPolicies`·`PostDeliveryTracking` |
| 우리에게만 | 플래그 `EnableOrgRoleManagement`·`EnableLexicalEditor` |
| 이름 차이 | upstream `EnableChannelCategorySorting` ↔ 우리 `ExperimentalChannelCategorySorting` |

**검증.** 2026-10-19, `TZ=UTC`. 다시 생성하기 전 `TestSupportPacketMarshalGolden/config` 실패를 확인했다.
`channels/app/platform`(`-run 'SupportPacket|GetSupportPacket'`)은 실패 목록이 반영 전과 같다(39건). 모두 macOS 로컬 환경 실패로,
`fstatat /dev/fd: bad file descriptor`와 `/var`→`/private/var` 심볼릭 링크로 로그 경로가 logging root 밖으로 판정되는 문제다.
`channels/app`(`-run SupportPacket`)도 반영 전과 같은 `TestGenerateSupportPacket` 5건(같은 원인의 `warning.txt`)이다. 새 golden 테스트는 모두 통과.

**다음에 만날 자리.** upstream이 `model.Config`나 `FeatureFlags`에 필드를 더하거나 빼는 커밋마다 이 golden에 hunk가 생긴다.
upstream hunk를 받지 말고, 그 커밋을 반영한 뒤 같은 방법으로 다시 생성한다(테스트 입력으로 `supportPacketConfigFile` 출력을 기록).

---

## ABAC 게시물 ETag 세션 속성 epoch — `GetEpoch`를 우리 초기판 store에 다시 썼다

**upstream**: [`cbdd84fb`](https://github.com/mattermost/mattermost/commit/cbdd84fbfba4ccd6324f0d335a66d07a9cfbf530)
([MM-70993] Include session attributes in the ABAC post ETag, #38821) — 11파일 +198/-21, 2026-10-19 반영

**받은 것.** `App.AppendABACEtag(rctx, base, channelID)`·`App.GetPostsEtag(rctx, channel, collapsedThreads)` 시그니처(사용자는 세션에서 읽는다),
ETag 꼬리의 세션 epoch(`base.policy.cpa.session`), api4 호출부 7곳(`post.go` 6, `channel.go` 1), `TestAppendABACEtag` 갱신 3건.

**다시 쓴 것.** upstream store는 제외한 Session Attributes MVF(`684ddb32` 계보)의 형태다 — `Refresh(sessionID, attrs, updatedAt)`, 키별
`Timestamps`, `Invalidate`·`Clear`. 우리 store는 그 이전 초기판(`bf53cd3345`, #36511)이라 `Refresh(sessionID, attrs)`가 맵을 통째로 바꾼다.
store 7파일 충돌을 모두 우리 쪽으로 두고 아래를 새로 썼다.

| 위치 | upstream | 우리 |
|---|---|---|
| `store.SessionAttributeStore` | `GetEpoch` 추가(+ 기존 `Invalidate`·`Clear`) | `GetEpoch`만 추가 |
| localcache `sessionAttributeEntry.ChangedAt` | 키마다 `updatedAt`과 비교해, 값이 바뀐 키가 있을 때 그 `updatedAt`을 기록 | `Refresh`가 기존 맵과 `reflect.DeepEqual`로 비교해 다를 때만 `model.GetMillis()`를 기록. 같은 밀리초 안의 연속 변경은 `기존+1`로 올려 epoch가 겹치지 않게 했다 |
| sqlstore `GetEpoch` | `"0"` | 같음 |
| retry·timer layer, mock | 생성 코드 | `make store-layers`·`make store-mocks`로 다시 생성(`GetEpoch`만 추가) |
| 테스트 | `Refresh(…, 1000)` 3인자, 정확한 epoch 숫자(`"1000"`) 단언, `SessionAttributesPropertyFieldClientVersion` | 2인자 `Refresh`, epoch는 바뀜/안 바뀜으로 단언, 우리 상수(`IPAddress`·`UserAgentBrowserName`·`UserAgentBrowserVersion`) |

**우리 빌드에서의 영향.** 세션 속성은 `FeatureFlags.SessionAttributes`(기본 false)와 Enterprise Advanced 라이선스가 있을 때만 수집되고
소비처는 비공개 ABAC 엔진이다. 평소 세션 epoch는 `"0"`(세션 있음) 또는 `unknown`(세션 없음)이라 ETag 값만 한 칸 길어진다.

**검증.** 2026-10-19. 테스트를 먼저 고친 뒤 `"0"` stub으로 실패를 확인했다 — localcache `GetEpoch advances only when a value changes`
(`Should not be: "0"`), app `TestAppendABACEtag/changes_only_when_a_session_attribute_value_changes`. 구현 후 둘 다 통과.
`go build ./...`·`go vet` 통과, api4 ETag 경로 테스트(`TestGetPostsForChannel`·`TestGetPost`·`TestGetPostThread`·`TestGetPinnedPosts` 등) 통과.
`store/retrylayer`(`TestRetry/on_regular_error_should_not_retry`)와 `store/localcachelayer`(`TestRoleStore/.../BackfillSchemeId`) 실패는 반영 전과 같다.

**다음에 만날 자리.** Session Attributes MVF 계보를 들이면 store를 upstream 형태(3인자 `Refresh`·키별 timestamp)로 바꾸고 이 `GetEpoch`를
upstream 구현으로 교체한다. 그 전에 `SessionAttributeStore`를 건드리는 upstream 커밋은 이 표의 차이로 충돌한다.

---

## Attribute Management 수정 — server en.json description 1줄만 받았다

**upstream**: [`f747d624`](https://github.com/mattermost/mattermost/commit/f747d6242a6d32eb9ac406f0b992384bf2f7857d)
(Fix Attribute Management listing permissions, Classification license gate, and sync-source cascade, #38830) — 13파일 +339/-55, 2026-10-19 반영

**받은 것.** `server/i18n/en.json`의 `api.emoji.upload.large_image.too_large_to_process.app_error`에 번역자용 `description` 추가(직전 `eaeebdc9`가 만든 키).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `admin_console/global_attributes/*` 6개, e2e `system_console/global_attributes/*` 2개 | 비 sysadmin 읽기 전용 목록, Classification 행 Enterprise Advanced 게이트·숨김, 템플릿 LDAP/SAML 동기화 출처를 연결된 Users 필드로 PATCH 전파, e2e | HEAD에 없다(modify/delete). Global Attributes(Attribute Management) 계보 전체를 제외했다 — `38b66d22`·`4ec0fe9c`·`846df3d3` 등, property 시스템 v2(`48f2fd08`) 미도입 | 이 계보를 들일 때 upstream 최신 상태로 받는다 |
| `admin_definition.tsx`, `access_control/policy_details/policy_details.tsx`, `permission_policies/policy_details/permission_policy_details.tsx` | ABAC 도움말·빈 상태 CTA 링크를 `/admin_console/system_attributes/user_attributes` → `…/manage_attributes`, `<a>` → `<Link>`, 문구 'User Attributes' → 'Attribute Management' | `manage_attributes` 페이지가 우리에게 없다(grep 0건). 우리 링크는 실제로 있는 `user_attributes`(CPA 관리 화면)를 가리켜야 한다 | 위와 같음 — Attribute Management가 들어오면 링크도 옮긴다 |
| `webapp/channels/src/i18n/en.json` | `admin.accesscontrol.enableDesc` 문구("define attributes in the … section")·링크 라벨 'Attribute Management' | 위 링크 변경과 한 묶음 | 위와 같음 |

**검증.** 2026-10-19. server en.json JSON 파싱 통과, `make i18n-check` 통과. `make i18n-verify`는 반영 전과 같은 806건(기존 다른 언어 누락).

---

## ABAC 권한 정책 Burn-on-Read — Lexical ATE에 전송 가능 판정을 이식했다

**upstream**: [`91b4450e`](https://github.com/mattermost/mattermost/commit/91b4450e49cd6e6b427fac629a71705aed793a75)
([MM-70692] New ABAC Permission Policy: Burn on Read, #38656) — 55파일 +2126/-172, 2026-10-19 반영

**받은 것.** server — 동작 `create_burn_on_read_post`(v0.3·v0.4 허용 목록), `HasPermissionToFileAction` → `HasPermissionToChannelAction` 개명과
호출부(api4 file·post·channel_bookmark·content_flagging_report, app post_metadata·web_broadcast_hooks·plugin_api, platform `SuiteIFace`·mock),
BoR 작성 시 정책 검사(403 `api.post.create_post.burn_on_read.abac_denied.app_error`), 예약 게시물 수정 시 type을 저장값으로 고정,
렌더 시점 판정 대상에 BoR 추가, 테스트. 플러그인 API 이름 `HasPermissionToFileAction`은 upstream처럼 그대로 두었다.
webapp — `useCreateBurnOnReadAccess`(MVP 셀렉터 `canUserSendBurnOnRead` 제거), `useBurnOnRead`의 `isBurnOnReadSendable`, 초안 행·예약 게시물
버튼 비활성, 시스템 콘솔·채널 설정 정책 탭의 BoR 항목, 테스트. e2e — `post_create.ts` POM, `abac/support.ts`의 BoR 권한 항목.

**우리 코드에 맞춘 것.**

| 위치 | upstream | 우리 |
|---|---|---|
| `server/channels/api4/post_utils.go` | `postCardTypeCheckWithContext` 뒤에 BoR 검사 | 우리는 그 함수를 뺐다 — BoR 검사·주석만 넣었다 |
| `server/channels/app/authorization.go` | `hasPropertyFieldScopeAccess`(제외 계보) 뒤의 함수 개명 | 개명 hunk만 우리 위치(`HasPermissionToChannelMemberCount` 뒤)에 옮겼다 |
| `advanced_text_editor.tsx` | `useBurnOnRead(…, showPreview, false)`, `isDraftSendable = isValidPersistentNotifications && burnOnReadSendable` | 우리 호출 인자(`false, false`)와 Lexical 핸들러(`handleLexicalChange` 등)를 지키고 `isBurnOnReadSendable`·`isDraftSendable`만 더했다. 전송 버튼·`handleSubmitWrapper`·`useKeyHandler`는 자동 병합 |
| `use_key_handler.tsx` | deps의 `textboxRef` | 우리 `editorRef`(Lexical) |

**버린 것.**

| 파일 | 버린 이유 | 되살릴 조건 |
|---|---|---|
| `docs/main/**/*.mdx` 4개 | 제외한 문서 사이트 계보(`1d3bbc63`) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |
| `e2e …/wysiwyg_editor.ts`, `…/wysiwyg_editor/composing.spec.ts` | 제외한 TipTap 편집기 계보 | TipTap 도입 시 |
| `e2e …/abac/policies/permission_policies_list.spec.ts` | 우리 트리에 없는 스펙(1줄 변경) | 그 스펙을 들일 때 |
| `e2e …/abac/burn_on_read/` 4개(edge_cases·policy_scope·scheduled_post·helpers) | 우리 트리에서 컴파일되지 않는다 — `licenseTier`(우리 playwright-lib에 없음), `@mattermost/types/properties_user`(제외한 `076370e6` 계보), `support.ts`의 `getUserAttributeFieldByName`·`adminClient` 옵션 부재 | 위 lib·support 헬퍼를 들인 뒤 upstream 최신본으로 받는다 |

**비활성.** 정책 판정(PDP)은 비공개 `github.com/mattermost/enterprise/access_control`에 있다. 우리 빌드에서는 ABAC가 비활성이라
`HasPermissionToChannelAction`이 항상 허용하고, 렌더 판정도 `DefaultWhenInactive: true`라 BoR 작성은 지금과 같다(private-module 등재).

**검증.** 2026-10-19. 새 jest 2건(`advanced_text_editor.test.tsx` › burn-on-read policy)을 먼저 넣고 이식 전(`isDraftSendable = isValidPersistentNotifications`)
"disables send…" 실패를 확인한 뒤 이식으로 통과. ATE suite의 다른 실패 15건은 반영 전과 같다(기존 Lexical 하네스). BoR 관련 jest 28 suite 338건 통과.
`go build ./...`·`go vet` 통과, `public/model`·`channels/app`(access control decision·broadcast hook)·`channels/api4`(BoR·scheduled post·access control) 통과.
webapp `check-types` 오류는 반영 전과 같은 파일들(13건, 미접촉), 변경 파일 eslint 오류는 ATE 기존 4건뿐. `i18n-extract:check`·server `make i18n-check` 통과.
Playwright tsc(lib 재빌드 후) 남은 11건은 모두 기존. 이 과정에서 로컬 `node_modules/react-bootstrap`이 옛 fork 커밋(react-overlays ^0.9.3 요구)으로 남아
jest suite가 돌지 않는 것을 찾아 재설치했다(lock 변경 없음).

---

## 21개 언어 카탈로그 누락 채우기 — 조건을 건 추가만 받았다

**upstream**: [`f5b9b0ed`](https://github.com/mattermost/mattermost/commit/f5b9b0ed4742ffac6dba6bb0f20680fe92b93b87)
(Fill the gaps in the 21 locale catalogs, #38904) — 42파일 +158,940/-17, 2026-10-19 반영

**받은 방식.** server·webapp 각 21개 로캘에서 키를 **추가만** 했다. 키 하나는 아래를 모두 만족할 때만 넣었다.

1. 이 커밋이 그 로캘에 새로 추가한 키다(부모에 없음).
2. 우리 en 카탈로그에 그 키가 있다 — 없으면 제외 계보(property v2·Global Attributes·Boards 등)의 키라 orphaned가 된다.
3. 우리 로캘에 그 키가 아직 없다 — 기존 번역(특히 우리 ko)을 덮어쓰지 않는다(원칙 V).
4. 우리 en 원문이 upstream en(이 커밋 시점)과 같다 — 원문이 다르면 번역 뜻이 어긋난다.

순서는 각 파일의 기존 순서를 지키고, 새 키는 upstream 파일 기준 바로 다음 키 앞에 끼웠다. 추가 수는 webapp ko 754·server ko 646을 포함해
로캘마다 다르다(예: webapp it 4,305, server it 1,731). 받지 않은 것은 로캘당 webapp 약 580~780키·server 약 120~330키(우리 en에 없음)와
원문이 다른 키(webapp 로캘당 3~148개, server 로캘당 1개)다.

**버린 변경 1건.** webapp ko `adminConsole.list.table.exactTime` 값을 `{date, date, long}에` → `{date, date, long} 에`로 띄우는 변경 — 한국어 조사는 붙여 쓰므로 우리 값(`4aa82f6f` 반영 때 넣은 것)을 지켰다.

**ko 리브랜드(신규 키만).** 우리 ko 관례(en이 Mattermost여도 ko는 OKR.BEST, 실측 155건 대 18건)에 따라 신규 26건 중 24건을 바꿨다.

| 처리 | 키 |
|---|---|
| `Mattermost` → `OKR.BEST` | webapp 데스크톱 앱 최소 버전, SMTP·LDAP·외부 TLS 검증 끄기 경고 3건, Azure 엔드포인트 설명(예시 호스트 `acmemattermost`는 그대로), 라이선스 차이 배너 7건(플랜명 OKR.BEST Enterprise 등), 모바일 임시 모드 안내, OpenID `preferred_username`, `bots.managed_by.system`, Google SSO 사용자 이름 안내 / server 게스트 매직 링크 2건, Intune 로그인 안내 |
| 브랜드 없이 | webapp `app.agents.bridge.*` 4건 → "Agents 플러그인…"(우리 기존 표기), server `app.export.generate_presigned_url.direct_download.app_error` → "Cloud에서만" |
| `Mattermost` 유지 | `admin.plugin.addOn.notLicensedWarning`(애드온 구매처가 실제로 Mattermost 계정 팀), `model.config.is_valid.atmos_camo_image_proxy_removed.app_error`("Mattermost v12.0에서 제거" — upstream 버전 이력) |

**결과.** ko 누락 webapp 763 → 9, server 845 → 199. orphaned는 변화 없음(webapp 8·server 90, 기존).

**검증.** 2026-10-19. 기존 키 유실·값 변경 0건(42파일 전수 비교). `check_icu` 오류 목록이 반영 전과 한 줄도 다르지 않다(1404건), missing-key 경고는 50,534 → 7,030.
`i18n-extract:check` 통과, server `make i18n-check` 통과, `make i18n-verify`는 반영 전과 같은 806건.

**다음에 만날 자리.** upstream의 다음 카탈로그 일괄 갱신(Weblate 포함)도 같은 조건으로 받는다 — 파일을 통째로 받으면 우리 en에 없는 키가 orphaned·extra key가 된다.

---

## 실험적 언어 8개 복원 — 검사기 완화만 받았다

**upstream**: [`70c1732d`](https://github.com/mattermost/mattermost/commit/70c1732d783fde4cbc7a88632721f4e134a57ec4)
(Bring back eight dropped locales as (Experimental) languages and fill their catalogs, #38944) — 37파일 +188,827/-50, 2026-10-19 반영

**받은 것(6파일).** webapp `scripts/check_icu.mjs`(+테스트)와 server `tools/mmgotool/commands/i18n.go`(+`i18n_verify_test.go`)가
"en.json에 없는 여분 키/id"를 **오류에서 경고로** 낮춘다. `user_settings/display/index.test.tsx`·`i18n/i18n.test.ts`의 "지원하지 않는 언어" 예시를
`cs`에서 `xx`·`fy`로 바꿨다(우리도 cs를 지원하지 않으므로 의미는 같다).

**버린 것(2026-10-19 사용자 결정, adapt-A).**

| 대상 | 이유 | 되살릴 조건 |
|---|---|---|
| 8개 언어(da·cs·hr·lt·nb-NO·pt·fi·be) server·webapp 카탈로그 16개, `i18n/glossary/<lang>.json` 8개, 등록 코드(`webapp i18n.ts`·`imports.ts`, server `supportedLocales`) | 지원 언어 확대는 제품 결정이다. 앞서 받은 `e9379690`(실험적 언어 제거)의 상태를 유지한다. 카탈로그에는 우리 en에 없는 제외 계보 키와 "Mattermost" 표기(da만 308곳)가 그대로 있다 | 이 언어들을 지원하기로 하면 이 커밋의 카탈로그를 `f5b9b0ed` 조건(우리 en에 있고 원문이 같은 키만)으로 걸러 받고 등록 코드를 들인다 |
| `webapp/channels/src/i18n/en.json` description 9개 | 전부 Classification Markings·채널 속성 배너 키라 우리 en에 없다(제외 계보) | 해당 계보 도입 시 |
| docs mdx 3개 | 문서 사이트 계보(`1d3bbc63`) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

**효과.** 로컬 실측(2026-10-19): webapp `check_icu --warn-missing-keys` 오류 1,404 → 244, server `make i18n-verify` 오류 806 → 20.
줄어든 것은 전부 extra-key 오류다(제외 계보 키가 다른 언어 파일에 남은 것). 남은 오류는 ICU 변수·태그 불일치 등 실제 결함이다.

**검증.** jest 3 suite 52건(검사기·display·i18n) 통과, `go test ./tools/mmgotool/...` 통과, ko orphaned는 기존 8건 그대로.

---

## autotranslation 플레이크·AI Actions 중복 버튼 — 없는 UI 스펙 수정을 버렸다

**upstream**: [`af4c3cfd`](https://github.com/mattermost/mattermost/commit/af4c3cfde668e006981efa29ba740791eb03fb13)
(Fix flaky autotranslation e2e tests and duplicate "AI Actions" button, #38965) — 3파일 +50/-15, 2026-10-20 반영

**받은 것(2파일).** `webapp/channels/src/components/advanced_text_editor/ai_actions_menu.tsx`는 aria-label "AI Actions"를
바깥 메뉴 트리거(`Menu.Container`, role=button)로 옮기고, 안쪽 `IconContainer` 버튼에 `aria-hidden`·`tabIndex=-1`을 준다.
같은 이름의 버튼이 둘 노출되던 문제가 없어진다. 우리 자체 스펙 `e2e-tests/playwright/specs/functional/channels/ai/rewrite_korean.spec.ts`의
`getByRole('button', {name: 'AI Actions'})`도 이제 하나만 찾는다.
`autotranslation.spec.ts`의 "unsupported language" 테스트는 사용자 locale을 `fr`로 바꾸지 않고 대상 언어를 `['es', 'de']`로 둔다.
reload 전후에 설정을 다시 적용해 병렬 worker의 `initSetup()` 초기화를 견딘다.

**버린 것.**

| 파일 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `e2e-tests/playwright/specs/functional/channels/autotranslation/autotranslation_ui.spec.ts` | 같은 "unsupported language" 테스트(462행 부근)를 `autotranslation.spec.ts`와 똑같이 고친다 | `userClient` 구조분해 제거, `patchMe({locale: 'fr'})` 삭제, `targetLanguages` `['en','es']` → `['es','de']`(설명 주석 4줄), reload 뒤 `enableAutotranslationConfig` + `waitUntil(AutoTranslationSettings.Enable)` 재적용 블록 추가, 기존 주석의 "French locale" 설명을 "'es'/'de'가 기본 'en'을 포함하지 않는다"로 교체 | 이 파일은 upstream `b052f346`(#36054 fullyParallel E2E 개편)이 `autotranslation.spec.ts`에서 쪼개 만든 것이다. 그 커밋을 exclude했으므로 우리에게 없다. 그 계보를 들이면 이 수정도 같은 형태로 함께 넣는다 |

---

## Playwright 플래그 헬퍼·실패 테스트 수정 — 없는 ChannelAttributes 플래그를 끄는 변경을 버렸다

**upstream**: [`05a293c6`](https://github.com/mattermost/mattermost/commit/05a293c603f9909565a8793148a5f7a08b4d3274)
(E2E/Test: Fix failing tests, #38981) — 39파일 +798/-661, 2026-10-20 반영

**받은 것(9파일).**
- `lib/src/server/feature_flags.ts`: `ensureFeatureFlag`가 `(이름, 값)`과 `{이름: 값}` 맵을 둘 다 받는다. 어긋난 플래그만 모아 서버를 한 번 재시작하고, 재시작 뒤 새 `adminClient`로 확인한다.
- `lib/src/flag.ts`·`test_fixture.ts`: `skipIfFeatureFlagNotSet`을 지웠다. 우리 트리의 호출처는 `channel_perm_rules_v0_4.spec.ts`·`discoverable_channels.spec.ts` 둘뿐이고, 둘 다 `ensureFeatureFlag`로 바꿨다.
- `discoverable_channels.spec.ts`: Browse Channels 경로 테스트를 `test.fixme`(@knownIssue)로 표시했다. `browse_channels.tsx`에서 검색 fetch와 `loadDiscoverableChannels()`가 경쟁하는 버그가 우리 코드에도 그대로 있다.
- `lib/src/ui/components/channels/profile_modal.ts`: Cancel 버튼을 `getByTestId('cancelButton')`으로 찾는다(우리 `setting_item_max.tsx`에 testid가 있다).
- `attribute_settings_behavior.spec.ts`: 테스트가 만든 CPA 필드를 `afterEach`에서 지운다. **타입 하나를 바꿨다** — upstream이 import하는 `CpaFieldsMap`은 exclude한 `b052f346`(#36054)이 만든 타입이라 우리 helpers에 없다. 우리 helpers가 반환하는 `Record<string, UserPropertyField>`로 바꿨다. 우리 `setupCustomProfileAttributeFields`는 기존 필드가 있으면 그것을 통째로 돌려주고, `deleteCustomProfileAttributes`는 맵 전체를 지운다. 우리 다른 CPA 스펙(`custom_attributes`·`user_settings`·`attribute_order_and_popover`)의 정리 방식과 같다.
- `initial_scroll_read.spec.ts`·`post_height.spec.ts`: 퍼머링크 미리보기 대기 타임아웃만 늘렸다.

**버린 것.**

| 파일 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `e2e-tests/playwright/specs/functional/channels/channel_banner/channel_banner.spec.ts` | 테스트 7개 맨 앞에 `await pw.ensureFeatureFlag('ChannelAttributes', false)`를 넣는다(첫 테스트에는 "레거시 AdvancedTextbox 배너 편집기는 ChannelAttributes가 꺼져 있어야 렌더된다" 주석 2줄) | 우리 `feature_flags.go`에는 `ChannelAttributes` 플래그가 없다. 받으면 재시작 뒤에도 값이 `undefined`라서 `ensureFeatureFlag`가 예외를 던지고 7개 테스트가 전부 skip된다. 우리 배너 설정 탭은 이 플래그로 편집기를 가르지 않는다 | ChannelAttributes 계보(채널 속성·배너 편집기 교체)를 들일 때 함께 넣는다 |
| `AGENTS.md` (루트) | import 목록에 `@e2e-tests/playwright/AGENTS.md` 한 줄을 추가한다 | 그 파일이 우리에게 없다(exclude한 계보에서 생겼다) | `e2e-tests/playwright/AGENTS.md`를 들일 때 |
| 제외 계보 스펙 28개 | 대부분 `skipIfFeatureFlagNotSet(flag, true)` → `ensureFeatureFlag` 기계적 치환(인접 호출은 맵 하나로 합침). `managed_categories.spec.ts` 다수를 `test.fixme`로, `channel_classification.spec.ts`는 `ChannelAttributes`를 강제 off | channel_attributes 9, global_attributes 9, categories 3(default·managed·managed_flag_off), channel_classification, board_attributes/setup, abac resource_attributes 3(graph_sync·masking·helpers)·policies/graph_operators·burn_on_read/helpers, `e2e-tests/playwright/AGENTS.md`. 전부 우리 트리에 없다 | 각 계보를 들일 때 그 시점의 upstream 스펙을 받으면 된다. 이 커밋의 치환을 따로 되살릴 필요는 없다 |

**검증.** playwright lib 재빌드 후 `tsc --noEmit` 오류 11건 — 반영 전과 같은 목록(전부 기존 파손), 수정 파일 0건. 수정 파일 eslint·prettier 통과. 포크 격차로 실제 Playwright 실행은 하지 않았다.

---

## Calls 전화 걸기 메뉴 — compass-ui 트리거를 일반 버튼으로 바꿨다

**upstream**: [`e8d7f37e`](https://github.com/mattermost/mattermost/commit/e8d7f37e923dc4d3582cdb83aefee751eab7bdba)
(Calls: Add phone call options menu to the call button in DMs and profile popover, #38941) — 20파일 +751/-69, 2026-10-20 반영

**받은 것.** `components/call_options_menu/` 7파일, 플러그인 API `registerCallButtonAction`의 `phoneAction`(`registry.ts`·`types/store/plugins.ts`),
`isCallsPhoneDialingEnabled` 셀렉터, 프로필 팝오버 통화 로직의 공용 훅(`useCanStartCall`·`useStartDMCall`) 추출, webapp `en.json` 키.
**비활성이다** — 우리가 번들하는 Calls 플러그인 v1.12.5는 `phoneAction`을 등록하지 않고 `EnableSIPOutbound`도 없다. 메뉴는 나타나지 않고 통화 버튼은 기존대로 동작한다.

**바꾼 것.**

| 파일 | upstream | 우리 | 이유 |
|---|---|---|---|
| `webapp/channels/src/plugins/call_button/call_button.tsx` | `StartCallMenuButton`을 `@mattermost/compass-ui`의 `Button`(quaternary·small)·`Icon`으로 만든다 | 같은 자리의 기존 드롭다운처럼 `<button className='style--none call-button dropdown'>` + compass-icons `PhoneIcon`·`ChevronDownIcon` + `call-button-label`. 문구 `call_button.start_call`은 그대로 | compass-ui는 라이선스가 없어 exclude했다(`70658e18`). 되살릴 조건: compass-ui 수용 시 upstream 형태로 되돌린다 |
| `call_options_menu/use_phone_call_options.ts`·`call_options_menu.test.tsx` | `@mattermost/types/properties_user`에서 `UserPropertyField` | `@mattermost/types/properties` | `properties_user` 분리는 exclude한 `076370e6`(Board Attributes, PSAv2) 계보 산물 |
| `webapp/channels/src/components/menu/menu.tsx` | 같은 커밋이 타입 확장(+10/-2) | 타입 확장만 손으로 넣었다 — `ButtonHTMLAttributes`·`ComponentType`·`Ref` import, `MenuButtonComponentProps`, `as`에 컴포넌트 허용, `children` 선택 | 우리 `menu.tsx`에 다른 계보 변경(`onMouseDown`·`allowTriggerInteraction`·`minWidth` 등)이 없어 문맥 충돌. 렌더 코드는 원래 `as`를 JSX 컴포넌트로 쓴다 |

**버린 것.** `docs/main/end-user-guide/collaborate/make-calls.mdx`(+30, 전화 걸기 사용 안내) — 제외한 `1d3bbc63` 문서 사이트 계보. 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋).

**검증.** `check-types` 기준선과 같은 13건, 접촉 파일 eslint 오류 0. jest 16 suite 중 실패 8건은 전부 레이블 `Start Call` 조회 실패다 —
우리 `profile_popover_call_button_wrapper`가 여전히 `webapp.mattermost.feature.start_call`("Start call")을 쓰고, upstream은 `db55f9fa43`에서 `user_profile.call.start`("Start Call")로 바꿨다(그 hunk 누락).
기존 기준선 6건(profile_popover 3·wrapper 3)에 이 커밋의 새 테스트 `call_options_menu.test.tsx` "keeps the plain button…" 2건이 같은 원인으로 더해졌다.
레이블을 upstream에 맞추면 8건이 함께 풀린다(ko 키 이동 동반).

---

## 업그레이드 경로 ABAC 시딩 건너뛰기 — 하네스 없이 스펙 2줄만 받았다

**upstream**: [`c307d634`](https://github.com/mattermost/mattermost/commit/c307d634d6ed9d090385e2b7dc5981c36e233805)
(Skip the setup project's ABAC seeding on upgrade paths, #39084) — 5파일 +28/-5, 2026-10-20 반영

**받은 것.** `e2e-tests/playwright/specs/functional/system_console/abac/policy_management/edit_action_navigation.spec.ts` —
두 테스트가 `initSetup()` 직후 `ensureUserAttributes(adminClient)`로 필요한 사용자 속성을 직접 준비한다.
우리 `specs/test_setup.ts`에는 upstream의 "ensure ABAC is configured" 시딩 단계가 처음부터 없으므로, 스펙이 자급하는 편이 우리에게 더 맞다.

**버린 것.**

| 파일 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `e2e-tests/playwright/lib/src/upgrade_env.ts` | `exportUpgradePathProjectSelection()` 추가(+17) — 선택된 업그레이드 프로젝트를 환경변수로 내보내 worker가 `isUpgradePathProjectSelected()`를 판정하게 한다 | 파일 자체가 우리에게 없다 | 업그레이드 경로 하네스(testcontainers lib 반영 때 들이지 않음)를 들일 때 |
| `e2e-tests/playwright/lib/src/index.ts` | 위 함수 export 1줄 | 우리 index.ts에 upgrade export 블록이 없다 | 같음 |
| `e2e-tests/playwright/playwright.config.ts` | 위 함수 import·호출(+3) | 우리 config에 upgrade 코드가 없다 | 같음 |
| `e2e-tests/playwright/specs/test_setup.ts` | "ensure ABAC is configured" 단계의 upgrade 건너뛰기 주석 갱신(업그레이드 후 속성이 Global Attribute 템플릿에 묶여 CPA API로 수정·삭제 불가) | 우리 test_setup에 그 단계가 없다 | ABAC 시딩 단계를 들일 때 upstream 형태로 |

**검증.** 수정 파일 eslint·prettier 통과, playwright `tsc` 오류 11건 — 기존 기준선과 같고 수정 파일 0건.

---

## ServiceNow 플러그인 제외 — 제품 쪽만 받고 문서 11파일을 버렸다

**upstream**: [`07b79a10`](https://github.com/mattermost/mattermost/commit/07b79a1087cdcf654ffa335f29a3394feb318a2a)
(Deprecate ServiceNow plugin: remove from prepackaged plugins, onboarding, and docs, #39105) — 16파일 +10/-219, 2026-10-20 반영(사용자 결정 adapt)

**받은 것.**
- `server/Makefile`: `PLUGIN_PACKAGES += mattermost-plugin-servicenow-v2.4.0` 삭제. 충돌 — upstream 문맥은 playbooks v2.12.1이지만 우리 번들 버전(playbooks v2.11.1, agents v2.4.2, boards v9.3.0, msteams-meetings v2.4.1)은 그대로 두고 servicenow 줄만 지웠다.
- `webapp/channels/src/components/preparing_workspace/plugins.tsx`·`steps.ts`: 설정 마법사 플러그인 단계의 ServiceNow 카드·옵션 삭제. 충돌 — 우리 카드의 tooltip defaultMessage가 upstream과 달라('ServiceNow tooltip') 문맥이 어긋났을 뿐, 블록 통째 삭제로 해소.
- `webapp/channels/src/components/common/svg_images_components/servicenow_svg.tsx` 삭제.
- webapp `en.json`: `onboarding_wizard.plugins.servicenow`·`.tooltip` 삭제.
- **ko 정리(우리 추가분)**: `webapp/channels/src/i18n/ko.json`의 같은 두 키를 함께 삭제했다 — en에서만 지우면 orphaned가 되어 `i18n-check-empty`가 CI를 막는다. 지운 ko 값: "ServiceNow", "이 플러그인은 OKR.BEST와 ServiceNow 간의 통합을 제공합니다."(우리 리브랜드 문구).

기존 설치에서 이미 켠 ServiceNow 플러그인은 그대로 남는다(번들 제외는 새 설치·설정 마법사에만 영향). 플러그인 저장소는 Apache-2.0·비보관(2026-10-20 확인)이라 라이선스 사유가 아니라 upstream의 제품 결정이다.

**버린 것** — 제외한 `1d3bbc63`(docs/ 이관, 원칙 IV) 문서 사이트 계보라 당시 전부 버렸다. 2026-11-11 문서 사이트 계보 복원에서 모두 되살렸다(`Upstream-docs` 커밋).

| 파일 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/integrations-guide/servicenow.mdx` | 파일 삭제(-153) | ServiceNow 연동 가이드 전체 | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |
| `docs/main/administration-guide/configure/plugins-configuration-settings.mdx` | -7 | 시스템 콘솔 플러그인 설정의 ServiceNow 항목 | 같음 |
| `docs/main/administration-guide/onboard/migrate-from-slack.mdx` | 1줄 수정 | Slack Marketplace 앱 대체표의 예시 목록에서 ServiceNow 제거 | 같음 |
| `docs/main/end-user-guide/collaborate/extend-mattermost-with-integrations.mdx`, `integrations-guide/popular-integrations.mdx`, `product-overview/cloud-supported-integrations.mdx` | 각 -1 | 연동 목록의 ServiceNow 줄 | 같음 |
| `docs/main/index.mdx`, `integrations-guide/plugins.mdx`, `product-overview/plans.mdx` | 각 1줄 수정 | 사전 번들 연동 예시 문장에서 ServiceNow 링크를 빼고 Jenkins 등으로 교체 | 같음 |
| `docs/site/scripts/gen-documentation-sidebar.mjs` | 사이드바 생성 목록에서 `'servicenow'` 제거 | 문서 사이드바 | 같음 |
| `docs/site/sidebars/active-redirects.json` | `/integrations-guide/servicenow` → `/integrations-guide/popular-integrations` 리다이렉트 추가 | 옛 URL 보존 | 같음 |

**검증.** 변경 파일 eslint 오류 0, `i18n-check-empty`의 orphaned 8건은 기존 기준선과 같고 servicenow 키 없음. `preparing_workspace` jest 18건 중 `invite_members` "should match snapshot when it is cloud" 1건 실패 — 변경 전 코드에서도 같은 실패(기준선).

---

## WebserverMode `uncompressed` 통일 — 없는 언어 카탈로그 7개를 버렸다

**upstream**: [`359fc924`](https://github.com/mattermost/mattermost/commit/359fc92417a9da2f671b5d6c04c71c202faf7963)
(Standardize WebserverMode on uncompressed instead of nogzip, #39116) — 33파일 +49/-39, 2026-10-20 반영(사용자 결정 adapt)

**고친 버그(우리에게도 있었다).** 시스템 콘솔 드롭다운(`admin_definition.tsx`)은 원래 `uncompressed`를 저장하는데, v12 검증(`32afca67` 반영)은
`gzip`·`nogzip`·`disabled`만 허용해 콘솔에서 "압축 안 함"을 저장하면 서버가 거부했다.

**받은 것(26파일).** `server/public/model/config.go` 검증 허용값을 `uncompressed`로, `server/config/utils.go` `fixWebserverMode`의 보정 대상도
`uncompressed`로(기존 `nogzip` 설정은 시작 시 경고와 함께 `uncompressed`로 보정된다 — 직전에 받은 `6320b80c`의 보정 함수), api4·config 테스트,
server `en.json`과 우리가 가진 언어 카탈로그 19개의 오류 메시지(ko 포함 — 우리 ko 값이 upstream 직전 문구와 같아 그대로 적용).

**버린 것** — 2026-10-19 `70c1732d` adapt에서 들이지 않은 실험적 언어의 server 카탈로그라 파일이 없다.

| 파일 | upstream 변경 | 바뀐 문구(upstream 결과) | 되살릴 조건 |
|---|---|---|---|
| `server/i18n/cs.json` | `model.config.is_valid.webserver_mode.app_error`의 `'nogzip'` → `'uncompressed'` | "Neplatný režim webového serveru {{.Value}}. Musí být 'gzip', 'uncompressed' nebo 'disabled'." | 이 언어를 지원하기로 하면(70c1732d 카탈로그 수용 시) 이 문구로 맞춘다 |
| `server/i18n/da.json` | `model.config.is_valid.webserver_mode.app_error`의 `'nogzip'` → `'uncompressed'` | "Ugyldig webservertilstand {{.Value}}. Skal være 'gzip', 'uncompressed' eller 'disabled'." | 이 언어를 지원하기로 하면(70c1732d 카탈로그 수용 시) 이 문구로 맞춘다 |
| `server/i18n/fi.json` | `model.config.is_valid.webserver_mode.app_error`의 `'nogzip'` → `'uncompressed'` | "Virheellinen web-palvelimen tila {{.Value}}. On oltava 'gzip', 'uncompressed' tai 'disabled'." | 이 언어를 지원하기로 하면(70c1732d 카탈로그 수용 시) 이 문구로 맞춘다 |
| `server/i18n/hr.json` | `model.config.is_valid.webserver_mode.app_error`의 `'nogzip'` → `'uncompressed'` | "Neispravan način rada web servera {{.Value}}. Mora biti 'gzip', 'uncompressed' ili 'disabled'." | 이 언어를 지원하기로 하면(70c1732d 카탈로그 수용 시) 이 문구로 맞춘다 |
| `server/i18n/lt.json` | `model.config.is_valid.webserver_mode.app_error`의 `'nogzip'` → `'uncompressed'` | "Netinkamas žiniatinklio serverio režimas {{.Value}}. Turi būti 'gzip', 'uncompressed' arba 'disabled'." | 이 언어를 지원하기로 하면(70c1732d 카탈로그 수용 시) 이 문구로 맞춘다 |
| `server/i18n/nb-NO.json` | `model.config.is_valid.webserver_mode.app_error`의 `'nogzip'` → `'uncompressed'` | "Ugyldig webservermodus {{.Value}}. Må være 'gzip', 'uncompressed' eller 'disabled'." | 이 언어를 지원하기로 하면(70c1732d 카탈로그 수용 시) 이 문구로 맞춘다 |
| `server/i18n/pt.json` | `model.config.is_valid.webserver_mode.app_error`의 `'nogzip'` → `'uncompressed'` | "Modo do servidor web {{.Value}} inválido. Deve ser 'gzip', 'uncompressed' ou 'disabled'." | 이 언어를 지원하기로 하면(70c1732d 카탈로그 수용 시) 이 문구로 맞춘다 |

**검증.** 서버 전체 빌드, `go test ./config/`, `public/model` config 테스트, api4 `TestAPIHandlersWithGzip` 통과, `make i18n-check` 통과. 남은 `nogzip` 참조 0건.

---

## SystemPolicyIndicator 완결 문장화 — ko 옛 문구를 지우고 upstream ko를 받았다

**upstream**: [`047fffb3`](https://github.com/mattermost/mattermost/commit/047fffb3138c394c981c1ceb3bb559e42a1446ce)
(Make SystemPolicyIndicator messages whole translatable sentences, #38967) — 31파일 +542/-495, 2026-10-20 반영(사용자 결정 adapt)

**받은 것.** `webapp/channels/src/components/system_policy_indicator/system_policy_indicator.tsx`(+테스트) — 메시지를 `resourceType` ICU `select`로 완결 문장화,
정책 이름은 `FormattedList`, "N개 더" aria-label은 복수형, Unknown Policy·영역 aria-label 번역. `en.json`과 우리가 가진 언어 카탈로그 21개(옛 키 17개 삭제·새 키 12개 추가).

**ko 처리.** 충돌 — upstream이 옛 키를 전부 지우므로 우리 ko 옛 값은 보존할 자리가 없다. ko의 `system_policy_indicator.*` 옛 키 11개를 지우고
새 키 12개(`title.single/multiple`, `summary.*`, `description.*`, `description_with_names.*`, `more_policies`, `more_policies_aria_label`, `details_aria_label`, `unknown_policy`)에
upstream ko 번역을 그대로 넣었다(키 집합 en과 일치 확인). 새 문구가 우리 문체와 어긋나면 별도 작업으로 다듬는다.

지운 우리 ko 옛 값 — 앞의 6개는 우리가 upstream 문구를 다듬어 둔 것이다("여기서 설정하는 … 규칙은 이 정책에 더해 적용됩니다" 문체):

| 키 | 지운 우리 ko 값 |
|---|---|
| `base_message_membership` | 이 {resourceType}에 시스템 수준 멤버십 {policyText}이(가) 적용되어 있습니다 |
| `description_with_membership_policies` | 이 {resourceType}에 시스템 수준 멤버십 정책이 적용되어 있습니다{policySuffix}. 여기서 설정하는 멤버십 규칙은 이 정책들에 더해 적용됩니다. |
| `description_with_membership_policy` | 이 {resourceType}에 시스템 수준 멤버십 정책이 적용되어 있습니다{policySuffix}. 여기서 설정하는 멤버십 규칙은 이 정책에 더해 적용됩니다. |
| `description_with_policy` | 이 {resourceType}에 시스템 수준 액세스 정책이 적용되어 있습니다{policySuffix}. 여기서 설정하는 액세스 규칙은 이 정책에 더해 적용됩니다. |
| `multiple_membership_policies_title` | 이 {resourceType}에 여러 시스템 멤버십 정책이 적용됨 |
| `single_membership_policy_title` | 이 {resourceType}에 시스템 멤버십 정책이 적용됨 |
| `base_message` | 이 {resourceType} 에는 시스템 수준 액세스 {policyText} 가 적용되었습니다. |
| `description_with_policies` | 이 {resourceType} 에는 시스템 수준 액세스 정책이 적용됩니다. {policyList}. 여기에서 설정한 모든 사용자 지정 액세스 규칙이 이 정책과 함께 적용됩니다. |
| `more_policies` | {count} 더 보기 (새 값: {count}개 더) |
| `multiple_policies_title` | 여러 시스템 액세스 정책이 여기에 적용됩니다. {resourceType} |
| `single_policy_title` | 여기에 적용된 시스템 액세스 정책 {resourceType} |

**버린 것** — 2026-10-19 `70c1732d` adapt에서 들이지 않은 실험적 언어의 webapp 카탈로그라 파일이 없다.

| 파일 | upstream 변경 | 되살릴 조건 |
|---|---|---|
| `webapp/channels/src/i18n/cs.json`·`da.json`·`fi.json`·`hr.json`·`lt.json`·`nb-NO.json`·`pt.json` | 각 언어의 `system_policy_indicator.*` 옛 키 삭제·새 키 12개 번역 추가(cs +23/-·나머지 +21/-) | 이 언어를 지원하기로 하면 그 시점 upstream 카탈로그에서 새 키를 받는다 |

**검증.** `system_policy_indicator` jest 19건 통과, eslint 0 오류, `check-empty-translations` orphaned 8건(기존 기준선, 이 키 없음), `check_icu` 이 키 오류 0건.

---

## webapp 영어 오타·문법 수정 — 리브랜드 줄에 수정만 옮겼다

**upstream**: [`6b5a174f`](https://github.com/mattermost/mattermost/commit/6b5a174f733f3193f8b532a3259396b6c33d9c94)
(Fix English typos and grammar in webapp source strings, #39127) — 45파일 +144/-144, 2026-10-20 반영(사용자 결정 adapt)

**충돌 해소 방식.** 10파일이 충돌했다. 원인은 같은 줄에 우리 리브랜드(예: `admin.service.extendSessionLengthActivity.helpText`의 "OKR.BEST client")와
upstream 오타 수정("Users sessions" → "User sessions")이 겹친 것이다. 충돌 hunk마다 upstream의 base→수정 토큰 차이만 우리 줄에 옮겨 적었다(OKR.BEST 2곳 보존 확인).
`admin.service.outgoingOAuthConnectionsDesc`는 우리 줄에 upstream의 eslint-disable 주석이 없어 문구만 바꿨다("set up oauth connections" → "the configured OAuth connections").
새로 들어온 "Mattermost" 3곳은 기존 소문자 "mattermost enterprise"를 "Mattermost Enterprise"로 고친 것뿐이다(license_diff_view·permission_policy_details·en.json, en은 Mattermost 표기 관례).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/src/components/keyboard_shortcuts/keyboard_shortcuts_sequence/keyboard_shortcuts.ts`·`en.json` `shortcuts.msgs.markdown.unordered` | `'Bulleted List\tShift|Alt|8'` → `'Bulleted List:\tShift|Alt|8'`(콜론 추가) | 우리 문구는 `'Bulleted List'`로 단축키 표기 형식부터 다르다 | 단축키 표기를 upstream 형식으로 되돌릴 때 |
| `e2e-tests/playwright/specs/functional/system_console/abac/policies/permission_policies_create_form.spec.ts`·`permission_policies_create_save.spec.ts` | 바뀐 문구에 맞춘 단언 수정 각 1줄 | 두 스펙 모두 우리 트리에 없다 | 해당 스펙을 들일 때 그 시점 upstream 판을 받는다 |

**검증.** 변경 테스트·스냅샷과 충돌 컴포넌트 jest 11 suite 128건·스냅샷 39건 통과, 충돌 해소 파일 eslint 오류 0, `check-empty-translations` orphaned 8건(기준선 그대로).

---

## 파일 검색 끄기 설정 노출 — 우리 Files 탭에도 조건을 걸었다

**upstream**: [`c205c6c6`](https://github.com/mattermost/mattermost/commit/c205c6c6aa4cdf09e6ded827c52c8b0dc5113d98)
(Expose EnableFileSearch in the System Console and hide file search UI when disabled, #39059) — 27파일 +227/-79, 2026-10-20 반영(사용자 결정 adapt)

**받은 것.** 서버가 클라이언트 설정에 `EnableFileSearch`를 내보내고 시스템 콘솔 권한 태그를 붙인다. 시스템 콘솔 파일 공유 화면에 토글, 새 헬퍼
`canSearchFiles`(첨부 허용 && 파일 검색 허용)로 검색 결과 Files 탭·검색창 유형 선택·검색 힌트·채널 정보 RHS 메뉴를 가리고 파일 검색 API 호출도 막는다. en 키 2개.

**우리 맞춤(포크 기능).** upstream이 가리는 채널 헤더의 `channelHeaderFilesButton`은 우리 Slack식 헤더 재구성(`b1914c9d`)에서 사라졌고,
대신 `webapp/channels/src/components/channel_header/channel_header_tabs/channel_header_tabs.tsx`의 Files 탭이 그 역할을 한다. 그대로 두면 파일 검색을 꺼도
우리 Files 탭만 남으므로, 탭에 `useSelector((state) => canSearchFiles(getConfig(state)))` 조건을 걸었다.
- 테스트: `channel_header_tabs.test.tsx`에 "파일 검색이 꺼져 있으면 파일 탭을 그리지 않는다"를 먼저 추가해 실패를 확인한 뒤 구현했다. 기존 테스트 상태에 config(`EnableFileAttachments`·`EnableFileSearch`)를 넣었다.
- `channel_header.test.tsx`는 store config 없이 헤더를 그리므로 탭이 사라져 스냅샷 13건이 깨졌다 — `utils/file_utils`의 `canSearchFiles`를 true로 mock해 기존 스냅샷을 유지했다.

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/src/components/channel_header/channel_header.tsx` | `{this.props.isFileAttachmentsEnabled &&` 헤더 Files 버튼을 `canSearchFiles`로 | 그 버튼이 우리 헤더에 없다(위 맞춤으로 대체) | 해당 없음 |
| `webapp/channels/src/components/channel_header/channel_header.test.tsx` | 옛 채널 파일 스냅샷 테스트 3개 주변 문맥 + 새 테스트 "should not render the channel files button when file search is disabled" | 우리는 `b1914c9d`에서 그 테스트들을 지웠고, 새 테스트가 찾는 `channelHeaderFilesButton`이 우리에게 없어 늘 통과하는 빈 검사가 된다(대신 탭 테스트를 추가) | 해당 없음 |
| `docs/main/administration-guide/configure/experimental-configuration-settings.mdx`·`site-configuration-settings.mdx` | EnableFileSearch 설명을 실험 설정 문서에서 파일 공유 설정 문서로 이동 | 제외한 `1d3bbc63` 문서 사이트 계보 | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

**검증.** jest 55 suite(헤더·탭·채널 정보 RHS·새 검색·검색 힌트·검색 결과·rhs/command/post 액션·채널 뷰) 통과, 헤더 스냅샷 13건 유지, eslint 0 오류, 서버 빌드·`go test ./config/` 통과.

---

## Health Dashboard PR28 — `client4.ts`의 delivery tracking 문맥을 버렸다

**upstream**: [`85b6fc1a`](https://github.com/mattermost/mattermost/commit/85b6fc1ac751261a3c9e3c6ba21072a00e80160f)
([MM-71079] Health Dashboard PR28: System Console page (read-only), #38943) — 47파일 +3271/-13, 2026-10-21 반영(사용자 결정 adapt). 연작 전체 반영 결정(A)의 한 편.

**받은 것.** System Console > Reporting의 읽기 전용 Site health 화면(`admin_console/health_dashboard/` 컴포넌트·scss·테스트), redux health action·reducer·selector·utils,
`Client4.getHealthFindingsRoute`·`getHealthFindings`, 타입 `@mattermost/types/health`, `admin_definition.tsx` 메뉴(플래그 `HealthDashboard`·Enterprise·시스템 관리자 조건),
`admin_sidebar`의 시스템 관리자 전달, 서버 `HealthFinding.DocsURL`·`ConsolePath` 렌더 필드, SiteURL 규칙의 `rules/cluster` → `rules/platform` 이동, en 키, Playwright smoke 스펙.
플래그 기본값이 `false`라 기본 상태에서는 메뉴가 보이지 않는다.

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `webapp/platform/client/src/client4.ts` | `getHealthFindingsRoute()` 앞의 `getDeliveryTrackingRoute()`, `getHealthFindings` 앞의 `getDeliveryTrackingConfig`·`saveDeliveryTrackingConfig` (이 커밋의 변경이 아니라 충돌 hunk에 딸려 온 문맥) | 게시물 전달 감사 기능(`0019ecc5`, #37882)을 보류성 제외해 우리 서버에 `/api/v4/delivery_tracking` 라우트가 없다. 받으면 호출처 없는 메서드가 생긴다 | `0019ecc5` 계보를 받을 때 그 커밋이 함께 넣는다 |

health 추가분은 delivery tracking 자리 대신 `getContentFlaggingRoute()` 뒤, `getAdminContentFlaggingConfig` 뒤에 놓였다. 후속 sync에서 이 부근 hunk가
delivery tracking 문맥을 달고 오면 같은 방식으로 문맥만 버린다.

**검증.** `go build ./...`, `go test ./public/model/ -run HealthFinding`, `./platform/shared/healthcheck/...`(rules/platform 포함), `./channels/api4/ -run TestGetHealthFindings` 통과.
jest 9 suite 93건·스냅샷 12건(health_dashboard·admin_definition_health_dashboard·admin_sidebar·redux health 4종) 통과. eslint 오류 0(경고 7건은 upstream 원본 그대로), `platform/client` `tsc --noEmit` 통과.

---

## Health Dashboard PR30 — 사이드바 테스트를 Reporting URL에서 렌더한다

**upstream**: [`86b88d6f`](https://github.com/mattermost/mattermost/commit/86b88d6f2532aedc18085af23273bdc32adb085c)
([MM-71110] Health Dashboard PR30: show Site health or Workspace Optimization, never both, #39076) — 5파일 +201/-40, 2026-10-21 반영(사용자 결정 cherry-pick, 커밋 직후 검증에서 테스트 맞춤이 필요해 adapt로 전환). 연작 전체 반영 결정(A)의 한 편.

**받은 것.** `admin_definition.tsx`의 `siteHealthHidden`·`workspaceOptimizationHidden` 공용 판정, 서버 `api4/health_dashboard_test.go`·`app/health_check_test.go` 테스트 보강,
`admin_definition_health_dashboard.test.tsx`. 제품 코드는 upstream과 같다.

**우리 맞춤.** upstream은 `b052f3463a`(#36054)에서 `admin_sidebar_category.tsx`의 `<Route path={link}>`를 걷어내 사이드바 하위 항목을 늘 그린다.
우리는 그 커밋을 제외하면서 이 제거도 받지 않았다(ledger 제외 사유 참조). 그래서 우리 사이드바는 현재 URL이 속한 카테고리의 하위 항목만 그린다.
`admin_sidebar.test.tsx`에 새로 들어온 `describe('Site health and Workspace Optimization')` 3건은 기본 URL(`/`)에서 렌더해 Reporting 항목을 찾지 못하고 실패했다.

| 파일 | upstream | 우리 | 되돌릴 조건 |
|---|---|---|---|
| `webapp/channels/src/components/admin_console/admin_sidebar/admin_sidebar.test.tsx` | `renderWithContext(<AdminSidebar {...props}/>)` | `renderWithContext(<AdminSidebar {...props}/>, {}, {history: createMemoryHistory({initialEntries: ['/admin_console/reporting']})})`와 이유 주석, `history`의 `createMemoryHistory` import | `<Route path={link}>` 제거를 받으면 upstream 형태로 되돌린다 |

**후속 sync 주의.** 이후 upstream `admin_sidebar.test.tsx`에 카테고리 하위 항목을 찾는 테스트가 들어오면 같은 이유로 실패한다. 그 카테고리 URL을 history로 넘긴다.

**검증.** 맞춤 전 3건 실패(`Unable to find an element with the text: Site health` / `Workspace Optimization`), 맞춤 후 `admin_sidebar` 2 suite·`admin_definition_health_dashboard` 30건·스냅샷 12건 통과, eslint 오류 0.
서버 `go test ./channels/api4/ -run 'TestHealthDashboardAccess|TestGetHealthFindings'`, `./channels/app/ -run TestRunHealthCheck` 통과.

---

## server 영어 오타·문법 수정 — content_flagging 키 3개로 옮겼다

**upstream**: [`43b5abce`](https://github.com/mattermost/mattermost/commit/43b5abce4e03e89a054e54f95f4634e25409686d)
(Fix English typos and grammar in server source strings, #39144) — `server/i18n/en.json` 1파일 +58/-58, 2026-10-21 반영(사용자 결정 adapt). webapp 짝 커밋은 `6b5a174f`(위 "webapp 영어 오타·문법 수정").

**받은 것.** 영문 메시지 57건의 수정. 반영 전 57건 모두 우리 문구가 upstream 수정 전 원문과 같았다(리브랜드 줄 없음). 54건은 자동 병합, 3건은 아래처럼 옮겼다.

**우리 맞춤.** upstream은 `f1b9aa05`(#35407)에서 Content Flagging 키를 `app.data_spillage.*`로 개명했다. 우리는 그 커밋을 제외해 `app.content_flagging.*`을 유지한다.

| upstream 키 | 우리 키 | 바뀐 문구 |
|---|---|---|
| `app.data_spillage.search_sysadmin_reviewers.app_error` | `app.content_flagging.search_sysadmin_reviewers.app_error` | "Failed to search the search term in System Admin Reviewers." → "Failed to search for System Admin Reviewers." |
| `app.data_spillage.search_team_admin_reviewers.app_error` | `app.content_flagging.search_team_admin_reviewers.app_error` | "… in Team Admin Reviewers." → "Failed to search for Team Admin Reviewers." |
| `app.data_spillage.search_team_reviewers.app_error` | `app.content_flagging.search_team_reviewers.app_error` | "… in Team Reviewers." → "Failed to search for Team Reviewers." |

**버린 것.** 충돌 hunk에 딸려 온 `app.data_spillage.save_reviewer_settings`·`search_common_reviewers`·`search_property_fields`·`search_property_values`·`search_reviewer_posts`·`search_status_property`·`set_thread_replies_properties` 등 개명 키 블록(이 커밋의 변경이 아니라 문맥). 우리에게는 같은 뜻의 `app.content_flagging.*` 키가 따로 있다.
되살릴 조건: `f1b9aa05` 개명 계보를 받을 때.

**후속 sync 주의.** 이후 upstream 서버 문자열 커밋이 `app.data_spillage.*` 키를 고치면 같은 방식으로 `app.content_flagging.*`에 옮긴다.

**검증.** upstream 수정 전·후 en.json과 우리 en.json을 id 단위로 대조하는 스크립트로 57건 모두 새 문구임을 확인(`data_spillage`→`content_flagging` 대응 포함). 변경 규모 +58/-58로 upstream과 같고, id 줄 변경 0, `app.data_spillage` 출현 수 78로 반영 전과 같다. JSON 유효, `make i18n-check`·`go test ./public/shared/i18n/...` 통과.

---

## 철자 틀린 메시지 id 개명 — 충돌 카탈로그는 우리 판에서 키만 바꿨다

**upstream**: [`8ebb3781`](https://github.com/mattermost/mattermost/commit/8ebb3781be0cb424ed191c0a676c9de7d99c0296)
(Rename misspelled message ids across code and all locale catalogs, #39145) — 69파일, 2026-10-21 반영(사용자 결정 adapt)

**받은 것.** webapp 20개·server 8개 id 개명(`dange_range→date_range`, `successfull→successful`, `wanring→warning`, `Gropus→Groups`, `singup→signup`, `post_prority→post_priority`,
`prepackged→prepackaged`, `manaultesting→manualtesting` 등). 코드 15파일과 자동 병합된 언어 카탈로그(server·webapp의 bg·de·es·fa·fr·hu·it·ja·nl·pl·pt-BR·ro·ru·sv·tr·uk·vi·zh-CN·zh-TW, webapp en-AU, server en)는 upstream 결과 그대로다.

**우리 맞춤.** 내용 충돌한 4파일 — `webapp/channels/src/i18n/en.json`·`ko.json`, `server/i18n/ko.json`·`en-AU.json` — 은 우리 문구·번역이 upstream과 갈라져 충돌했다(특히 ko).
upstream 쪽으로 풀면 우리 ko 번역을 upstream ko로 덮어쓰게 되므로(constitution 원칙 V), **HEAD판에서 출발해 개명 맵 28개로 키 이름만 바꿨다.** 값과 항목 순서는 우리 것 그대로다.
충돌 hunk에 딸려 온 upstream 문맥(우리에게 없는 키, upstream ko 문구)은 하나도 들이지 않았다.

**버린 것.**

| 파일 | 버린 이유 | 되살릴 조건 |
|---|---|---|
| `server/i18n/{cs,da,fi,hr,lt,nb-NO,pt}.json`, `webapp/channels/src/i18n/{cs,da,fi,hr,lt,nb-NO,pt}.json` | 우리가 지운 언어 카탈로그(modify/delete). "WebserverMode `uncompressed` 통일" 절과 같은 처리 | 해당 언어를 되살릴 때 |

**후속 sync 주의.** 이후 upstream 커밋이 옛 id(`successfull` 등)를 문맥으로 달고 오는 일은 없어진다. 반대로 이 개명 이전 upstream 판을 기준으로 한 우리 자체 변경이 있다면 새 id로 맞춘다(현재 코드 참조 0건 확인).

**검증.** 4파일 모두 "HEAD판에 개명 맵을 적용한 결과"와 정확히 같음을 스크립트로 확인(옛 id 0, 새 id webapp 20·server 8, server는 항목 순서까지 동일). 병합 후 트리에서 코드의 옛 id 참조 0건.
`npm run i18n-extract:check` 통과(en.json 순서까지 코드 추출 결과와 일치), `check-empty-translations` orphaned 8건(기준선 그대로), `make i18n-check` 통과.
`go build ./...`, `go vet ./channels/manualtesting/ ./channels/web/`, `go test ./channels/app/ -run 'PostPriority|Team|Prepackaged|Plugin'`, `./channels/web/ -run OAuth` 통과.
jest(`npm run test`, TZ=UTC) 30 suite 중 28 통과·스냅샷 55건 통과. 나머지 둘 — `channel_intro_message`는 로컬에 빠져 있던 `fflate`(package.json·lock에는 있음)를 `--no-save`로 설치한 뒤 통과,
`advanced_text_editor.test.tsx`는 15 실패/8 통과로 개명 전 HEAD와 실패 목록이 같다(기준선).

---

## 로그 경로 루트 강제 — 제외한 게시물 전달 감사 문맥을 걷어냈다

**upstream**: [`abf088ca`](https://github.com/mattermost/mattermost/commit/abf088ca912c4b1f0969804596eb3820faf56f5a)
(MM-70595: Enforce log path root behind a feature flag, #38634) — 13파일 +596/-25, 2026-10-21 반영(사용자 결정 adapt)

**받은 것.** 기능 플래그 `EnforceLogPathRoot`(기본 꺼짐), `config.ValidateLogPaths`·`IsLogPathEnforcementEnabled`·`LogPathOutsideRootWarning`(`WarnIfLogPathsOutsideRoot` 대체),
`platform/log.go` `initLogging`의 시작·재로드 검사, `platform/config.go` `SaveConfig`의 400 거부, `ValidateLogFilePath`의 루트 쪽 symlink 해석 수정, en 키 `app.save_config.log_path_outside_root.app_error`, 테스트.

**우리 맞춤.** 이 커밋 바로 앞에 upstream이 넣은 게시물 전달 감사(`0019ecc5`, #37882 — 보류성 제외)가 같은 자리에 있어 셋이 충돌했고, 하나는 import 의존이었다.

| 파일 | upstream | 우리 | 되돌릴 조건 |
|---|---|---|---|
| `server/public/model/feature_flags.go` | `PostDeliveryTracking` 필드·주석·기본값 뒤에 `EnforceLogPathRoot` | `EnforceLogPathRoot`만 `RecurringScheduledPosts` 뒤에 | `0019ecc5`를 받을 때 그 필드를 앞에 넣는다 |
| `server/channels/app/platform/testdata/support_packet/sanitized_config.json` | `"PostDeliveryTracking": false,` 뒤에 `"EnforceLogPathRoot": false,` | `"EnforceLogPathRoot": false,`만 | 같음 |
| `server/config/logger_test.go` | `TestIsAuditLevelActive`(`0019ecc5`) 뒤에 새 테스트 3개 | 새 테스트 3개(`TestIsLogPathEnforcementEnabled`·`TestValidateLogPaths`·`TestValidateLogFilePathSymlinkResolution`)만 — 우리에게 `IsAuditLevelActive`가 없다 | 같음 |
| `server/config/logger.go` | import에 `maps`만 추가(`slices`는 `0019ecc5`가 이미 넣음) | `maps`·`slices` 둘 다 추가 — `slices.Sorted(maps.Keys(...))`가 필요 | `0019ecc5`를 받을 때 그 커밋의 `slices` import 추가는 이미 있는 것으로 처리 |

**버린 것.** `e2e-tests/playwright/lib/src/server/default_feature_flags.ts`(제외한 `5dec0b82`가 만든 파일), 문서 2개(`1d3bbc63` 계보). 되살릴 조건: 각 계보를 받을 때. 문서 2개는 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋).

**후속 sync 주의.** 이 커밋 직후 `TestGetAdvancedLogs/path_validation_prevents_reading_files_outside_log_directory`가 결정적으로 실패한다 — 새로 검사하는
`LogSettings.FileLocation` 경고가 테스트가 읽는 로그 파일에 덧붙는다. upstream도 같았고 `20aadca1`(#39198)로 고쳤다. 우리는 사용자 결정으로 그 커밋을 순서를 당겨 바로 다음에 반영했다.

**검증.** `go build ./...`, `go vet ./config/ ./channels/app/platform/ ./public/model/`, `go test ./config/ -run Log`, `./public/model/ -run FeatureFlag` 통과. platform 테스트는 `20aadca1` 반영 뒤 함께 확인(그 커밋 본문 참조).

---

## 새·수정 문구 일괄 번역 — 조건부 추가에 "옛 값과 같은 수정"을 더했다

**upstream**: [`5c246f54`](https://github.com/mattermost/mattermost/commit/5c246f54fd761f99828c7320d2d74ce0b1f3b119)
(Translate the new and corrected source strings into all locales, #38945) — 60파일 +8675/-325, 2026-10-21 반영(사용자 결정 adapt)

**받은 방식.** 위 "21개 언어 카탈로그 누락 채우기"(`f5b9b0ed`)의 조건 넷을 그대로 썼다(새로 추가된 키 / 우리 en에 있음 / 우리 로캘에 없음 / en 원문 일치). 이번에는 여기에 둘을 더했다.

- **수정**: upstream이 기존 번역을 고친 키는 **우리 값이 upstream 옛 값과 같고 en 원문도 같을 때만** 새 값으로 바꿨다. 우리가 직접 번역한 값(옛 값과 다름)은 지켰다(원칙 V).
- **삭제**: upstream이 지운 키 중 우리 en에도 없는 것(webapp `onboarding_wizard.plugins.servicenow`·`.tooltip`, 우리가 받은 `809b04d2` ServiceNow 제거 이후 남은 extra key)만 지웠다.

반영 수: webapp 로캘당 추가 95·수정 0~1·삭제 0~2, server 로캘당 추가 37·수정 2~7. 버린 것: 우리 en에 없는 키(webapp 43~44·server 7, 제외 계보), en 원문이 다른 키(webapp 0~1).

**ko 처리.**

| 처리 | 키 |
|---|---|
| 수정 받음 (우리 = 옛 값) | webapp `admin.system_users.date_range_selector.menuButtonAriaLabel`("표시할 열을 선택" → "날짜 범위를 선택", en과 맞춤), server `app.health_finding.mute.app_error`·`mute.not_found`·`unmute.app_error`·`unmute.not_found`("상태 점검 결과" → "발견 사항", Site health 용어 통일) |
| 우리 값 유지 (우리 ≠ 옛 값) | server `api.shared_channel.invite_remote_to_channel_error`, `api.shared_channel.uninvite_remote_to_channel_error`, `app.team.get_by_scheme.app_error` — 마지막은 우리 값이 "채널"이라 en("teams")과 어긋나는 오역이지만, 사용자 결정으로 이번에는 유지했다(별도 수정 대상) |
| 신규 키 리브랜드 | webapp `call_options.audio_sub` "Mattermost 통화" → "OKR.BEST 통화", server `health.rule.site_url_http.remediation` "Mattermost를 HTTPS로…" → "OKR.BEST를 HTTPS로…" |
| 신규 키 Mattermost 유지 | server `health.rule.push_test_proxy.message` — 실제 Mattermost 사의 테스트 푸시 프록시 `push-test.mattermost.com`을 가리킨다 |

**코드.** `call_options_menu.tsx` description 추가와 en.json description 6개, `health_dashboard_test.go`(번역 없는 언어 fr → sw)는 그대로 받았다. `call_button.tsx`는 우리 판(compass-ui 대신 `button`)의 같은 `FormattedMessage`에 description 한 줄만 넣었다.
지운 언어 7개(cs·da·fi·hr·lt·nb-NO·pt)의 server·webapp 카탈로그 14파일은 버렸다.

**결과.** ko 누락 webapp 99 → 4, server 233 → 196. orphaned 변화 없음(webapp 8).

**검증.** 2026-10-21. 반영 로그(ADD/MOD/REM) 밖의 키 유실·값 변경 0건(42파일 전수 비교, en.json description 6개만 자동 병합). 새로 생긴 extra key 0건.
`check_icu`의 extra/오류 줄은 826 → 822(ServiceNow extra key 정리, 출력 형식상 밀려 나온 기존 줄 외 신규 없음). `i18n-extract:check`·server `make i18n-check` 통과.
`TestGetHealthFindingsRendering`·`TestHealthDashboard*`·slashcommands·`public/shared/i18n` 통과. `call_options_menu.test.tsx`의 "Start Call" 라벨 2건 실패는 반영 전 HEAD와 같다(기준선).

**다음에 만날 자리.** 이후 일괄 번역 커밋도 이 절의 조건(추가 넷 + 옛 값 일치 수정 + en에 없는 키 삭제)으로 받는다.

---

## 하드코딩 영어 라벨 정리 + pt-BR 보강 — 카탈로그는 앞 절의 조건으로

**upstream**: [`0d4385d1`](https://github.com/mattermost/mattermost/commit/0d4385d1259da280837c6b6826c784bc03468284)
(Fix Brazilian Portuguese gaps and hardcoded English web labels, #39113) — 57파일 +689/-150, 2026-10-21 반영(사용자 결정 adapt)

**받은 것.** 웹앱 28개 컴포넌트의 하드코딩 aria-label·placeholder·로딩 문구를 번역 키로 바꾼 코드(자동 병합 그대로), 새 en 키 16개.

**우리 맞춤.** en.json이 충돌해 새 키가 빠졌으므로, 우리 판에 upstream 새 15키를 upstream 순서 위치에 넣고 `forward_post_modal.channel_select.placeholder`(원문 동일, 우리에게 이미 있음)에 description만 반영했다.
그 뒤 각 언어 카탈로그는 위 "새·수정 문구 일괄 번역" 절의 조건 그대로 반영했다 — ko 추가 15(기존 1키는 우리 번역 "채널 또는 사용자 선택" 유지), pt-BR 추가 16·수정 59(우리 en 원문이 다른 4건 유지),
나머지 언어 추가 16. 커밋에 섞여 있던 `5c246f54`(#38945) squash분은 이미 반영돼 변화가 없다. 지운 언어 7개 카탈로그는 버렸다. 리브랜드 대상 문자열 없음.

**검증.** 2026-10-21. 반영 로그 밖의 키 유실·값 변경 0건(webapp 22파일 전수 비교). `i18n-extract:check` 통과, ko 누락 4(변화 없음)·orphaned 8(기존).
접촉 디렉터리 24개 jest 51 suite 중 49 통과 — `add_groups_to_channel_modal`·`add_groups_to_team_modal`의 `renderOption` 스냅샷 5건 실패는 반영 전 HEAD와 같다(기준선).
접촉 파일 eslint 오류 0, `tsc` 52건은 기준선과 같고 접촉 파일 0건.

---

## SAML/OAuth 감사 이벤트 user_created — SAML은 인터페이스만, 문서는 버렸다

**upstream**: [`678386ea`](https://github.com/mattermost/mattermost/commit/678386eaf2023eb7753840dcae089126f59f0b98)
([MM-70287] Add user_created to SAML/OAuth SSO audit events, #38006) — 10파일 +203/-60, 2026-10-21 반영(사용자 결정 adapt)

**받은 것.** `app.CreateOAuthUser`·`LoginByOAuth`·`CompleteOAuth`의 `userWasCreated bool` 반환, `web/oauth.go`·`web/saml.go`의 감사 메타 `user_created`(로그인 실패 시에도 기록),
`einterfaces.SamlInterface.DoLogin` 시그니처(`userWasCreated bool` 추가)와 mock, 테스트. 바뀌는 함수의 호출부는 모두 이 커밋 안에서 함께 바뀌며 포크 자체 호출은 없다.

**동작 차이.** OAuth(Google·GitLab·OpenID 등)는 공개 코드라 그대로 동작한다. SAML은 `SamlInterface` 구현이 Mattermost 비공개 enterprise 저장소에만 있어 우리 트리에는
인터페이스·mock뿐이다 — 시그니처는 맞췄지만 SAML 로그인 자체가 비활성이라 `user_created`도 기록되지 않는다. ledger "Mattermost 비공개 사설 모듈 커밋" 표에 함께 올렸다.
SAML을 자체 구현하게 되면 `DoLogin`이 생성 여부를 돌려주도록 이 시그니처를 따라야 한다(계정은 만들었으나 후속 단계가 실패한 경우 user와 err를 함께 돌려줄 수 있다는 주석 계약 포함).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/administration-guide/comply/embedded-json-audit-log-schema.mdx` | `completeSaml`·`completeOAuth` 감사 이벤트 설명에 "`meta.user_created`는 JIT로 새 계정을 만든 로그인에서 true" 문장 추가(2줄) | 제외한 `1d3bbc63` 문서 사이트 계보라 파일이 없다(modify/delete) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

**검증.** `go build ./...`, `go vet ./channels/app/ ./channels/web/ ./einterfaces/...`, `go test ./channels/app/ -run 'OAuth|CreateOAuthUser|LoginByOAuth'`, `./channels/web/ -run 'Saml|OAuth'` 통과.

---

## Health Dashboard PR19 데이터베이스 규칙 — 문서 1줄만 버렸다

**upstream**: [`353f76fe`](https://github.com/mattermost/mattermost/commit/353f76fe3008b87cb56c9072263d85e37d69d6c1)
([MM-71101] Health Dashboard PR19: rules for database, #39021) — 33파일 +1442/-16, 2026-10-22 반영(사용자 결정 adapt)

**받은 것.** 문서를 뺀 32파일 전부. `rules/database/` 규칙 10파일, support packet 진단 항목, `model.MinimumPostgresMajorVersion`(15) 상수와 `sqlstore/store.go`의
`minimumRequiredPostgresVersion` 계산식 변경(값 150000 동일), en.json 새 키, 테스트 데이터. 코드는 upstream과 같다.

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/deployment-guide/scale/enterprise-search.mdx` | "기본 DB 검색은 게시물 약 250만 건부터 성능 저하"를 "약 200만 건"으로 고침(1줄) | 제외한 `1d3bbc63` 문서 사이트 계보라 파일이 없다(modify/delete) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

---

## drip: delivery tracking AppError → error — 전달 감사 설정 파일만 버렸다

**upstream**: [`b25056d4`](https://github.com/mattermost/mattermost/commit/b25056d4ea9eddc726b45daffd4d8936201aaedc)
(drip: AppError -> error: delivery tracking, #39171) — 7파일 +82/-14, 2026-10-22 반영(사용자 결정 adapt)

**받은 것.** 6파일 전부. `model.AsAppError`(오류 체인의 `*AppError`를 꺼내거나 `model.app_error.internal_error` 500으로 감싼다)와 테스트,
`web.Context.SetError`와 테스트, `app/ldap.go`의 `TestLdapConnection`·`TestLdapDiagnostics`가 `AsAppError`를 쓰도록 한 변경, en.json 새 키 1개.
LDAP 테스트 연결에서 `*AppError`가 아닌 오류가 나면 응답 오류 ID가 `ent.ldap.app_error`에서 `model.app_error.internal_error`로 바뀐다(상태 500 동일, upstream과 같음).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `server/channels/app/delivery_tracking_config.go` | `validateTrackedChannelIDs` 반환형을 `*model.AppError`에서 `error`로 바꾸고, `SaveDeliveryTrackingConfig`가 `model.AsAppError(err)`로 감싸 반환(3줄) | 보류성 제외한 `0019ecc5`(#37882 게시물 전달 감사 Post Delivery Tracking)가 만든 파일이라 우리에게 없다(modify/delete) | `0019ecc5` 계보를 반영할 때 이 반환형 변경까지 함께 적용 |

---

## 최소 지원 Firefox 버전 153 — 요구사항 문서만 버렸다

**upstream**: [`640b099b`](https://github.com/mattermost/mattermost/commit/640b099b643ab2063b553e346425aac98cecb324)
(Update minimum supported Firefox version, #39253) — 2파일 +3/-3, 2026-10-22 반영(사용자 결정 adapt)

**받은 것.** `server/i18n/en.json`의 `web.error.unsupported_browser.min_browser_version.firefox`를 "Version 140+"에서 "Version 153+"로. 브라우저 검사 코드는 바뀌지 않는다.
우리 ko.json 같은 키는 "버전 119+"로 이전 갱신(119→140)부터 밀려 있다 — i18n 후속에서 맞춘다.

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/deployment-guide/software-hardware-requirements.mdx` | PC 웹 브라우저 지원 표의 Firefox 행(자체 호스팅·Cloud)을 v140+에서 v153+로(2줄) | 제외한 `1d3bbc63` 문서 사이트 계보라 파일이 없다(modify/delete) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

---

## 번역 오류 일괄 수정·용어집 — 지운 언어와 우리 다듬은 문구는 건너뛰었다

**upstream**: [`57ea425e`](https://github.com/mattermost/mattermost/commit/57ea425e5a95784d9089b007f671142c5f00182e)
(Fix existing translation errors and add glossary terms, #39207) — 69파일 +1031/-368, 2026-10-22 반영(사용자 결정 adapt)

**받은 것.** 54파일. 충돌한 webapp 카탈로그 12개는 텍스트 병합 대신 키 단위로 적용했다 — 우리 값이 upstream 변경 전 값과 같은 키만 upstream 값으로 바꿨다
(de 4·en-AU 2·en 1·ja 8·ko 2·nl 4·pl 4·ro 25·ru 3·sv 58·tr 5·zh-CN 120). 나머지 언어 카탈로그·server 카탈로그·용어집 새 용어 6개는 자동 병합 그대로.
`push_settings.tsx`의 TPNS 도움말 수정(태그 `linkHPNS`→`linkTPNS`, 문구 "Test Push Notification Service")은 받되 우리 리브랜드 앱 이름(OKR.BEST iOS·Android app)은 유지했다.
en.json `admin.email.mtpnsHelp`도 같은 방식(defaultMessage·description의 태그와 서비스명만 바꿈).

**버린 것.**

| 대상 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| cs·da·fi·hr·lt·nb-NO·pt 카탈로그(webapp 7)·용어집 7·`server/i18n/pt.json` | 각 언어 번역 수정·용어집 새 용어 | 우리가 지운 언어라 파일이 없다(modify/delete) | 해당 언어를 되살릴 때 |
| ko `admin.email.agreeHPNS` | "나는 Mattermost Hosted Push Notification Service의 서비스 약관 및 개인 정보 보호 정책을 이해하고 동의합니다" | 우리 문구("OKR.BEST Hosted Push Notification Service의 이용약관과 개인정보 처리방침에 동의합니다")가 리브랜드·다듬은 것이라 보존(원칙 V) | 해당 없음 |
| ko `admin.email.mhpnsHelp` | "Mattermost iOS 앱… 다운로드하십시오" 띄어쓰기·"app"→"앱" 정리 | 우리 문구가 이미 OKR.BEST·"~하세요"체로 다듬어져 있다 | 해당 없음 |
| ko `admin.email.mtpnsHelp` 문구 | upstream 문구로 교체 | 우리 문구 보존. **태그만 `<linkHPNS>`→`<linkTPNS>`로 바꿨다** — tsx가 `linkTPNS`만 넘기므로 안 바꾸면 링크가 깨진다 | 해당 없음 |
| ro 3키·sv 1키 (`admin.global_attributes.*` plugin 표기) | "plugin-ul"→"pluginul", "pluginen"→"pluginet" | 제외한 Global Attributes 계보 키라 우리 카탈로그에 없다 | Global Attributes 계보를 반영할 때 |

**검증.** 2026-10-22. 바꾼 JSON 전부 파싱 통과, `mtpnsHelp`에 `linkHPNS`가 남은 언어 0, `i18n-extract:check` 통과,
`i18n-check-empty` ko orphaned 8·missing 4(기존과 같음), `push_settings` jest 2 테스트·스냅샷 2 통과.

---

## 체크박스 다이얼로그·채널별 입장/퇴장 메시지 문서 — API 문서 2줄만 받았다

**upstream**: [`e7e0ee99`](https://github.com/mattermost/mattermost/commit/e7e0ee99d2127fa2ca28f9895a6a2110c5288bae)
(Docs: interactive dialog checkbox elements and per-channel join/leave messages, #39260) — 5파일 +143/-3, 2026-10-22 반영(사용자 결정 adapt)

**받은 것.** `api/v4/source/actions.yaml`에서 `checkbox_group`·`checkbox_matrix`의 "minimum server version"을 11.10에서 12.0으로(2줄). 기능(28227e2962 #37656)은 이미 받았다.

**버린 것.** 모두 제외한 `1d3bbc63` 문서 사이트 계보라 파일이 없다(modify/delete). 2026-11-11 문서 사이트 계보 복원에서 모두 다시 반영했다(`Upstream-docs` 커밋).

| 파일 | upstream 변경 |
|---|---|
| `docs/develop/integrate/plugins/interactive-dialogs/index.md` | `checkbox_group`(옵션 최대 50, `default`는 쉼표 구분, 제출값은 배열)·`checkbox_matrix`(`matrix_config`의 rows·columns, 최대 30행·10열, `row_selection`) 요소 설명과 예제(+116) |
| `docs/main/end-user-guide/collaborate/join-leave-channels.mdx` | "채널에서 입장·퇴장 메시지 숨기기" 절 신설 — 채널 설정 > Configuration의 **Join/Leave System Messages** 끄기, 기본은 채널 멤버 누구나 변경(관리 권한은 Manage Channel Settings), 사용자별 설정과 달리 채널 전체에 적용, 숨겨도 메시지는 저장됨, DM·그룹 메시지 불가, 추가된 사용자 알림은 유지(+22). 우리 구현(6fb605eab9)과 대조할 때 참고 |
| `docs/main/end-user-guide/preferences/manage-advanced-options.mdx` | 사용자별 Enable Join/Leave Messages 설명에 채널별 설정 안내 추가(+2) |
| `docs/main/administration-guide/configure/site-configuration-settings.mdx` | 관련 설정 설명 1줄 수정 |

---

## 2026-10 월간 서버 의존성 업데이트 — blang/semver와 e2e 워크플로 잡 이름은 버렸다

**upstream**: [`491e853f`](https://github.com/mattermost/mattermost/commit/491e853f7b6495c065ec2745702c5d0f6509b553)
(Monthly maintenance (2026-10): Update server dependencies, #39220) — 6파일 +395/-435, 2026-10-22 반영(사용자 결정 adapt)

**받은 것.** `server/go.mod`·`go.sum`, `server/public/go.mod`·`go.sum`의 버전 갱신 전부(aws-sdk-go-v2 v1.43→v1.47 등, `go` 지시문·toolchain 변화 없음).
`server/go.mod`는 충돌 구간(aws-sdk-go-v2·bep/imagemeta 블록)만 upstream 쪽으로 풀었다. 그래서 upstream과의 기존 포크 차이 두 가지 —
`blang/semver/v4` 부재와 `hashicorp/golang-lru/v2`의 `// indirect` — 가 그대로 남는다.

**버린 것.**

| 대상 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `server/go.mod`의 `github.com/blang/semver/v4 v4.0.0` (require 블록) | upstream require에 있는 직접 의존 | 우리 Go 코드 어디에서도 import하지 않아 우리 go.mod에 원래 없다 — upstream에서 우리가 받지 않은 코드가 쓰는 모듈 | 이 모듈을 import하는 upstream 코드를 반영할 때 `go get`으로 추가 |
| `.github/workflows/e2e-tests-cypress-template.yml` | 잡 이름 `dispatch-run-${{ matrix.worker_index }}` → `dispatch-run-cypress-${{ inputs.server_edition }}-${{ matrix.worker_index }}` (name·gh-job-name 2줄) | CODEOWNERS 보호 경로이고, upstream이 받지 않은 `prep-deps` 캐시 잡 문맥과 충돌한다. upstream CI 상태 보고용 표기라 우리 CI 동작과 무관 | 우리 e2e CI를 upstream 템플릿에 맞출 때 |
| `.github/workflows/e2e-tests-playwright-template.yml` | 잡 이름 → `dispatch-run-playwright-${{ inputs.server_edition }}-${{ inputs.playwright_project }}-${{ matrix.worker_index }}` (2줄) | 위와 같다 | 위와 같다 |

**검증.** `server/public`에서 `go mod tidy -diff` 변화 없음. `server`는 enterprise 빌드 태그 파일이 비공개 `github.com/mattermost/enterprise/*`를 import해
`go mod tidy`를 돌릴 수 없다(upstream도 enterprise 저장소 없이는 같다) — 대신 빌드·vet·표본 테스트로 확인했다.

---

## 사용자 영구 삭제가 데이터 전부를 지우게 — Scheduled Recaps 부분만 버렸다

**upstream**: [`de9d77e4`](https://github.com/mattermost/mattermost/commit/de9d77e456ce61b1b6f2ab71758f1adea7121026)
([MM-65788] Make PermanentDeleteUser delete all of a user's data, #38773) — 48파일 +2351/-227, 2026-10-22 반영(사용자 결정 adapt)

**받은 것.** 45파일. `app.PermanentDeleteUser`가 시작 전에 master에서 게시물 수를 세서 한도(1만) 초과면 아무것도 지우지 않고 거부하고,
안전장치가 9천 건에서 걸리던 오차를 고친다. 그동안 남던 사용자 데이터 16개 테이블(Status·ChannelMemberHistory·Sidebar*·ProductNoticeViewState·
ThreadMemberships·PostAcknowledgements·ReadReceipts·PostReminders·UploadSessions·NotifyAdmin·UserTermsOfService·CommandWebhooks·DesktopTokens·
SharedChannelUsers·OAuthAuthData 등)과 PropertyValues·Recaps·RecapChannels·ChannelJoinRequests를 함께 지운다. 각 sqlstore의 `PermanentDeleteByUser`,
store 인터페이스, mocks, 테스트, en.json(삭제 13키·추가 3키 — 삭제 키는 우리 코드에서 쓰지 않음을 확인).
retrylayer·timerlayer는 충돌을 손으로 풀지 않고 `make store-layers`로 다시 생성했다(`make mocks`는 변화 없음).

**버린 것.**

| 대상 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `server/channels/store/sqlstore/scheduled_recap_store.go`·`_test.go`, `storetest/mocks/ScheduledRecapStore.go` | `ScheduledRecapStore.PermanentDeleteByUser` 구현·테스트·mock | 보류성 제외한 `25f3a75c`(#35495 Scheduled Recaps)의 store라 파일이 없다(modify/delete) | `25f3a75c` 계보를 반영할 때 |
| `server/channels/store/store.go` 충돌 구간 | upstream 문맥에 딸린 RecapStore 확장 메서드 3개(CountForUserSince·SumTotalMessageCountForUserSince·GetLastCompletedManualRecap)와 `ScheduledRecapStore` 인터페이스 | 우리가 받지 않은 Recaps 확장·Scheduled Recaps 계보. `RecapStore.PermanentDeleteByUser` 추가는 받았다 | 위와 같다 |
| `server/channels/app/user.go` | `ss.ScheduledRecap().PermanentDeleteByUser(userID)` 호출과 "Scheduled recaps go before recaps" 주석 | 위와 같다 | 위와 같다 — Recap 삭제보다 **먼저** 넣어야 한다(스케줄러가 recap을 계속 만든다) |
| `server/channels/app/user_test.go` | 정리 대상 표의 `"ScheduledRecaps"`, ScheduledRecap 픽스처, Recap 픽스처의 `ScheduledRecapId` | 위와 같다(우리 `model.Recap`에 `ScheduledRecapId`가 없다) | 위와 같다 |

**포크 쪽 남은 빈틈(별도 작업).** 포크 기능 알림 히스토리(d429d6f781 #167)의 `NotificationHistories`는 이 수정 뒤에도 지워지지 않는다(정리 잡도 없다).
sync와 분리해 별도 브랜치에서 TDD로 `PermanentDeleteByUser`를 추가하기로 했다(사용자 결정).

---

## 시스템 콘솔 서버 로그 화면 재설계 — 문서만 버리고 ko orphan 18키를 정리했다

**upstream**: [`82b042b9`](https://github.com/mattermost/mattermost/commit/82b042b9b2afbd2bcf59545ee2d99191d5b487ad)
(Redesign and refactor system console logs view, #35569) — 33파일 +5609/-1479, 2026-10-22 반영(사용자 결정 adapt)

**받은 것.** 문서 1개를 뺀 32파일 전부(로그 행 펼침 목록·평문 보기·형식 메뉴·키보드 안내·클립보드·폴링 훅, 기존 전체 로그 모달 제거, jest·Playwright).
**우리 맞춤.** upstream이 webapp en.json에서 지운 18키(`admin.logs.*` 13개, `admin.server_logs.CopyLog`·`DataCopied`·`LogEvent`, `admin.log.Level`,
`admin.channel_settings.channel_list.no_logs_found`)가 우리 ko.json에 모두 있어 그대로 두면 orphaned가 18개 늘어 `i18n-check-empty`가 CI를 막는다 — ko.json에서 같은 18키를 지웠다.
새 키 80개의 ko 번역은 i18n 후속으로 넘긴다.

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/administration-guide/configure/reporting-configuration-settings.mdx` | 서버 로그 화면 설명을 새 UI에 맞춰 고침(5줄) | 제외한 `1d3bbc63` 문서 사이트 계보라 파일이 없다(modify/delete) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

**검증.** 2026-10-22. jest `admin_console/server_logs` 8 스위트 152건 통과, 변경 TS eslint 오류 0·SCSS stylelint 통과,
`i18n-extract:check` 통과, `i18n-check-empty` ko orphaned 8(기존 그대로)·missing 84(새 키 80 추가).

---

## 다이얼로그 grid 배치·너비 지정 — 개발자 문서만 버렸다

**upstream**: [`79e74485`](https://github.com/mattermost/mattermost/commit/79e7448565b46c272b18d18af2f9869d1c36423c)
(Lay dialog elements out as a grid, and let a dialog pick its width, #39082) — 22파일 +2595/-18, 2026-10-22 반영(사용자 결정 adapt)

**받은 것.** 문서 1개를 뺀 21파일 전부(model Dialog/DialogElement 필드·검증, `apps_form_grid`, apps_form·dialog_conversion·types 확장, SCSS, Cypress·jest·go 테스트).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `docs/develop/integrate/plugins/interactive-dialogs/index.md` | (+123) 다이얼로그 `size`(`small`·`medium`·`large`, 기본 small, 서버 12.1+) 설명과 "Dialog width" 절, collapsible의 `subtype: "grid"`(서버 12.1+) "Grid layout" 절 — 자식 컨테이너가 행·그 자식이 셀, 열 머리는 첫 행에서 가져오고 셀은 위치로 열에 맞춘다(행에서 요소를 빼면 뒤 요소가 왼쪽으로 밀림, 짧은 행은 오른쪽 채움, 긴 행은 표를 넓힘), 셀 이름은 grid 전체에서 유일해야 셀별 오류가 정확히 붙는다(`cell_<row>_<column>` 권장), 알 수 없는 subtype은 서버 로그에 남기고 세로 배치로 되돌아감 | 제외한 `1d3bbc63` 문서 사이트 계보라 파일이 없다(modify/delete) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

---

## Brotli 응답 압축 — e2e 플래그 목록과 OpenID 속성 동기화 플래그는 버렸다

**upstream**: [`269bdfd0`](https://github.com/mattermost/mattermost/commit/269bdfd0f00d38fcbdd271a88e874862aece4854)
(Add Brotli response compression behind a new webserver mode, #38637) — 25파일 +1388/-51, 2026-10-22 반영(사용자 결정 adapt)

**받은 것.** 24파일. `api4/brotli.go`·`compression.go`(Brotli 협상, 미지원 클라이언트는 gzip), `ServiceSettings.CompressResponses()`·`CompressResponsesWithBrotli()` 도우미,
feature flag `EnableBrotliCompression`(기본 false — 기본 동작 변화 없음), 새 의존성 `github.com/molecule-man/go-brrr` v1.3.0(MIT)과 `NOTICE.txt` 고지(원칙 IV),
FIPS 비밀번호 길이 테스트 수정, 테스트·벤치마크.
**우리 맞춤.** `model/feature_flags.go` 충돌 구간에서 `EnableBrotliCompression`만 넣고 같은 구간의 `OpenIdAttributeSync`(필드·기본값 true)는 넣지 않았다 —
`85b7d85b`(#38939 OIDC 속성 동기화)를 제외했기 때문. `support_packet/sanitized_config.json` 테스트 데이터도 우리 플래그 목록 끝에 `EnableBrotliCompression`만 추가했다.

**버린 것.**

| 대상 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `e2e-tests/playwright/lib/src/server/default_feature_flags.ts` | e2e 기본 플래그 목록에 `EnableBrotliCompression` 1줄 | 제외한 `5dec0b82`(Playwright 리셋 개편) 계보 파일이라 우리에게 없다(modify/delete) | `5dec0b82` 계보를 반영할 때 |
| `model/feature_flags.go`·`sanitized_config.json`의 `OpenIdAttributeSync` | 충돌 문맥에 딸린 OIDC 속성 동기화 kill switch | 제외한 `85b7d85b`(#38939)의 플래그 | `85b7d85b`를 반영할 때 |

---

## 번역 규칙 도구 — 없는 로케일 7개와 read-only 입력은 버렸고, ko 리브랜드 예외를 더했다

**upstream**: [`58b104ca`](https://github.com/mattermost/mattermost/commit/58b104cac39cc2d3addfa9e782096efc0cdf9c4e)
(The rules a new translation is held to, #39299) — 18파일 +1184/-52, 2026-10-23 반영(사용자 결정 adapt)

**받은 것.** 18파일 전부. `i18n/scripts/`(rules·glossary·catalogs·repo 라이브러리, `check_glossary.mjs`, 테스트), `i18n/style.json`, `server_plurals.json`과
mmgotool 고정 테스트, `check_icu.mjs`·`icu_rules.mjs` 보강, `make i18n-verify-all`, CI 통합 job `verify`.
**우리 맞춤.**
- `check_glossary.mjs`에 `REBRANDED_TARGETS = {ko: {Mattermost: 'OKR.BEST'}}` 예외를 넣었다. upstream 규칙("doNotTranslate 용어의 target은 그 용어 자체")이
  우리 `glossary/ko.json`의 리브랜드 target과 부딪쳐서다(원칙 IV). 테스트 `accepts the okrbest rebrand target and nothing else`가 다른 대체어는 계속 거부함을 고정한다.
- `glossary/README.md` 충돌은 upstream 새 문장과 우리 okrbest 메모를 둘 다 남겼다.

**버린 것.**

| 대상 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `i18n/scripts/lib/server_plurals.json`의 `cs`·`da`·`fi`·`hr`·`lt`·`nb-NO`·`pt` | go-i18n 복수형 표 29개 로케일 | 우리는 21개 로케일만 둔다(`26c2875411` adapt 때 8개 실험 언어를 버린 사용자 결정). 카탈로그 없는 로케일이 있으면 `TestServerPluralTableMatchesGoI18n`이 실패한다 | 실험 언어를 되살릴 때 |
| `i18n/style.json`의 `da`·`nb-NO` | 존댓말·반말 규칙 | 같은 사유 — `check_glossary`가 "no catalog has this locale"로 실패한다 | 같음 |
| `i18n-ci-template.yml`의 `webapp-setup` `read-only: "true"` | CI 캐시 읽기 전용 복원 | 그 입력을 만든 `2d05d063`(#37182)을 제외해 우리 action에 입력이 없다 | `2d05d063` 계보를 반영할 때 |

---

## 환경변수 감사 대상 판정 — 게시물 전달 감사에 딸린 코드만 버렸다

**upstream**: [`06e8471b`](https://github.com/mattermost/mattermost/commit/06e8471b5782a7ea79d0271e4e9098bae2599809)
(Count env var audit targets in IsAuditLoggingActive, #39243) — 7파일 +573/-58, 2026-11-02 반영(사용자 결정 adapt)

**받은 것.** 6파일. `config/logger.go`의 `AdditionalAuditTargetsEnv`·`AdditionalAuditConfig`·`EffectiveAuditConfig`·`hasAuditTargetFor`·`validateAuditTargets` 계열,
`audit.go`의 `configureAudit` 단순화, `server.go` ABAC 경고 문구, `client_test.go`·healthcheck `audit_test.go` 조정, `logger_test.go`의 환경변수·대상 검증 테스트.
**우리 맞춤.** `auditLevelIDs`는 우리 정의(`mlog.MLvlAuditAll` — audit-delivery 레벨이 없다)를 그대로 둔다. 테스트의 `noneAuditTargetJSON`·syslog dial 테스트·`TestAdditionalAuditConfig`에서 audit-delivery 레벨을 audit-api로 바꿨다.

**버린 것.**

| 대상 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `config/logger.go`의 `IsAuditLevelActive` | 특정 감사 레벨(주로 audit-delivery)이 실제 sink에 닿는지 판정, `hasAuditTargetFor` 위로 재작성 | 보류성 제외한 `0019ecc5`(#37882 게시물 전달 감사)가 만든 함수라 우리에게 없다. 호출처도 없다 | `0019ecc5`를 반영할 때 |
| `channels/app/delivery_tracking_config.go` | 전달 감사 대상 누락 경고에 환경변수 안내 추가 | 같은 계보 파일이라 없다(modify/delete) | 같음 |
| `logger_test.go`의 `deliveryTargetJSON`·`TestIsAuditLevelActive`(15건)·delivery 전용 케이스 2건 | audit-delivery 전용 대상 판정 테스트 | 같은 계보 — 대상 함수·레벨이 없다 | 같음 |

---

## Support Packet에 감사 상태 기록 — 전달 감사 파일의 hunk만 버렸다

**upstream**: [`80c85f72`](https://github.com/mattermost/mattermost/commit/80c85f72c5f4ddcbe3496ef5c238aa9d74a4641c)
(Evaluate AUDIT_LOG_OFF offline from the server's recorded audit state, #39395) — 13파일 +152/-10, 2026-11-02 반영(사용자 결정 adapt)

**받은 것.** 12파일. `diagnostics.yaml`의 `config.audit_logging_configured` 기록, `AUDIT_LOG_OFF` 규칙의 기록값 우선 판정, `License.HasAdvancedLogging()`과 `server.go`·`client.go`·`platform/log.go` 치환, 테스트.

**버린 것.**

| 대상 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `channels/app/delivery_tracking_config.go` | `warnIfDeliveryAuditTargetMissing`의 인라인 라이선스 검사를 `s.License().HasAdvancedLogging()`으로 치환(−4/+1) | 보류성 제외한 `0019ecc5`(#37882 게시물 전달 감사) 파일이라 없다(modify/delete) | `0019ecc5`를 반영할 때 |

---

## 감사 상태를 실제 audit logger에서 읽기 — 전달 감사 레벨과 파일을 버렸다

**upstream**: [`99135372`](https://github.com/mattermost/mattermost/commit/99135372ab4690d5fa27ec0e465895509723931e)
(Report audit logging state from the live audit logger instead of config, #39397) — 16파일 +460/-275, 2026-11-02 반영(사용자 결정 adapt)

**받은 것.** 14파일. `audit.Audit.IsLevelEnabled`·`IsActive`, `PlatformService.SetAuditLoggingActiveFunc`(클라이언트 config 주입·hash 제외), ABAC 경고의 live 판정과 `s.Log()` 출력,
`GenerateClientConfig`의 `AuditLoggingActive` 제거, `config/logger.go`의 `hasAuditTargetFor` → `IsAuditLoggingActive` 병합, `mlog.MLvlAuditGeneral`, 테스트.
**우리 맞춤.** `MLvlAuditGeneral`은 우리 `MLvlAuditAll`과 같은 4개 레벨이다(audit-delivery가 없다). `levels_test.go`는 upstream의 "general = all − delivery" 대신 두 묶음이 같음을 확인한다.
`logger.go`의 `auditLevelIDs` 주석에서 audit-delivery 설명을 뺐다.

**버린 것.**

| 대상 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `channels/app/delivery_tracking_config.go`·`_test.go` | 전달 감사 경고를 live logger(`s.Audit.IsLevelEnabled(LvlAuditDelivery)`)로 판정, 경고 문구 상수화, 변경 트리거 축소, 테스트 +103 | 보류성 제외한 `0019ecc5`(#37882 게시물 전달 감사) 파일이라 없다(modify/delete) | `0019ecc5`를 반영할 때 — 그때 `MLvlAuditGeneral`에서 `LvlAuditDelivery`를 빼고 `levels_test`를 upstream 형태로 되돌린다 |
| `mlog/levels.go`의 `LvlAuditDelivery` 문맥 | 충돌 문맥(레벨 정의) | 같은 계보 | 같음 |
| `app/config_test.go`·`audit/audit_test.go`의 "audit-delivery에만 묶인 대상" 케이스 각 1건 | delivery 전용 대상은 일반 감사가 아님을 확인 | 레벨이 없다 | 같음 |

---

## 서버 로그 노드 선택기 — 관리자 문서만 버렸다

**upstream**: [`07b2683c`](https://github.com/mattermost/mattermost/commit/07b2683c77a739578f2e2309da373c6594f5d25d)
(Add a node selector to the System Console server logs, #39320) — 16파일 +904/-44, 2026-11-02 반영(사용자 결정 adapt)

**받은 것.** webapp 15파일 전부(`server_logs/` 노드 선택기·노드 열·클라이언트 시간 필터·SCSS, `getAllLogsWithNode`·`getLogNodes` selector, `LogNodeKey` 타입, `en.json` 5키, 테스트).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/administration-guide/configure/reporting-configuration-settings.mdx` | 서버 로그 설명에 "cluster node" 필터 추가, v12.2+ HA 배포의 **Node** 선택기 안내 — 노드가 2개 이상 응답해야 선택기가 보임, 단일 노드 선택 후 새로고침하면 **All nodes**를 다시 골라야 함, 연결 안 되는 노드는 **Failed to fetch logs from node** 오류 항목 하나로 대체, **Download**는 요청을 처리한 노드의 로그 파일 | 제외한 `1d3bbc63` 문서 사이트 계보라 파일이 없다(modify/delete) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

---

## E2E triage 워크플로 — 이미지 pull 재시도만 받았다

**upstream**: [`f54f3f76`](https://github.com/mattermost/mattermost/commit/f54f3f765d1034b67e091cbfb43cf391165044d5)
(ci(e2e): triage red Playwright and Cypress runs against test history, #38601) — 14파일 +1257/-71, 2026-11-03 반영(사용자 결정 adapt, 우리 커밋 `71a0e96f`)

**받은 것.** `e2e-tests/.ci/server.start.sh` — `create` 전에 `${MME2E_DC_SERVER} pull`을 `mme2e_wait_command_success`로 5회·30초 간격 재시도한다(레지스트리 5xx 대비).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `.github/workflows/e2e-tests-lane-result.yml`(신규) | Cypress·Playwright 공용 재사용 워크플로 — lane 상태 게시, `e2e-test-triage`로 실패 분류(flaky·master에서도 깨짐·PR 탓·out of date·조사 필요), `e2e-test/triage` 요약 갱신, 웹훅, pass/fail 게이트 | `mattermost/mattermost-test-automation-toolkit@main`·TSIO·`ANTHROPIC_API_KEY`·`REPORT_WEBHOOK_URL` 의존. 우리 CI에 소비자·시크릿 없음 | 자체 E2E CI와 triage 인프라를 갖출 때 |
| `.github/actions/e2e-status-lanes/action.yml`·`.github/e2e-status-lanes.json`(신규) | PR lane 목록(enterprise·fips·subpath) 단일 정의와 그 읽기 액션 | 위와 같음 | 같음 |
| `.github/workflows/e2e-tests-status-wiring.yml`·`.github/scripts/test_e2e_status_workflows.py`(신규) | 위 배선을 검증하는 워크플로와 python 테스트(495줄) | 검증 대상이 없다 | 같음 |
| `e2e-tests-ci.yml`·`-cypress(-template).yml`·`-playwright(-template).yml`·`-override-status.yml`·`-verified-label.yml`, `.github/e2e-tests-workflows.md` | lane-result 호출로 교체, verified label·override를 모든 lane으로 확장, subpath lane 별도 concurrency, `use-staging`으로 TSIO 인스턴스 선택 | TSIO 계보(33ddd8a4·c3322b3a·8eb97fa6·1d1580cb)를 제외해 8파일이 충돌. 후속 `bb499f9f`(#38978) 등 같은 워크플로를 고치는 커밋도 충돌한다 | TSIO 계보를 되살릴 때 함께 |

---

## 최근 멘션 필터 — server 두 조각만 받았다

**upstream**: [`f98944a8`](https://github.com/mattermost/mattermost/commit/f98944a807d7f3bd1d36f64ada34071375da83bb)
(Filter recent mentions by team, channel, mention type and date, #38976) — 48파일 +3299/-116, 2026-11-03 반영(사용자 결정 adapt, 우리 커밋 `49fd88eb`)

**받은 것.**
- `server/channels/app/group.go` — `CreateGroupWithUserIds`가 초기 멤버마다 `group_member_add` WS 이벤트를 보낸다. 나중에 멤버를 추가할 때와 같은 동작이다. `api4/group_test.go`의 `TestCreateGroupWithUserIdsNotifiesMembers`.
- `server/channels/app/post.go` — `convertChannelNamesToChannelIds`가 이름 조회에 실패한 값이 유효한 id면 경고 로그를 남기지 않는다(동작은 그대로, store가 id로 매칭). `app/post_test.go`의 `TestSearchPostsForUser/in: a channel id` 9케이스.

**버린 것.**

| 대상 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/src/components/search_results/mention_filters/`(신규 13파일), `utils/mention_search.ts`·`.test.ts` | 최근 멘션 패널 헤더의 Filters 버튼과 팝오버(팀·채널 다중·멘션 유형 direct/keyword/group·날짜 on:/after:), 적용 필터 칩, `buildMentionSearchQuery`(멘션 키를 따옴표로 감싼 뒤 in:/on:/after: 수식어 결합) | (1) 우리는 `888f6d78`(#203)에서 최근 멘션을 전용 API `GET /users/{id}/recentmentions`+`fetchRecentMentions(filter)`로 재설계해 upstream의 멘션 키 검색 경로(`getMentionSearchTerms`·`performSearch`)가 없다. 우리 필터는 `MentionFilter = 'personal_only' \| 'include_groups'`. (2) UI가 `@mattermost/compass-ui`(Button·Icon·Chip·Checkbox·Combobox·Radio)에 의존 — 라이선스 부재로 제외(2026-10-18) | 팀·채널·날짜 필터가 필요하면 우리 `/recentmentions` API에 파라미터를 붙이는 spec을 새로 연다 |
| `actions/views/rhs.ts`·`reducers/views/rhs.ts`·`selectors/rhs.ts`·`types/store/rhs.ts`와 테스트 | `mentionFilters`·`mentionSearchTeam` RHS state, `updateMentionFilters`, 멘션 검색 팀 범위 유지·페이징 경로, 전역 @ 버튼이 좁혀진 패널을 닫지 않고 넓히게 수정 | 위 (1) — merge-tree CONFLICT | 같음 |
| `search_results.tsx`·`sidebar_right/index.ts`·`rhs_search_popout.tsx`·`at_mentions_button`·`global_search_nav`·`new_search`·`search.tsx`·`no_results_indicator`·`use_search_results_actions`·`utils/popouts/popout_windows.ts`·SCSS 2개 | 필터 UI 배선, 팝아웃 URL로 필터·검색 팀 전달 | 위 (1)·(2), `rhs_search_popout.tsx`는 우리 `e3553e69`(검색 결과 RHS 팝아웃)와 충돌 | 같음 |
| `webapp/channels/src/i18n/en.json` +84줄 | 필터 UI 문구 | UI를 받지 않았다 | 같음 |
| `e2e-tests/playwright/` 스펙 557줄·`mention_filters.ts` POM·`search_results_panel.ts`·`accessibility_sidebar_spec.ts` | 필터 E2E 12케이스, RHS 첫 포커스가 Filters로 바뀐 것 반영 | UI가 없다 | 같음 |
| `docs/main/end-user-guide/collaborate/mention-people.mdx` | 필터 설명, 그룹 멘션 포함 안내 | 제외한 문서 사이트 계보(`1d3bbc63`) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

---

## 관리 디렉터리 안 로그 대상 거부 — 관리자 문서만 버렸다

**upstream**: [`501becc7`](https://github.com/mattermost/mattermost/commit/501becc7f6bd299f23c09d1716ba2ea3b54b077b)
([MM-70595] Reject log targets inside server-managed directories, #39296) — 13파일 +577/-48, 2026-11-03 반영(사용자 결정 adapt, 우리 커밋 `ec90befbc2`)

**받은 것.** server 11파일 전부(`config/logger.go` 관리 디렉터리 검사, `platform`의 기동 이후 적용 config 관리 디렉터리 기록·`SaveConfig`/`initLogging` 전달, logr `v2.0.25-0.20261027195236-6fac73ae3fcc`, `en.json` `app.save_config.log_path_outside_root.app_error` 문구 확장, 테스트).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/administration-guide/configure/environment-configuration-settings.mdx` | 로그 경로 설명에 "관리 디렉터리 안 경로도 로깅 루트 밖과 같은 규칙(오류 로그, `EnforceLogPathRoot`일 때만 거부)" 추가 | 제외한 문서 사이트 계보(`1d3bbc63`)라 없다(modify/delete) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |
| `docs/main/deployment-guide/server/troubleshooting.mdx` | 관리 디렉터리 목록 — `PluginSettings.Directory`·`ClientDirectory`, `FileSettings.Directory`·`ExportDirectory`, `ComplianceSettings.Directory`, 로드한 config 파일 디렉터리(`--config`·`MM_CONFIG` 포함), 서버 실행 파일 디렉터리, `client`·`prepackaged_plugins`·`templates`·`fonts`·`i18n`. 기동 이후 적용된 모든 config 값으로 검사(재시작 후 반영되는 설정 때문), 로깅 루트를 포함하는 관리 디렉터리는 검사 제외, 해결은 로깅 루트 안·관리 디렉터리 밖으로 이동. 넓은 `MM_LOG_PATH`(예: `/opt`)로 플러그인 바이너리·설정·데이터를 덮어쓰는 것을 막는 목적 | 같음 | 같음 |

---

## ES·OpenSearch highlight 파싱 실패 — 쓰이지 않게 된 ko 문자열을 지웠다

**upstream**: [`e26664d8`](https://github.com/mattermost/mattermost/commit/e26664d892d2715e9ac775ac10382e24d8215410)
([MM-71303] Fix empty OpenSearch/Elasticsearch post search when a highlight contains an illegal XML character, #39358) — 8파일 +137/-8, 2026-11-03 반영(사용자 결정 adapt, 우리 커밋 `a274b76b4a`)

**받은 것.** `server/enterprise/elasticsearch/` 7파일 전부(XML 1.0 금지 문자 제거, 한 건의 highlight 파싱 실패를 로그로 넘기고 검색 계속, 테스트)와 `en.json`의 키 삭제.

**우리 맞춤.** upstream이 `en.json`에서 지운 키를 server `ko.json`에서도 지웠다. 남겨 두면 orphaned로 `i18n-check-empty`가 CI를 막는다. 코드 참조(`elasticsearch.go`·`opensearch.go`의 `NewAppError`)는 이 커밋으로 0건이 됐다.

**지운 문자열.**

| 키 | en (upstream이 삭제) | ko (우리가 삭제) |
|---|---|---|
| `ent.elasticsearch.search_posts.parse_matches_failed` | "Failed to parse search result matches" — description: "Error when the highlighted match data in message search results from the search backend cannot be parsed." | "검색 결과 일치 항목 파싱 실패" |

**되살릴 조건.** upstream이 같은 키를 다시 쓰면 위 ko 문자열을 그대로 되돌린다.

---

## 반응 이모지 이름 import 검증 — 키 교체로 쓰이지 않게 된 ko 문자열을 지웠다

**upstream**: [`c8559579`](https://github.com/mattermost/mattermost/commit/c85595794a0591a1035a16affe2e523105590902)
(Validate reaction emoji names on bulk import, #37912) — 3파일 +49/-6, 2026-11-03 반영(사용자 결정 adapt, 우리 커밋 `721f3f92`)

**받은 것.** 3파일 전부(`import_validators.go`가 `Reaction.IsValid`와 같은 빈 값·길이·문자셋 규칙 적용, 테스트, `en.json` 키 교체 `emoji_name_length.error` → `emoji_name_invalid.error`).

**우리 맞춤.** upstream이 `en.json`에서 지운 키를 server `ko.json`에서도 지웠다(orphaned 방지). 새 키의 ko 번역은 i18n 후속으로 남겼다.

**지운 문자열.**

| 키 | en (upstream이 삭제) | ko (우리가 삭제) |
|---|---|---|
| `app.import.validate_reaction_import_data.emoji_name_length.error` | "Reaction EmojiName property is longer than the maximum permitted length." — description: "Bulk-import validation error when an emoji reaction's emoji name exceeds the maximum length; 'EmojiName' is a literal field name." | "반응 EmojiName 속성이 허용된 최대 길이를 초과했습니다." |

**되살릴 조건.** 없음 — 대체 키 `app.import.validate_reaction_import_data.emoji_name_invalid.error`를 번역할 때 위 ko 표현을 참고한다.

---

## Redis TLS — 관리자 문서만 버렸다

**upstream**: [`0c10fcbe`](https://github.com/mattermost/mattermost/commit/0c10fcbec524145e406b4ff8507e7048e903163a)
(Add TLS support for Redis connections, #39474) — 12파일 +583, 2026-11-03 반영(사용자 결정 adapt, 우리 커밋 `8285a266bb`)

**받은 것.** server·webapp 10파일 전부 — `CacheSettings.RedisEnableTLS`·`RedisTLSSkipVerify`·`RedisTLSCA`·`RedisTLSClientCert`·`RedisTLSClientKey`(기본 off·빈 값, cert·key 동시 지정 검증), `cache/redis_tls.go`, System Console 캐시 설정 5항목, support packet golden, `en.json`(server 1키·webapp 10키).

**버린 것.**

| 파일 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/administration-guide/configure/environment-configuration-settings.mdx` (+75) | 설정 5개 표 — Enable Redis TLS(TLS 1.2 이상, 기본 false), Skip Redis TLS verification(서버 인증서 미검증, 운영 비권장), CA 인증서 경로(PEM, 비우면 OS 신뢰 CA), 클라이언트 인증서·키 경로(PEM, mTLS, 둘을 함께 지정). 인증서 경로는 각 서버 로컬 파일시스템의 절대 경로이며 Elasticsearch 인증서와 달리 파일 저장소에서 읽지 않아 클러스터 모든 서버에 있어야 함. 각 항목에 config.json 경로와 `MM_CACHESETTINGS_REDIS…` 환경 변수, "From Mattermost v12.2" | 제외한 문서 사이트 계보(`1d3bbc63`)라 없다(modify/delete) | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |
| `docs/main/deployment-guide/scale/redis.mdx` (+39) | "Secure Redis connections with TLS" 절 — TLS는 캐시와 HA 클러스터 메시지 모두에 적용, 절차 6단계(Redis TLS 설정 → 인증서를 모든 서버 같은 경로에 복사 → Enable TLS → 필요 시 CA·클라이언트 인증서 → 저장 후 재시작), config.json 예시, 인증서를 못 읽거나 핸드셰이크 실패 시 서버 기동 실패, Skip verification 경고, 인증서 교체 후 재시작 필요, AWS ElastiCache(전송 중 암호화 시 TLS on, 주소는 IP 아닌 엔드포인트 호스트명, 공인 인증서라 CA 경로 불필요, mTLS 미지원이라 cert·key 비우고 AUTH 토큰은 Redis Password) | 같음 | 같음 |

---

## Cloud 결제 배너 제거 — 삭제한 컴포넌트와 문자열

**upstream**: [`1cf0caf2`](https://github.com/mattermost/mattermost/commit/1cf0caf2d9a3a237582dd1178a9707ca7cb66512)
(Remove unused payment announcement bar, #39521) — 7파일 +2/-236, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `bb05bd2990`)

**받은 것.** 7파일 전부. Mattermost Cloud·결제 코드 제거 연작의 첫 커밋이다.

**우리 맞춤.** `announcement_bar_controller.tsx`의 `AUTO_START_TRIAL_MODAL_ENABLED`는 보존했다. 충돌 2건은 삭제 쪽으로 풀었다. 우리 `updatePaymentInfo` 문구(`Update payment info`)가 upstream(`Update Payment Information`)과 달라서 난 충돌이다.

**버린 것.**

| 위치 | 버린 내용 |
|---|---|
| `components/announcement_bar/payment_announcement_bar/index.tsx` | `license.Cloud === 'true'`일 때 뜨는 배너. Cloud 고객 정보를 읽어 카드가 만료됐거나 최근 결제가 실패하면 경고하고, 결제 정보 페이지(`PAYMENT_INFO`)로 연결한다 |
| `components/announcement_bar/payment_announcement_bar/index.test.tsx` | 위 배너 테스트 |
| `announcement_bar_controller.tsx` | `paymentAnnouncementBar` 렌더링, 쓰지 않는 자리표시자 `notifyAdminDowngradeDelinquencyBar`·`toYearlyNudgeBannerDismissable`, `getCloudCustomer` prop |
| `announcement_bar/index.ts` | `getCloudCustomer` 액션 연결 |
| `utils/cloud_utils.ts` | `isCustomerCardExpired(customer)` — 카드 만료 연·월로 만료 여부 판정 |
| `utils/constants.tsx` | `ConsolePages.PAYMENT_INFO` (`/admin_console/billing/payment_info`) |

**지운 문자열.** `en.json`은 이 커밋에서 지웠다. `ko.json`은 sync 마감 때 함께 정리한다.

| 키 | en (upstream이 삭제) |
|---|---|
| `admin.billing.subscription.creditCardExpired` | "Your credit card has expired. Update your payment information to avoid disruption." |
| `admin.billing.subscription.mostRecentPaymentFailed` | "Your most recent payment failed" |
| `admin.billing.subscription.updatePaymentInfo` | "Update payment info" (upstream 문구는 "Update Payment Information") |

**되살릴 조건.** Mattermost Cloud 결제 화면을 다시 쓰기로 하면 upstream `1cf0caf2^`의 파일을 복원한다.

---

## 쓰지 않는 Cloud 결제·구매 컴포넌트 제거 — 포크 차이가 있던 파일까지 삭제했다

**upstream**: [`49a923f5`](https://github.com/mattermost/mattermost/commit/49a923f5c2158271a959e06a842ef4f3415f93b4)
(Remove orphaned billing and purchase components, #39522) — 56파일 -4002, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `6979087293`)

**받은 것.** 56파일 전부. 53개 파일을 지우고, `en.json`·`cloud_utils.ts`·`constants.tsx`에서 관련 항목을 지웠다.

**우리 맞춤.** `en.json` 충돌의 upstream 쪽에 우리에게 없는 키가 문맥으로 섞여 있어, HEAD 파일에서 삭제 대상 55개 키만 지웠다. `ko.json`은 sync 마감 때 함께 정리한다.

**버린 것 — 삭제한 기능.**

| 위치 (`webapp/channels/src/`) | 버린 내용 |
|---|---|
| `components/admin_console/billing/billing_subscriptions/` | `cancel_subscription`, `limits`, `limit_card` — 구독 취소 안내, 플랜 사용량 제한 카드 |
| `components/admin_console/billing/delete_workspace/` | `progress_modal`, `success_modal` — 워크스페이스 삭제 진행·완료 모달 |
| `components/payment_form/` | `address_form`, `card_image` — 결제 주소·카드 입력 일부 |
| `components/seats_calculator/` | 좌석 수·금액 계산기 |
| `components/downgrade_modal/`, `switch_to_yearly_plan_confirm_modal/` | 다운그레이드 진행, 연간 요금제 전환 확인 모달 |
| `components/cloud_subscribe_result_modal/`, `screening_in_progress_modal/`, `icon_message_with_progress_bar/` | 구매 결과·심사 중 표시 |
| `components/air_gapped_contact_sales_modal/`, `air_gapped_self_hosted_purchase_modal/`, `choose_different_shipping/` | 폐쇄망 구매, 배송지 변경 안내 |
| `components/cloud_start_trial/input_business_email`, `common/plan_label/` | 업무용 이메일 입력, 플랜 표시 라벨 |
| `components/common/hooks/` | `useControlModal`, `useGetMultiplesExceededCloudLimit` |
| `components/common/svg_images_components/`, `images/air_gapped_contact_us_image.png` | 결제 일러스트 5종과 이미지 |
| `selectors/cloud.ts` | `getExpandSeatsLink`, `getCloudDelinquentInvoices`, `isCloudDelinquencyGreaterThan90Days`, `isCwsMockMode` |
| `utils/cloud_utils.ts` | `buildInvoiceSummaryPropsFromLineItems`, `openExternalPricingLink`, `daysToExpiration`, `daysToCancellation` |
| `utils/constants.tsx` | `ModalIdentifiers`의 구매·다운그레이드·워크스페이스 삭제 항목 21개. `Preferences.START_TRIAL_MODAL`은 그대로 쓴다 |
| `i18n/en.json` | 위 화면의 문자열 키 55개 (`admin.billing.*`, `workspace_limits.*`, `delete_success_modal.*` 등) |

**버린 것 — 포크 차이.** 다음 10개 파일은 upstream과 달랐지만 자체 기능은 없었다. Compass UI를 제외해서 생긴 `@mattermost/shared` 대체 코드와 문구 차이다: `cancel_subscription.tsx`, `limit_card.tsx`, `limits.scss`, `limits.test.tsx`, `limits.tsx`, `progress_modal.scss`, `progress_modal.tsx`, `cloud_subscribe_result_modal/__snapshots__/success.test.tsx.snap`, `downgrade_modal/index.scss`, `downgrade_modal/index.tsx`.

**되살릴 조건.** Mattermost Cloud 결제·구매 화면을 쓰기로 하면 upstream `49a923f5^`의 파일을 복원하고, Compass UI 대신 `@mattermost/shared`로 다시 맞춘다.

---

## 게시글 우선순위 대량 이전 — 미룬 팀·채널 이전 구조 없이 넣었다

**upstream**: [`540a5d7b`](https://github.com/mattermost/mattermost/commit/540a5d7b5cca9ee22720d7a6f2ec8befefddc585)
(Add post priority and acknowledgements to bulk import and export, #39551) — 8파일 +438, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `f5e615b28c`)

**받은 것.** 8파일 전부. 버린 기능은 없다.

**우리 맞춤.** spec으로 미룬 단일 팀·채널 이전(`41c482b4`, `4527f4c1`)이 없어서 코드 위치가 다르다.

| 위치 | upstream | 우리 |
|---|---|---|
| `app/export.go` `exportAllPosts` | `exportPostsForFilter` 클로저 안의 반복문, `return appErr` | 기존 `for` 반복문, `return nil, appErr` |
| `app/import_functions.go` `importReplies`·`importMultiplePostLines` | `deactivateMissingUsers`, `ImportReport` 인자 있음 | 인자 없음. 테스트 호출도 우리 인자로 고쳤다 |

**후속 주의.** 단일 팀·채널 이전을 구현할 때 `exportAllPosts`의 우선순위 조회 코드도 클로저로 옮겨야 한다.

**i18n 후속.** `server/i18n/en.json`에 추가된 키 6개의 ko 번역이 없다.

---

## hosted customer 상태 제거 — webapp만 지우고 서버 코드는 남았다

**upstream**: [`19cd4917`](https://github.com/mattermost/mattermost/commit/19cd4917f67773a090f9ed33d02edf8f6a5479b6)
(Remove unused hosted customer state, #39520) — 19파일 +3/-199, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `3468fe11c7`)

**받은 것.** 19파일 전부.

**우리 맞춤.** `overage_users_banner.test.tsx` import에서 `SelfHostedProducts`만 빼고, 우리 리브랜드 링크 검증이 쓰는 `LicenseLinks`는 남겼다.

**버린 것.**

| 위치 (`webapp/`) | 버린 내용 |
|---|---|
| `mattermost-redux/src/reducers/entities/hosted_customer.ts`, `action_types/hosted_customer.ts` | 자체 호스팅 구매용 `hostedCustomer` 리듀서와 액션 타입 |
| `platform/types/src/hosted_customer.ts`, `store.ts` | `HostedCustomerState` 타입 |
| `mattermost-redux/src/action_types/cloud.ts` | `RECEIVED_BOARDS_USAGE`, `RECEIVED_LICENSE_SELF_SERVE_STATS`, `LICENSE_SELF_SERVE_STATS_FAILED`, `LICENSE_SELF_SERVE_STATS_REQUEST`, `RECEIVED_SELF_HOSTED_SIGNUP_PROGRESS` |
| `reducers/entities/usage.ts` | `RECEIVED_BOARDS_USAGE` 분기. `boards` 필드는 남는다 |
| `platform/client/src/client4.ts` | `getHostedCustomerRoute()` |
| `platform/client/src/websocket_*.ts`, `utils/constants.tsx` | 이벤트 `hosted_customer_signup_progress_updated` 정의 |

**서버 쪽 잔여.** `api4/hosted_customer.go`, `app/hosted_customer.go`, 서버의 `WebsocketEventHostedCustomerSignupProgressUpdated`는 이 커밋 범위가 아니어서 남아 있다.

**되살릴 조건.** 자체 호스팅 구매 흐름을 다시 쓰기로 하면 upstream `19cd4917^`의 파일을 복원한다.

---

## Cloud 사용량 제한 UI 제거 — upstream 범위 밖 파일까지 지웠다

**upstream**: [`718b00b3`](https://github.com/mattermost/mattermost/commit/718b00b337cf399b69948c556f4c46f3c07f4edb)
(Remove unused Cloud usage limits UI, #39530) — 58파일 +67/-3978, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `c8046960fb`)

**받은 것.** 사용량 제한 UI 삭제 전체. 자체 호스팅 동작은 바뀌지 않는다 — 팀 생성·복원 제한은 `license.Cloud`나 `isCloud` 조건에서만 작동했다.

**우리 맞춤.**

| 위치 | upstream | 우리 |
|---|---|---|
| `team_profile.tsx` | Compass `Button`·`Icon` | `@mattermost/shared` `Button`, `variant='destructive'`, `<i>` 아이콘 |
| `advanced_text_editor.tsx` | WYSIWYG import 포함 | `FileLimitStickyBanner` 줄만 지웠다. 우리 에디터는 그대로다 |
| `sidebar_team_menu.tsx` | Cloud 팀 제한 분기 수정 | 변경 없음. 포크에 해당 Cloud 코드가 없다 |
| `switch_product_menu` 3개 파일 | 수정 | 우리 삭제(spec 017)를 유지 |
| `utils/limits.tsx` | Compass `ProgressBarProps` import | import하지 않는다 |

**upstream 범위를 넘어 지운 것.** 이번에 지운 훅에 의존하고 호출자가 없어서 함께 지웠다. upstream은 우리가 제외한 `913291dd`(#38561)에서 지웠다.

| 파일 | 내용 |
|---|---|
| `widgets/menu/menu_items/menu_item_cloud_limit.tsx` (테스트·스냅샷 포함) | 제한 상태를 보여 주는 메뉴 항목 |
| `widgets/menu/menu_items/useWords.tsx` (테스트 포함) | 제한 문구 생성 훅 |
| `widgets/menu/menu.tsx` | `ItemCloudLimit` 정적 필드와 import |

**남겨 둔 것.** `menu_item.scss`의 `.MenuItemCloudLimit` 스타일은 쓰이지 않지만 그대로 두었다.

**버린 것.**

| 위치 (`webapp/channels/src/`) | 버린 내용 |
|---|---|
| `components/cloud_usage_modal/` | 사용량 모달, `lhs_nearing_limit_modal`, `limit_line`, `workspace_limits_panel` |
| `components/cloud_effects/`, `root.tsx` | 관리자 제한 도달 효과 |
| `components/file_limit_sticky_banner/` | 파일 저장 한도 배너 |
| `components/common/hooks/`, `common/hocs/cloud/` | `useGetUsageDeltas`, `useGetHighestThresholdCloudLimit`, `useShowAdminLimitReached`, `with_use_get_usage_deltas` |
| `create_team`, `select_team`, `team_profile`, `mobile_sidebar_right` | Cloud 플랜 팀 수 제한 분기와 안내 문구 |
| `three_days_left_trial_modal`, `menu_cloud_trial` | 제한 초과 시 다른 문구 표시 |
| `actions/websocket_actions.ts` | `cloud_subscription_changed`의 limits 분기 |
| `utils/limits.tsx` | `inK`, `toUsagePercent`, `anyUsageDeltaExceededLimit` |
| `i18n/en.json` | 키 41개. `ko.json`은 sync 마감 때 함께 정리한다 |

**되살릴 조건.** Mattermost Cloud 플랜 제한을 다시 쓰기로 하면 upstream `718b00b3^`와 `913291dd^`의 파일을 복원하고 `@mattermost/shared`로 맞춘다.

---

## Cloud 사용량 API 제거 — 지운 서버 API 기록

**upstream**: [`51e826ea`](https://github.com/mattermost/mattermost/commit/51e826eae1b103129fba36fd9b7d80f23eb62e0d)
(Remove AdjustInProductLimits and the Cloud usage API, #39527) — 16파일 +2/-779, 2026-11-04 반영(사용자 결정 cherry-pick, 우리 커밋 `9fe2407484`)

**차이 없음.** 그대로 받았다. 사용자 요청으로 지운 내용만 기록한다.

**버린 것.**

| 위치 | 버린 내용 |
|---|---|
| `server/channels/api4/usage.go`, `api/v4/source/usage.yaml` | `GET /api/v4/usage/posts`, `/storage`, `/teams`와 OpenAPI 문서 |
| `server/channels/app/cloud.go`, `app/team.go` | `AdjustInProductLimits`, `AdjustTeamsFromProductLimits` — 플랜 제한에 맞춰 팀을 보관·복원 |
| `server/channels/app/usage.go` | `GetPostsUsage`, `GetStorageUsage`. `GetTeamsUsage`는 남는다 |
| `server/channels/utils/utils.go` | `RoundOffToZeroesResolution` |
| `server/public/model/client4.go` | `Client4.GetPostsUsage`, `GetStorageUsage`, `GetTeamsUsage`. 모델 타입은 Deprecated로 남는다 |
| `server/i18n/en.json` | `app.teams.analytics_teams_count.app_error`, `app.usage.get_storage_usage.app_error`. `ko.json`은 sync 마감 때 함께 정리한다 |

**webapp 잔여.** `client4.ts`의 `getPostsUsage`·`getFilesUsage`·`getTeamsUsage`와 호출 코드는 남아 있지만 모두 Cloud 라이선스 조건 안에 있다.

**되살릴 조건.** 외부에서 `/api/v4/usage/*`가 필요해지면 upstream `51e826ea^`의 파일을 복원한다.

---

## 결제 Cypress 스펙 제거 — 지운 테스트 기록

**upstream**: [`9a78a71c`](https://github.com/mattermost/mattermost/commit/9a78a71c285e423a7fcf242db69b1e6f92244ed7)
(Remove Cypress specs for removed billing flows, #39516) — 14파일 +1/-2746, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `2c08926b64`)

**우리 맞춤.** `self_hosted_purchase_spec.ts`의 삭제 충돌만 풀었다. 우리 변경은 `uiGetProductMenuButton` 1줄이었다.

**버린 것.**

| 위치 (`e2e-tests/cypress/tests/`) | 버린 내용 |
|---|---|
| `integration/channels/enterprise/cloud/billing/` | `after_subscription`, `cloud_pricing_modal`, `downgrade_feedback_modal`, `payment_free_trial`, `yearly_subscription` 스펙. `subscriptions_free_trial`의 구매 모달 케이스 |
| `integration/channels/enterprise/self-hosted/` | `self_hosted_pricing_modal`, `self_hosted_purchase` 스펙 |
| `integration/channels/system_console/workspace_deletion_spec.js` | 워크스페이스 삭제 스펙 |
| `fixtures/client_billing.json`, `support/ui/cloud_billing.*` | 결제 픽스처, `cy.uiGetPaymentCardInput` |
| `support/api_commands.ts` | `cy.simulateSubscription`. 같은 이름의 지역 함수를 쓰는 스펙은 영향 없다 |

**되살릴 조건.** 결제 화면을 복원할 때 upstream `9a78a71c^`에서 함께 복원한다.

---

## Cloud 팀 수 제한 검사 제거 — 지운 서버 검사 기록

**upstream**: [`926a4c8a`](https://github.com/mattermost/mattermost/commit/926a4c8a835304596233aa5c9dc1029d9ac93dd7)
(Remove Cloud team limit checks on team create and restore, #39525) — 3파일 -141, 2026-11-04 반영(사용자 결정 cherry-pick, 우리 커밋 `6ef510f3c1`)

**차이 없음.** 그대로 받았다. 사용자 요청으로 지운 내용만 기록한다.

**버린 것.**

| 위치 | 버린 내용 |
|---|---|
| `server/channels/api4/team.go` `createTeam`·`restoreTeam` | `License().IsCloud()`일 때 Cloud 팀 수 제한을 넘으면 400으로 거부하는 검사 |
| `server/channels/api4/team_test.go` | 위 검사 테스트 |
| `server/i18n/en.json` | `api.cloud.teams_limit_reached.create`, `.restore`. `ko.json`은 sync 마감 때 함께 정리한다 |

**잔여.** `App.GetTeamsUsage`는 호출자가 없지만 upstream도 이 커밋에서 지우지 않아 남겨 두었다.

**되살릴 조건.** Mattermost Cloud 플랜 제한을 다시 쓰기로 하면 upstream `926a4c8a^`의 검사를 복원한다.

---

## Compass 버튼 아이콘 후속 — 업로드 버그 수정만 받았다

**upstream**: [`f7f54c09`](https://github.com/mattermost/mattermost/commit/f7f54c096818a49a0a45a4be608fa4eb91032397)
(Use compass-ui Icon in Button icon slots and fix follow-ups from the Button migration, #39559) — 49파일 +688/-803, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `6829bdd1d3`)

**받은 것.** `admin_console/file_upload_setting.tsx`의 로직 수정과 `file_upload_setting.test.tsx`. 파일이 없으면 업로드를 시작하지 않고, 실패하면 선택 상태를 비운다.

**우리 맞춤.** upstream은 Compass `Button`의 `loading`을 쓴다. 우리는 `@mattermost/shared` `Button`에 `disabled={!isFileSelected || isUploading}`를 주고 기존 스피너를 유지한다.

**버린 것.** Compass UI 제외 결정(`70658e18`, 라이선스 없음)과 선행 `e190c0f1` 제외에 따라 나머지 47파일을 받지 않았다.

| 영역 | 버린 내용 |
|---|---|
| 버튼 호출 지점 | compass-ui `Icon`을 Button 아이콘 슬롯에 쓰도록 교체 (관리 콘솔, 프로필 팝오버, 이모지 목록, 투어 팁 등 20곳) |
| `tour_tip.tsx` | `nextTrailingIcon`·`prevLeadingIcon`을 `...Glyph`로 변경 |
| `recaps` | 빈 상태를 `recaps_empty_state`로 분리, `recaps.scheduled.emptyState.*` 키 2개 삭제 |
| `scroll_to_bottom_toast` | 메시지를 `span`으로 감싸고 `inline-flex`로 정렬 |
| `remove_file_setting.tsx` | `loading` prop 사용 |
| 스냅샷, SCSS, `e2e-tests/playwright/lib/src/ui/pages/recaps.ts` | 위 변경에 따른 갱신 |

**되살릴 조건.** compass-ui 라이선스가 확인되어 제외 결정을 뒤집으면 upstream `f7f54c09`를 Compass 계보와 함께 다시 검토한다.

---

## 2026-11-04 sync — ko.json에서 지운 문자열

이번 sync에서 upstream이 `en.json`에서 지운 키를 `ko.json`에서도 지웠다(orphaned 방지, CI `i18n-check-empty` 차단 해소). upstream 커밋: `1cf0caf2`·`49a923f5`·`718b00b3`(webapp), `78232608`·`51e826ea`·`926a4c8a`(server).

**되살릴 조건.** upstream이 같은 키를 다시 쓰거나 해당 기능을 복원하면 아래 문자열을 되돌린다.

### server

| 키 | ko (우리가 삭제) |
|---|---|
| `api.cloud.teams_limit_reached.create` | 팀을 생성할 수 없습니다. 팀 최대 생성 한도에 도달했습니다. |
| `api.cloud.teams_limit_reached.restore` | 팀 복원이 불가능합니다. 생성 가능한 팀 수의 한도에 도달했습니다. |
| `api.command_share.service_inactive` | 공유 채널 서비스가 활성화되어 있지만 실행 중이 아닙니다. |
| `app.teams.analytics_teams_count.app_error` | 팀 수를 가져올 수 없습니다. |
| `app.usage.get_storage_usage.app_error` | 저장소 사용량을 가져올 수 없습니다. |

### webapp

| 키 | ko (우리가 삭제) |
|---|---|
| `admin.billing.deleteWorkspace.progressModal.title` | 워크스페이스를 삭제합니다 |
| `admin.billing.deleteWorkspace.successModal.subtitle` | 워크스페이스가 삭제되었습니다. 고객이 되어 주셔서 감사했습니다. |
| `admin.billing.deleteWorkspace.successModal.title` | 워크스페이스가 삭제되었습니다 |
| `admin.billing.subscription.byClickingYouAgree` | {buttonContent}을(를) 클릭하면 <linkAgreement>{legalText}</linkAgreement>에 동의하게 됩니다 |
| `admin.billing.subscription.cancelSubscriptionSection.contactUs` | 문의 |
| `admin.billing.subscription.cancelSubscriptionSection.description` | 현재, 워크스페이스 삭제는 고객 지원 담당자의 도움이 있어야만 가능합니다. |
| `admin.billing.subscription.cancelSubscriptionSection.title` | 구독 취소 |
| `admin.billing.subscription.complianceScreenShippingSameAsBilling` | 배송지 주소가 청구지 주소와 동일합니다. |
| `admin.billing.subscription.creditCardExpired` | 신용 카드가 만료되었습니다. 원할한 서비스 제공을 위해 결제 정보를 업데이트하세요. |
| `admin.billing.subscription.downgrading` | 워크스페이스 다운그레이드 중 |
| `admin.billing.subscription.mostRecentPaymentFailed` | 최근 결제가 실패했습니다 |
| `admin.billing.subscription.privateCloudCard.contactSupport` | 고객센터에 문의 |
| `admin.billing.subscription.proratedPayment.title` | 이제 {selectedProductName}에 가입되었습니다 |
| `admin.billing.subscription.updatePaymentInfo` | 결제 정보 업데이트 |
| `admin.billing.subscription.userCount.tooltipText` | 당신은 최소한 현재 활성화된 사용자 숫자만큼은 결제를 해야 합니다. |
| `admin.billing.subscription.userCount.tooltipTitle` | 현재 사용자 숫자 |
| `air_gapped_contact_sales_modal.body` | 영업팀에 연락하시려면 아래 링크를 이용해주세요. |
| `air_gapped_contact_sales_modal.title` | 인터넷에 접속할 수 없는 것 같습니다 |
| `cloud_signup.signup_consequences` | 오늘 신용카드로 결제됩니다. <a>결제 방식 확인하기.</a> |
| `cloud_upgrade.error_min_seats` | 최소 10개의 시트가 필요합니다 |
| `confirm_switch_to_yearly_modal.confirm` | 확인 |
| `confirm_switch_to_yearly_modal.contact_sales` | 영업팀 문의 |
| `confirm_switch_to_yearly_modal.subtitle` | 연간 요금제로 변경하면 되돌릴 수 없습니다. 월간 요금제에서 연간 요금제로 전환하시겠습니까? |
| `confirm_switch_to_yearly_modal.subtitle2` | 자세한 내용은 영업팀에 문의하세요. |
| `confirm_switch_to_yearly_modal.title` | 연간 요금제로 전환 확인 |
| `create_post.file_limit_sticky_banner.admin_message` | 새로운 업로드는 자동으로 이전 파일을 보관합니다. 다시 보려면 이전 파일을 삭제하거나 <a>유료 플랜으로 업그레이드</a>하세요. |
| `create_post.file_limit_sticky_banner.admin_message_airgapped` | 새 파일을 업로드하면 이전 파일이 자동으로 보관됩니다. 이전 파일을 다시 보려면 이전 파일을 삭제하면 됩니다. |
| `create_post.file_limit_sticky_banner.messageTitle` | 무료 플랜은 {storageGB}의 파일로 제한됩니다. |
| `create_post.file_limit_sticky_banner.non_admin_message` | 새로운 업로드는 자동으로 이전 파일을 보관합니다. 다시 보려면 <a>관리자에게 유료 플랜으로 업그레이드하도록 알려주세요.</a> |
| `create_post.file_limit_sticky_banner.non_admin_message_airgapped` | 새 업로드는 이전 파일을 자동으로 보관합니다. 이전 파일을 다시 보려면 관리자에게 문의하세요. |
| `create_post.file_limit_sticky_banner.snooze_tooltip` | {snoozeDays}일 동안 다시 알리지 않기 |
| `create_team.createTeamRestricted.message` | 워크스페이스 플랜이 팀 수 제한에 도달했습니다. 30일 무료 평가판으로 무제한 팀을 생성하세요. 시스템 관리자에게 문의하세요. |
| `create_team.createTeamRestricted.title` | Professional 기능 |
| `delete_success_modal.button_text` | okrbest.com으로 이동 |
| `error_modal.subtitle` | 요금제를 변경하는 동안 오류가 발생했습니다. 돌아가서 다시 시도하거나 지원팀에 문의하세요. |
| `error_modal.title` | 요금제를 변경할 수 없습니다. |
| `error_modal.try_again` | 다시 시도 |
| `payment_form.address` | 주소 |
| `payment_form.address_2` | 상세주소 |
| `payment_form.city` | 도시 |
| `payment_form.zipcode` | 우편 번호 |
| `plan.cloud` | 클라우드 |
| `plan.self_serve` | 셀프 서비스 |
| `pricing_modal.plan_label_trialDays` | 평가판 {days}일 남음 |
| `self_hosted_signup.air_gapped_content` | 인스턴스가 에어갭 상태이거나 인터넷에 연결되어 있지 않은 것 같습니다. 라이선스를 구매하려면 다음을 방문하세요 |
| `self_hosted_signup.air_gapped_title` | 고객 포털을 통해 구매 |
| `self_hosted_signup.close` | 닫기 |
| `self_hosted_signup.error_invalid_number` | 유효한 사용자 수를 입력하세요 |
| `self_hosted_signup.error_max_seats` | 라이선스 구매는 최대 {num}명까지만 가능합니다 |
| `self_hosted_signup.error_min_seats` | 현재 워크스페이스에는 {num}명의 사용자가 있습니다 |
| `self_hosted_signup.line_item_subtotal` | {num}명 × 12개월 |
| `self_hosted_signup.screening_description` | 라이선스가 승인되면 3일 이내에 연락드리겠습니다. 그동안 무료 버전을 계속 사용하실 수 있습니다. |
| `self_hosted_signup.screening_title` | 거래가 검토 중입니다 |
| `self_hosted_signup.seats` | 사용자 수 |
| `self_hosted_signup.signup_consequences` | 오늘 청구됩니다. 라이선스는 자동으로 적용됩니다. <a>청구 방식 확인하기</a> |
| `self_hosted_signup.total` | 총액 |
| `start_cloud_trial.modal.enter_trial_email.input.label` | 업무용 이메일 입력 |
| `start_cloud_trial.modal.enter_trial_email.input.placeholder` | name@companyname.com |
| `success_modal.return_to_workspace` | 워크스페이스로 돌아가기 |
| `success_modal.subtitle` | 최종 청구서는 일할 계산됩니다. 이제 워크스페이스에 {plan} 제한이 적용됩니다. |
| `three_days_left_trial.modal.limitsTitle` | 제한 |
| `three_days_left_trial.modal.subtitleLimitsOverpassed` | 체험판이 3일 남았습니다. 무료 플랜의 데이터 제한을 초과하지 않으려면 Professional 또는 Enterprise 플랜으로 업그레이드하세요. |
| `three_days_left_trial.modal.titleLimitsOverpassed` | 체험판 종료 전에 업그레이드하세요 |
| `workspace_limits.file_storage` | 파일 저장소 |
| `workspace_limits.file_storage.short` | 파일 |
| `workspace_limits.file_storage.short.usage` | {actual} / {limit} |
| `workspace_limits.file_storage.usage` | {limit} 중 {actual} ({percent}%) |
| `workspace_limits.menu_limit.critical.files_storage` | {limit} 파일 저장소 제한에 가까워지고 있습니다. <a>{callToAction}</a> |
| `workspace_limits.menu_limit.critical.messages_history` | 무료 {limit} 메시지 기록 제한에 가까워지고 있습니다. <a>{callToAction}</a> |
| `workspace_limits.menu_limit.critical.messages_history_non_admin` | 메시지 제한에 거의 도달했습니다. 관리자가 무제한 메시지를 위해 요금제를 업그레이드할 수 있습니다. <a>{callToAction}</a> |
| `workspace_limits.menu_limit.file_storage` | 파일 저장소 제한 |
| `workspace_limits.menu_limit.messages` | 전체 메시지 |
| `workspace_limits.menu_limit.notify_admin` | 관리자에게 알리기 |
| `workspace_limits.menu_limit.over.files_storage` | {limit} 파일 저장소 제한을 초과했습니다. 최근 {limit}까지의 파일만 액세스할 수 있습니다. <a>{callToAction}</a> |
| `workspace_limits.menu_limit.over.messages_history` | 무료 메시지 기록 제한을 초과했습니다. 기록에서 최근 {limit}개의 메시지까지만 볼 수 있습니다. <a>{callToAction}</a> |
| `workspace_limits.menu_limit.over.messages_history_non_admin` | 메시지 제한을 초과했습니다. 관리자가 무제한 메시지를 위해 요금제를 업그레이드할 수 있습니다. <a>{callToAction}</a> |
| `workspace_limits.menu_limit.reached.files_storage` | {limit} 파일 저장소 제한에 도달했습니다. 최근 {limit}까지의 파일만 액세스할 수 있습니다. <a>{callToAction}</a> |
| `workspace_limits.menu_limit.reached.messages_history` | 무료 메시지 기록 제한에 도달했습니다. 기록에서 최근 {limit}개의 메시지까지만 볼 수 있습니다. <a>{callToAction}</a> |
| `workspace_limits.menu_limit.reached.messages_history_non_admin` | 메시지 제한에 도달했습니다. 관리자가 무제한 메시지를 위해 요금제를 업그레이드할 수 있습니다. <a>{callToAction}</a> |
| `workspace_limits.menu_limit.view_upgrade_options` | 업그레이드 옵션 보기 |
| `workspace_limits.menu_limit.warn.files_storage` | {limit} 파일 저장소 제한에 가까워지고 있습니다. <a>{callToAction}</a> |
| `workspace_limits.menu_limit.warn.messages_history` | 무료 {limit} 메시지 제한에 가까워지고 있습니다. <a>{callToAction}</a> |
| `workspace_limits.message_history` | 메시지 기록 |
| `workspace_limits.message_history.short` | 메시지 |
| `workspace_limits.message_history.short.usage` | {actual} / {limit} |
| `workspace_limits.message_history.usage` | {limit}개 중 {actual}개 메시지 ({percent}%) |
| `workspace_limits.modals.close` | 닫기 |
| `workspace_limits.modals.informational.description.freeLimits` | {planName}은(는) {messages} 메시지 기록과 {storage} 파일 저장소로 제한됩니다. |
| `workspace_limits.modals.informational.title` | {planName} 제한 |
| `workspace_limits.modals.limits_reached.description.message_history` | 보낸 메시지 기록을 더 이상 사용할 수 없지만 계속 메시지를 보낼 수 있습니다. 유료 요금제로 업그레이드하여 메시지 기록에 무제한으로 액세스하세요. |
| `workspace_limits.modals.limits_reached.title` | {limitName} 제한에 도달함 |
| `workspace_limits.modals.limits_reached.title.message_history` | 메시지 기록 |
| `workspace_limits.modals.view_plan_options` | 요금제 옵션 보기 |
| `workspace_limits.modals.view_plans` | 요금제 보기 |
| `workspace_limits.teams_limit_reached.tool_tip` | 현재 요금제의 팀 제한에 도달했습니다. 이 팀의 보관을 해제하거나 다른 팀을 보관하려면 업그레이드를 고려하세요 |
| `workspace_limits.teams_limit_reached.upgrade_to_unarchive` | 보관 해제를 위해 업그레이드 |
| `workspace_limits.teams_limit_reached.view_upgrade_options` | 업그레이드 옵션 보기 |
| `workspace_limits.upgrade` | {planName} 데이터 제한을 피하려면 업그레이드하세요 |
| `workspace_limits.upgrade_reasons.free` | {planName}은(는) {messagesLimit} 메시지 기록과 {storageLimit} 파일 저장소로 제한됩니다. 공간을 확보하기 위해 항목을 삭제하거나 유료 요금제로 업그레이드할 수 있습니다. |

---

## 웹소켓 멤버십 자료구조 압축 — 전달 감사 없이 넣었다

**upstream**: [`e8d166d8`](https://github.com/mattermost/mattermost/commit/e8d166d8fcc6fdce43e7009dd1b1281bc288475e)
(Compact the websocket channel membership structures, #38993) — 12파일 +394/-113, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `17e53a32d3`)

**받은 것.** `model.DecodeId`, `channelSet`, 허브 채널별 연결 집합의 슬라이스 표현(64개 이하), `ShouldSendEvent(msg, channelKey)`.

**우리 맞춤.** 보류 제외한 게시물 전달 감사(`0019ecc5`)가 없어 `web_hub.go` 구조가 다르다.

| 위치 | upstream | 우리 |
|---|---|---|
| `web_hub.go` 브로드캐스트 | `h.broadcastToConn(..., channelKey, deliveryMarker, ...)` | 기존 인라인 전송 반복문에서 `ShouldSendEvent(msg, channelKey)` 호출 |

**버린 것.**

| 위치 | 버린 내용 | 되살릴 조건 |
|---|---|---|
| `web_hub.go` `recordPostDelivery`, `broadcastToConn` | 전송 버퍼에 넣은 뒤에만 전달을 기록 | `0019ecc5` 계보를 도입할 때 |
| `web_hub_delivery_test.go` | `ShouldSendEvent` 인자 변경분 | 같음 |

**동작 주의.** `DecodeId`로 풀리지 않는 채널 ID의 이벤트는 경고 로그를 남기고 전달되지 않는다. 운영 DB는 `SELECT count(*) FROM channels WHERE id !~ '^[a-z0-9]{26}$'`로 근사 확인한다.

**후속 주의.** `0019ecc5`를 도입할 때 `broadcastToConn`으로 다시 추출한다.

---

## 회사 정보 편집 페이지 제거

**upstream**: [`414ca16c`](https://github.com/mattermost/mattermost/commit/414ca16c11b37c3d2156b216e78e5ea83974384a)
(Remove company information edit page, #39518) — 9파일 +5/-842, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `25bae4b8bd`)

**우리 맞춤.** 충돌을 삭제 쪽으로 풀었다. `@mattermost/shared` 링크 코드는 포크 기능이 아니라 Compass UI 제외로 생긴 차이다. upstream 문맥의 `BoardAttributes` import는 들이지 않았다.

**버린 것.**

| 위치 | 버린 내용 |
|---|---|
| `admin_console/billing/company_info_edit.tsx`, `.scss` | 회사 정보 편집 페이지와 라우트 `billing/company_info_edit` |
| `company_info_display.tsx`, `.scss` | 추가·편집 링크. 읽기 전용 표시는 남는다 |
| `mattermost-redux/src/actions/cloud.ts`, `client4.ts` | `updateCloudCustomer`, `updateCloudCustomerAddress` |
| `company_information_free_trial_spec.ts` | Cypress 스펙 |
| `i18n/en.json` | 키 15개. `ko.json`은 sync 마감 때 함께 정리한다 |

**되살릴 조건.** Mattermost Cloud 결제 화면을 복원할 때 upstream `414ca16c^`에서 복원하고 `@mattermost/shared`로 맞춘다.

---

## Cloud 고객 수정 API 제거 — 지운 서버 API 기록

**upstream**: [`a29df1bb`](https://github.com/mattermost/mattermost/commit/a29df1bb0f1988246b920c45235d6146a3abe9ff)
(Remove cloud customer update endpoints, #39519) — 5파일 -258, 2026-11-04 반영(사용자 결정 cherry-pick, 우리 커밋 `21acc13c06`)

**차이 없음.** 그대로 받았다. 사용자 요청으로 지운 내용만 기록한다: `PUT /api/v4/cloud/customer`, `PUT /api/v4/cloud/customer/address`, OpenAPI 문서, `CloudInterface`·`Client4`의 `UpdateCloudCustomer`·`UpdateCloudCustomerAddress`.

**되살릴 조건.** 외부에서 이 API가 필요해지면 upstream `a29df1bb^`에서 복원한다.

---

## Cloud 청구서 API 제거 — 지운 서버 API 기록

**upstream**: [`4df6bbc7`](https://github.com/mattermost/mattermost/commit/4df6bbc764dc5b4e199a6ef0caaa86c9d44c8218)
(Remove unused cloud invoice endpoints, #39523) — 10파일 +19/-298, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `aac5e169f5`)

**우리 맞춤.** `web/params.go` 충돌에서 upstream 문맥의 `ViewId`(제외 기능)는 들이지 않고 `InvoiceId`만 지웠다.

**버린 것.** `GET /api/v4/cloud/subscription/invoices`, `/invoices/{invoice_id}/pdf`와 OpenAPI 문서, `CloudInterface.GetInvoicesForSubscription`·`GetInvoicePDF`, `Client4.GetInvoicesForSubscription`, `Context.RequireInvoiceId`, `Params.InvoiceId`. `model.Invoice`는 Deprecated로 남는다.

**되살릴 조건.** Mattermost Cloud 결제 화면을 복원할 때 upstream `4df6bbc7^`에서 복원한다.

---

## Cloud Starter 빌링 UI 제거

**upstream**: [`b4fb9d16`](https://github.com/mattermost/mattermost/commit/b4fb9d16bd42105e2c4f79c77b6fd327166b883f)
(Remove Cloud Starter billing UI, #39529) — 11파일 +6/-680, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `3c03d2f9db`)

**우리 맞춤.** 충돌을 삭제 쪽으로 풀었다. `announcement_bar_controller.tsx`의 `AUTO_START_TRIAL_MODAL_ENABLED`는 유지했다.

**버린 것.**

| 위치 (`webapp/channels/src/`) | 버린 내용 |
|---|---|
| `components/announcement_bar/cloud_trial_ended_announcement_bar/` | Cloud 체험 종료 배너와 테스트 |
| `admin_console/billing/plan_details/` | Starter 기능 목록, `Cloud Free` 제품명, Starter 배지 분기 |
| `billing_subscriptions/contact_sales_card.tsx` | Starter 전용 문구와 `onUpgradeMattermostCloud` |
| `utils/constants.tsx` | `CLOUD_TRIAL_END_BANNER`, `HIDE` |
| `i18n/en.json` | 키 14개. `ko.json`은 sync 마감 때 함께 정리한다 |

**되살릴 조건.** Mattermost Cloud Starter 플랜 UI를 복원할 때 upstream `b4fb9d16^`에서 복원한다.

---

## 미사용 Cloud 이메일 템플릿 제거

**upstream**: [`7605721b`](https://github.com/mattermost/mattermost/commit/7605721bd7f005b1ad58ba248a7ecddbc2a7c23d)
(Remove unused Cloud email templates, #39517) — 23파일 -5030, 2026-11-04 반영(사용자 결정 cherry-pick, 우리 커밋 `22f8cd442e`)

**우리 맞춤.** 없다. 그대로 적용했다. 삭제한 파일에는 포크 자체 수정이 없고, `server/` Go 코드와 Makefile에서 참조하지 않는다.

**버린 것.**

| 위치 (`server/templates/`) | 버린 내용 |
|---|---|
| `cloud_{7,14,30,45,90}_day_arrears` | 요금 연체 안내 메일 (html·mjml) |
| `cloud_renewal_notification` | 갱신 안내 메일 (html·mjml) |
| `cloud_upgrade_confirmation` | 업그레이드 확인 메일 (html·mjml) |
| `payment_failed_body`, `payment_failed_no_card_body` | 결제 실패 메일 |
| `partials/cloud_*` | 위 메일만 쓰던 조각 6개 |

**되살릴 조건.** Mattermost Cloud 결제 메일을 복원할 때 upstream `7605721b^`에서 복원한다.

---

## 미사용 청구 내역 페이지 제거

**upstream**: [`89f34ef2`](https://github.com/mattermost/mattermost/commit/89f34ef2ad223a5a871ea5a08c8660fa7b1fb10c)
(Remove unused billing history page, #39524) — 25파일 +4/-2019, 2026-11-04 반영(사용자 결정 adapt, 우리 커밋 `43792009fc`)

**우리 맞춤.** 충돌을 삭제 쪽으로 풀었다. `billing_summary.tsx`는 `compass-ui`의 `Button`을 들이지 않고 `buttonClassNames`를 유지했다. `admin_sidebar` 스냅샷은 우리 것을 유지했다. 우리 스냅샷에는 청구 내역 항목이 없다. `en.json`은 삭제 키만 지웠다.

**버린 것.**

| 위치 | 버린 내용 |
|---|---|
| `webapp/channels/src/components/admin_console/billing/` | `billing_history`·`billing_history_modal`·`billing_history_table`·`invoice_user_count`와 테스트·스타일 |
| `billing/billing_summary/` | `InvoiceInfo`, `getPaymentStatus`, 인보이스 뷰 스타일 |
| `components/cloud_invoice_preview/` | 인보이스 미리보기 모달 |
| `admin_definition.tsx` | `billing/billing_history` 라우트 |
| `mattermost-redux` | `getInvoices`, `getCloudInvoices`, 인보이스 액션 타입·reducer 상태 |
| `webapp/platform/client/src/client4.ts` | `getInvoices`, `getInvoicePdfUrl` |
| `e2e-tests/cypress/` | `billing_history_free_trial_spec.ts`, 콘솔 경로 목록의 Billing History 항목 |
| `i18n/en.json` | 키 34개. `ko.json`은 sync 마감 때 함께 정리한다 |

**되살릴 조건.** Mattermost Cloud 결제 화면을 복원할 때 upstream `89f34ef2^`에서 복원한다. 서버 API는 `4df6bbc7`에서 함께 복원해야 한다.

---

## Cloud 파일 저장 한도 제거

**upstream**: [`bd812193`](https://github.com/mattermost/mattermost/commit/bd812193069bde22867f1ea52f2f3185042bc291)
(Remove Cloud file storage limit, #39526) — 27파일 +28/-955, 2026-11-05 반영(사용자 결정 adapt, 우리 커밋 `7c3ace0dc4`)

**우리 맞춤.** 우리가 이미 삭제한 `server/channels/app/migration_test.go`는 삭제를 유지했다. 나머지는 upstream 그대로다.

**버린 것.**

| 위치 (`server/`) | 버린 내용 |
|---|---|
| `channels/jobs/last_accessible_file/` | 스케줄러와 워커 |
| `channels/app/file.go`, `file_helper.go` | `GetLastAccessibleFileTime`, `ComputeLastAccessibleFileTime`, 접근 불가 파일 필터 |
| `channels/app/post.go` | `GetFileInfosForPost`의 `firstInaccessibleFileTime` 반환값 |
| `channels/api4/file.go`, `api/v4/source/files.yaml` | `First-Inaccessible-File-Time` 헤더와 문서 |
| `channels/store/` | `GetUptoNSizeFileTime`(레이어·mock 포함) |
| `i18n/en.json` | 키 2개. `ko.json`은 sync 마감 때 함께 정리한다 |

기존 DB의 `LastAccessibleFileTime` 행과 옛 잡 기록은 지우지 않는다. 읽는 코드가 없다.

**되살릴 조건.** Mattermost Cloud 파일 저장 한도를 복원할 때 upstream `bd812193^`에서 복원한다.

---

## 미사용 보관 파일 UI 제거

**upstream**: [`3c0d58fc`](https://github.com/mattermost/mattermost/commit/3c0d58fcb667e8285e6f3c01e9a4ab04aa044370)
(Remove unused archived file UI, #39532) — 23파일 +120/-635, 2026-11-05 반영(사용자 결정 adapt, 우리 커밋 `505ed20835`)

**우리 맞춤.** `file_preview_modal.tsx`는 자동 병합을 쓰지 않았다. 자동 병합이 upstream의 확대 렌더링까지 끌어와 코드가 겹쳤다. HEAD 판에서 `archived` 분기만 직접 지웠고, `panOffset` 확대 방식은 유지했다.

**안 들인 것.** upstream 문맥에 있던 커서 기준 확대 코드(`translate`, `computeZoomAtCursor`, `prevFileIds`)다. 이 커밋과 무관하며 우리 확대 구현과 다르다.

**버린 것.**

| 위치 | 버린 내용 |
|---|---|
| `webapp/channels/src/components/archived_preview.tsx` | 보관 파일 미리보기 |
| `components/file_attachment/archived_tooltip.tsx` | 보관 파일 툴팁 |
| `file_attachment`, `file_attachment_list`, `file_preview`, `file_preview_modal` | `archived` 분기와 관련 테스트 |
| `webapp/platform/types/src/files.ts` | `FileInfo.archived` |
| `sass/components/_files.scss`, `_post.scss` | 보관 파일 스타일 |
| `e2e-tests/cypress/` | `cloud_upload_files_spec.js` |
| `i18n/en.json` | 키 4개. `ko.json`은 sync 마감 때 함께 정리한다 |

`components/common/hooks/useGetLimits.ts`는 쓰는 곳이 없어지지만 upstream처럼 남겼다.

**되살릴 조건.** Mattermost Cloud 파일 저장 한도를 복원할 때 `bd812193`과 함께 upstream `3c0d58fc^`에서 복원한다.

---

## 미사용 셀프 호스팅 구매 코드 제거

**upstream**: [`f619e1e3`](https://github.com/mattermost/mattermost/commit/f619e1e3e032b535504ec3b058003b42175df69c)
(Remove dead self-serve purchase code, #39528) — 16파일 +18/-252, 2026-11-05 반영(사용자 결정 cherry-pick, 우리 커밋 `ed91832434`)

**우리 맞춤.** 없다. 그대로 적용했다. 삭제한 이름을 포크 고유 코드에서 쓰지 않는다.

**버린 것.**

| 위치 | 버린 내용 |
|---|---|
| `server/channels/api4/hosted_customer.go`, `api/v4/source/cloud.yaml` | `GET /api/v4/hosted_customer/signup_available`와 문서 |
| `server/channels/jobs/hosted_purchase_screening/` | 스케줄러와 워커 |
| `server/channels/app/hosted_customer.go` | `NotifySelfHostedSignupProgress` |
| `server/channels/app/platform/license.go` | `SaveLicense`의 `SystemHostedPurchaseNeedsScreening` 삭제 |
| `server/einterfaces/cloud.go` | `ChangeSubscription`, `GetSelfHostedProducts`, `InvalidateCaches` |
| `server/public/model/client4.go` | `Client4.GetSelfHostedProducts` |
| `server/i18n/en.json` | 키 1개. `ko.json`은 sync 마감 때 함께 정리한다 |

`Client4.InvalidateCaches`는 관리자 캐시 초기화 API로, 이 삭제와 별개이며 남는다.

**되살릴 조건.** 셀프 호스팅 구매 흐름을 복원할 때 upstream `f619e1e3^`에서 복원한다.

---

## 플러그인 KV 접두어 필터링 — 문서 절만 버렸다

**upstream**: [`2b3fb21f`](https://github.com/mattermost/mattermost/commit/2b3fb21fe39e6d8178625aabd8b9176596ad4cf5)
(Add KVListWithOptions for server-side prefix filtering in plugin KV store, #35441) — 29파일 +1030/-16, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** 코드는 수정 없이 받았다. 문서 파일만 뺐다.

**남는 차이.** `KVListWithOptions` 주석은 "Minimum server version: 12.2"이고 501 동작도 "12.2 미만" 기준으로 설명한다. 우리 서버는 12.1.0인데 이 API가 이미 동작한다. 플러그인이 서버 버전으로 지원 여부를 판단하면 우리 서버를 미지원으로 본다. `ListKeys`는 버전을 보지 않고 501 응답으로 판단하므로 영향이 없다. 우리 버전이 12.2에 이르면 차이가 사라진다.

**버린 것.**

| 위치 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `docs/develop/integrate/plugins/components/server/best-practices.md` | 절 추가 +24줄 "How should plugins list key-value store keys with a prefix?" | 접두어 목록은 `KVListWithOptions`나 `ListKeys` + `WithPrefix`로 조회한다. `KVList`로 받아 플러그인에서 거르면 짧은 페이지에서 멈춘 반복문이 키를 놓치고 느리다. 접두어의 `%`·`_`는 글자 그대로 비교한다. `WithChecker`는 페이지 적용 뒤에 돌아 마지막 전 페이지도 짧을 수 있다. 12.2 미만에서 `KVListWithOptions`는 501을 돌려주고 `ListKeys`가 플러그인 쪽 필터링으로 대체한다. 페이지 순회 Go 예제가 함께 있다. | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

## 서버 로그 실시간 보기 — 새 항목 버튼만 Compass를 뺐다

**upstream**: [`4028643a`](https://github.com/mattermost/mattermost/commit/4028643a0abe570b99fd6103c5cb2a25f67a5092)
(Fetch only new server log entries in live tail and highlight them, #39507) — 23파일 +975/-114, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** `log_list.tsx`의 새 항목 버튼을 `btn btn-xs btn-primary` 버튼과 `icon-arrow-*` 아이콘으로 바꿨다. 나머지 기능·리듀서·테스트는 upstream 그대로다.

**버린 것.**

| 위치 | 버린 내용 | 되살릴 조건 |
|---|---|---|
| `log_list.tsx` import | `@mattermost/compass-ui`의 `Button`·`Icon`, `@mattermost/compass-icons`의 화살표·다운로드·새로고침 아이콘 | compass-ui에 라이선스가 붙고 수용을 결정할 때 |
| `log_list.tsx` 새 항목 버튼 | `<Button emphasis='primary' size='x-small' leadingIcon=...>` | 위와 같다 |

## 서버 로그 서버 측 검색 — 안내와 다운로드 버튼을 포크 컴포넌트로 바꿨다

**upstream**: [`d62af319`](https://github.com/mattermost/mattermost/commit/d62af319e868519799ab91a6fa2fc201ddf6a549)
(Search server logs on the server and flag truncated results, #39478) — 30파일 +981/-208, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** 잘림 안내는 `components/section_notice`를 쓴다. 이 컴포넌트에는 `className`과 `description`이 없어서 `LogViewer__notice` div로 감싸고 설명을 children으로 넘겼다. `plain_log_list.tsx`의 다운로드 버튼은 `ExternalLink` + `btn`을 유지하고 문구 ID만 `admin.logs.DownloadLogs`로 바꿨다. 서버 코드와 테스트는 upstream 그대로다.

**버린 것.**

| 위치 | 버린 내용 | 되살릴 조건 |
|---|---|---|
| `log_list.tsx` | `@mattermost/compass-ui`의 `SectionNotice`와 `Button`·`Icon` import | compass-ui에 라이선스가 붙고 수용을 결정할 때 |
| `plain_log_list.tsx` | Compass `Button`으로 감싼 다운로드 버튼 | 위와 같다 |

## 봇 토큰 URL 제거 — 제외한 봇 저장 흐름 대신 add_bot.tsx에 넣었다

**upstream**: [`9535783e`](https://github.com/mattermost/mattermost/commit/9535783ef9d3ab166da83e9ba3b8f7003d6449ca)
(Update bot account confirmation navigation, #39317) — 12파일 +232/-47, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** 봇 생성 뒤 토큰을 `setPendingBotToken`으로 메모리에 두고, 확인 페이지가 `takePendingBotToken`으로 한 번만 꺼낸다. upstream과 달리 `add_bot.tsx`가 저장과 이동을 직접 한다. 토큰이 비었거나 생성에 실패하면 봇 목록으로 간다. 테스트는 upstream 케이스를 포크 구조로 옮겼다. `bot_pending_token.ts`와 Cypress 4개는 upstream 그대로다.

**버린 것.**

| 위치 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `add_bot/bot_attributes.ts` | `getBotCreateRedirectUrl` 인자를 `token`에서 `hasToken`으로 변경 | 리다이렉트 URL에서 `token=`을 빼고, 토큰 유무로만 확인 페이지와 목록을 나눈다. | 봇 속성 계보를 들일 때 |
| `add_bot/bot_attributes.test.ts` | 위 함수 테스트 수정 | 새 인자 형식과 `token=` 없는 URL을 검증한다. | 같다 |
| `add_bot/bot_save_flow.ts` | `saveBotCreate`에서 `setPendingBotToken` 호출 | 토큰이 있을 때만 보관하고 `Boolean(token)`을 리다이렉트에 넘긴다. | 같다 |
| `add_bot/bot_save_flow.test.ts` | 케이스 추가 | 실패·빈 토큰은 보관하지 않고, 최신 봇 ID의 토큰만 남는지 검증한다. 빈 토큰이면 목록과 토큰 경고로 간다. | 같다 |
| `add_bot.test.tsx` | 속성 저장 테스트의 `CONFIRM_URL`과 대기 방식 수정 | `attributes` describe와 `bot_warnings` 쿼리 검증 전체가 포크에 없다. | 같다 |
| `confirm_integration.tsx` 문맥 | `BotCreateWarnings` 상태·배너·`bot_warnings` 쿼리 정리 | 이 커밋의 변경이 아니라 충돌 문맥에 있던 코드다. 봇 저장 경고 배너를 표시한다. | 같다 |
| `confirm_integration.test.tsx` | `bot create warnings` describe | 경고 배너와 URL 정리 테스트에 토큰 시드를 넣는다. 토큰 케이스만 `bot token` describe로 옮겼다. | 같다 |

## 서버 로그 사용자 지정 기간 — Compass 토큰을 고정 값으로 바꿨다

**upstream**: [`47b81751`](https://github.com/mattermost/mattermost/commit/47b81751a4e5c402aa61523e51ecbcf1f33bbfda)
(Add a custom from/to time range to the Server Logs viewer, #39509) — 15파일 +793/-58, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** `custom_range_modal.scss`의 `--spacing-l`·`--spacing-xs`·`--font-size-100`·`--line-height-100`·`--font-weight-semibold`는 포크에 정의가 없다. 각각 16px·4px·12px·16px·600으로 바꿨다. 값은 근사치이며 브라우저에서 확인하지 않았다. 나머지 코드는 upstream 그대로다.

**버린 것.**

| 위치 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/administration-guide/configure/reporting-configuration-settings.mdx` | 1줄 추가 | v12.2부터 **Duration > Custom range…**로 시작·종료 일시 사이의 구조화 로그를 볼 수 있고, 이때 실시간 보기는 쓸 수 없다. | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |
| `custom_range_modal.scss` | Compass 토큰 사용 | 위 다섯 토큰 참조 | compass-ui에 라이선스가 붙고 수용을 결정할 때 |

## Cloud Starter 조건 제거 — 포크에 없는 파일과 항목만 뺐다

**upstream**: [`5a9a4dff`](https://github.com/mattermost/mattermost/commit/5a9a4dff1085a476f82621367b9ee63484e38f26)
(Remove unused Cloud Starter conditions, #39531) — 28파일 +72/-406, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** `admin_definition.tsx`에서는 `OpenIDCustomFeatureDiscovery` 항목만 지웠다. `en.json`은 포크에 있는 키 3개만 지웠다. 나머지는 upstream 그대로다.

**버린 것.**

| 위치 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `global_header/left_controls/switch_product_menu/switch_product_cloud_trial_menuitem.tsx` | Cloud Starter 분기 제거 | 무료 체험 구독일 때만 메뉴 항목을 표시하고, 요금제 안내 클릭과 `noFreeTrial` 문구를 없앤다. | 제품 전환 메뉴 계보를 들일 때 |
| 같은 경로 `switch_product_cloud_trial_menuitem.test.tsx` | 위 동작에 맞춰 수정 | Starter 관련 렌더링 검증을 뺀다. | 같다 |
| 같은 경로 `switch_product_user_groups_menuitem.tsx` | `isCloudStarterFree` 제거 | Starter 판정을 자체 호스팅 Starter로만 한다. | 같다 |
| `admin_definition.tsx` 문맥 | `OpenIdSettings.AdditionalScopes`, `OpenIdSettings.CustomProfileAttributes` 항목 | 이 커밋이 조건을 지운 대상이다. 포크에 없는 항목이라 들이지 않았다. | 해당 OpenID 기능을 들일 때 |
| `en.json` | `globalHeader.productSwitcherMenu.trialMenuItem.noFreeTrial.*` 삭제 | 포크에 없는 키다. 문맥의 다른 `productSwitcherMenu` 키도 들이지 않았다. | 제품 전환 메뉴 계보를 들일 때 |

## recap 인용·프롬프트 강화 — 사용자 지시 블록을 뺐다

**upstream**: [`5f2ab3e2`](https://github.com/mattermost/mattermost/commit/5f2ab3e2292d1721d61ec5f96b83b481a3bed03e)
(Adjust recap citation and post-history handling, #38204) — 6파일 +439/-28, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** 포크 `SummarizePosts`에 대화 구분 표시, 시스템 메시지로 옮긴 형식 규칙, `sanitizePermalinkCitations`를 넣었다. 삭제 게시물 제외와 웹앱 `parsePermalink`는 upstream 그대로다. `recap_test.go`에는 upstream 판과 같게 `strings` import를 더했다.

**버린 것.**

| 위치 | upstream 코드 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `summarization.go` | `customInstructionsBlock` | 지시문을 다듬어 `\nAdditional user instructions:\n%s\n` 블록을 만들어 사용자 프롬프트 끝에 붙인다. 비어 있으면 붙이지 않는다. | Scheduled Recaps 계보(`25f3a75c`)를 들일 때 |
| `summarization.go` | `SummarizePostsWithInstructions` 시그니처 | 이 커밋이 고친 대상 함수다. 포크 `SummarizePosts`에는 `customInstructions` 인자가 없다. | 같다 |
| `summarization_test.go` | `custom instructions are included in prompt` 테스트 | `Focus on launch risks`를 넘겨 두 번째 메시지에 `Additional user instructions:`와 지시문이 들어가는지 검증한다. | 같다 |

## 대량 채널 삭제 색인 안내 — docs/main 4파일을 버렸다

**upstream**: [`ad8460ad`](https://github.com/mattermost/mattermost/commit/ad8460ad4d1d81c47d5d64a996dba7af8f870180)
(Document turning off Elasticsearch indexing before large bulk channel deletes, #39547) — 7파일 +35/-2, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** `api/v4/source/channels.yaml`, `mmctl channel delete` 도움말, `mmctl_channel_delete.rst`는 upstream 그대로다. 안내의 `docs.mattermost.com` 링크도 그대로 뒀다.

**버린 것.**

| 위치 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/.../environment-configuration-settings.mdx` | 경고 추가 | 영구 삭제는 멤버마다 재색인해 약 100,000 멤버십에서 메모리를 고갈시킬 수 있다. 색인을 끄고 클러스터는 유지한 채 삭제한 뒤, 다시 켜고 전체 색인한다. 꺼 둔 동안 삭제한 채널의 문서는 색인에 남을 수 있지만 일반 검색은 DB를 거쳐 걸러 낸다. | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |
| `docs/main/.../user-management-configuration-settings.mdx` | 삭제 안내 수정 | 삭제 안내에 색인 절차 링크를 더한다. | 같다 |
| `docs/main/.../mmctl-command-line-tool.mdx` | 경고 추가 | 위와 같은 절차를 `mmctl channel delete` 항목에 적는다. | 같다 |
| `docs/main/deployment-guide/scale/enterprise-search.mdx` | 경고 추가 | 대량 삭제 전 색인을 끄라고 안내한다. | 같다 |

## 로그인 전 플러그인 노출 제한 — 문서와 업그레이드 스펙을 버렸다

**upstream**: [`e8c7307f`](https://github.com/mattermost/mattermost/commit/e8c7307f42a870a545f07fcd68aaff81f1e68346)
(Restrict unauthenticated webapp plugin manifests to pre-auth plugins, #39433) — 35파일 +2398/-142, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** `plugin_management.test.tsx.snap`은 upstream의 Compass 라디오 클래스가 포크 마크업과 달라 재생성했다. 기존 스냅샷 줄은 바뀌지 않았고 새 설정 행만 늘었다. `plugin_management.ts` POM에는 토글 locator와 `saveButton`만 넣었다. 나머지 서버·웹앱 코드는 upstream 그대로다.

**버린 것.**

| 위치 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `docs/develop/integrate/plugins/components/webapp/index.md` | 절 추가 | `webapp.pre_auth`로 로그인 전 로드를 선언하는 방법과 매니페스트 예시. **Restrict Plugins Available Before Login**이 켜지면 표시한 플러그인만 비로그인 사용자에게 간다. v12.2부터다. | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |
| `docs/main/administration-guide/configure/plugins-configuration-settings.mdx` | 설정 항목 추가 | 새 설정의 true/false 의미, 새 설치 기본 true, config 경로 `PluginSettings.RestrictUnauthenticatedWebappPlugins`. | 같다 |
| `e2e-tests/playwright/upgrade-specs/` 3파일 | 업그레이드 검증 추가 | 기존 설치를 올리면 설정이 false로 유지되어 비로그인 플러그인 목록이 그대로인지 확인한다. | 롤링 업그레이드 계보(`fe9a36e8`)를 들일 때 |
| `migrations.go` 키 목록 문맥 | `managedCategory*`·`boardsProperty*`·`cpaToGlobalAttributes*` 키 | 이 커밋의 변경이 아니라 문맥이다. 포크에 없는 키라 들이지 않았다. | 해당 계보를 들일 때 |
| `migrations.go` 함수 문맥 | `systemCallerContext` | 이 커밋의 변경이 아니라 `3525e8fa`(#39081)가 넣은 문맥이다. 호출하는 Boards·Session Attributes·Managed Category 마이그레이션이 포크에 없어 미사용 lint 오류가 났고, 후속 커밋으로 지웠다. 설정 마이그레이션이 property 필드를 쓰고 읽을 때 호출자 ID를 담은 컨텍스트를 만드는 함수다. | 해당 계보를 들일 때 |
| `e2e-tests/playwright/lib/src/index.ts`·`server/index.ts` 문맥 | `upgradeServerImage`·`saveUpgradePhaseLogs`·`ensureDemoPlugin`·`defaultEnabledPluginIds`·`disableUnexpectedPlugins` export | 위와 같다. 새 웹앱 플러그인 헬퍼 export만 넣었다. | 같다 |
| `plugin_management.ts` POM 문맥 | `pluginFileInput`, `uploadButton` | 이번 스펙에 쓰지 않아 들이지 않았다. | 플러그인 업로드 스펙을 들일 때 |

## 웹소켓 재연결 실패 원인 보고 — docs/main 메트릭 문서를 버렸다

**upstream**: [`8824cd2f`](https://github.com/mattermost/mattermost/commit/8824cd2f9957a8e09a23342fb782242934f3e9c3)
(Report why websocket reconnects fail to resume, #39388) — 12파일 +1086/-42, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** 서버 코드, 테스트, mock, Grafana 대시보드는 upstream 그대로다.

**버린 것.**

| 위치 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/administration-guide/scale/performance-monitoring-metrics.mdx` | 메트릭 설명 추가·수정 | `mattermost_websocket_reconnect_failures_total`은 이전 연결을 잇지 못해 새 연결과 재동기화가 필요한 재연결 수다. 레이블은 `origin_client`, `disconnect_err_code`, `reason`, `is_remote`다. `reason`은 `old_conn_still_open`(이전 연결이 아직 열림), `missed_events_evicted`(놓친 이벤트가 버퍼에서 사라짐), `conn_not_found`(어느 노드에도 없음), `cluster_lookup_failed`(다른 노드 조회 실패)다. `is_remote`는 이전 연결이 다른 노드에 있었으면 `true`다. `mattermost_websocket_reconnects_total`의 레이블은 `origin_client`, `disconnect_err_code`, `type`이고, `success`·`lossless`는 이벤트 손실 없이 이어졌다는 뜻, `failure`는 잇지 못했다는 뜻이다. | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

## 지원 Chrome·Edge 최소 버전 표기 — docs/main 요구 사항 문서를 버렸다

**upstream**: [`18c8573a`](https://github.com/mattermost/mattermost/commit/18c8573aa970b88edc29036ea6cb6cf876fff7dc)
(Update minimum supported Chrome and Edge versions to 156+, #39641) — 2파일 +8/-8, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** `server/i18n/en.json`의 `web.error.unsupported_browser.min_browser_version.chrome`·`.edge`는 upstream 그대로 `Version 156+`다. `ko.json`은 `버전 144+`로 뒤처져 있고 이번에 고치지 않았다.

**버린 것.**

| 위치 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/deployment-guide/software-hardware-requirements.mdx` | 지원 표 수정 | PC 웹의 Chrome·Edge를 v150+에서 v156+로, 모바일 웹의 iOS·Android Chrome을 150+에서 156+로 올린다. | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |

## 팀당 최대 사용자·채널 수 0 허용 — 없는 Space·속성 문맥을 뺐다

**upstream**: [`c57388e7`](https://github.com/mattermost/mattermost/commit/c57388e7c1a7751f3b2197766b4da22302362f7f)
([MM-71123] Allow 0 (unlimited) for MaxUsersPerTeam and MaxChannelsPerTeam, #39110) — 14파일 +190/-55, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** 기본값 변경(50·2000 → 0)을 포함해 나머지는 upstream 그대로다.

**버린 것.** 모두 이 커밋의 변경이 아니라 문맥이다.

| 위치 | upstream 코드 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `sqlstore/channel_store.go` `saveChannelT` | `channel.Type != model.ChannelTypeSpace` 조건과 "Space channels are exempt" 주석 | Space 채널은 팀당 채널 수 제한에서 빠진다. 포크에 Space 채널이 없어 `maxChannelsPerTeam > 0`만 바꿨다. | Space 채널 계보를 들일 때 |
| `model/config.go` `TeamSettings` | `EnableChannelCategorySorting` 필드 | 포크에 없는 필드라 주석 변경만 받았다. | 해당 설정 계보를 들일 때 |
| `app/channel_test.go` | `TestCreateChannelWithUserIgnoresRequiredAttributesWithNoValues` | 필수 채널 속성은 api4 핸들러에서만 강제하고 앱 계층 호출은 값 없이 통과한다는 테스트다. | 채널 속성 계보를 들일 때 |
| `app/channel_test.go` | `TestCreateChannelSpaceRequiresEnableDocs` | `EnableDocs`가 꺼지면 Space 채널 생성을 막고, `CreateChannelWithUser`는 Space 채널을 거부한다는 테스트다. | Space 채널 계보를 들일 때 |

## 안 읽은 채널까지 접는 사이드바 설정 — docs/main과 Boards 문맥을 버렸다

**upstream**: [`71bd2fb0`](https://github.com/mattermost/mattermost/commit/71bd2fb039327802ddeb2a1f157d7217860f9df1)
([GH-39438] Add a setting to fully collapse sidebar categories with unread channels, #39439) — 17파일 +1172/-6, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** `selectors/views/channel_sidebar.ts`에서 새 selector와 접힘 조건만 받았다. 나머지 코드, 테스트, 스냅샷, Playwright 스펙은 upstream 그대로다.

**버린 것.**

| 위치 | upstream 변경 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `docs/main/end-user-guide/preferences/customize-your-channel-sidebar.mdx` | 문장 수정 | 접은 카테고리에 안 읽은 채널이 남는 동작은 설정으로 바꿀 수 있다고 알린다. | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |
| `docs/main/end-user-guide/preferences/manage-your-display-options.mdx` | 절 추가 | Settings > Display의 새 설정을 설명한다. 기본은 꺼짐이고, 켜면 접은 카테고리의 안 읽은 채널과 멘션 채널까지 숨기며 현재 채널만 남는다. 모바일 앱에는 이 설정이 없어 접어도 안 읽은 채널이 보인다. | 같다 |
| `channel_sidebar.ts` 문맥 | `getProductRailFilter`, `getBoardChannelIds`, `filterChannelIdsForSection` | 이 커밋의 변경이 아니다. 제품 레일의 Boards 구분 selector로, 포크에 없다. | Integrated Boards 계보(`48f2fd08`)를 들일 때 |

## 코드 블록 구문 강조 처리 — 마크다운 토글 코드와 테스트를 뺐다

**upstream**: [`06ab8d2c`](https://github.com/mattermost/mattermost/commit/06ab8d2cffe974ec1595224681e34c360110cb0e)
(MM-69951: Update code block syntax highlighting handling, #38680) — 8파일 +829/-44, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** `syntax_highlighting.tsx`, `code_block.tsx`, 대형 입력 테스트, `message_channel` 헬퍼는 upstream 그대로다. `code_preview.tsx`에는 취소 처리와 제목 변경만 포크 구조에 맞춰 넣었다. 포크의 미리보기는 upstream과 달리 언어 라벨을 항상 그린다.

**버린 것.** `markdown-preview-toggle`(`36ebc1f6` #39378)을 구현할 때 다시 맞춘다. **2026-11-09 spec 032에서 아래 표의 세 항목을 모두 되살렸다**(`code_preview.tsx`·`code_preview.test.tsx`·`code_block.test.tsx`는 `upstream/master` 판과 같고, 포크 차이는 `LoadingSpinner size='24'` 한 줄뿐이다 — "Markdown 미리보기·코드 전환" 절 참조).

| 위치 | upstream 코드 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `code_preview.tsx` | `isMarkdownFile`, `canToggleMarkdownPreview`, 렌더링 분기, `code-preview--fixed-size` 클래스 | 마크다운 파일은 두 보기 모두 고정 크기 상자를 쓰고 라벨을 그리지 않으며, 렌더링 보기면 `Markdown`으로 그린다. 문맥이지 이 커밋의 변경이 아니다. | 토글 구현 때 |
| `code_preview.test.tsx` | `components/CodePreview markdown files` describe 전체(8건) | 원본 보기 강조, 렌더링 보기, 보기 전환 시 재요청 없음, 모바일은 원본, 고정 크기 상자, `canToggleMarkdownPreview` 판정을 확인한다. | 토글 구현 때 |
| `code_block.test.tsx` | `ToggleableCodeBlock`, `markdown code blocks` describe 전체 | 마크다운 블록의 토글 표시, 저장한 보기 유지, 복사 시 원본 유지, 검색 결과에서 렌더링 금지, 중첩 토글 금지를 확인한다. | 토글 구현 때 |

## 최신 마이너 버전 12.2.0 — Compass와 앞선 의존성 문맥을 뺐다

**upstream**: [`bc15e733`](https://github.com/mattermost/mattermost/commit/bc15e733bd58e9e08c2aa04a1bc123c7821856c1)
(Update latest minor version to 12.2.0, #39729) — 8파일 +29/-28, 2026-11-05 반영(사용자 결정 adapt)

**우리 맞춤.** 파일별 변경 줄 수는 upstream과 같다. `package-lock.json`은 `npm install`로 재생성하지 않고 워크스페이스 버전과 `@mattermost/{client,shared,types}` 줄만 고쳤다.

**버린 것.** 모두 이 커밋의 변경이 아니라 충돌 구간의 문맥이다.

| 위치 | upstream 값 | 포크 값 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/package.json`·lock | `@mattermost/compass-ui` 0.1.0-alpha.25 | 없음(라이선스 문제로 제외) | Compass 제외를 풀 때 |
| `webapp/channels/package.json`·lock | `@mattermost/desktop-api` 6.3.0-2 | 6.2.0-1 | 해당 의존성 커밋을 들일 때 |
| `webapp/platform/components/package.json`·lock | `@babel/runtime-corejs3` ^7.29.10, `compass-icons` 0.1.64, `classnames` ^2.5.1, `compass-ui` | ^7.17.8, 0.1.61, ^2.3.1, 없음 | `4ca793bd` 등 의존성 갱신을 들일 때 |

## 2026-11-05 sync에서 지운 `ko.json` 번역

upstream이 `en.json`에서 지운 키를 `ko.json`에서도 지웠다. 고아 키는 `npm run i18n-check-empty`를 막는다. 코드 참조가 없음을 확인했다. 기능을 되살릴 때 아래 번역을 다시 쓴다.

대상 커밋은 `414ca16c`, `b4fb9d16`, `89f34ef2`, `bd812193`, `3c0d58fc`, `f619e1e3`이다.

### `webapp/channels/src/i18n/ko.json` (67개)

| 키 | 번역 |
|---|---|
| `admin.billing.company_info.add` | 회사 정보 추가 |
| `admin.billing.company_info.address` | 주소 |
| `admin.billing.company_info.address_2` | 주소 2 |
| `admin.billing.company_info.billingAddress` | 결제 주소 |
| `admin.billing.company_info.city` | 도시명 |
| `admin.billing.company_info.companyName` | 조직명 |
| `admin.billing.company_info.numEmployees` | 조직원의 수 (선택) |
| `admin.billing.company_info.zipcode` | 우편번호 |
| `admin.billing.company_info_display.provideDetails` | 회사명과 주소를 입력하세요 |
| `admin.billing.company_info_edit.cancel` | 취소 |
| `admin.billing.company_info_edit.companyDetails` | 회사 상세 정보 |
| `admin.billing.company_info_edit.company_address` | 회사 주소 |
| `admin.billing.company_info_edit.sameAsBillingAddress` | 청구 주소와 동일 |
| `admin.billing.company_info_edit.save` | 정보 저장 |
| `admin.billing.company_info_edit.title` | 회사 정보 수정 |
| `admin.billing.history.allPaymentsShowHere` | 모든 월별 결제 금액이 여기에 표시됩니다 |
| `admin.billing.history.date` | 날짜 |
| `admin.billing.history.description` | 설명 |
| `admin.billing.history.fractionalAndRatedSeats` | {fractionalSeats} 미터식 좌석, {fullSeats} 전액 요금 좌석, {partialSeats} 부분 유료 좌석 |
| `admin.billing.history.fractionalSeats` | {fractionalSeats} 좌석 |
| `admin.billing.history.noBillingHistory` | 앞으로, 이곳에 결제내역이 표시됩니다. |
| `admin.billing.history.onPremSeats` | {num} 좌석 |
| `admin.billing.history.pageInfo` | 전체 {totalRecords} 중 {startRecord} - {endRecord} |
| `admin.billing.history.paid` | 구매 완료 |
| `admin.billing.history.paymentFailed` | 결제 실패 |
| `admin.billing.history.pending` | 보류 중 |
| `admin.billing.history.seatsAndRates` | {fullSeats} 전액 요금 좌석, {partialSeats} 부분 유료 좌석 |
| `admin.billing.history.seeHowBillingWorks` | 청구 방식 보기 |
| `admin.billing.history.status` | 상태 |
| `admin.billing.history.title` | 결제 내역 |
| `admin.billing.history.total` | 합계 |
| `admin.billing.history.transactions` | 거래 내역 |
| `admin.billing.subscription.invoice.next` | 다음 인보이스 |
| `admin.billing.subscription.planDetails.features.groupAndOneToOneMessaging` | 그룹 및 일대일 메시징, 파일 공유 및 검색 |
| `admin.billing.subscription.planDetails.features.incidentCollaboration` | 공동작업 |
| `admin.billing.subscription.planDetails.features.limitedFileStorage` | {limit} 파일 저장소로 제한 |
| `admin.billing.subscription.planDetails.features.limitedMessageHistory` | {limit} 메시지의 메시지 기록으로 제한됨 |
| `admin.billing.subscription.planDetails.features.mfa` | 다중 인증(MFA) |
| `admin.billing.subscription.planDetails.features.multilanguage` | 다국어 번역 |
| `admin.billing.subscription.planDetails.features.unlimitedUsers` | 무제한 사용자 |
| `admin.billing.subscription.planDetails.features.unlimittedUsersAndMessagingHistory` | 무제한 사용자 및 메시지 기록 |
| `admin.billing.subscription.planDetails.productName.cloudFree` | 클라우드 무료 |
| `admin.billing.subscription.privateCloudCard.cloudFree.description` | 게스트 계정, Office365 제품군 통합, GitLab SSO 및 고급 권한으로 프로세스를 최적화하세요. |
| `admin.billing.subscription.privateCloudCard.cloudFree.title` | Cloud Professional로 업그레이드 |
| `admin.billing.subscription.privateCloudCard.upgradeNow` | 지금 업그레이드 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.monthlyFlatFee` | 월 정액 요금 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.paid` | 지불 완료 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.partialCharges` | 부분 청구 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.seatCount` |  x {seats} 좌석 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.seatCountPartial` | {seats} 좌석 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.seeBillingHistory` | 결제 내역보기 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.taxes` | 세금 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.title` | 마지막 인보이스 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.total` | 합계 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.viewInvoice` | 청구서 보기 |
| `admin.billing.subscriptions.billing_summary.lastInvoice.whatArePartialCharges` | 부분 청구 란 무엇입니까? |
| `admin.billing.subscriptions.billing_summary.lastInvoice.whatArePartialCharges.message` | 해당 월의 전체 기간 동안 활성화되지 않은 사용자에게는 매월 비율에 따라 요금이 청구됩니다. |
| `admin.billing.subscriptions.billing_summary.upcomingInvoice.has_more_line_items` | 외 {count}개 항목 |
| `admin.sidebar.billing_history` | 결제 내역 |
| `cloud.invoice_pdf_preview.download` | 기록을 위해 이 페이지를 <downloadLink>다운로드</downloadLink>하세요 |
| `cloud_billing_history_modal.title` | 청구서 |
| `free.banner.downgraded` | 워크스페이스에 제한이 적용되었으며 일부 데이터가 보관되었습니다 |
| `more.details` | 세부사항 |
| `workspace_limits.archived_file.archived` | 이 파일은 보관되었습니다 |
| `workspace_limits.archived_file.archived_compact` | (보관됨) |
| `workspace_limits.archived_file.tooltip_description` | 워크스페이스가 파일 저장소 제한인 {storageLimit}에 도달했습니다. 다시 보려면 유료 요금제로 업그레이드하세요 |
| `workspace_limits.archived_file.tooltip_title` | 업그레이드하여 이 파일 보관 해제하기 |

### `server/i18n/ko.json` (3개)

| 키 | 번역 |
|---|---|
| `api.server.hosted_signup_unavailable.error` | 자체 호스팅 가입을 위한 포탈을 사용할 수 없습니다. |
| `app.file.cloud.get.app_error` | 클라우드 플랜의 한도를 초과하여 파일을 가져올 수 없습니다. |
| `app.last_accessible_file.app_error` | 마지막 접근 가능한 파일을 가져오는 중 오류가 발생했습니다. |

## 2026-11-05 두 번째 sync에서 지운 `ko.json` 번역

upstream `4028643a` 다음 로그 뷰어 커밋(#39478)과 Cloud Starter 정리(#39531)가 `en.json`에서 지운 키다. CI의 orphaned 검사를 통과하려고 `ko.json`에서도 지웠다. 같은 키를 되살릴 때 아래 번역을 쓴다.

### `webapp/channels/src/i18n/ko.json` (8개)

| 키 | 번역 |
|---|---|
| `admin.logs.copiedLine` | 복사했습니다! |
| `admin.logs.download` | 다운로드 |
| `admin.logs.plain.loading` | 로그 불러오는 중 |
| `admin.logs.reload` | 다시 로드 |
| `admin.logs.showingMatching` | 필터와 일치하는 항목 {matches, number}개 중 {start, number} - {end, number} 표시 중(전체 {total, number}개) |
| `admin.openid_custom_feature_discovery.copy` | Apple, Okta, OneLogin 등 OIDC 사양을 지원하는 모든 서비스와 인증 및 SSO(Single Sign-On)를 위해 OpenID Connect를 사용하세요. |
| `admin.openid_custom_feature_discovery.title` | OKR.BEST Professional과 OpenID Connect 통합하기 |
| `menu.cloudFree.postTrial.tryEnterprise` | 제한 없는 플랜과 고급 보안 기능에 관심이 있으신가요? <openModalLink>플랜 보기</openModalLink> |

## 메시지 선택 영역 인용 — Lexical 입력창에 인용 삽입을 새로 만들었다

**upstream**: [`caaec8cd`](https://github.com/mattermost/mattermost/commit/caaec8cda5e34866ccb2f7a4eb93e9dee585601c)
(Add a button to quote text selected in a message, #39237) — 27파일 +2013, 2026-11-09 반영(spec 032, 커밋 `ae761f9357`)

**우리 맞춤.** 인용 버튼, 선택 판정, `quote.ts`, draft 상태(`pendingQuote`), 셀렉터, turndown 멘션 규칙은 upstream 그대로다. upstream은 인용문을 TipTap(`WysiwygEditorHandle.appendQuote`)이나 Textbox(draft 메시지 교체)에 넣는다. 포크 입력창은 Lexical 하나뿐이라 아래를 새로 만들었다.

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `lexical_editor/lexical_text_editor.tsx` | (없음) `WysiwygEditorHandle.appendQuote` | `LexicalTextEditorHandle.appendQuote` — 인용 블록 + 빈 문단, 커서는 빈 문단 | 포크가 Lexical을 쓰는 동안 유지 |
| `lexical_editor/nodes/quoted_markdown_text_node.ts`(신규) | (없음) | 인용한 Markdown을 담는 `TextNode`. 일반 텍스트는 Lexical 0.40이 `*`·`_`·백틱을 이스케이프하므로 이 노드는 text-match transformer `QUOTED_MARKDOWN_TEXT`로 원문 그대로 내보낸다 | 같음 |
| `lexical_editor/config/markdown_transformers.ts` | (없음) | 기본 `QUOTE` 대신 `CHANNELS_QUOTE` — 인용 안 빈 줄을 `> ` 대신 `>`로 내보낸다(upstream `formatQuote`와 같게). 사용자가 직접 친 인용에도 적용된다. 렌더링 결과는 같다 | 같음 |
| `advanced_text_editor/use_pending_quote.tsx` | `wysiwygRef: RefObject<WysiwygEditorHandle>` | 타입만 `QuotableEditorHandle = Pick<LexicalTextEditorHandle, 'appendQuote'>`. 본문·시그니처·Textbox 분기는 그대로(다음 sync 충돌을 줄이려고) | upstream이 이 훅을 바꾸면 타입 줄만 다시 맞춘다 |
| `advanced_text_editor/advanced_text_editor.tsx` | `usePendingQuote(…, textboxRef, wysiwygRef)` | `usePendingQuote(…, noTextboxRef, lexicalEditorRef)` — Textbox가 없으니 비어 있는 ref | 같음 |
| `advanced_text_editor.test.tsx` 인용 3건 | `getByTestId('post_textbox')` + `toHaveValue('…> …')` | id로 찾고 인용 블록(`.markdown__quote`)·텍스트로 단언, Lexical microtask를 `await act`로 기다림 | 포크 입력창에 `data-testid`·textarea 값이 생기면 |

**같음의 기준.** 전송 Markdown이 upstream `appendQuoteToMessage(기존, 선택)`과 같다. 끝 공백·끝 빈 줄만 다르다(upstream이 커서 줄로 붙이는 `\n\n`). `lexical_editor/utils/append_quote.test.ts` 7경우와 실주행(spec 032 evidence/us1.md)이 확인한다.

**버린 것.**

| 위치 | 내용 | 되살릴 조건 |
|---|---|---|
| `wysiwyg_editor/wysiwyg_editor.tsx`, `wysiwyg_editor_interactions.test.tsx` | TipTap `appendQuote`와 그 테스트 | TipTap 작성기(제외한 0fa2713b 계보)를 들일 때 |
| `e2e-tests/playwright/.../wysiwyg_editor/quote_selection.spec.ts` | TipTap 인용 e2e | 같음 |
| 충돌 문맥 | `advanced_text_editor.test.tsx`의 `composer placeholder` describe, `types/store/views.ts`의 `ProductRailSection`·`ProductRailTab` | 해당 계보를 들일 때 |

**판정에서 뺀 것.** `e2e-tests/playwright/.../messaging/quote_selection.spec.ts`·`_helpers.ts`는 들였지만 돌리지 않는다. `post_textbox` testid의 `toHaveValue`를 단언하는데 포크 Lexical 입력창에는 그 testid가 없다(메모리 playwright-e2e-fork-gaps).

## Markdown 미리보기·코드 전환 — compass-ui를 대체 컴포넌트로 바꿨다

**upstream**: [`36ebc1f6`](https://github.com/mattermost/mattermost/commit/36ebc1f6fc024e0c15d24e5dd925f7daf2ce88ad)
(Add Preview/Code toggle for Markdown file previews and code blocks, #39378) — 49파일 +2096/-211, 2026-11-09 반영(spec 032, 커밋 `7daa28e350`·`48c03eee81`)

**우리 맞춤.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `components/compass_shim/`(신규) | `@mattermost/compass-ui` `IconButton`·`Icon` | 같은 이름·props(`size`·`padding`·`style`·`asChild`)의 대체 컴포넌트. 클래스 `compass-shim-icon-button--*`. 포크에 없는 Compass 토큰 `--duration-moderate`·`--ease-transition`을 `:root`에 정의 | compass-ui 수용 시 import 경로를 되돌리고 이 디렉터리를 지운다 |
| `copy_button.tsx`, `file_preview_modal_main_actions.tsx`, `file_preview_modal_main_nav.tsx`, `markdown_view_toggle.tsx` | compass-ui import | import 경로만 `components/compass_shim/...` | 같음 |
| `channels/eslint.config.mjs` | `react/style-prop-object` allow `['Timestamp', 'IconButton']` | 같게 맞췄다(포크는 `['Timestamp']`였다) | — |
| `file_preview_modal.tsx` | 상태에 `translate`·`isDragging`, `getDefaultScaleForFile`(upstream 확대·이동 계보) | 포크 `fitScale`·`panOffset`·`fileIdentities`를 유지하고 `content: {fileId, text} \| null`만 얹었다 | upstream 확대·이동 계보를 들일 때 |
| `file_preview_modal.test.tsx` | `drops the loaded content…`가 `fileId: 'f:a'` | 포크 `getFileIdentity` 형식 `id:a`로, 포크 `renderModal` 헬퍼로 옮겼다 | 같음 |
| `file_preview_modal_header`·`file_preview_modal_main_nav` 스냅샷 | compass-ui 해시 클래스·`Icon` DOM | 대체 컴포넌트로 재생성(버튼 클래스·아이콘 감싸기만 다름) | compass-ui 수용 시 upstream 스냅샷으로 |
| `code_preview.tsx` | `<LoadingSpinner size='24'/>` | `<LoadingSpinner/>`(#39035 Compass 계보 제외, 포크 컴포넌트에 `size` 없음) | #39035를 들일 때 |

**버린 것.**

| 위치 | 내용 | 되살릴 조건 |
|---|---|---|
| `docs/main/end-user-guide/collaborate/format-messages.mdx`, `share-files-in-messages.mdx` | 사용자 안내 문서에 미리보기·코드 전환 설명 추가 | 2026-11-11 문서 사이트 계보 복원에서 되살렸다(`Upstream-docs` 커밋) |
| 충돌 문맥 | `file_preview_modal.test.tsx`의 `seeds default scale/translate…`(upstream 확대·이동 계보) | 그 계보를 들일 때 |


## 플러그인 Channel Info·북마크 메뉴 항목 — 충돌 문맥의 제외 계보 코드를 뺐다

**upstream**: [`1a518841`](https://github.com/mattermost/mattermost/commit/1a518841fb48410b0b5e2fcdd9ab892e962aaa17)
(Let plugins add Channel Info and bookmark menu items, #39613) — 11파일 +489/-8, 2026-11-09 sync 반영

이 커밋이 추가한 `registerChannelInfoMenuAction`·`registerChannelBookmarksMenuAction`, 선택자, 리듀서 슬롯, 타입, 메뉴 렌더링, 테스트는 한 줄도 빼지 않았다. 변경 줄 비교에서 upstream과 다른 곳은 아래 두 곳뿐이다. 소비처는 Agents 플러그인(`mattermost-ai`)의 Channel artifacts다. 우리 Agents 포크(`okrbest-plugin-agents`)가 이 기능을 들일 때 호스트 쪽 훅이 이미 준비되어 있다.

**우리 맞춤.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `selectors/plugins.test.ts` import | `ChannelSettingsTabComponent` 포함 | 뺐다. 포크 `types/store/plugins`에 그 타입이 없다 | `4255e314`(#35591)를 들일 때 |
| `channel_header_menu/menu_items/channel_bookmarks_submenu.test.tsx`(신규) | `getByText('Bookmarks Bar')`로 서브메뉴를 연다 | `getByText('Bookmarks')`. 포크 `d913a70cf8`이 서브메뉴 레이블을 "Bookmarks"로 통일했다 | 포크가 upstream 레이블로 돌아갈 때 |

**버린 것.** 모두 3-way 충돌의 theirs 쪽에 문맥으로 끼어든 코드다. 이 커밋이 바꾼 줄이 아니다.

| 위치 | 내용 | 출처(제외한 계보) | 되살릴 조건 |
|---|---|---|---|
| `plugins/registry.ts` | `registerChannelSettingsTab` 메서드 전체 | `4255e314` Support pluggable channel settings tabs (#35591) | `4255e314`를 들일 때(ledger 재검토 조건: 번들 플러그인이 이 훅을 쓰기 시작할 때) |
| `selectors/plugins.ts` | `getChannelSettingsTabs` 선택자 | 같음 | 같음 |
| `selectors/plugins.test.ts` | `describe('getChannelSettingsTabs')` 3건 | 같음 | 같음 |
| `components/channel_info_rhs/menu.test.tsx` | `should display Board Settings for a board` 테스트(`boardChannelsState` 헬퍼 사용) | `621cfdf4` Let plugins mark channels as boards (#39463) | 그 계보를 들이거나 자체 Boards 보드 문구 spec을 만들 때 |
| `components/channel_bookmarks/bookmarks_bar_menu.test.tsx` | `describe('BookmarksBarMenu — IconButton triggers')` 3건(`icon-button--size-x-small` 등 compass 클래스를 단언) | `2412cad8` Migrate icon-only buttons to Compass IconButton (#39029) | compass-ui를 받아들일 때 |

## 팀 상세 고급 CEL 편집기 — 제외 계보 헬퍼를 로컬로 두고 Session Attributes 부분을 뺐다

**upstream**: [`60cf157a`](https://github.com/mattermost/mattermost/commit/60cf157a9ac10dbf0cd0a47d96f937abc19e9b74)
(Mm 71104 - Add advanced CEL editor to teams details page in the system console, #39062) — 41파일 +4046/-178, 2026-11-09 sync 반영

서버(`checkMembershipRuleEditable`·`rejectAdvancedMembershipRules`·`CheckMembershipExpression`·`checkExpression`의 `membership` 플래그·PAP 인터페이스·mock·`Client4`·API yaml)는 그대로 받았다. 우리 빌드는 ABAC 엔진(비공개 `github.com/mattermost/enterprise/access_control`)이 없어 `acs == nil` 경로로 빠지므로 가드는 발동하지 않는다(private-module 표에 기록). webapp 편집기 전환·고급 규칙 잠금·접근성 보강과 테스트도 받았다. squash 본문의 MM-71261(#39290)은 메시지뿐이고 코드는 `984b0dd973`으로 이미 반영되어 있다.

**우리 맞춤.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `team/details/team_level_access_rules.tsx` | `editors/shared`의 `toCELEditorAttributes` | 같은 이름의 로컬 함수. 필터는 포크 `permission_policy_details`와 같다(사용자 관리 허용이거나 ldap·saml·admin·protected). `isNative`·`objectType`은 넣지 않는다 | native 속성 계보 `17c77e27`(#37174)를 들일 때 로컬 함수를 지우고 import로 되돌린다 |
| 같음 | `membershipAttributes = useMemo(() => excludeSessionAttributes(userAttributes))` | `membershipAttributes = userAttributes` | Session Attributes 계보를 들일 때 |
| 같음 | `@mattermost/types/properties_user` | `@mattermost/types/properties` | properties 타입 분리 계보를 들일 때 |
| `team/details/team_rule_guards.ts`(신규) | `editors/shared`의 `referencesResourceAttributes` | 같은 동작의 로컬 함수와 `RESOURCE_ATTRIBUTES_PREFIX` | 채널 속성 계보 `c3a5a087`(#37755)를 들일 때 import로 되돌린다 |
| `channel_settings_access_rules_tab.tsx` | `import {canTableEditorRender, excludeSessionAttributes}` | `import {canTableEditorRender}`(포크엔 원래 `excludeSessionAttributes` 호출이 없다) | Session Attributes 계보를 들일 때 |
| `team/details/team_level_access_rules.test.tsx` | `the advanced editor gets no team scope, no resource attributes and no session attributes`에 `object_type: 'session'` 필드 주입 | session 필드를 빼고 `…no team scope and no resource attributes`로 이름을 바꿨다 | 같음 |
| `e2e .../abac/teams/helpers.ts` `setToggle` | `toggle.check()/uncheck({force: true})`(Compass Switch) | `aria-pressed`를 읽어 `click()`(포크 토글은 버튼이다) | Compass Switch 이관 `e3d074ff`(#39038)을 들일 때 |

**버린 것.** 앞의 셋은 3-way 충돌의 theirs 쪽에 문맥으로 끼어든 코드다.

| 위치 | 내용 | 출처(제외한 계보) | 되살릴 조건 |
|---|---|---|---|
| `server/i18n/en.json` | `app.pap.rehydrate_rank.app_error` | PropertyFieldRank 계보 | rank 계보를 들일 때 |
| `webapp/channels/src/i18n/en.json` | `channel_settings_modal.purpose.placeholder.board` | `621cfdf4`(#39463, Boards) | 그 계보를 들일 때 |
| `editors/shared.test.tsx` | `excludeSessionAttributes`·`celPrefixForField`·`mergeSessionAttributes`·`isNativeMethodOperator`·`referencesResourceAttributes` 등 describe 약 340줄 | Session Attributes·native 속성·채널 속성 계보 | 각 계보를 들일 때 |
| `channel_settings_access_rules_tab.test.tsx` | `describe('session attributes')`(2건) | Session Attributes 계보 | 같음 |
| `team/details/team_level_access_rules.test.tsx` | `the table editor gets no session attributes` | 같음 | 같음 |

**판정에서 뺀 것.** 새 Playwright 스펙 셋(`team_advanced_rules.spec.ts`·`team_advanced_rules_flag_off.spec.ts`·`channel_settings_access_rules_locked.spec.ts`)은 들였지만 돌리지 않았다. Enterprise 라이선스와 ABAC 엔진이 있어야 동작한다.

## 플러그인 API GetSharedChannelCursor — 제외 계보의 채널 타입 허용 목록을 새로 두고 Space 테스트를 뺐다

**upstream**: [`1381b881`](https://github.com/mattermost/mattermost/commit/1381b881f4908381a3dd50aa40aa8a1c955bd320)
(MM-71217: Add GetSharedChannelCursor plugin API, #39756) — 14파일 +471/-2, 2026-11-10 sync 반영(사용자 결정 adapt)

merge-tree는 CLEAN이었지만 빌드가 깨졌다. 새 코드가 제외한 [`5f7f967a`](https://github.com/mattermost/mattermost/commit/5f7f967a7dbfbfe3fe7dae96ad6b7142268be5bc)(MM-69268 ChannelTypeSpace, #37321)의 식별자 두 개에 기댄다. 플러그인 API·app·store·생성 코드(retrylayer·timerlayer·mocks·RPC·plugintest)는 그대로 받았다. `make store-layers`·`store-mocks`·`plugin-mocks`·`pluginapi` 재생성 diff는 0이다.

**우리 맞춤.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `sqlstore/channel_store.go` | `messageChannelTypes`는 `5f7f967a`가 정의했다(같은 파일, `nonMessageBackingChannelTypes`와 함께) | 같은 이름·같은 값(`O`·`P`·`D`·`G`)으로 새로 정의했다. 포크에 다른 채널 타입이 없어 `GetRemoteByIdsFromMaster`의 필터는 "채널이 존재하는가"로만 동작한다 | Space 계보 `5f7f967a`를 들일 때 이 정의를 지우고 upstream 정의를 쓴다 |

**버린 것.**

| 위치 | upstream 코드 | 버린 내용 요지 | 되살릴 조건 |
|---|---|---|---|
| `storetest/shared_channel_store.go` `testGetSharedChannelRemoteByIds` | `t.Run("Get shared channel remote by ids from master for non-message channel type", …)` 약 22줄 | 채널을 만들고 remote를 붙인 뒤 `Type`을 `model.ChannelTypeSpace`로 바꾼다. `GetRemoteByIds`(replica, 타입 무관)는 그 remote를 돌려주고, `GetRemoteByIdsFromMaster`는 메시지 채널 타입이 아니라서 `ErrNotFound`를 낸다는 테스트다. 포크에 `ChannelTypeSpace`가 없어 컴파일되지 않는다 | Space 계보 `5f7f967a`를 들일 때 upstream 테스트를 그대로 되살린다 |

## E2E lane 확정 판정 — server.start.sh만 받고 TSIO 워크플로 9파일을 버렸다

**upstream**: [`86a1d5cd`](https://github.com/mattermost/mattermost/commit/86a1d5cd7972c11d764b62787674e2595270c2b7)
(ci(e2e): a definitive verdict for every red E2E lane, #39803) — 10파일 +319/-73, 2026-11-10 sync 반영(사용자 결정 adapt)

`e2e-tests/.ci/server.start.sh`(+15/-1)는 upstream 그대로 받았다. 끝내 healthy가 되지 않은 컨테이너의 상태와 로그 마지막 200줄을 덤프하는 `mme2e_dump_unhealthy`를 넣고, webhook-interactions 헬스 대기를 2회×10초에서 12회×5초로 늘린다. 우리 `e2e-tests/Makefile`의 `start-server`가 이 스크립트를 쓴다. 같은 계보의 `f54f3f76`(#38601)도 `5d781f8116`에서 같은 방식으로 받았다.

**버린 것.** 모두 test-system-io(TSIO) 오케스트레이션 계보다(91de3d23 adapt 이후 33ddd8a4·c3322b3a·8eb97fa6·1d1580cb·2d05d063·49891e2f·bd0d8866·c77efb5a 제외, ledger 참조). MM_E2E_* 시크릿과 Mattermost 내부 저장소의 액션(mattermost-test-automation-toolkit, mattermost-test-system-io)에 기댄다.

| 위치 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `.github/workflows/e2e-tests-lane-result.yml` (+29/-18) | lane 잡 목록을 triage에 넘겨 보고서 유실·테스트 밖 실패에 원인과 다음 조치를 붙인다. upgrade lane도 이 워크플로로 상태를 게시한다 | 파일이 포크에 없다 | TSIO 계보를 들일 때 |
| `.github/workflows/e2e-tests-playwright-rolling-upgrades-template.yml` (+92/-20) | upgrade lane에 triage 입력·PR 전체 체크 갱신·커밋 상태 잠금, 캐시 미스 시 설치, 단일 커밋 checkout | 파일이 포크에 없다 | 같음 |
| `.github/workflows/e2e-tests-playwright-rolling-upgrades.yml` (+1) | 위 템플릿 호출 입력 | 파일이 포크에 없다 | 같음 |
| `.github/workflows/e2e-tests-rerun.yml` (+4/-1) | 재실행 시 triage가 prepare-run에서 시작하게 한다 | 파일이 포크에 없다 | 같음 |
| `.github/workflows/e2e-tests-playwright-template.yml` (+35/-6) | 워커에 `deadline-minutes` 전달, 프로젝트별 브라우저(firefox) 설치, 오래된 재실행 시도는 report-only | 포크 워크플로가 갈라져 충돌한다. CODEOWNERS 보호 경로 | 같음 |
| `.github/workflows/e2e-tests-cypress-template.yml` (+18/-6) | 워커에 `deadline-minutes` 전달 | 같음 | 같음 |
| `.github/workflows/e2e-tests-playwright.yml` (+1) | 템플릿 호출 입력 | 충돌한다 | 같음 |
| `.github/e2e-tests-workflows.md` (+17/-11) | enforce 기본값, 테스트 밖 lane red의 오케스트레이션 근거, 오래된 재실행, upgrade lane 게시 경로 설명 | 위 워크플로를 설명하는 문서라 포크와 맞지 않는다 | 같음 |
| `.github/scripts/test_e2e_status_workflows.py` (+107/-10) | 상태 배선 계약 테스트 갱신, upgrade lane 배선 검증 | 파일이 포크에 없다 | 같음 |

## 웹소켓 바이너리 프레임 디코딩 — Session Attributes Playwright 페이지 객체를 버렸다

**upstream**: [`8848564c`](https://github.com/mattermost/mattermost/commit/8848564c6fb129d84caa24ebf91c056bd9e11599)
(MM-70927: Update binary websocket frame decoding, #38790) — 4파일 +544/-8, 2026-11-10 sync 반영(사용자 결정 adapt)

서버 변경(`web_conn.go` +39/-7 `decodeBinaryRequest`·`binaryFramePool`, `web_conn_test.go` +476)과 Cypress 스펙(`disallow_username_profile_override_spec.js` +24)은 upstream 그대로 받았다.

**버린 것.**

| 위치 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `e2e-tests/playwright/lib/src/ui/components/system_console/sections/system_attributes/session_attributes.ts` (+5/-1) | `SessionAttributes` 점 메뉴를 닫을 때 Escape를 두 번 누르고, 메뉴가 남아 있으면 본문 (1,1)을 강제 클릭한다. `toBeHidden` 대기를 3초에서 5초로 늘린다 | 파일이 포크에 없다. 제외한 Session Attributes 계보(684ddb32 #36934)가 만든 페이지 객체다(modify/delete 충돌) | Session Attributes 계보를 들일 때 |

## 플러그인 검색 유형 우선순위 — registry.test.ts 충돌 문맥의 MBE 8a 테스트를 버렸다

**upstream**: [`9ec63888`](https://github.com/mattermost/mattermost/commit/9ec63888c24025e8885dda49c53763b17dea3859)
(Let plugin search types take priority over keyword search, #39217) — 13파일 +222/-40, 2026-11-10 sync 반영(사용자 결정 adapt)

이 커밋의 변경은 하나도 버리지 않았다. `registerSearchComponents`의 `priority` 옵션, 셀렉터 `getPrimarySearchButtons`·`getSecondarySearchButtons`·`getDefaultSearchType`, 검색 유형 선택기 정렬과 `aria-checked`, placeholder "by keyword", Cypress 접근성 스펙 1줄, 테스트를 upstream 그대로 받았다. 반영 결과 통계도 upstream과 같다.

**우리 맞춤.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/src/plugins/registry.test.ts` | 3-way 문맥에 `describe('PluginRegistry — registerChannelTypeOption')` 등 약 700줄이 있고, 이 커밋은 `registerProduct` describe 뒤에 `describe('PluginRegistry — registerSearchComponents')` 36줄을 더한다 | 우리 파일은 그대로 두고 `describe('PluginRegistry lifetime')` 바로 앞에 같은 36줄을 넣었다 | 버린 문맥은 제외한 MBE 8a `263b3c11`(#36569, `registerChannelTypeOption`)의 테스트다. 그 계보를 들일 때 upstream 파일 순서로 맞춘다 |

**i18n.** webapp `en.json`의 `search_bar.search_messages`("Search messages by keyword")와 `search_bar.search_files`("Search files by keyword") 영문이 바뀌었다. 우리 ko(각각 "메시지, 파일, 채널 검색...", "파일 검색")는 손대지 않았다. 번역 재검토 대상이다.

## 플러그인 iframe 메시지 격리 — 충돌 문맥의 editor·components 공개를 버렸다

**upstream**: [`c4e7f8a3`](https://github.com/mattermost/mattermost/commit/c4e7f8a369f186b305424df78958006d60b4c4a0)
(Isolate messages from plugin-framed untrusted content, #39609) — 9파일 +356/-1, 2026-11-10 sync 반영(사용자 결정 adapt)

이 커밋의 변경은 하나도 버리지 않았다. 메시지 방화벽(`utils/isolated_frame_firewall.ts`, `root.tsx` 맨 위 설치), 공개 API `window.WebappUtils.isolatedFrames`(`published_isolated_frames.ts`, 계약 타입 `isolated_frames.ts`), 테스트 2개, `AGENTS.md` 항목을 upstream 그대로 받았다. 반영 결과 통계도 upstream과 같다.

**버린 것.** 세 파일의 3-way 충돌에서 theirs 쪽에 문맥으로 끼어든 줄이다. 이 커밋의 변경이 아니라, 우리가 "플러그인 공개 API — 모달은 받고 에디터 공개는 뺐다" 절에서 빼기로 한 공개 항목이다.

| 위치 | upstream 문맥 | 포크 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/src/plugins/export.ts` | 타입 import의 `PublishedComponents`·`PublishedEditorUtils`, `./published_components`·`./published_editor` import, `WindowWithLibraries`와 `window.WebappUtils`의 `editor`·`components` 항목 | `PublishedIsolatedFrameUtils`와 `isolatedFrames` 항목만 더했다 | 에디터·컴포넌트 공개 계보를 들일 때 |
| `webapp/platform/shared/src/types/global/index.ts` | `./components`·`./editor` 타입 import, `export * from './editor'`, `WindowShared`의 `editor`·`components` | `./isolated_frames` import·export와 `isolatedFrames`만 더했다 | 같음 |
| `webapp/AGENTS.md` | `WebappUtils.editor`(contract `PublishedEditorUtils`)·`WebappUtils.components` 항목 | 우리 "editor — not published in okrbest" 안내는 그대로 두고 `isolatedFrames` 항목만 더했다 | 같음 |

**확인한 것.** 방화벽은 등록된 프레임에서 온 메시지와, origin이 `'null'`이면서 출처 프레임이 사라진 메시지만 가로챈다. 포크의 `message` 리스너(`utils/desktop_api.ts`, `utils/popouts/browser_popouts.ts`·`use_browser_popout.ts`, `components/login/login.tsx`)는 실제 origin을 가진 메시지를 받으므로 영향이 없다. `tsc -b` 오류는 기준선과 같은 5건이고 새 오류는 0건이다.

## Support Packet 옵션 설명 — compass-ui 컴포넌트를 포크 컴포넌트로 바꿔 다시 짰다

**upstream**: [`565277ba`](https://github.com/mattermost/mattermost/commit/565277baadd2fbf1fc2218a66d9d617b8adb5be6)
([MM-71657] Describe Support Packet options in the Commercial Support dialog, #39754) — 5파일 +504/-78, 2026-11-10 sync 반영(사용자 결정 adapt)

upstream은 이 모달을 이미 `@mattermost/compass-ui`로 옮긴 상태에서 이 커밋을 얹었다. 포크는 compass-ui를 받지 않는다(70658e18, 2026-10-18 결정). 그래서 4파일이 모두 충돌했고, 동작과 문구는 그대로 두고 렌더 구조만 포크 컴포넌트로 다시 썼다.

**그대로 받은 것.** 메시지 정의 전부(`messages` 6개, `basicContentsIncludedItems` 10개)와 webapp `en.json` 16개 키(번역자 설명 포함), `renderOptionLabel`(내장 옵션 라벨을 번역하고 플러그인 라벨은 그대로 둔다), `renderOptionDescription`, `toggleBasicContentsIncluded`, `aria-describedby`·`aria-expanded`·`aria-controls`, `SERVER_LOGS_ID` 상수화, 새 테스트 3개(문구·순서 동일).

**우리 맞춤.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `commercial_support_modal.tsx` 옵션 체크박스 | compass-ui `<Checkbox className='…__option_checkbox' aria-describedby>`의 children으로 라벨 | 포크 기존 `<input type='checkbox' className='…__options__checkbox'>` + `<label htmlFor>`를 유지하고 `aria-describedby`를 `input`에 달았다. `(required)` span은 같은 헤더 div 안에 둔다 | compass-ui 수용 시 |
| 같음, "What's included" 토글 | compass-ui `<Button emphasis='link' size='small' leadingIcon={<Icon glyph={<ChevronDownIcon/>…}/>}>` | shared `<Button type='button' emphasis='link' size='sm'>` 안에 `<i className='icon icon-chevron-down'/'icon-chevron-right' aria-hidden>`(모달의 다운로드 버튼과 같은 아이콘 폰트 방식) | 같음 |
| 같음, 옵션 목록 | `<div className='CommercialSupportModal__options'>`로 감싼다(upstream 앞선 compass 이관에서 생김) | 포크는 감싸지 않은 기존 구조를 유지 | 같음 |
| `commercial_support_modal.scss` | `&__options { gap: var(--spacing-m) }`, `&__option_checkbox { width: auto }`, `--spacing-*`·`--font-size-75`·`--line-height-75`·`--icon-size-16` 토큰 | 포크에 그 토큰이 없어 고정값(12px/16px, 들여쓰기 25px)과 fallback(`var(--spacing-m, 16px)`)으로 같은 모양을 냈다. 옵션 간격은 `&__option + &__option`으로 준다 | compass 토큰을 들일 때 |
| `commercial_support_modal.test.tsx` | `baseProps.packetContents`가 Basic contents + Server logs 두 항목 | 포크 `baseProps`(Server Logs 하나, mandatory)는 그대로 두고, 새 테스트 3개는 `builtInPacketContents`·명시 props를 넘긴다. upstream 앞선 compass 이관이 넣은 `should render packet content checkboxes with mandatory disabled`·`should toggle optional packet content checkbox`는 포크에 원래 없고, 이 커밋은 그 둘의 라벨만 고친다(받을 대상 없음) | 같음 |
| `__snapshots__/…snap` | compass-ui 해시 클래스 DOM | 포크 구조로 재생성 | 같음 |

**i18n.** webapp `en.json`에 16개 키가 추가됐다(`commercial_support_modal.basic_contents.*`, `.server_logs.*`, `.required`). 우리 ko는 손대지 않았다. 번역 후속 대상이다.

> **2026-11-12 갱신.** 아래 #39739 adapt에서 테스트 파일을 upstream 것으로 받았다. 위 표의 `commercial_support_modal.test.tsx` 줄(포크 `baseProps`)과 `__snapshots__/…snap` 줄은 더 이상 해당하지 않는다. upstream이 스냅샷 테스트를 지웠고, compass 이관 때 생긴 체크박스 테스트 2개는 포크 `<input>`+`<label>`에서도 통과한다.

## Support Packet 다운로드 수정·Client4 이동 — 충돌 문맥의 compass-ui 코드를 버렸다

**upstream**: [`2d2d4e7a`](https://github.com/mattermost/mattermost/commit/2d2d4e7a4e7cfa7a45dc2fdf70c98a44da86f4ca)
(Fix Support Packet download in Commercial Support modal and move it to Client4, #39739) — 6파일 +410/-352, 2026-11-12 sync 반영(사용자 결정 adapt)

이 커밋은 compass-ui를 새로 들이지 않는다. 충돌 3건은 모두 upstream이 앞서 compass-ui로 옮긴 모달 코드가 hunk 문맥에 걸려서 났다. 동작 수정은 하나도 빼지 않았다.

**그대로 받은 것.** `webapp/platform/client/src/client4.ts`의 `getSupportPacket()`과 `doFetchWithResponse`의 Content-Type 판정(파라미터를 떼고 `application/octet-stream`도 blob으로 읽는다), `client4.test.ts` 72줄, `en.json` 키 `commercial_support_modal.download_error`. 모달에서는 `getDownloadError`, `REVOKE_OBJECT_URL_DELAY_MS`(40초 뒤 object URL 해제), `unmounted` 플래그와 `componentWillUnmount`, `getSupportPacketOptions`, `getSupportLink`(`buildQueryString`으로 이름·이메일 인코딩), `ExternalLink`·`strong`·`Link`의 `key`, `error === true`일 때 보이는 일반 오류 문구. `genereateDownloadURLWithParams`·`extractFilename`·`moment` import 제거. 테스트 파일 전체와 스냅샷 파일 삭제.

**버린 것.**

| 위치 | upstream 결과본에 있는 것 | 포크 | 되살릴 조건 |
|---|---|---|---|
| `commercial_support_modal.tsx` import | `@mattermost/compass-icons/components`의 `ChevronDownIcon`·`ChevronRightIcon`·`DownloadOutlineIcon`, `@mattermost/compass-ui/components/`의 `button`·`checkbox`·`icon` 4줄 | 이 커밋이 실제로 바꾼 import(`ClientError`·`buildQueryString` 추가, `extractFilenameFromContentDisposition`·`moment` 제거)만 반영했다. shared `Button`·`LoadingSpinner` import는 유지한다 | compass-ui 수용 시 |
| 같음, 옵션 목록 | `<div className='CommercialSupportModal__options'>` 래퍼 + compass `Checkbox` | 포크 `<input type='checkbox'>`+`<label htmlFor>` 구조를 유지한다(#39754 절 참조) | 같음 |
| 같음, 다운로드 버튼 | compass `Button`의 `loading`·`leadingIcon` prop | 포크 `LoadingSpinner`/`icon-download-outline` 아이콘 폰트를 유지한다 | 같음 |

upstream 결과본과 포크 결과본의 차이는 위 세 곳과 #39754 절의 "What's included" 토글뿐이다(`diff`로 확인).

**검증.** `commercial_support_modal` jest 22건, `platform/client` `client4.test.ts` 30건 통과. `platform/client` `tsc --noEmit` 오류 0.

**i18n.** `commercial_support_modal.download_error` 1개가 en에만 있다(missing). 번역 후속 대상이다.

## 검색 팝아웃 `searchTeamId` 검증 — 멘션 필터 쪽 코드와 테스트를 버렸다

**upstream**: [`9a6b5574`](https://github.com/mattermost/mattermost/commit/9a6b557455b8894434eb7e842486fde38ac46587)
(MM-71543: Update search popout team handling, #39625) — 4파일 +69/-9, 2026-11-12 sync 반영(사용자 결정 adapt)

팝아웃 URL의 `searchTeamId`는 검색 API 경로(`/teams/{teamId}/posts/search`)에 들어간다. 검증하지 않으면 `..%2Fusers%2F…` 같은 값으로 요청 경로를 바꿀 수 있다. 포크 팝아웃(spec 008, e3553e69dc)에도 같은 결함이 있었다. 수정 전 테스트 29건 중 16건이 실패했고, 수정 후 29건이 통과했다.

**그대로 받은 것.** `utils/path.ts`의 `ID_PATH_REGEX` export, `rhs_search_popout.tsx`의 검증 2줄(빈 문자열이나 26자 소문자·숫자 ID만 쓰고, 나머지는 `null`로 보아 현재 팀으로 대체), 테스트의 `validSearchTeamId` 상수와 `'other-team'` 케이스 수정, 경계값 18개(search 모드).

**버린 것.**

| 위치 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/src/utils/mention_search.ts` | 로컬 `CHANNEL_ID_REGEX`를 지우고 `ID_PATH_REGEX`를 쓴다 | 포크에 파일이 없다. f98944a8(#38976) adapt 때 멘션 필터 webapp을 버렸다(위 "최근 멘션 필터" 절) | 멘션 필터 webapp 수용 시 |
| `rhs_search_popout.tsx` | `mentionFiltersFromSearchParams` import 문맥(충돌 원인) | 포크 팝아웃은 멘션 필터를 읽지 않는다 | 같음 |
| `rhs_search_popout.test.tsx` | 경계값 18개를 mention 모드로도 돌려 `updateMentionFilters(defaultMentionFilters, expected)`를 확인한다. 멘션 필터 복원 테스트의 팀 id를 `validSearchTeamId`로 바꾼다 | `updateMentionFilters`·`defaultMentionFilters`가 포크에 없다. 테스트 목록을 search 모드 전용으로 줄이고 `// okrbest:` 주석을 달았다 | 같음 |

## config-change-checker 기준점 — 같이 묶인 changelog 자동화를 버렸다

**upstream**: [`14e1f11f`](https://github.com/mattermost/mattermost/commit/14e1f11f7e2d7aaeb24aa2fb4f4b864d987d848f)
(Don't fail the changelog run when the model drops a release note, #39685) — 6파일 +1150/-89, 2026-11-12 sync 반영(사용자 결정 adapt)

제목은 changelog 이야기지만 서로 무관한 두 변경이 한 커밋에 들었다. 우리 트리에 있는 config-change-checker 쪽만 받았다.

**그대로 받은 것.** `.github/scripts/check_config_changes_ci.py`(`BASE_REF`, `default_merge_base`·`base_tip_ref`·`file_at_base_tip`·`net_changes`·`release_merge_base` — PR의 기준점을 가장 오래된 커밋의 부모 대신 default 브랜치 merge-base와 대상 브랜치 끝으로 잡아, 쌓인 PR이나 release 브랜치 cherry-pick에서 이미 들어간 설정 변경을 새 변경으로 세지 않는다), `test_check_config_changes_ci.py`, `.github/workflows/config-change-checker.yml`의 `BASE_REF` env 1줄(보호 경로). 새 테스트를 옛 스크립트로 돌리면 15건 중 8건이 실패하고(failures 4·errors 4), 새 스크립트로는 15건 통과(`python3 -m unittest`).

**버린 것.**

| 위치 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `.github/scripts/generate_changelog.py` (+384/-89 상당) | opt-out 라벨 PR 건너뛰기, 빠진 노트만 재시도해 섹션에 병합, 그래도 빠진 노트는 "Not placed by the model" 목록으로 보고하고 changelog-sources에서 빼 다음 실행에서 재시도, Go Version 절 노트 ID 단위 정리, `body_changed` 출력 | 파일이 포크에 없다. changelog 생성 자동화를 들인 53aaf6a4(#38113)를 Mattermost 릴리스 운영 전용으로 제외했고 346c94f0도 같은 계보로 제외했다 | changelog 자동화 계보 복원 시 |
| `.github/scripts/test_generate_changelog.py` | 위 동작의 테스트 372줄 | 같음 | 같음 |
| `.github/workflows/generate-changelog.yml` | `body_changed`일 때 PR 본문만 고치는 publish 스텝 | 같음 | 같음 |

## 로그인 세션의 비활성·봇 거부 — OAuth 테스트 하나를 포크 시그니처로 고쳤다

**upstream**: [`40d4abaa`](https://github.com/mattermost/mattermost/commit/40d4abaa10aac26bfa5ae86e5993b2f6390ebff9)
(MM-71227: Update login session handling, #39251) — 4파일 +296, 2026-11-12 sync 반영(cherry-pick 뒤 테스트 빌드 실패로 adapt 전환)

merge-tree는 CLEAN이었고 cherry-pick도 충돌 없이 됐다. 그러나 app 테스트 패키지가 `undefined: OAuthAuthorization`으로 빌드되지 않았다. 그 타입은 85b7d85b(#38939, OIDC claim 동기화)가 `CompleteOAuth` 시그니처를 바꾸며 들였는데, 포크는 그 커밋의 `docs/`만 받고 코드는 제외했다.

**그대로 받은 것.** `app/login.go`의 `DoLogin` 맨 앞 `checkUserNotDisabled`·`checkUserNotBot` 호출, `login_test.go`의 `TestDoLogin_RespectsUserDeleteAt`, `api4/user_test.go` 추가분. `login.go`를 수정 전으로 되돌리면 `TestDoLogin_RespectsUserDeleteAt`가 실패하고, 수정 후 통과한다.

**고친 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `app/oauth_test.go` `TestCompleteOAuthDeactivatedUser` | `gitlabAuth()`가 `*OAuthAuthorization{UserInfo: …}`를 돌려주고 `CompleteOAuth(ctx, service, auth, props)` | `gitlabAuth()`가 `io.ReadCloser`를 돌려주고 `CompleteOAuth(ctx, service, body, props, nil)`. `// okrbest:` 주석 | OIDC claim 동기화(#38939) 코드 수용 시 |

## 플러그인에서 서버 로그로 연결 — compass-ui 버튼과 Session Attributes 문맥을 버렸다

**upstream**: [`0ab1ee51`](https://github.com/mattermost/mattermost/commit/0ab1ee517228f811b828c62504ed5a03354fb65c)
([MM-71814] Link plugins to their server logs, #39694) — 12파일 +285/-27, 2026-11-12 sync 반영(사용자 결정 adapt)

merge-tree는 5건 충돌로 봤지만 실제 적용에서는 2건만 남았다(`docs/main` 등은 자동 병합).

**그대로 받은 것.** `server_logs/url_filters.ts`의 `canViewServerLogs`·`canViewPluginLogs`·`pluginLogsPath`, `admin_definition.tsx`의 Server Logs `isHidden`을 `canViewServerLogs`로 바꾼 것, `plugin_management.tsx`의 플러그인별 View logs 링크와 `consoleAccess` prop, `schema_admin_settings.tsx`의 `logsPath` 전달, `enable_plugin_button.tsx`의 `logsPath` prop과 `BlockableLink`(저장 안 된 변경 경고 유지), 테스트 4파일, Playwright `server_logs.spec.ts`, `docs/main` 1파일, en.json `admin.plugin.viewLogs` 등.

**버리거나 바꾼 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `admin_definition.tsx` import | `canViewServerLogs`와 같은 hunk의 `SessionAttributesPage` import | `canViewServerLogs`만 넣었다. Session Attributes 콘솔 페이지는 제외 계보(684ddb32 등)다 | Session Attributes 수용 시 |
| `enable_plugin_button.tsx` import | compass-ui `Button`·`Icon`·`Switch` | 버렸다. 활성화 스위치는 포크 `Toggle` 그대로다. `TextBoxOutlineIcon`은 이미 쓰는 compass-icons에서 가져왔다 | compass-ui 수용 시 |
| 같음, View logs | `<Button asChild emphasis='tertiary' size='small' leadingIcon={<Icon glyph={<TextBoxOutlineIcon/>}/>}><BlockableLink …>` | `<BlockableLink className='btn btn-tertiary btn-sm'>` 안에 `<TextBoxOutlineIcon size={16}/>` + 문구. `// okrbest:` 주석 | 같음 |
| `enable_plugin_button.test.tsx` "links to the plugin logs…" | `getByRole('switch', {name: 'Disable plugin'})` | `getByRole('button', …)` — 포크 `Toggle`은 `aria-pressed` 버튼이다. 같은 파일의 기존 테스트도 `button`으로 찾는다 | 같음 |

**검증.** `custom_plugin_settings`·`plugin_management`·`server_logs`·`schema_admin_settings`·`admin_definition` jest 27 스위트 493건 통과(수정 전에는 위 `switch` 줄 1건 실패), 바뀐 두 파일 eslint 오류 0.

## 게스트 웹소켓의 CPA 값 이벤트 거르기 — property 시스템 v2 경로를 버렸다

**upstream**: [`e5fedb1a`](https://github.com/mattermost/mattermost/commit/e5fedb1afe01aacfc661bc09607ae63b08eda130)
(MM-69954: Update websocket event handling for guest sessions, #37909) — 6파일 +647/-3, 2026-11-12 sync 반영(사용자 결정 adapt)

게스트는 채널을 같이 쓰는 사용자만 볼 수 있다. 그런데 사용자 속성 값 이벤트를 `ShouldSendEventToGuest`가 거르지 않아, 게스트가 볼 수 없는 사용자의 CPA 값을 받았다. 포크에도 같은 노출이 있었다 — 아래 api4 테스트를 수정 전 `web_conn.go`로 돌리면 서브테스트 3개가 모두 "guest must not receive value events…"류로 실패하고, 수정 후 통과한다.

**그대로 받은 것.** `platform/web_conn.go`의 `WebsocketEventCPAValuesUpdated` case(`user_id` 검증), `canSeeUserCached`(연결 사용자의 `ViewUsersRestrictions`를 30초 캐시하고 채널 멤버십을 메모리에서 비교, 팀 단위 가시성이면 `UserCanSeeOtherUser`로 위임), `sharesChannel`, 캐시 필드와 `InvalidateCache` 초기화, `web_hub.go`의 `SuiteIFace.GetViewUsersRestrictions`(구현은 포크 `app/user.go`에 이미 있다), mock·`helper_test.go`, `web_conn_test.go`의 CPA·캐시 테스트(`TestWebConnCanSeeUserCached` 전체).

**버리거나 바꾼 것.**

| 위치 | upstream 변경 | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `web_conn.go` `ShouldSendEventToGuest` | `WebsocketEventPropertyValuesUpdated` case — `object_type`이 user일 때 `target_id`로 같은 검사, 그 밖의 object type은 통과, 필드 전체 초기화 이벤트는 통과 | `WebsocketEventPropertyValuesUpdated`·`PropertyFieldObjectType*`는 property 시스템 v2(제외한 48f2fd08 계보)의 식별자라 포크 model에 없다(받으면 컴파일 실패). 포크는 그 이벤트를 발행하지 않는다. `// okrbest:` 주석 | property 시스템 v2 수용 시 |
| `web_conn.go` | `isPropertyFieldValuesClearedEvent` 헬퍼 | 위 case 전용 | 같음 |
| `web_conn_test.go` `TestWebConnShouldSendEventToGuest` | `propertyEvent`·`fieldClearedEvent` 헬퍼와 서브테스트 6개 | 같음. CPA 서브테스트 3개와 "unrelated events"는 남겼다 | 같음 |
| `api4/custom_profile_attributes_test.go` `TestCPAValuesWebSocketEventsForGuests` | 값 하나를 바꿀 때 CPA·property v2 이벤트 2개를 기대(`len(...) == 2`), "guest receives field-wide value clears" 서브테스트 | CPA 이벤트 1개만 기대하도록 세는 방식을 바꾸고 field-wide 서브테스트를 뺐다. 파일 상단 import에 `assert`를 더했다 | 같음 |
| 같은 파일 | 3-way 병합이 끌어온 upstream CPA 테스트 약 1276줄(`TestPatchCPAValuesForBotTarget` 등) | 이 커밋의 변경이 아니라 제외 계보 테스트가 hunk 문맥에 걸린 것이다(우리 쪽 파일을 유지) | — |

**검증.** `platform` 패키지 전체, `TestCPAValuesWebSocketEventsForGuests` 3 서브테스트 통과, `go vet` 통과.

## 공유 채널 post sync 생성 단계 정렬 — 테스트의 카드 게시물을 포크 타입으로 바꿨다

**upstream**: [`3dcc438e`](https://github.com/mattermost/mattermost/commit/3dcc438efa148574474bd224157dc094195b33c9)
([MM-71095] Page shared channel post sync create pass by CreateAt, #39905) — 2파일 +196/-7, 2026-11-12 sync 반영(cherry-pick 뒤 storetest 빌드 실패로 adapt 전환)

merge-tree는 CLEAN이었고 서버 빌드도 통과했다. 그러나 `storetest`가 `undefined: model.PostTypeCard`, `unknown field ExcludedPostTypes`로 빌드되지 않았다. 둘 다 제외한 Integrated Boards(48f2fd08) 계보가 `GetPostsSinceForSyncOptions`와 게시물 타입에 더한 것이다.

**그대로 받은 것.** `sqlstore/post_store.go`의 생성 단계 `(CreateAt, Id)` 정렬, CreateAt 하한, 삭제 포함 시 live·deleted 분리 페이징. storetest 새 서브테스트 3개(`GetPostsSinceCreateForSync` 아래). 수정 전 store 코드로 돌리면 "Posts modified after creation are paged in CreateAt order"·"CreateAt collisions" 2개가 실패하고, 수정 후 3개 모두 통과한다.

**고친 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `storetest/post_store.go` "Posts modified after creation…" | 끼워 넣는 제외 타입 게시물 중 삭제된 하나가 `model.PostTypeCard`이고, 옵션에 `ExcludedPostTypes: []string{model.PostTypeCard}` | 삭제된 `model.PostTypePurposeChange`로 바꾸고 `ExcludedPostTypes`를 뺐다. purpose change는 `ExcludeChannelMetadataSystemPosts`가 거르므로 "삭제된 제외 타입이 결과에 섞이지 않는다"는 검사 의도가 그대로다. `// okrbest:` 주석 | Integrated Boards 계보 수용 시 |

## YouTube 임베드 referrer 고정 — 콘솔 토글을 지우고 ko.json 고아 키 2개를 지웠다

**upstream**: [`e0bf7e02`](https://github.com/mattermost/mattermost/commit/e0bf7e021a8b47a50230b6539dbf204c4dd5c4f0)
([MM-67464] Always send a referrer to the embedded YouTube player, #39865) — 6파일 +10/-82, 2026-11-10 sync 반영(사용자 결정 adapt)

이 커밋의 변경은 하나도 버리지 않았다. iframe `referrerPolicy='strict-origin-when-cross-origin'` 고정, `youtubeReferrerPolicy` prop·셀렉터 제거, 테스트·스냅샷 정리, webapp `en.json` 2개 키 삭제를 upstream 그대로 받았다. 서버 `ExperimentalSettings.YoutubeReferrerPolicy` 필드(`model/config.go`, `config/client.go`)는 upstream처럼 그대로 남는다.

**우리 맞춤.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `admin_console/admin_definition.tsx` 실험 기능 목록 | `ExperimentalSettings.YoutubeReferrerPolicy` bool 항목(7줄) 삭제. 앞뒤 문맥은 `delayChannelAutocomplete`·`EnableWatermark` | 포크는 바로 앞 항목 문맥이 달라 3-way가 실패했다. 같은 7줄 블록만 지웠다(결과는 upstream과 같다) | — |
| `webapp/channels/src/i18n/ko.json` | (upstream은 ko를 건드리지 않는다) | en.json에서 빠진 키 2개를 지웠다. 그대로 두면 고아 키가 되어 `npm run i18n-check-empty`가 CI에서 실패한다 | 콘솔 토글을 되살릴 때 아래 번역을 다시 쓴다 |

**지운 `ko.json` 번역** (`webapp/channels/src/i18n/ko.json`, 2개)

| 키 | 지운 번역 |
|---|---|
| `admin.experimental.youtubeReferrerPolicy.title` | YouTube 참조자 정책: |
| `admin.experimental.youtubeReferrerPolicy.desc` | 활성화하면 임베디드 YouTube 동영상의 참조자 정책이 "strict-origin-when-cross-origin"으로 설정되어 YouTube 동영상 미리보기가 사용 불가능으로 표시되는 문제를 해결하면서도, 분석, 로깅, 타사 통합과 같은 웹 기능을 지원하기 위한 참조 데이터를 보호합니다. 비활성화하면 참조자 정책이 "no-referrer"로 설정되어 소스 URL을 공개하지 않아 사용자 개인정보를 보호하지만, 분석 도구에서 사용자 참여도와 트래픽 소스를 추적하는 기능이 제한됩니다. |

**지운 콘솔 항목** (`admin_definition.tsx`, upstream과 같은 7줄)

```tsx
{
    type: 'bool',
    key: 'ExperimentalSettings.YoutubeReferrerPolicy',
    label: defineMessage({id: 'admin.experimental.youtubeReferrerPolicy.title', defaultMessage: 'YouTube Referrer Policy:'}),
    help_text: defineMessage({id: 'admin.experimental.youtubeReferrerPolicy.desc', defaultMessage: 'When true, the referrer policy for embedded YouTube videos will be set to "strict-origin-when-cross-origin" … When false, the referrer policy will be set to "no-referrer" …'}),
    isDisabled: it.not(it.userHasWritePermissionOnResource(RESOURCE_KEYS.EXPERIMENTAL.FEATURES)),
},
```

## webapp 의존성 2026-10·11과 TypeScript 7.0 — 버전은 upstream 그대로, TipTap·compass-ui만 뺐다

**upstream**: [`4ca793bd`](https://github.com/mattermost/mattermost/commit/4ca793bd9e78bc5b6055a7e0e4560849792f7dbe)
(Monthly maintenance (2026-10), #39222), [`20c15b9d`](https://github.com/mattermost/mattermost/commit/20c15b9d2be5c7409a16b6831b5979de76812d4f)
(Monthly maintenance (2026-11), #39583), [`a28b09d7`](https://github.com/mattermost/mattermost/commit/a28b09d787b0697e294c1efe916f4765002a0636)
(Upgrade the webapp to TypeScript 7.0, #39697) — sync에서 spec으로 넘겨 `specs/033-webapp-deps-ts7`로 처리(2026-11-11)

`package.json` 버전은 upstream 변경 전 값이 포크와 같을 때만 upstream 변경 후 값으로 옮겼다
(`specs/033-webapp-deps-ts7/tools/bump_upstream_deps.py`). lockfile은 upstream 파일을 쓰지 않고
고정 npm(11.6.2)으로 다시 만들었다. 단계마다 peer 표시 변화가 upstream lockfile과 같다.

**버린 것.**

| 단계 | 버린 것 | 이유 | 되살릴 조건 |
|---|---|---|---|
| S1 `4ca793bd` | `@tiptap/*` 10건 버전 | 포크는 메시지 입력기로 Lexical을 쓴다. TipTap 패키지가 없다 | TipTap WYSIWYG 수용 시 |
| S1 | 루트 `overrides.@deanwhillier/jest-matchmedia-mock` | 포크가 `b04f29a892`에서 이 패키지를 로컬 matchMedia mock으로 바꿨다 | — |
| S1 | `advanced_text_editor/wysiwyg_editor/` 4파일(`wysiwyg_editor_interactions.test.tsx`, `wysiwyg_image.test.ts`, `wysiwyg_markdown.test.ts`, `wysiwyg_markdown.ts`) | 같음(TipTap) | TipTap 수용 시 |
| S1 | upstream `.snap` 37개 | compass-ui·TipTap 전제 마크업이 섞여 있다. 포크에서 다시 만들었고 31개가 바뀌었다(전부 upstream 목록 안, styled-components 해시와 katex 0.19 클래스 접두어·소수 반올림뿐). `files_filter_menu.test.tsx.snap`은 포크에 없다 | — |
| S2 `20c15b9d` | `@tiptap/*` 10건 버전 | S1과 같다 | TipTap 수용 시 |
| S3 `a28b09d7` | `styles.d.ts`의 `declare module '@mattermost/compass-ui/styles'`·`'…/styles/standalone'` 2줄 | 포크는 compass-ui를 받지 않는다(`70658e18`). 선언이 있으면 compass-ui import가 타입 검사를 조용히 통과한다 | compass-ui 수용 시 |

**우리 맞춤.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `channels/src/plugins/channel_header_plug/channel_header_plug.test.tsx` (S1) | 테스트 추가 없음 | "Plugins" 툴팁 회귀 테스트 1건을 더했다. React 19.3에서 Fragment 자식이면 툴팁이 뜨지 않고 `onPointerDown` 경고가 난다. upstream `<span>` 변경 전 실패·후 통과 | — |
| `access_control/editors/cel_editor/editor.tsx` (S2) | `MONACO_EDITOR_OPTIONS`에 주석 4줄 + `editContext: false` | 포크 파일이 upstream 부모와 +41/−91 달라 `git apply`가 실패했다. 같은 자리에 같은 6줄을 손으로 넣었다. jsdom에 EditContext가 없어 테스트로 재현하지 못했다(upstream도 무테스트) | — |
| `platform/components/rollup.config.js` (S3) | `@rollup/plugin-typescript` → `@swc/core` `swc()`, `external: isExternal` | `swc()` 교체만 받고 `external: externals`를 유지했다. `isExternal()`은 제외한 compass-ui 이관(`e190c0f1`, #38903) 소속이다 | compass-ui 이관 수용 시 `isExternal` 함께 |
| `channels/package.json` `scripts.i18n-extract` (S3) | 작은따옴표, `../platform/components/src` 포함, `--ignore '../**/*.d.ts'` 추가 | 포크 문자열(큰따옴표, components 경로 없음, `localizeAndFormatMessage` 추가)을 유지하고 `--ignore "../**/*.d.ts"`만 넣었다 | — |
| `admin_console/settings_group.tsx`, `admin_console/types.ts`, `ldap_wizard/ldap_wizard.tsx` (S3) | 변경 없음(upstream LDAP 마법사 섹션 `subtitle`·`sectionTitle`은 문자열) | 포크 `f2513ec08f`가 이 값들을 `defineMessage`로 번역해서 생긴 결함을 고쳤다. `SettingsGroup`이 `subtitle`을 그대로 자식으로 그려 React가 던졌고, 타입은 `string`이라 TS5는 TS2322 6건, TS7은 TS2353 6건을 더 냈다. `SettingsGroup`이 MessageDescriptor `subtitle`을 `FormattedMessage`로 그리고, `AdminDefinitionConfigSchemaSection.subtitle`·`LDAPAdminDefinitionConfigSchemaSection.sectionTitle`을 `string \| MessageDescriptor`로 넓혔다. 회귀 테스트 `settings_group.test.tsx` | upstream이 같은 타입을 바꾸면 그쪽에 맞춘다 |

**기록해 둘 결과.** S2 뒤 `channels/dist`가 166.9MB → 199.6MB로 커졌다. monaco 0.57이 `languages: []`와 상관없이
TypeScript 언어 워커(`esm/vs/languages/features/typescript/`)를 별도 워커 청크로 넣어서다. `@mattermost/compass-icons`는
components `package.json`에서 0.1.61로 남는다(upstream 0.1.64는 이 세 커밋 밖의 변경).

## 문서 사이트 계보 복원 — `docs/`는 upstream 미러로 받고 저장소·도메인 값만 바꿨다

**upstream**: 뿌리 [`1d3bbc63`](https://github.com/mattermost/mattermost/commit/1d3bbc638b140e19541cdc4acb73d5dafa22c6ac)
(feat(docs): move docs-experimental content into monorepo docs/, #37330)부터 `587083dd`(2026-11-10, ledger 마지막
반영 커밋)까지 `docs/`와 문서 인프라를 건드린 커밋 196개. 작업 지시는 `spec-docs/upstream/upstream-docs-restore-directive.md`.
2026-11-11 반영.

**제외를 철회한 근거.** 2026-11-10 사용자 결정(지시문 §2-1).

- D1 본문 모델은 upstream 미러다. `docs/main`·`docs/develop` 본문을 고치지 않는다. 본문의
  `docs.mattermost.com` 절대 링크 2,034개도 그대로 둔다.
- D2 원칙 IV는 `docs/` 폴더에 한정해 다시 판정했다. `docs/` 안의 "Mattermost"는 upstream 문서의 출처를
  가리킨다. UI·이메일·서버 문자열에는 기존 규칙이 그대로 적용된다(`spec-docs/rebrand.md` 상표 절).
- D3 워크플로 파일은 전부 받고 자동 트리거는 인프라를 확보할 때까지 끈다.
- D4 Agents 문서 서브모듈은 유지하고 URL만 `okrbest/okrbest-plugin-agents`로 바꾼다.

**반영 방식과 수.**

| 그룹 | 수 | 정의 | 방식 |
|---|---|---|---|
| A | 110 | `docs/`만 바꾼 커밋 | `cherry-pick -x` |
| B (가) | 7 | `docs/`와 문서 인프라를 함께 바꾼 커밋(`1d3bbc63` `dd69d06d` `33eb5b1a` `5fbb2a32` `d584e926` `9fa53220` `c57df45d`) | `cherry-pick -x`. `1d3bbc63`의 `.gitignore` 충돌은 우리 내용 뒤에 upstream 블록을 붙여 풀었다 |
| B (나) | 13 | 코드 부분은 다른 계보로 제외한 커밋 | `docs/` 부분만 `git apply`, `Upstream-docs:` 트레일러 |
| C | 53 | 반영 당시 `docs/` 부분을 버린 커밋 | `docs/` 부분만 `git apply`, `Upstream-docs:` 트레일러 |
| D | 13 | `docs/`는 안 건드리고 문서 인프라만 만든 커밋 | `cherry-pick -x` |

D는 지시문 표에 없던 그룹이다. `docs-cd.yml`(`1b27d5d7`), AI 문서 봇(`3a1f5f0d` `27c501d2` `5427f6b0`
`e32d8734` `4f932a45` `356bdc7d`), 미리보기 수정(`2d8a5f94` `24a5dd28` `8828e5a2` `f292f95d`),
`docs-editor-review-label.yml`(`86ee66a9`), `docs-ime-render.yml` 수정(`9026858e`)이 여기에 든다.
지시문 §5.4~§5.7이 받으라고 한 파일을 이 커밋들이 만든다.

B (나) 13개: `4255e314`(channel_settings_modal), `2ba31db3`·`751b8cb6`(프리패키지 플러그인 버전),
`b2ce71db`(be 카탈로그, 포크에 원래 없음), `f434bd9d`(오프라인 문서 동봉, 아래 보류 참조),
`fbc17416`·`85b7d85b`(property v2), `e3d074ff`(compass-ui), `4527f4c1`(server import),
`c7ae9d59`·`10e1a4be`·`b4465ee1`(Global Attributes), `b9eed09f`(제외 계보 API 문서).

반영하지 않은 문서 인프라 커밋은 docs-impact-review·docs-needed 계열 24개다(`45f54a0e` 외).
별도 저장소 mattermost/docs를 보던 구형이고, upstream이 `27c501d2`(#38177)의 `docs-gap.yml`로
대체하며 지웠다. ledger 사유를 "upstream이 대체한 구형"으로 고쳤다.

**지금 바꾼 값.** 저장소·도메인·인프라를 가리키는 값만 바꿨다. 커밋 "docs(site): Mattermost 귀속 저장소·도메인
참조를 okrbest 값으로 치환".

| 파일 | 키 | upstream | okrbest |
|---|---|---|---|
| `docs/site/docusaurus.config.ts` | `url` | `https://docs.mattermost.com` | `https://docs.okrbest.com` |
| 〃 | `organizationName`·`projectName` | `mattermost` | `okrbest` |
| 〃 | `editUrl` 3곳 | `github.com/mattermost/mattermost/tree/master/docs/…` | `github.com/okrbest/okrbest/tree/master/docs/…` |
| 〃 | navbar·footer GitHub `href` | `github.com/mattermost/mattermost` | `github.com/okrbest/okrbest` |
| 〃 | Algolia `indexName` | `mattermost-docs` | `okrbest-docs` |
| `docs/site/scripts/check-egress.mjs` | `DOCS_HOST` | `docs.mattermost.com` | `docs.okrbest.com`. 미러 본문 때문에 `docs.mattermost.com`도 `DOCS_META_HOSTS`로 함께 허용 |
| `docs/site/scripts/check-egress.test.mjs` | 테스트 | — | `docs.okrbest.com` canonical·og 허용 테스트 1건 추가 |
| `.gitmodules` | agents 서브모듈 `url` | `mattermost/mattermost-plugin-agents` | `okrbest/okrbest-plugin-agents`. 경로와 gitlink(`c234d175`)는 그대로, okrbest 저장소 master의 조상이다 |
| `docs-preview-template.yml`·`docs-preview-cleanup.yml` | 버킷 접두어 | `mattermost/pr-N/` | `okrbest/pr-N/` |
| `docs-writer-merged-pr.yml` | App 토큰 `repositories` | `mattermost` | `okrbest` |
| 〃 | `GIT_USERNAME` 기본값 | `mattermost-docs-ai[bot]` | `okrbest-docs-ai[bot]` |
| `.github/prompts/` 3파일 | 사이트 도메인 | `docs.mattermost.com` | `docs.okrbest.com` |
| `docs-cd.yml` | `ONETRUST_DOMAIN_SCRIPT` (e125d79f, #40098, 2026-11-18 반영) | mattermost.com 소유 OneTrust ID `720431b2-…` 하드코딩 | `${{ vars.ONETRUST_DOMAIN_SCRIPT }}`. 우리 동의 관리 계정이 없어 비워 두고, 비면 배너·Cookie settings 버튼이 빠진다 |
| 〃 | `GTM_CONTAINER_ID` (2505339d, #40101, 2026-11-18 반영) | docs.mattermost.com GTM 컨테이너 `GTM-K874RWM` 하드코딩 | `${{ vars.GTM_CONTAINER_ID }}`. 우리 분석 계정이 없어 비워 두고, 비면(또는 OneTrust가 비면) GTM이 실리지 않는다 |

AWS 리전 `us-east-1`은 포크 워크플로와 같아 그대로 뒀다. `docs-cd.yml`의 OIDC 역할(`role-to-assume`)도
그대로 뒀다. 역할을 만들지 않기로 하면 포크 관례(액세스 키 시크릿)로 바꾼다.

**리브랜딩 과제로 넘긴 것.** 보이는 브랜드는 upstream 그대로 미러한다.

- `docusaurus.config.ts`: `title`('Mattermost Documentation'), `tagline`('Mission in Motion'), `favicon`,
  로고 `alt`, Forum `href`(forum.mattermost.com), 푸터 `copyright`
- `docs/site/static/img/brand/` SVG 4개(`icon-denim`·`icon-white`·`logo-horizontal-denim`·`logo-horizontal-white`),
  `docs/site/src/css`의 denim 테마 색. 교체 기준은 REBRAND.md 자산과 `webapp/channels/src/sass/okrbest/` 변수
- `docs/site/src`에서 "mattermost"가 나오는 15개 파일: `components/CompassIcon/index.tsx`,
  `components/DeploymentArchitectureBuilder/{data.ts,index.tsx,styles.module.css}`,
  `components/DeploymentAvailability/index.tsx`, `components/EditionAvailability/index.tsx`,
  `components/IMEDiagram/content/entadv.ts`, `components/PlanAvailability/index.tsx`,
  `components/PluginGoDocs/types.ts`, `components/SecurityUpdates/feed.ts`,
  `components/TryMattermostCTA/index.tsx`, `css/custom.css`, `css/tokens.css`, `theme/MDXComponents.tsx`,
  `theme/SearchPage/index.tsx`. 요금제·보안 공지 피드·체험 신청 URL이 여기 있다
- `docs/styles/Mattermost/` Vale 용어 규칙. 우리 규칙이 필요하면 `docs/styles/OKRBEST/`를 더한다
- `.github/prompts`·`.github/scripts/docs-ai`의 제품명 "Mattermost". writer의 `From Mattermost vX.Y`
  버전 앵커 정규식(`writer/files.mjs`)과 테스트, 본문 관례가 묶여 있어 함께 바꿔야 한다

**비워 둔 변수·시크릿.** 키 이름만 upstream과 맞췄다. 값이 들어오면 해당 워크플로 트리거를 되살린다.

| 워크플로 | 필요한 값 |
|---|---|
| `docs-cd.yml` | `vars.DOCS_DEPLOY_ROLE_ARN`, `vars.DOCS_BUCKET_NAME`, `vars.DOCS_CF_DISTRIBUTION_ID` |
| `docs-ci.yaml`·`docs-cd.yml` (선택) | `vars.ALGOLIA_APP_ID`, `vars.ALGOLIA_SEARCH_API_KEY`. 없으면 검색 없이 빌드된다 |
| `docs-cd.yml` (선택) | `vars.ONETRUST_DOMAIN_SCRIPT`. 우리 OneTrust 도메인 스크립트 ID. 없으면 쿠키 배너 없이 빌드된다 |
| `docs-cd.yml` (선택) | `vars.GTM_CONTAINER_ID`. 우리 GTM 컨테이너 ID(`GTM-…` 형식, 아니면 빌드 실패). OneTrust 값과 함께 있어야 실린다 |
| `docs-preview.yml`·`docs-preview-cleanup.yml`·`docs-preview-fork.yml` | `secrets.AWS_DOCS_PR_PREVIEW_KEY_ID`, `secrets.AWS_DOCS_PR_PREVIEW_SECRET_ACCESS_KEY`, `vars.DOCS_PREVIEW_BUCKET_NAME` |
| `docs-gap.yml`·`docs-review.yml`·`docs-writer-merged-pr.yml` | `secrets.ANTHROPIC_API_KEY`(이미 있음), `vars.DOCS_AI_GAP_MODEL`·`DOCS_AI_REVIEW_MODEL`·`DOCS_AI_ROUTER_MODEL`·`DOCS_AI_WRITER_MODEL`(기본값 `claude-sonnet-4-6`은 구형, 현재 모델 ID로 설정), `vars.DOCS_AI_MAX_REVISIONS`(선택) |
| `docs-writer-merged-pr.yml` | `vars.DOCS_AI_APP_CLIENT_ID`, `secrets.DOCS_AI_APP_PRIVATE_KEY`(okrbest 조직 GitHub App), `vars.DOCS_AI_BOT_LOGIN`·`DOCS_AI_GIT_USERNAME`·`DOCS_AI_GIT_EMAIL`(선택) |
| `docs-editor-review-label.yml` | 값 없음. 저장소에 `2: Editor Review` 라벨이 있어야 한다 |
| `docs-needed-reminder.yml` | 값 없음(GITHUB_TOKEN만 쓴다). 저장소 가드는 `okrbest/okrbest`로 바꿨다(bbbc593c, #40009, 2026-12-01 반영) |

**트리거를 끈 워크플로.** 커밋 "ci(docs): 문서 워크플로 자동 트리거를 인프라 확보 전까지 끈다".
`on:` 블록의 `push`·`pull_request`를 주석으로 남기고 `workflow_dispatch`만 둔다.

| 워크플로 | 끈 트리거 | 복원 조건 |
|---|---|---|
| `docs-ci.yaml` | `pull_request`·`push` | 값 없이 돈다. 가장 먼저 되살릴 후보 |
| `docs-ime-render.yml` | `pull_request` | 값 없이 돈다(GITHUB_TOKEN만 쓴다) |
| `docs-editor-review-label.yml` | `pull_request` | 라벨 생성 |
| `docs-cd.yml` | `push` | 배포 버킷·CloudFront·IAM 확보 |
| `docs-preview.yml`·`docs-preview-cleanup.yml` | `pull_request` | 미리보기 버킷·자격 확보 |
| `docs-gap.yml` | `pull_request` | 모델 변수 설정 |
| `docs-writer-merged-pr.yml` | `pull_request` | GitHub App·모델 변수 확보 |
| `docs-needed-reminder.yml` | `schedule`(매월 8·12일) | `docs-gap.yml`과 함께. 라벨을 붙이는 쪽이 꺼져 있으면 대상이 없다 |

원래 수동·호출 전용인 `docs-review.yml`·`docs-preview-fork.yml`·`docs-preview-template.yml`은 그대로다.

**보류.** [`f434bd9d`](https://github.com/mattermost/mattermost/commit/f434bd9d)(docs: ship offline documentation in the
release tarball, #38957)는 `docs/` 부분(`docs/scripts/build-offline-bundle.py`·README)만 받았다. 서버 코드 5파일
(`server/build/release.mk`, `server/channels/web/docs.go`·`docs_test.go`·`static.go`,
`server/cmd/mattermost/commands/docs.go`, +442줄)은 받지 않았다. 미러 상태의 Mattermost 브랜드 문서가 고객
설치본 `/_documentation`에 노출되어 D2 예외가 제품 배포본으로 넓어지기 때문이다. 복원 조건은 `docs/` 리브랜딩
완료와 릴리스 파이프라인(okrbest-deploy)의 문서 빌드·`DOCS_BUNDLE` 전달이다. 그때 후속 문서 핸들러 커밋과 함께
다시 본다(지시문 §5.9).

**검증(2026-11-11).**

- `git diff 587083dd HEAD -- docs/ .github/prompts .github/scripts/docs-ai '.github/workflows/docs-*' .gitmodules`:
  치환 커밋 전 차이 0. 치환 뒤에는 위 표의 파일만 다르다
- 서브모듈 `git submodule update --init`이 okrbest-plugin-agents에서 `c234d175`를 받고,
  `npm run stage:agents-docs`가 문서 12개·이미지 6개를 스테이징했다
- `docs/site`: `npm run typecheck` 오류 0, `npm run test:egress` 32/32, `npm run build` 성공,
  `npm run check:egress` "3346 html, 1 css, 1349 js, 0 external loads"
- 빌드 결과 `index.html`의 editUrl은 `github.com/okrbest/okrbest`만, canonical은 `docs.okrbest.com`이다.
  "Mattermost Documentation"은 이월이라 남는다
- 빌드 경고로 깨진 링크 24개(14페이지)가 나온다. 모두 upstream 본문 링크이고 `onBrokenLinks: 'warn'`이라
  빌드를 막지 않는다
- `.github/scripts/docs-ai` `npm test` 185/185

**후속 과제.** 본문의 `docs.mattermost.com` 절대 링크 2,034개·`forum.mattermost.com` 132개·
`developers.mattermost.com` 22개 처리(바꾸면 이후 본문 커밋이 adapt가 된다), `okrbest/okrbest-docs`(Sphinx)
보관, 위 리브랜딩 과제. 지시문 §10. 진행 상황은 `spec-docs/upstream/docs-site-followups.md`에서 추적한다.

## Cypress 의존성 갱신 — 포크에 남긴 S3·리포트 의존 6개를 지키고 lock은 upstream에 이식했다

**upstream**: [`8718ca0a`](https://github.com/mattermost/mattermost/commit/8718ca0ac356f027eb9b3b3cf23be437e7c42cfc)
(chore(e2e): upgrade Cypress dependencies, #39914) — 3파일 +235/-443, 2026-11-16 sync 반영(사용자 결정 adapt)

`package.json`·`package-lock.json`에서 merge-tree CONFLICT가 났다. 원인은 하나다. upstream은
[`bd0d8866`](https://github.com/mattermost/mattermost/commit/bd0d8866d623e77e48b36befca1ba66e0372c54f)(#37413)에서
S3 리포트 업로드와 그 의존을 지웠다. 우리는 그 커밋을 exclude해서 `e2e-tests/cypress/utils/artifacts.js`와 의존이 남아 있다.

**그대로 받은 것.**

- 직접 의존 6개 제거: `@cypress/request`, `@types/lodash`, `chai`, `jiti`, `mime`, `mocha-multi-reporters`.
  포크에서도 쓰지 않는다. `chai`는 Cypress가 전역으로 주므로 `tests/support/chai.ts`에 import가 없고,
  리포터는 `cypress-multi-reporters`를 쓴다
- 버전 갱신 전부: cypress 15.20.1→15.21.1, axios 1.19.0→1.21.1, express 5.2.1→5.3.0(proxy-addr critical 권고 해소),
  eslint·globals·mochawesome·pg·uuid·yargs 등
- `e2e-tests/.ci/server.generate.sh`의 `cypress/browsers` 이미지 태그(node-24.22.1·chrome-156)

**고친 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `e2e-tests/cypress/package.json` | `@aws-sdk/client-s3`·`@aws-sdk/lib-storage`·`async`·`@types/async`·`recursive-readdir`·`@types/recursive-readdir`가 없다 | 6줄을 기존 버전 그대로 남겼다(`artifacts.js`가 쓴다) | bd0d8866의 S3 제거를 받거나 별도 정리 과제로 지울 때 같이 지운다 |
| `e2e-tests/cypress/package-lock.json` | upstream 재생성본 | upstream lock을 출발점으로 삼고, 기존 lock에서 포크 고유 항목 44개(AWS SDK·smithy 계열, async, recursive-readdir 등)를 버전 그대로 이식한 뒤 `npm install --package-lock-only`를 안정될 때까지(2회) 돌렸다. upstream에 있는 항목은 전부 upstream과 바이트 단위로 같다. 새로 생긴 것은 `@aws-sdk/lib-storage/node_modules/buffer@5.6.0` 하나다(루트 `buffer`가 5.7.1로 올라가 lib-storage의 고정 버전을 중첩 설치) | 위와 같다 |

기존 lock 위에서 바로 재생성하는 방법은 버렸다. npm이 기존 전이 의존 버전(@babel·acorn·body-parser 등 30여 개)을 그대로 붙잡아
upstream lock과 어긋났기 때문이다. upstream lock만으로 재생성하면 AWS SDK 전이 의존이 새로 풀려
(`@smithy/core` 3.26→3.40 등) 이번 커밋 범위 밖의 변경이 섞였다.

**검증(2026-11-16, Node v24).**

- `CYPRESS_INSTALL_BINARY=0 npm ci --ignore-scripts` 성공
- `npm run check`(eslint) 오류 0, 경고 5(기존 max-lines)
- `npm run check-types` 오류 10건. master 의존성으로 같은 디렉터리에서 다시 재도 같은 10건이 나온다(diff 0, 기준선)
- `npm audit`에 critical 없음(low 8·moderate 4·high 2)

## 문서 깨진 링크 정리와 CI 차단 — 절대 링크 검사에 okrbest 호스트를 더하고 onBrokenLinks는 warn으로 뒀다

**upstream**: [`2cce4231`](https://github.com/mattermost/mattermost/commit/2cce4231cbe50fb4a5cf4b276c1fe8345e6551d7)
(docs: fix broken internal links and fail CI on new ones, #39953) — 32파일 +223/-65, 2026-11-16 sync 반영(사용자 결정 adapt)

merge-tree는 CLEAN이었다. 문서 인프라 기본 판정(ㄴ)에 따라 Mattermost 귀속 도메인 값을 손봤고,
property v2 API를 exclude한 탓에 생기는 깨진 링크 때문에 빌드 정책 한 줄을 upstream과 다르게 뒀다.

**그대로 받은 것.** `docs/develop`·`docs/main` 본문 24파일의 링크·앵커 수정, `PluginGoDocs`·`PluginJsDocs`·
`PluginManifestDocs`의 `collectAnchor` 등록, IME 다이어그램 갱신, `onBrokenMarkdownLinks: 'throw'`,
`onBrokenAnchors: 'warn'`, `package.json`의 `check:absolute-links` 스크립트, `docs-ci.yaml`의 검사 단계.

**고친 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `docs/site/scripts/check-absolute-docs-links.mjs` `ABSOLUTE_LINK` | `docs.mattermost.com`만 잡는다 | `docs\.(?:okrbest\|mattermost)\.com`으로 두 호스트를 잡는다. 실패 메시지도 두 호스트를 적는다. `// okrbest:` 주석. `check-egress.mjs`의 `DOCS_HOST`·`UPSTREAM_DOCS_HOST` 처리와 같은 기준이다 | 본문 절대 링크를 okrbest로 바꾸는 후속 과제 때 `mattermost` 쪽을 뺄지 다시 본다 |
| `.github/workflows/docs-ci.yaml` 단계 이름 | `Check absolute docs.mattermost.com links` | `Check absolute docs.okrbest.com / docs.mattermost.com links` | 위와 같다 |
| `docs/site/docusaurus.config.ts` `onBrokenLinks` | `'throw'` | `'warn'`. `// okrbest:` 주석 | property v2 API(`api/v4/source/properties.yaml`, `introduction.yaml`의 `properties`·`custom profile attributes` 태그)를 받으면 `'throw'`로 되돌린다 |

`onBrokenLinks`를 `throw`로 두면 빌드가 실패한다. 남는 깨진 링크는
`docs/develop/integrate/plugins/components/server/property-system.md:279`의 `/api/reference/properties`·
`/api/reference/custom-profile-attributes` 두 개다. 이 본문은 59f7cfbc에서 `docs/` 부분만 받았다. 그런데 링크 대상 태그
페이지가 포크 API 레퍼런스에서는 생성되지 않는다. `properties.yaml`이 없고, `custom_profile_attributes.yaml`은 있지만
`introduction.yaml` `tags:`에 태그가 등록되어 있지 않다. 본문은 미러 원칙(D1)대로 고치지 않았다.
그 대가로 새로 깨진 사이트 내부 링크를 빌드가 막지 못한다(빌드 로그에 경고로만 남는다).

**검증(2026-11-16, Node v24).** 서브모듈 `docs/vendor/mattermost-plugin-agents`를 `c234d175`로 초기화한 뒤 실행했다.

- `npm run typecheck` 오류 0
- `DOCUSAURUS_SSR_CONCURRENCY=2 npm run build` 성공. 기본 동시 실행 수로는 SSG 단계에서 `ENOMEM`으로 죽는다(환경 문제)
- 깨진 링크 경고가 24개(11-11 기준)에서 위 2개로 줄었다. broken anchor 경고는 남는다(upstream도 `warn`)
- `npm run postbuild` 후 `BASE_URL=/ npm run check:absolute-links`: "2006 absolute link(s) across 584 content files, 0 unresolved"
- `npm run test:egress` 32/32, `npm run check:egress` "3346 html, 1 css, 1349 js, 0 external loads"

## 메시지 메뉴의 Quote — Post Attributes·quarantine 문맥 코드와 TipTap 3파일을 버렸다

**upstream**: [`6db12d1e`](https://github.com/mattermost/mattermost/commit/6db12d1e896135977cbc319a2d61beac52f9a42e)
(Add "Quote" to the post dot menu, #39484) — 12파일 +403/-11, 2026-11-16 sync 반영(사용자 결정 adapt)

선택 영역 인용(`14d1483e0c`, upstream caaec8cd adapt)의 후속이다. 메뉴 항목은 그때 받은 `quoteTextFromPost`·
`canQuoteFromPost`·pending quote 경로를 그대로 탄다. 포크의 `usePendingQuote`가 Lexical `appendQuote`로 이어지므로
포크 입력창에서도 동작한다.

**그대로 받은 것.** `dot_menu.tsx`의 Quote 항목·단축키 Q·`canQuotePost`, `index.ts`의 `canQuote`·`quoteTextFromPost`,
`en.json` `post_info.quote`, `dot_menu.test.tsx`의 `quote` describe 3개, `dot_menu_empty`·`dot_menu_mobile` 테스트의
prop 추가, Playwright `post_dot_menu.ts` `quoteMenuItem`, `intro_channel.spec.ts` 포커스 순서.

**버린 것.**

| 위치 | upstream | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `dot_menu.tsx` | `FormatListBulletedIcon` import, `showPostAttributes`와 `secondSectionHasItems`의 그 조건 | 3-way 충돌 문맥으로 끼어든 Post Attributes 계보 코드다. 이 커밋의 변경이 아니다 | Post Attributes 계보 수용 시 |
| `index.ts` | `hasPostAttributes` 계산 블록(`getPostAttributeFields`·`canEditPostAttributeValue` 등) | 위와 같다 | 위와 같다 |
| `dot_menu.test.tsx` | `the Attributes menu item` describe 전체, import의 `PostTypes` | 위와 같다(`waitFor`는 quote 테스트가 써서 받았다) | 위와 같다 |
| `en.json` | `post_info.quarantine` | 충돌 문맥으로 끼어든 콘텐츠 모더레이션 계보 키다 | 콘텐츠 모더레이션 계보 수용 시 |
| `advanced_text_editor/wysiwyg_editor/` 3파일(`wysiwyg_editor.tsx`·`wysiwyg_markdown.ts`·`wysiwyg_editor_interactions.test.tsx`) | 빈 TipTap 에디터에 인용을 넣을 때 caret을 인용 아래 빈 문단에 두고 debounce를 즉시 flush한다 | TipTap을 받지 않았다. 포크 입력창은 Lexical이고 인용은 `LexicalTextEditorHandle.appendQuote`가 넣는다 | TipTap 수용 시 |
| `post_dot_menu_quote.spec.ts` | `WYSIWYG editor` describe(테스트 1개)와 `setWysiwygUserPreference`·`WysiwygEditor` import | 포크 Playwright lib에 없다. 선택 영역 인용 스펙도 같은 블록을 버렸다 | TipTap 수용 시 |

`ko.json`의 `post_info.quote` 번역은 이 커밋에서 넣지 않았다(sync i18n 예외, 세션 마감 보고에 올린다).

## 로그인 활성 검사의 error 전환 — scoped import 테스트 파일 hunk를 버렸다

**upstream**: [`c83f84c1`](https://github.com/mattermost/mattermost/commit/c83f84c1aa34fcad50febc8faa907665a7e79b9e)
(drip: AppError -> error: user active check, #39962) — 3파일 +9/-9, 2026-11-16 sync 반영(사용자 결정 adapt)

`authentication.go`·`login.go`는 그대로 받았다. `checkUserNotDisabled`가 `error`를 돌려주고 호출부 4곳이 `model.AsAppError`로 감싼다.

**버린 것.**

| 위치 | upstream | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `server/channels/app/import_imported_users_test.go` | `TestScopedImportImportedUsersActive`·`Inactive`의 `assert.Nil`/`NotNil` → `assert.NoError`/`Error` 2줄 | 파일이 포크에 없다. scoped import 계보(41c482b4, spec 전환)가 만든 파일이다 | 그 spec을 구현해 파일을 들일 때 `error` 반환에 맞춰 이 단언을 쓴다 |

## System Scheme의 Outgoing OAuth 권한 저장 — 제품 전환 메뉴 수정을 팀 메뉴로 옮겼다

**upstream**: [`b0aeaa3c`](https://github.com/mattermost/mattermost/commit/b0aeaa3c872f8070ded017a9e3dc18fc7576a798)
([MM-71370] Fix Manage Outgoing OAuth Credentials not saving in System Scheme, #39706) — 8파일 +189/-5, 2026-11-16 sync 반영(사용자 결정 adapt)

**그대로 받은 것.** `utils/constants.tsx` `PermissionsScope`의 `MANAGE_OUTGOING_OAUTH_CONNECTIONS: 'system_scope'`(본 수정),
`permissions_tree.test.tsx`·`permission_system_scheme_settings.test.tsx`의 새 테스트, `backstage/index.ts`의 조건 추가와
`mapStateToProps` export, 새 `backstage/index.test.ts`.

**옮긴 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `global_header/left_controls/switch_product_menu/` 3파일(`switch_product_menu.tsx`·`switch_product_integrations_menuitem.tsx`·그 테스트) | 제품 전환 메뉴 Integrations 항목에 `haveEnabledOutgoingOAuthConnections && 시스템 권한 MANAGE_OUTGOING_OAUTH_CONNECTIONS` 조건을 더하고 테스트 3개를 추가 | 파일을 받지 않았다. 포크는 spec 017(`f95ba5a8d7`)에서 제품 전환 메뉴를 없앴고(913291dd exclude), Integrations 항목은 `sidebar/sidebar_header/sidebar_team_menu.tsx` `AdminToolsSection`으로 옮겨 있다 | 제품 전환 메뉴를 되살릴 때 |
| `sidebar/sidebar_header/sidebar_team_menu.tsx` `showIntegrations` | (upstream에 없는 파일) | `canManageOutgoingOAuthConnections`(`EnableOutgoingOAuthConnections === 'true'` && `haveISystemPermissionFromRoles(MANAGE_OUTGOING_OAUTH_CONNECTIONS)`)를 OR로 더했다. 기존 조건은 그대로다 | — |
| `sidebar_team_menu.test.tsx` | (위 테스트 3개) | 같은 세 경우(켜짐+시스템 권한 → 보임, 팀 role로만 → 숨김, 꺼짐 → 숨김)를 팀 메뉴 기준으로 옮겼다. 구현 전 "보임" 1건만 실패하는 것을 확인했다 | — |

**검증(2026-11-16, /tmp worktree).** jest `sidebar_header`·`backstage`·`permission_schemes_settings` 18 스위트 166건 통과,
eslint 오류 0, `npm run check-types` 오류 7건은 기준선과 같다(diff 0).

## 권한 그룹 펼침 잘림 수정 — 시스템 스킴 스냅샷은 포크 상태로 다시 생성했다

**upstream**: [`bc151c65`](https://github.com/mattermost/mattermost/commit/bc151c65fae68c10806e29c352439c2dc16eb1d7)
(MM-71832: Stop clipping rows in expanded permission groups, #39956) — 4파일 +7840/-7202, 2026-11-16 sync 반영(사용자 결정 adapt)

버린 코드는 없다. `permission_group.tsx`의 wrapper div, `_permissions.scss`의 grid 애니메이션, `permission_group.test.tsx.snap`은 그대로 받았다.

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `permission_system_scheme_settings/__snapshots__/permission_system_scheme_settings.test.tsx.snap` | upstream 트리에서 다시 생성한 스냅샷 | 포크 스냅샷(리브랜드·role 표시명·b0aeaa3c 테스트가 upstream과 다르다)을 기준으로 `npm run test -- … -u`로 다시 생성했다. `git diff -w`로 보면 삭제 0줄, 추가는 `permission-group-permissions-content` wrapper div와 닫는 태그뿐이다 | — (cdd96ece가 webapp 스냅샷 테스트를 지우면 함께 사라진다) |

## 서버 로그 스캔 시간·크기 상한 — scanLimited 안내를 포크 SectionNotice로 옮기고, 잘림 안내 삭제를 받았다

**upstream**: [`c89ca100`](https://github.com/mattermost/mattermost/commit/c89ca100dc71e394dd8b707a44595637a85e2114)
([MM-71587] Bound Server Logs scans with a time and size budget, #39645) — 23파일 +767/-133, 2026-11-16 sync 반영(사용자 결정 adapt)

**그대로 받은 것.** 서버 `platform/log.go`·`log_reader.go`(20초·1 GiB 상한, `scan_limited` 항목)와 테스트, `api/v4/source/system.yaml`,
redux 액션·리듀서·셀렉터와 테스트, `client4.ts`(AbortSignal), `@mattermost/types` `admin.ts`, `logs.tsx`·`index.ts`·`types.ts`,
`log_list.scss` `&__notice-line`, `log_list.tsx`의 하단 건수 `N+` 표시(`showingCapped`·`showingMatchesCapped`), Playwright 스펙,
`en.json` 키 9개 추가·4개 삭제.

**고친 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `log_list.tsx` scanLimited 안내 | compass-ui `SectionNotice`에 `className='LogViewer__notice'`·`description` prop | 포크 `components/section_notice`에는 두 prop이 없다. `<div className='LogViewer__notice'>`로 감싸고 description 내용(노드별 줄 + 안내 문구)을 children으로 넘겼다. `// okrbest:` 주석. d62af319 때와 같은 처리다 | compass-ui 수용 시 |

**삭제한 것(upstream이 지웠고 포크도 따랐다).** upstream 부속 커밋 [MM-71392] "Drop the Server Logs truncation banner"가 잘림
안내 배너를 없애고 하단 건수 뒤에 `+`를 붙이는 방식으로 바꿨다. 포크의 배너는 d62af319 adapt 때 포크 `SectionNotice`로 옮긴 형태였고,
이번에 통째로 지웠다. `General` import(`LOGS_PAGE_SIZE_DEFAULT` 용)도 같이 빠졌다. `ko.json`에는 이 4개 키 번역이 없어 orphaned는 생기지 않는다.

지운 `en.json` 키(4개)

| 키 | 지운 원문 |
|---|---|
| `admin.logs.truncated.title` | Only the latest {limit, number} entries are shown |
| `admin.logs.truncated.titleNodes` | Only the latest {limit, number} entries from each node are shown |
| `admin.logs.truncated.description` | Older entries aren't loaded or counted. Download the log file to see them. |
| `admin.logs.truncated.descriptionNodes` | Older entries aren't loaded or counted. |

지운 포크 배너(`log_list.tsx`, 변경 전 946행부터)

```tsx
{truncated && (
    <div className='LogViewer__notice'>
        <SectionNotice
            type='info'
            title={showNodes && !selectedNode ? (
                <FormattedMessage
                    id='admin.logs.truncated.titleNodes'
                    defaultMessage='Only the latest {limit, number} entries from each node are shown'
                    values={{limit: General.LOGS_PAGE_SIZE_DEFAULT}}
                />
            ) : (
                <FormattedMessage
                    id='admin.logs.truncated.title'
                    defaultMessage='Only the latest {limit, number} entries are shown'
                    values={{limit: General.LOGS_PAGE_SIZE_DEFAULT}}
                />
            )}
        >
            {showNodes ? (
                <FormattedMessage
                    id='admin.logs.truncated.descriptionNodes'
                    defaultMessage="Older entries aren't loaded or counted."
                />
            ) : (

                // Download saves the log file of the node serving the request, so it's only offered with a single node
                <FormattedMessage
                    id='admin.logs.truncated.description'
                    defaultMessage="Older entries aren't loaded or counted. Download the log file to see them."
                />
            )}
        </SectionNotice>
    </div>
)}
```

## Membership Policies 목록 검색 e2e — 페이지 객체 locator를 포크 마크업에 맞췄다

**upstream**: [`db408425`](https://github.com/mattermost/mattermost/commit/db408425b40f6843c87b64ac3e8af52396ad6783)
(fix(e2e): search the Membership Policies list instead of assuming page 1, #39875) — 4파일 +51/-6, 2026-11-16 sync 반영(사용자 결정 adapt)

**그대로 받은 것.** `apostrophe_values.spec.ts`의 `searchPolicy` 사용, 새 페이지 객체 `system_attributes/membership_policies.ts`(locator 하나 빼고),
`system_console.ts`의 `membershipPolicies` 등록 3줄.

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `membership_policies.ts` `container` | `getByRole('region', {name: 'Membership Policies', exact: true})` | `locator('.PolicyTable')`. `// okrbest:` 주석. upstream `policies.tsx`는 compass `AdminPanel`이 region을 만들지만, 포크 `policies.tsx`는 compass-ui를 빼고 `<div className='PolicyTable'>`·`<h1>` 구조라 그 region이 없다. 검색 입력(placeholder `Search`)은 포크 `DataGrid`에도 있어 그대로 맞는다 | compass-ui `AdminPanel` 수용 시 |
| `system_console.ts` | 충돌 문맥에 `SessionAttributes`·`BoardAttributes`·`GlobalAttributes` import·필드가 함께 온다 | 받지 않았다. 제외한 property v2 계보(Global/Board Attributes, Session Attributes)의 페이지 객체다 | 그 계보 수용 시 |
| `specs/functional/system_console/abac/policies/ranked_operators.spec.ts` | 같은 `searchPolicy` 교체 | 파일이 포크에 없다(rank 속성 계보 제외) | rank 속성 계보 수용 시 |

## 세션 조회 실패 메시지 정리 — 포크에 없는 session attributes 테스트 단언을 버렸다

**upstream**: [`d8a487e7`](https://github.com/mattermost/mattermost/commit/d8a487e792643177d37e2fb2ba4a49fd9430bfd2)
(MM-71509: update session lookup messages, #39603) — 13파일 +248/-57, 2026-11-16 sync 반영(사용자 결정 adapt)

aeca0518(토큰 로그 제거)의 후속이다. `session.go`의 `redactedTokenParams` 제거와 `api.context.invalid_session.error` 전환,
detail의 `session_id`·`remote_id`·`token_id`·`user_id`, `web_conn.go` `sessionLogFields`, store 문구, 테스트(`session_test.go`·
`web/handlers_test.go` 등), server `en.json`을 그대로 받았다.

| 위치 | upstream | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `server/channels/app/session_attributes_test.go` 432행 부근 | `TestProcessSessionAttributesRequest`의 `getErr.Id` 단언을 `invalid_token.error` → `invalid_session.error`로 | 포크 파일에 그 단언이 있는 테스트가 없다. 3-way 충돌 문맥으로 제외 계보(클라이언트 속성 헤더·TLS device ID·`TrustProxyDeviceIdentityHeader`) 서브테스트 수십 줄이 함께 온다 | session attributes 확장 계보 수용 시 이 단언을 새 id로 쓴다 |

**i18n.** server `ko.json`의 `api.context.invalid_token.error`("유효하지 않은 세션 토큰={{.Token}}, err={{.Error}}")가 orphaned가 된다.
CI `i18n-check-empty`는 webapp 카탈로그만 보므로 막히지 않는다. 새 키 `api.context.invalid_session.error` 번역과 함께 sync 예외 규칙대로 후속 작업으로 넘겼다.

## Calls 가이드 링크·오프라인 번들 모양 검사 — 꺼 둔 Docs CI 트리거에는 주석으로만 경로를 더했다

**upstream**: [`75dd22f3`](https://github.com/mattermost/mattermost/commit/75dd22f30ce352a1b13f161bba66d48e2f78134d)
(docs: fix Calls deployment guide links that break the offline docs build, #39990) — 2파일 +13/-8, 2026-11-16 sync 반영(사용자 결정 adapt)

`calls-deployment-guide.mdx` 링크 6개, `docs-ci.yaml`의 egress 재빌드 `BASE_URL: /_documentation/`·단계 이름·주석은 그대로 받았다.

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `.github/workflows/docs-ci.yaml` `on.pull_request.paths`·`on.push.paths` | `".github/workflows/docs-ci.yaml"` 추가 | 포크는 자동 트리거를 주석으로 꺼 두었다(문서 사이트 계보 복원 절). 주석 블록 안 두 `paths` 목록에 같은 줄을 넣어, 트리거를 되살리면 upstream과 같아지게 했다 | 트리거 복원 시 주석을 푼다 |

**검증(2026-11-16).** `BASE_URL=/_documentation/ DOCUSAURUS_SSR_CONCURRENCY=2 npm run build` 성공. 깨진 링크 경고는 property-system 2개(기존,
`onBrokenLinks: 'warn'` 사유)뿐이다. `npm run check:egress` "3346 html, 1 css, 1349 js, 0 external loads".

## webapp 스냅샷 테스트 전면 제거 — 충돌 31파일은 포크 테스트를 지키고 스냅샷만 걷어냈다

**upstream**: [`cdd96ece`](https://github.com/mattermost/mattermost/commit/cdd96ece41a21f1880f3e877d1abb2eba950187e)
(Remove all webapp snapshot tests, #39970) — 807파일 +541/-217310, 2026-11-16 sync 반영(사용자 결정 adapt). 포크 결과 802파일 +706/-185285.

**그대로 받은 것.** 충돌 없는 파일 전부(스냅샷 단언·스냅샷 전용 케이스 삭제, 이름 바꾸기, 단언 채우기), ESLint `no-restricted-properties`
스냅샷 matcher 금지(`webapp/channels`·`platform/components`·`platform/shared` eslint config), `test:updatesnapshot` 스크립트·jest
`snapshotFormat` 제거, `react_testing_utils.tsx`·테스트 문서 정리.

**충돌 해소 원칙.**

- modify/delete 218건(217건 `.snap`, 포크 스냅샷이 리브랜드·포크 UI로 달랐다. 나머지 1건은 upstream이 빈 파일이 되어 지운 `search_results/files_filter_menu.test.tsx`): upstream대로 지웠다.
- deleted in HEAD 1건(`widgets/modals/components/checkbox_setting_item.test.tsx`, 포크가 이미 지운 테스트): 지운 상태를 유지했다.
- 내용 충돌 31건: 포크 테스트 내용(포크 전용 테스트·한국어 이름·리브랜드 문자열·포크 UI 단언)을 지키고 upstream 규칙대로 스냅샷 단언과
  스냅샷 전용 케이스만 걷어냈다. upstream이 스냅샷 대신 넣은 동작 단언은 포크 컴포넌트에서 참일 때만 받았다. 충돌 문맥으로 끼어든 제외 계보
  테스트(boards `channelKind`, `ChannelIconOverride`, Session Attributes, Compass AdminPanel·Checkbox·Switch, mention filters, managed category,
  imported inactive 태그 등)는 받지 않았다.
- 테스트가 하나도 안 남아 빈 스위트가 되는 파일(jest가 실패한다)은 포크 동작에서 참인 테스트를 하나 남기거나 옮겨 썼다. 단, `user_profile.test.tsx`는
  upstream처럼 지웠다(포크 테스트 5개가 모두 스냅샷 전용, upstream 대체 테스트는 포크에 없는 imported inactive 태그 검사).

**포크 쪽으로 판단한 곳**(받지 않은 upstream 대체 테스트, 또는 포크 동작에 맞춰 옮겨 쓴 테스트)

| 파일(`webapp/channels/src/components/` 아래) | 포크 처리 |
|---|---|
| `admin_console/admin_sidebar` | Session Attributes 순서 테스트 버림(섹션 없음). 포크 Site health·Workspace Optimization 테스트 유지 |
| `admin_console/team_channel_settings/channel/details/channel_details` | session attributes 제외 테스트 버림. 빈 스위트 방지로 "should render channel configuration with members section" 새로 씀 |
| `admin_console/team_channel_settings/team/details/team_modes` | upstream "omits separator…" 유지, "keeps separator … when ABAC row follows" 버림(e3d074ff Compass Switch 계보, 포크는 `last={syncChecked}`). e3d074ff 수용 시 다시 충돌한다 |
| `suggestion/search_channel_suggestion` | plugin override 아이콘 테스트 버림. fallback 테스트를 "should render globe icon for open channel"로 옮겨 씀 |
| `post_view/post_add_channel_member`, `post_view/combined_system_message`, `channel_view`, `edit_channel_purpose_modal` | board 관련 테스트 버림(boards 계보 없음) |
| `channel_selector_modal` | `ChannelIconOverride` 테스트 3개 버림 |
| `card` | `disableExpandAnimation` 테스트 2개 버림. 빈 스위트 방지로 upstream `transitionend` 테스트 유지(포크 `card_body.tsx`에 같은 동작) |
| `channel_invite_modal/team_warning_banner` | board 문구 테스트를 채널 문구 테스트로 옮겨 씀 |
| `admin_console/license_settings` | Compass panel-card·banner 테스트 2개 버림(13ce8add) |
| `sidebar/sidebar_category` | upstream "Favorites category should not render" 거부(포크 Slack식 사이드바는 반대로 보여 준다) |
| `admin_console/data_retention_settings/global_policy_form` | `#global_policy.AdminPanel` 단언 버림(포크 마크업은 `className='global_policy'`) |
| `channel_header` | 스냅샷 전용 13개 삭제. pin·files·members 활성 상태, files 비활성, board 테스트 버림(포크에 Pin·Files 버튼 없음). 포크 "우측 운영 아이콘(US2)" 블록 유지 |
| `admin_console/access_control/policy_details/channel_list` | Compass Checkbox 전제(`data-testid`·`aria-checked`) 테스트 2개를 포크 체크박스(`id`·`indeterminate`·`toBeChecked`)로 옮겨 씀 |
| `global_header/center_controls/global_search_nav` | mention filters 전제 테스트를 포크 동작("opens mentions when another view is showing")으로 옮겨 씀 |
| `sidebar/sidebar_channel/sidebar_channel_menu` | managed category 테스트 버림(`isChannelInManagedCategory` 없음) |
| `widgets/admin_console/admin_panel_togglable` | Compass collapse 클래스 단언을 포크 `closed` 클래스 기준으로 옮겨 씀 |
| `sidebar/channel_filter` | 포크 쪽 그대로(Slack식 "Filter" 드롭다운 테스트). upstream `.SidebarFilters_filterButton` 토글 테스트는 포크 UI에 맞지 않는다 |
| `admin_console/group_settings/group_details/group_profile_and_settings` | 포크 문자열 "Enable Group Mention"(단수) 유지 |

**검증(2026-11-16, /tmp worktree, 변경 전 HEAD를 별도 worktree에서 같은 파일 집합으로 측정).**

- 스냅샷 matcher(`toMatchSnapshot`·`toMatchInlineSnapshot`·`toThrowErrorMatching*`)·충돌 마커·`__snapshots__` 디렉터리 0건
- jest(수정·충돌 테스트 299 스위트): 변경 전 3222건 중 실패 16 → 변경 후 2566건 중 실패 4. 새 실패 0. 남은 4건은 `about_build_modal`의
  기존 실패(리브랜드 문자열 "Mattermost Entry"·"Mattermost Team Edition" 불일치)로, 그중 3건은 upstream이 이름만 "should render for … edition"으로 바꿨다.
  사라진 12건은 `sidebar_channel_menu` 10건(실패 원인이 스냅샷 단언이었다)·`custom_terms_of_service_settings`·`invite_members` 스냅샷 단언이다
- `platform/components` 수정 테스트 2 스위트 통과
- channels eslint 오류 106건(기준선과 diff 0, 새 `no-restricted-properties` 위반 0), `platform/components`·`shared` eslint 개수 기준선과 같음, `check-types` 기준선과 같음

## 문서 Editor Review 라벨 범위 축소 — 꺼 둔 트리거의 paths는 주석 안에서 바꿨다

**upstream**: [`dc6bec2c`](https://github.com/mattermost/mattermost/commit/dc6bec2c0dc3883d772a9ea36083e9613d5a1fb3)
(ci(docs): apply Editor Review only for TOC changes and new pages, #40010) — 1파일 +39/-8, 2026-11-16 sync 반영(사용자 결정 adapt)

상단 설명 주석과 라벨 단계 스크립트(`gh api`로 목차 변경·`docs/main` 새 페이지를 찾을 때만 라벨)는 그대로 받았다.

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `.github/workflows/docs-editor-review-label.yml` `on.pull_request.paths` | `docs/**`(site·vendor 제외) → `docs/main/**`·`gen-documentation-sidebar.mjs`·`sidebars/documentation.ts` | 자동 트리거를 주석으로 꺼 둔 상태라 주석 블록 안 목록을 새 값으로 바꿨다. 포크가 더한 `workflow_dispatch`는 유지 | 트리거 복원 시 주석을 푼다 |

## 번역 서버 링크 제거 — 포크 콘솔 구조에 맞춰 옮기고 ko.json 고아 키 2개를 지웠다

**upstream**: [`5bb4671a`](https://github.com/mattermost/mattermost/commit/5bb4671a26106b22175b3716af08f9a842845fca)
([MM-71873] Remove translate.mattermost.com links from webapp, #40023) — 5파일 +13/-39, 2026-11-16 sync 반영(사용자 결정 adapt)

포크는 문구를 "OKR.BEST Translation Server"로 리브랜드했지만 링크는 `translate.mattermost.com`(운영 중단)을 가리키고 있었다. upstream처럼 지웠다.

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `admin_console/localization/localization.tsx` | compass `AdminPanel` 구조로 바뀐 파일에서 문구·링크 제거 | 포크는 `SectionHeader`·`SectionContent` 구조를 유지한다(3-way 문맥의 AdminPanel은 받지 않았다). 이 커밋 변경만 옮겼다 — 메시지 id `availableLocalesDescription` → `availableLocalesHelpText`, 문구 끝 번역 서버 문장 삭제, `link` value·`ExternalLink` import 삭제 | — |
| `manage_languages.tsx`·`en.json` | 문장·링크·키 삭제 | 포크 리브랜드 문자열 때문에 충돌했을 뿐 삭제 대상은 같다. upstream대로 지웠다 | — |
| `manage_languages.test.tsx` | 새 테스트가 "Select which language Mattermost displays…"를 찾는다 | 포크 문구 "Select which language OKR.BEST displays…"로 바꿨다(`// okrbest:` 주석) | — |
| `webapp/channels/src/i18n/ko.json` | (upstream은 ko를 건드리지 않는다) | en에서 빠진 키 2개를 지웠다. 그대로 두면 orphaned로 `i18n-check-empty`가 CI에서 실패한다. 새 키 `availableLocalesHelpText` 번역은 후속 작업 | 번역 서버 안내를 되살릴 때 아래 번역을 다시 쓴다 |

**지운 `ko.json` 번역**

| 키 | 지운 번역 |
|---|---|
| `admin.general.localization.availableLocalesDescription` | `<strong>설정 > 표시 > 언어</strong>`에서 사용할 언어를 설정합니다(지원되는 모든 언어를 사용하려면 비워두세요.) 새 언어를 수동으로 추가하는 경우에는 이 설정을 저장하기 전에 `<strong>기본 클라이언트 언어</strong>`를 추가해야 합니다.\n\n번역을 도와주시겠어요? `<link>OKR.BEST Translation Server</link>`에 가입한 후 기여해 주세요. |
| `user.settings.languages.promote2` | 번역에 도움을 주고 싶으신가요? `<link>OKR.BEST 번역 서버</link>`에 참여하여 기여하세요. |

**지운 포크 문구**(`manage_languages.tsx`): `Would you like to help with translations? Join the <link>OKR.BEST Translation Server</link> to contribute.` (링크 `http://translate.mattermost.com`)

**검증(2026-11-16, /tmp worktree).** jest `manage_languages`·`localization` 2 스위트 7건 통과, `i18n-check-empty` 통과, eslint 문제 0, `check-types` 기준선과 같다.

## changelog 생성기 dry run 수정 — config-change-checker 2파일만 받고 생성기 5파일은 버렸다

**upstream**: [`3c6e3e09`](https://github.com/mattermost/mattermost/commit/3c6e3e099092e92155b1a3d1084b227b70b88305)
(Changelog generator: fixes from the v12.2.0 dry run, #39932) — 7파일 +697/-27, 2026-11-17 sync 반영(사용자 결정 adapt)

한 커밋에 두 계보가 섞여 있다. 포크가 PR마다 돌리는 config-change-checker 수정만 받았다. `_route_prefixes`가 서브라우터 접두어를 `APIRoot`(`/api/v4`)·`APIRoot5`(`/api/v5`)까지 거슬러 붙인다. 전에는 `GET /api/v4/usage/posts`가 `GET /posts`처럼 잘려 보고됐다. `router_endpoints()`도 같이 받았다. 포크에서는 호출하는 곳이 없고, 새 테스트가 검증한다.

**버린 것.**

| 위치 | upstream | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `.github/scripts/generate_changelog.py` (+298) | DB 스키마 요약에 릴리스 이름을 쓴다. 문장형 노트에 "Added"를 붙이지 않는다. 마이그레이션 이름만 있는 노트는 Database Schema Changes로 합친다. 문서 페이지 링크를 모든 섹션에 넣는다. 동작을 바꾸는 의존성 교체는 Compatibility로 보낸다. milestone 밖 문서 PR을 이전 릴리스 브랜치 분기점부터 찾는다 | 파일이 포크에 없다. 제외한 changelog 자동화 계보(53aaf6a4 #38113, 346c94f0 #38478, 10dc5245 #39380)다. Mattermost 소유 GitHub App 자격증명(`CHANGELOG_READ/WRITE_*`)과 비공개 enterprise 저장소 접근이 있어야 돈다 | 자체 changelog 자동화를 도입하기로 하면 53aaf6a4부터 계보째 다시 검토한다 |
| `.github/scripts/test_generate_changelog.py` (+341) | 위 동작의 테스트 | 같은 계보 | 같은 조건 |
| `.github/scripts/changelog_release.py` (+17) | API 변경 줄의 전체 경로를 라우터에서 읽는다. 경로를 못 찾는 줄은 노트에서 빼고 보고서에 표시한다 | 같은 계보 | 같은 조건 |
| `.github/workflows/generate-changelog.yml` (+9), `.github/workflows/changelog-scripts-test.yml` (+1) | dry run 요약을 잡 로그에도 출력한다. 테스트 워크플로 경로를 더한다 | 같은 계보. 보호 경로 | 같은 조건 |

**검증(2026-11-17).** `.github/scripts`에서 `python3 -m unittest test_check_config_changes_ci` 16건 통과.

## Go 1.27.3 업그레이드 — mock은 포크 트리에서 다시 만들고, go.mod는 `go` 줄만 올렸다

**upstream**: [`83b0f078`](https://github.com/mattermost/mattermost/commit/83b0f0782ee00aebb75c04c4663681e0f8c77ab1)
(Bump Go version to v1.27.3, #39301) — 151파일 +410/-216, 2026-11-17 sync 반영(사용자 결정 adapt)

툴체인 고정값, golangci-lint v2.15.0·mockery v2.53.8, Go 1.27 대응 테스트 수정, FIPS 빌드 이미지(Chainguard `go-openssl-fips`), TOTP의 `fips140.WithoutEnforcement` 래퍼(`mfa/totp.go`), 시스템 콘솔 MFA 페이지의 FIPS 경고 배너, FIPS·SAML 문서는 upstream대로 받았다.

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `.cursor/Dockerfile`·`.cursor/README.md` | Go 버전 1.27.3, README 버전 표기 삭제 | 버렸다. Cursor Agent 계보(11b55b77)를 제외해 파일이 없다. 직전 Go 업그레이드 de205c85ba와 같은 처리 | 그 계보를 들일 때 |
| `server/go.mod` | `go 1.27.3`과 require 블록 정리(indirect 블록 병합, `golang-lru/v2` 직접 의존으로 이동) | `go` 줄만 올렸다. 포크 require는 이미 달라(`blang/semver/v4` 없음 등) 충돌했다. `go mod tidy`는 비공개 `mattermost/enterprise` 모듈 때문에 돌지 않는다 | — |
| mock 111파일 | mockery v2.53.8로 다시 만든 결과(헤더·import 순서) | upstream 파일을 복사하지 않고 `GOTOOLCHAIN=go1.27.3 make mocks`로 포크 인터페이스에서 다시 만들었다(110파일, 같은 종류의 변경만) | — |
| `storetest/mocks/DeliveryTrackingStore.go`·`ScheduledRecapStore.go`·`ViewStore.go`, `einterfaces/mocks/OAuthClaimsProvider.go` | 헤더 갱신 | 버렸다. 인터페이스가 포크에 없다 | 해당 계보를 들일 때 make mocks가 만든다 |
| `channels/app/oauth.go` | `AuthorizeOAuthUser`가 토큰 응답을 1MB 상한으로 먼저 다 읽고 `json.Unmarshal` | 같은 변경을 옮겼다. 포크 `AuthorizeOAuthUser`는 반환값이 4개(`OAuthAuthorization` 구조체 계보 미반영)라 문맥이 달라 충돌했다 | — |
| `channels/app/oauth_test.go` | 새 하위 테스트 "with an oversized token response"가 반환값 3개를 받는다 | 반환값 4개로 맞췄다 | — |
| `webapp/channels/src/utils/constants.tsx` | `FIPS_MFA_TOTP: 'https://docs.mattermost.com/...fips-stig#multi-factor-authentication-totp'` | 포크 DocLinks 리브랜드에 맞춰 `https://docs.okrbest.com/...`로 바꿨다 | — |

**i18n 후속.** `admin.mfa.fipsBannerDesc`가 en에만 추가됐다(missing, CI 통과). ko 번역은 별도 작업.

**검증(2026-11-17, GOTOOLCHAIN=go1.27.3).** `go build ./...`, `go vet ./...`, `make vet`·`plugin-checker` 통과. `go fix -diff -embedlit=false -errorsastype=false -stringscut=false ./...` 출력 0줄. `golangci-lint run -j 1 ./... ./public/...` 0 issues. 테스트: `platform/shared/mfa`, `channels/app/imaging`, `channels/app/platform` 통과. `channels/app -run 'OAuth|Authentication|Login|Password|…|PluginSignature'` 통과. `channels/api4 -run 'TestWebSocket|TestLogin|TestMfa…'` 통과. `elasticsearch TestWrapElasticsearchTemplateError` 통과(나머지 ES 테스트 9건은 로컬 ES 서버 부재로 실패한 환경 문제다). webapp `admin_definition*` jest 14 스위트 79건 통과, eslint 오류 0.

## 넓은 이미지 로딩 중 레이아웃 이동 수정 — e2e 스펙의 subpath 프로젝트와 siteURL은 포크 문맥을 지켰다

**upstream**: [`47848ece`](https://github.com/mattermost/mattermost/commit/47848ecede87387ae2d8303339ff10e2169d8ffd)
([MM-69773] Fix layout shift when wide images in posts finish loading, #39961) — 15파일 +604/-24, 2026-11-17 sync 반영(사용자 결정 adapt)

webapp 9파일(`size_aware_image`, `image_block`, `post_attachment_opengraph`, `_files.scss`, jest 4개)과 e2e 자산 5개는 upstream 그대로 받았다. `post_height.spec.ts`도 upstream 변경을 받았다. 고쳐진 큰 이미지 케이스 2개(`large Markdown image`, `large image preview`)의 `skipProjects` 줄을 upstream처럼 지워 다시 켰다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `post_height.spec.ts` `post with an SVG Markdown image` | `skipProjects: ['chrome', 'firefox', 'ipad', 'subpath']` | `'subpath'`를 넣지 않았다. subpath 프로젝트는 제외한 d430bb29(#38833, testcontainers subpath e2e) 계보라 포크 playwright 설정에 없다. 충돌은 이 차이에서 왔다 | d430bb29 계보를 들일 때 `'subpath'`를 더한다 |
| `post_height.spec.ts` `makePost` 호출 | `siteUrl: testConfig.siteURL` | 포크의 `testConfig.internalBaseURL`을 유지했다. 컨테이너 안 서버 주소를 쓰는 포크 lib 구조다 | — |

**검증(2026-11-17).** jest `size_aware_image`·`image_block`·`markdown_image`·`post_attachment_opengraph` 6 스위트 79건 통과. 변경 파일 eslint 오류 0(경고 12건은 변경 전과 같다). playwright `tsc --noEmit`에서 `post_height.spec.ts` 오류 0(전체 12건은 abac 스펙의 기존 오류). e2e 실주행은 포크 격차(post_textbox testid 부재)로 채널 스펙이 원래 실패해서 판정에 쓰지 않았다.

## user-survey 플러그인 번들 제거 — 지울 줄은 같고, 문맥의 포크 플러그인 버전은 그대로 뒀다

**upstream**: [`98563b9f`](https://github.com/mattermost/mattermost/commit/98563b9f40417e68b5345634133ab89b6bbab6c5)
(Remove mattermost-plugin-user-survey from prepackaged plugins, #40074) — 1파일 -1, 2026-11-17 sync 반영(사용자 결정 adapt)

`server/Makefile` `PLUGIN_PACKAGES`에서 `mattermost-plugin-user-survey-v1.1.1`을 지웠다. 지운 줄은 upstream과 같다. 서버·webapp·CI에 user-survey 참조는 없다.

**받지 않은 것.** upstream 변경에서 버린 줄은 없다. merge-tree CONFLICT는 위아래 문맥 줄에서 왔고, 그 줄은 포크 값을 지켰다.

| 위치 | upstream 문맥 | 포크 | 되살릴 조건 |
|---|---|---|---|
| `server/Makefile` `PLUGIN_PACKAGES` | playbooks `v2.12.1`, agents `v2.9.0`, boards `v10.1.0`, msteams-meetings `v3.0.0` | playbooks `v2.11.1`, agents `v2.4.2`, boards `v9.3.0`, msteams-meetings `v2.4.1`을 유지했다. 공식 번들이 같은 ID의 포크 플러그인을 덮어써서 버전업 커밋을 exclude한 계보다. msteams-meetings는 라이선스 확인 대기 중이다 | 포크 플러그인 ID를 분리하거나 공식 번들로 돌아가기로 할 때 |

**검증(2026-11-17).** `make -n prepackaged-plugins`의 내려받기 목록에서 user-survey가 빠졌다(0건). 나머지 13개 플러그인과 버전은 그대로다.

**이후 변경(2026-11-18).** spec 034로 playbooks·agents·boards 줄을 목록에서 뺐다. 위 표의 "포크" 열은 그 전 상태다. 아래 "포크 플러그인 3종 공식 번들 제거" 절을 본다.

## 포크 플러그인 3종 공식 번들 제거 — 운영 이미지와 Makefile 두 경로를 모두 막았다

**근거**: [specs/034-unbundle-forked-plugins](../../specs/034-unbundle-forked-plugins/spec.md) — upstream 커밋이 아니라 포크 결정이다(2026-11-18).

**무엇이 문제였나.** 우리 Playbooks(`playbooks`)·Boards(`focalboard`)·Agents(`mattermost-ai`)는
공식 플러그인과 ID가 같은 포크다. 서버는 시작할 때 파일 저장소의 포크를 설치한 뒤, 함께 실린
공식판이 버전이 더 높으면 지우고 공식판을 깐다(`processPrepackagedPlugin`). 공식판은 우리 서버·DB와
맞지 않아 활성화에 실패하거나(Boards 9.3.0 nil 패닉, 10.1.0 마이그레이션 실패) 우리 기능을 잃는다.
운영에서는 배포·재시작 때마다 세 플러그인을 재배포해야 했다.

**공식판이 들어오던 두 경로와 바꾼 것.**

| 경로 | 운영에 쓰나 | 바꾼 것 |
|---|---|---|
| `server/build/Dockerfile` — `MM_PACKAGE`(upstream 최신 릴리스 tarball)의 `prepackaged_plugins/`를 그대로 물려받는다 | 쓴다(`okrbest-deploy` dev·prd·starter) | builder 단계 끝에 `mattermost-plugin-{playbooks,boards,agents,google-calendar}-v*`를 지우는 `RUN`을 더했다(Google Calendar는 예방). 남아 있으면 빌드를 멈춘다 |
| `server/Makefile` `PLUGIN_PACKAGES` — `prepackaged-plugins`·`fetch-prepackaged-plugins`가 내려받는다 | 쓰지 않는다(`make package` 경로) | 일반 목록에서 세 줄을 지웠다. FIPS 블록은 세 줄뿐이라 `PLUGIN_PACKAGES  =`로 비우고 블록은 남겼다(지우면 FIPS가 일반 목록을 받는다) |

**ledger와의 관계.** 세 플러그인의 번들 버전 올림 커밋 14건(`41e59bf1`, `863d581f`, `f84dd257`,
`1bfa2e51`, `dc41b72f`, `10804f80`, `f21b0299`, `1361e922`, `443c6fdf`, `289d5e5e`, `cb4254cc`,
`05553d08`, `26ee3a47`, `751b8cb6`)은 이미 "제외된 커밋" 부록에 있다. 여러 행의 재검토 조건("번들 정책이 정해지면
그 정책에 따른다")이 이 절로 확정됐다. 결정은 **번들에서 뺀다**이다. ledger 행은 고치지 않았다.

**이후 sync 규칙.**

- 세 플러그인의 번들 버전 올림·추가 커밋은 계속 exclude한다. 사유는 이 절을 가리킨다.
- `PLUGIN_PACKAGES` 주변 줄을 바꾸는 upstream 커밋(다른 플러그인 추가·제거)은 받는다. 충돌은 세 줄이
  우리 쪽에 없어서 생긴다. 세 줄을 되살리지 말고 문맥만 맞춘다.
- `server/build/Dockerfile`은 이미 포크 전용 구조다(okrbest-deploy 공통). upstream Dockerfile 변경을 받을 때
  삭제 `RUN`을 지우지 않는다.
- **Google Calendar도 같다.** 우리 Google Calendar 포크(`com.mattermost.gcal`)는 공식판과 ID가 같다. 2026-11-18
  기준 upstream 번들에는 없지만 Dockerfile 삭제 대상에 미리 넣었다(`mattermost-plugin-google-calendar-v*`).
  upstream이 `PLUGIN_PACKAGES`에 Google Calendar를 추가하는 커밋은 exclude한다. Gmail 포크
  (`mattermost-plugin-gmail`)는 같은 ID의 공식판이 없어 해당하지 않는다.
- 새 포크 플러그인을 만들 때 공식판과 ID가 같으면 이 목록(Dockerfile 삭제 대상)에 더한다.

**되살릴 조건.** 포크 플러그인 ID를 공식판과 다르게 바꾸거나, 공식 번들로 돌아가기로 할 때.

**검증(2026-11-18).** `make -n prepackaged-plugins` 일반 13→10개, FIPS 3→0개. 12.1.0 tarball로 만든
builder 이미지의 `prepackaged_plugins` 30→24개(세 플러그인 6개 파일만 빠짐). 격리 로컬 서버에서
고치기 전 이미지로는 재시작 1회에 포크 Boards 9.2.4가 공식 10.1.0으로 바뀌고 활성화에 실패했다.
고친 이미지로는 재시작 3회 모두 9.2.4가 유지됐다. 원문은 spec 034의 `tasks.md`·`evidence/`에 있다.

## 채널 인트로 레이아웃 이동 수정 — 코드는 다 받고, 테스트 2곳만 포크 인트로에 맞췄다

**upstream**: [`19c11116`](https://github.com/mattermost/mattermost/commit/19c111167b214a3576c5a360dd7bba220b0e3441)
(Fix channel intro layout shift while the total user count loads, #40119) — 6파일 +447/-7, 2026-11-19 sync 반영(사용자 결정 adapt)

사용자 수(`total_users_count`)를 받기 전에는 인트로가 10명 이상용 레이아웃으로 그려졌다가 줄어드는 버그를 고친다. `post_list`는 마운트할 때 사용자 수를 요청하고, 인트로가 처음 보일 때는 값이 올 때까지(최대 2초) 로딩 화면을 유지한다. `channel_intro_message`는 값을 모르면 액션 버튼을 그리지 않는다.

**버린 것.** upstream 코드에서 버린 줄은 없다. `post_list/index.tsx`·`post_list.tsx` 충돌은 포크 멤버 필터(#156/#159)·봇 메시지 필터(#164) 코드와 자리가 붙어 생겼고, 양쪽을 모두 남겼다.

**포크에 맞춘 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `post_list/index.tsx` autotranslation selector | 문맥 줄 `isMyChannelAutotranslated` | 포크의 `isChannelAutotranslated`를 유지하고 `getChannel` import만 더했다. upstream 변경 대상이 아닌 문맥 줄이다 | — |
| `channel_intro_message.test.tsx` import | `Permissions`가 이미 import돼 있다 | `import {Permissions} from 'mattermost-redux/constants'`를 더했다. upstream은 제외한 cd3a263d96(#39030, Compass TileButton 이관)에서 이 import를 넣었다 | — |
| `channel_intro_message.test.tsx` `total user count` 알림 버튼 단언 2곳 | `{name: 'Notifications'}` | `{name: 'Notification Preferences'}`. 포크 알림 버튼은 `ToggleModalButton`에 `aria-label` 'Notification Preferences'를 쓴다. upstream은 Compass TileButton 기준이다 | cd3a263d96 계보(Compass UI)를 들일 때 upstream 값으로 되돌린다 |

**검증(2026-11-19).** jest `post_list`·`channel_intro_message` 3 스위트 53건 통과. 수정 전 소스로 돌리면 새 테스트 13건이 실패한다(`post_list` 7, `channel_intro_message` 6). 변경 파일 eslint 오류 0(경고 16건). e2e 스펙 `channel_intro_layout.spec.ts`는 upstream 그대로 받았다. 의존하는 `watchElementSize`·`centerView.channelIntro`는 포크 playwright-lib에 있다. 실주행은 포크 격차로 채널 스펙이 원래 실패해서 판정에 쓰지 않았다.

## HealthDashboard 플래그 기본 on — 포크에 없는 Playwright 기본 플래그 파일 hunk를 버렸다

**upstream**: [`fdbd92cc`](https://github.com/mattermost/mattermost/commit/fdbd92cceeb88cd89fe31422fd0819d903c7ede3)
([MM-72002] Turn the HealthDashboard feature flag on by default, #40117) — 9파일 +62/-33, 2026-11-19 sync 반영(사용자 결정 adapt)

`FeatureFlags.HealthDashboard` 기본값을 `true`로 받았다. 서버 2파일, `docs/main` mdx 4개, e2e `site_health.spec.ts` 수정과 `site_health_flag_off.spec.ts` 신규는 upstream 그대로다.

**우리 서버 동작은 바뀌지 않는다.** 잡 스케줄러(`jobs/health_check/scheduler.go`), API(`requireHealthDashboard`), webapp 메뉴(`siteHealthHidden`) 모두 플래그와 함께 Professional 이상 라이선스를 요구한다. 포크는 유료 라이선스 없이 운영하는 전제라(`spec-docs/enterprise-self-development.md`) 잡을 만들지 않고, API는 501, Site health 메뉴는 숨는다. 라이선스를 올린 서버에서는 Site health가 켜지고 매시간 외부 서비스 연결을 시험한다. 끌 때는 `MM_FEATUREFLAGS_HEALTHDASHBOARD=false`를 쓴다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `e2e-tests/playwright/lib/src/server/default_feature_flags.ts` | `HealthDashboard: 'false'` → `'true'` | 파일이 없다. 제외한 5dec0b82(#39091, Playwright config 리셋 개편)가 만든 생성 파일이다. modify/delete 충돌은 여기서 났다 | 5dec0b82 계보를 들일 때 생성기로 다시 만든다 |

**검증(2026-11-19).** `public/model` FeatureFlag 테스트, `jobs/health_check`, `app`·`api4` `-run Health`, `app/platform` support packet, `platform/shared/healthcheck/...` 모두 통과. support packet golden(`sanitized_config.json`의 `"HealthDashboard": false`)은 upstream도 고치지 않았고 테스트가 통과한다. playwright `tsc --noEmit` 오류 12건은 기존 abac 스펙 기준선 그대로, site_health 스펙 0건.

## Health Dashboard 즉시 실행 — 버튼만 compass-ui 대신 shared Button으로 만들었다

**upstream**: [`f3624d99`](https://github.com/mattermost/mattermost/commit/f3624d99d7bdbef59f00b9500adaf30271a2f053)
([MM-71427] Health Dashboard: run the health check on demand, #39648) — 26파일 +1325/-55, 2026-11-19 sync 반영(사용자 결정 adapt)

서버(잡 즉시 실행, jobs API 허용, 스케줄러·store 보정), `mmctl health run`, webapp 실행 버튼·상태 폴링·실패 배너는 upstream 그대로 받았다. 텍스트 충돌은 없었다. 다만 upstream 버튼이 제외한 Compass UI 계보(`@mattermost/compass-ui`)를 import해서 jest·tsc·빌드가 모듈을 찾지 못했다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `health_dashboard.tsx` import | `Button`(`@mattermost/compass-ui/components/button`), `Icon`(`@mattermost/compass-ui/components/icon`) | `Button`(`@mattermost/shared/components/button`). `commercial_support_modal.tsx`와 같은 방식이다 | Compass UI 계보를 들일 때 upstream 값으로 되돌린다 |
| `health_dashboard.tsx` `runButton` | `size='small'`, `loading={running}`, `leadingIcon={<Icon glyph={<RefreshIcon/>}/>}` | `size='sm'`, `type='button'`, 자식으로 `<RefreshIcon size={16}/>`. 실행 중 버튼 안 스피너가 없다. `disabled`와 "Running checks…" 문구로 상태를 알린다 | 같다 |

**검증(2026-11-19).** jest `admin_console/health_dashboard` 4 스위트 94건 통과(수정 전에는 `health_dashboard.test.tsx`가 모듈 해석 실패로 로드되지 않았다). 변경 파일 eslint 오류 0. 서버 빌드, `jobs`·`jobs/health_check`, `app`·`api4` `-run Health`, sqlstore `TestJobStore|TestHealthFindingStore` 44건, mmctl `-tags unit` `TestMmctlUnitSuite/TestHealth` 42건 통과.

## 채널 초대 칩 표시 이름 — 코드는 다 받고, 테스트만 포크 이름 형식에 맞췄다

**upstream**: [`5b113dca`](https://github.com/mattermost/mattermost/commit/5b113dcae735eaafaf9651fdee90515f7a0c8a25)
(MM-62006 Use display setting for invite chips, #36520) — 3파일 +43/-1, 2026-11-19 sync 반영(사용자 결정 adapt)

`MultiSelect`의 `valueLabelRenderer` prop과 채널 초대 모달의 `renderValueLabel`은 upstream 그대로 받았다. 칩이 `getDisplayName`(닉네임 우선) 대신 `displayUsername(option, teammateNameDisplaySetting)`을 따른다. 포크는 `5bfd6df5d5`에서 초대 모달(`invite_view.tsx`) 칩을 이미 같은 방식으로 바꿨으니 방향이 같다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `channel_invite_modal.test.tsx` 신규 테스트 단언 3곳 | SHOW_USERNAME에서 목록·칩이 `user-with-nick`, 화면 어디에도 `Unexpected Nickname`이 없다 | 목록·칩이 `user-with-nick (Unexpected Nickname)`, 칩(`.react-select__value__name`)에 닉네임만 있지 않다. 포크 `displayUsername`이 SHOW_USERNAME을 `아이디 - 성명 (닉네임)` 형식으로 그린다(`user_utils.ts`) | 포크가 `displayUsername` 커스텀 형식을 거둘 때 upstream 값으로 되돌린다 |

**검증(2026-11-19).** jest `channel_invite_modal`·`multiselect` 5 스위트 34건 통과. 운영 코드 2파일을 빼고 돌리면 수정한 테스트가 칩 단언에서 실패한다. 변경 파일 eslint 오류 0.

## App 메서드 error 반환 정리 — Health 부분만 받고, 제외한 게시물 속성 hunk를 버렸다

**upstream**: [`3e8334d7`](https://github.com/mattermost/mattermost/commit/3e8334d7715d4869ebb32a16d8053df8831c73b0)
(Fix master check-style: return error from new App methods, #40162) — 8파일 +52/-42, 2026-11-19 sync 반영(사용자 결정 adapt)

vet `appErrorReturn` 규칙에 걸린 새 App 메서드 3개의 반환 타입을 `error`로 바꾸는 커밋이다. `StartHealthCheckRun`(반영한 `f3624d99`)은 그대로 받았다. nil일 수 있는 `*AppError`를 job과 함께 돌려주던 분기를 나눈 수정과 `CreateJob` 호출부 `model.AsAppError`도 함께 받았다. 나머지 두 메서드는 제외한 `2a515687`(#39796, 게시물 속성) 코드라 포크에 없다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `api4/post_utils.go` `postAttributeValuesForCreate` | `PreparePostPropertyValuesForCreate` 결과를 `error`로 받고 `model.AsAppError`로 감싼다 | 함수가 없다 | 게시물 속성 계보(`2a515687` 등)를 들일 때 함께 받는다 |
| `app/plugin_api.go` `CreatePost` | 같은 변환 | `PostAttributes` 분기가 없다 | 같다 |
| `app/post.go` `CreatePost` | `setPostPropertyValuesOnCreate` 결과를 `error`로 받는다 | 속성 값 저장 블록이 없다 | 같다 |
| `app/post_property_values.go`·`_test.go` | 두 메서드 시그니처를 `error`로 바꾼다 | 파일이 없다(modify/delete) | 같다 |

**검증(2026-11-19).** `go build ./channels/...`, `go vet ./channels/app/ ./channels/api4/` 통과. `app -run 'Health|CreateJob'`, `api4 -run 'Health|Job'` 통과.

## healthcheck 설계 문서화 — CODEOWNERS 개인 소유자 줄을 버렸다

**upstream**: [`2dae77ca`](https://github.com/mattermost/mattermost/commit/2dae77ca7214faae986383fb5c0af689c8ae1d63)
(Document the healthcheck engine's design decisions in its package doc, #40111) — 4파일 +116/-20, 2026-11-20 sync 반영(사용자 결정 adapt)

`healthcheck/doc.go` 설계 문서와 `imports_test.go`(healthcheck 하위 전체의 server import 검사, `server/v8/config`만 예외)는 그대로 받았다. `packet/reader_test.go`의 옛 import 테스트 삭제도 받았다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `CODEOWNERS` | `/server/platform/shared/healthcheck/ @hanzei` 추가 | 줄을 넣지 않았다. 포크는 `@okrbest/okrbest` 단일 팀으로 CODEOWNERS를 관리한다(`7a3a625dc6`). `@hanzei`는 우리 저장소에 없는 upstream 작성자 개인 계정이다. 팀명으로 바꾸면 이후 Health Dashboard sync PR마다 `--admin` 병합이 필요해진다. ProdSec 줄(`155bffdc65`)은 보안 리뷰 의도가 있어 팀명으로 바꿔 받았지만, 이 줄은 개인 소유권이라 옮길 의도가 없다 | 포크가 healthcheck 패키지에 별도 리뷰 담당을 두기로 할 때 `@okrbest/okrbest`로 넣는다 |

**검증(2026-11-20).** `go test ./platform/shared/healthcheck/...` 전부 통과, `TestImportsStayOutOfTheServer` 통과. `go vet` 오류 0.

## errors.AsType 관용구 정리(audit·plugin KV·post action) — 제외한 Integrated Boards의 board.go hunk를 버렸다

**upstream**: [`1c9208b4`](https://github.com/mattermost/mattermost/commit/1c9208b4a2f1e09ad65542fae55f7ca283d399db)
(drip: go idioms: errors.AsType in app/audit, board, plugin_key_value_store, integration_action_setup, #40189) — 5파일 +269/-50, 2026-11-20 sync 반영(사용자 결정 adapt)

`audit.go`·`integration_action_setup.go`·`plugin_key_value_store.go`의 `errors.As` switch → `errors.AsType` early return 전환은 그대로 받았다(동작 동일). 새 테스트 파일 `store_error_classification_integration_test.go`의 `TestAuditPluginKeyStoreErrorClassification`·`TestPostActionSetupStoreErrorClassification`도 받았다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `app/board.go` `CreateBoardChannel` | `SaveBoardChannel` 오류 분류를 `errors.AsType` 4단으로 바꾼다 | 파일이 없다(modify/delete). 제외한 Integrated Boards 계보(`48f2fd08`·`323841e9`) 소산 | Integrated Boards 계보를 들일 때 함께 받는다 |
| `store_error_classification_integration_test.go` `TestCreateBoardChannelStoreErrorClassification` | BO 채널 생성 오류 5종 분류 검사 | 함수를 뺐다. `FeatureFlags.IntegratedBoards`·`model.ChannelTypeOpenBoard`·`SaveBoardChannel` mock이 없다 | 같다 |

**검증(2026-11-20).** `go vet ./channels/app/` 통과. `app -run 'StoreErrorClassification|TestGetAudits|PluginKey|TestKV|PostAction'` 통과.

## DM 채널 export의 error 반환 전환 — 미반영 scoped export 블록 없이 포크 호출부에 옮겼다

**upstream**: [`604b4674`](https://github.com/mattermost/mattermost/commit/604b467454dd3471d6b32ac6a3de3e525a8f1e55)
(drip: AppError -> error: direct channel export, #40188) — 2파일 +22/-26, 2026-11-20 sync 반영(사용자 결정 adapt)

`exportAllDirectChannels`·`buildThreadFollowers`·`buildPostAttachments`·`buildFavoritedByList`·`buildShownByList`의 반환을 `error`로 바꾸고, 호출부를 `model.AsAppError`로 감싸며, `apperror_baseline.txt`에서 5줄을 지우는 내용은 그대로 받았다. 변환 결과는 upstream과 줄 수까지 같다(+22/-26).

**고친 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `export.go` `BulkExport`의 `exportAllDirectChannels` 호출 | `if len(teamNames) == 0 { ... }` 블록 안에 있다(scoped export) | 블록 없이 기존 위치에서 같은 변환만 했다. 블록과 custom emoji 범위 분기는 spec 전환한 `41c482b4`(단일 팀·채널 이전, #37868) 소산이다 | `41c482b4` spec 구현 때 블록이 들어오며 upstream 형태가 된다 |
| `export.go` `exportAllPosts` | 3-way theirs에 upstream 함수 구조(반환값 1개)가 섞여 들어왔다 | 포크 구조(`return nil, err`)를 지키고 `followersErr`·`model.AsAppError(err)` 변환만 넣었다 | 없음 |

**검증(2026-11-20).** `go vet ./channels/app/` 통과. mattermost-govet `-appErrorReturn` 기준선 검사 exit 0. `app -run Export` 통과.

## 예약 메시지 Today 시각·오류 처리 — Lexical 제출 합성을 지키고, compass-ui의 로딩 prop을 버렸다

**upstream**: [`2d9ef16b`](https://github.com/mattermost/mattermost/commit/2d9ef16b91fe9c46d72ac0ba41a39c2c283a4c96)
(CS-1: Fix scheduled post "Today" picking a past time and swallowed schedule errors, #40174) — 14파일 +638/-61, 2026-11-20 sync 반영(사용자 결정 adapt)

`getRoundedTime`·Today 선택 수정(`datetime_input`), `use_submit`의 `SubmitResult` 반환과 `create_post.scheduling_blocked_by_error`, 예약 후 afterSubmit 오류 격리, 성공 시에만 "Message Sent" 알림, 모달의 pending 가드·오류 초기화·`isConfirmDisabled`는 그대로 받았다.

**고친 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `advanced_text_editor.tsx` `handleSubmitWithErrorHandling` | `handleSubmit(submittingDraft, ...)` 결과를 반환한다 | 포크의 Lexical 합성(`readMarkdownForSubmit`로 최신 본문을 읽어 `merged` draft 생성, `9fae005295`·`73f763f5c2`)을 지키고 `handleSubmit(merged, ...)` 결과에 upstream 알림·반환 구조를 붙였다 | 없음 |
| `use_submit.tsx` import | `utils/i18n` 추가 | 포크의 `utils/markdown_normalize` import와 함께 둔다 | 없음 |

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `date_time_picker_modal.tsx` `isConfirmLoading` prop, `scheduled_post_custom_time_modal.tsx`의 전달 | 진행 중 Schedule 버튼에 스피너를 띄운다 | 뺐다. GenericModal의 `isConfirmLoading`은 제외한 compass-ui 이관 `e190c0f1`(#38903) 소산이라 포크 GenericModal에 없다(tsc TS2322). 버튼 비활성은 남는다 | compass-ui 계보를 들이거나 포크 GenericModal에 로딩 상태를 넣을 때 |
| `scheduled_post_custom_time_modal.test.tsx` 스피너 단언 3줄(`within(...).getByRole('status')` 등)과 `within` import | 진행 중 스피너 표시·해제를 검사한다 | 뺐다. 비활성·재활성 단언은 남겼다 | 같다 |

**검증(2026-11-20, Node v24).** jest `advanced_text_editor`·`datetime_input`·`drafts/draft_row`·`date_time_picker_modal` 24 스위트 301건 중 실패 15건. 적용 전 같은 디렉터리 기준선도 같은 15건이다(`advanced_text_editor.test.tsx`, jsdom Lexical 한계, diff 0). 변경 파일 eslint 오류 0(`advanced_text_editor.tsx`의 기존 4건은 적용 전과 같다). tsc 오류 7건은 모두 이 커밋이 건드리지 않은 파일(lexical_editor·post_view·resizable_lhs)이다.

## 플러그인 ABAC 일괄 판정·엔진 부재 시 Get/Delete fallback — 제외한 property v2·graph 속성 계보 참조를 걷어냈다

**upstream**: [`f5de7974`](https://github.com/mattermost/mattermost/commit/f5de7974950be46a8e63c95c7c4a774331cd33d2)
(Plugin API: EvaluateAccessControlBatch, CheckAccessControlExpressionForSearch, and ABAC-unavailable Get/Delete fallback, #39895) — 15파일 +1213/-41, 2026-11-20 sync 반영(사용자 결정 adapt)

새 Plugin API 2개(`EvaluateAccessControlBatch`·`CheckAccessControlExpressionForSearch`), `AccessControlPolicyStore.GetTypesByIDs`와 생성 레이어, 엔진이 없거나 라이선스가 모자랄 때의 store fallback(Get/Delete), develop 문서, 서버 `en.json` 5키를 받았다. 포크 빌드는 판정 엔진이 없어(`ch.AccessControl` nil) fallback이 사실상 기본 경로다. 비공개 모듈 표에도 올렸다.

**고친 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `plugin_access_control_test.go` `breakSubjectBuild` | `model.AccessControlPropertyGroupName` 조회를 깨뜨린다 | `model.CustomProfileAttributesPropertyGroupName`. 포크 subject 빌더는 CPA 그룹을 읽는다(기존 adapt와 같은 기준) | property v2(`9f1fe90b`)를 들일 때 |

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `plugin_access_control.go` `DeletePluginAccessControlPolicy` fallback의 `acs.InvalidateAllPolicyCaches(rctx)` | 엔진이 있으면 store 삭제 뒤 캐시를 비운다 | 블록을 지웠다. 인터페이스 메서드가 제외한 graph 속성 계보 `9ef79330`(#37851) 소산이라 포크 `AccessControlServiceInterface`에 없다. 포크는 엔진이 nil이라 이 분기에 들어가지 않는다 | `9ef79330` 계보나 자체 엔진을 들일 때 |
| 같은 파일 테스트의 `mockACS.On("InvalidateAllPolicyCaches", ...)` 2줄 | 위 호출 기대 | 지웠다 | 같다 |
| 같은 파일 `TestPluginAPIAccessControlCallsNameThePlugin`(약 100줄) | 3-way theirs에 섞여 들어온 문맥 | 넣지 않았다. 제외한 `3525e8fa`(#39081) 소산이라 이 커밋의 변경이 아니다 | `3525e8fa` 계보를 들일 때 |

**검증(2026-11-20).** `go vet ./channels/app/ ./channels/store/...`·public `./plugin/...` 통과, mattermost-govet `-appErrorReturn` exit 0. `app -run 'PluginAccess|PluginAPIAccessControl|EvaluatePluginAccess|AccessControlPlugin'`·`sqlstore -run TestAccessControlPolicyStore`·public `plugin` 통과.

## job 타입별 권한 표 — 제외한 Scheduled Recap의 job 타입 두 줄을 버렸다

**upstream**: [`1d8fd26f`](https://github.com/mattermost/mattermost/commit/1d8fd26f0bc803ed5d49602b54373349e77b0520)
([MM-69559] Map permissions for every job type and make internal jobs read-only, #39722) — 11파일 +477/-242, 2026-11-23 sync 반영(사용자 결정 adapt)

`app/job.go`의 권한 switch 3개를 `app/job_permissions.go` 표 하나로 합치는 변경은 upstream 그대로 받았다. 함께 받은 것은 `model.AllJobTypes`(사용 중인 job 타입 전부)·`CreatableJobTypes` 신설, 내부 job의 목록 제외·상태 변경 불가, mmctl `job create` 자동완성, `jobs.yaml` 문서다. `cleanup_expired_access_tokens`·`notify_expiring_access_tokens`가 내부 job이 되면서 위임 관리자 역할(`read_jobs`·`manage_jobs`)이 이 두 job에 접근하지 못하는 것도 upstream 의도대로 받았다.

충돌은 `model/job.go` 한 곳이었다. upstream 목록에 있는 `JobTypeScheduledRecap`이 포크에 없어서 났다. 이 상수를 빼면 포크의 job 타입 상수 블록은 upstream과 같다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `server/public/model/job.go` `AllJobTypes` | `JobTypeScheduledRecap,` 항목 | 없음. 상수 `JobTypeScheduledRecap = "scheduled_recap"` 자체가 포크에 없다. 제외한 Scheduled Recap 계보(a0850b9b 제외 사유의 `api4/scheduled_recap.go` 부재와 같은 계보)가 만든 상수다 | Scheduled Recap 계보를 들일 때 상수와 함께 되살린다 |
| `server/channels/app/job_permissions.go` 권한 표 | `model.JobTypeScheduledRecap: internalJobPermissions,` | 없음. 같은 이유다 | 같다 |

upstream 결과물과 비교하면 두 파일의 차이는 위 세 줄(상수 선언 포함)뿐이다.

**검증(2026-11-23).** 서버 `go build ./...`, `go vet`(model·app·api4·mmctl) 통과. `public/model -run Job`(AllJobTypes 누락 검사 포함), `app -run Job`, `api4 -run Job`, `channels/jobs` 전체, mmctl `-tags unit` `TestMmctlUnitSuite -testify.m Job` 통과.

## errors.AsType 관용구 정리(property·shared channel) — shared_channel.go만 받고, 제외 계보 3곳 hunk를 버렸다

**upstream**: [`4ad2fa2a`](https://github.com/mattermost/mattermost/commit/4ad2fa2a08e05e4c8f77f1f57b7b585591ebe0c1)
(drip: go idioms: errors.AsType in app property and shared channel helpers, #40229) — 4파일 +9/-12, 2026-11-23 sync 반영(사용자 결정 adapt)

`errors.As(err, &x)`를 `errors.AsType[T](err)`로 바꾸는 동작 불변 정리다. 포크에 있는 `app/shared_channel.go`의 `isNotFoundError` hunk(+2/-2)만 `git diff ... -- server/channels/app/shared_channel.go | git apply --index`로 받았다. 포크의 이 함수는 upstream 변경 전 코드와 같았다.

merge-tree 충돌 표시에는 제외 계보 함수(`isEligibleForGlobalAttributesMigration`·`isPlainCPAField`·새 시그니처의 `createPropertyField`)가 문맥으로 끌려 들어왔다. 3-way 결과를 그대로 받지 않고 파일 단위로 적용했다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `server/channels/app/properties/migrations.go` `isPermanentPropertyFieldFailure` | `errors.As` → `errors.AsType[*model.AppError]` | 함수가 없다. 제외한 Global Attributes(Attribute Management) 계보(38b66d22 #37580 등)의 CPA→템플릿 마이그레이션 코드다 | Global Attributes 계보를 들일 때 upstream 최신 코드로 함께 받는다 |
| `server/channels/app/properties/property_field.go` `groupConvertsAttrs` | `switch`+`errors.As` → `if`+`errors.AsType[*store.ErrNotFound]` | 함수가 없다. 제외한 property 시스템 v2(48f2fd08)·ABAC 속성 변환 계보 코드다 | property v2 계보를 들일 때 같다 |
| `server/channels/app/property_sync.go` `PropertySyncer.SyncUser` | `errors.As` → `errors.AsType[*model.AppError]` | 파일이 없다(modify/delete). 제외한 속성 외부 원천 동기화 계보다 | 그 계보를 들일 때 같다 |

**검증(2026-11-23).** `go build ./channels/app/`, `go vet ./channels/app/` 통과. `app -run SharedChannel` 통과.

## analytics의 error 반환 전환 — 코드는 다 받고, vet 기준선은 포크 파일에서 줄만 지웠다

**upstream**: [`30e36c77`](https://github.com/mattermost/mattermost/commit/30e36c77a0c8d9e7e4150323cf12a5b45aff86d2)
(drip: AppError -> error: analytics, #40225) — 3파일 +16/-24, 2026-11-23 sync 반영(사용자 결정 adapt)

`app/analytics.go`의 8개 함수(`GetAnalytics`·`GetAnalyticsForSupportPacket`·`getAnalytics`·`getStandardAnalytics`·`getBotPostCountsAnalytics`·`getPostCountsAnalytics`·`getUserCountsWithPostsAnalytics`·`getExtraCountsAnalytics`)를 `error` 반환으로 바꾼 코드와 `api4/system.go` `getAnalytics`의 `c.SetError(err)` 호출부는 upstream 그대로 받았다. 포크에서 `GetAnalytics`를 부르는 곳은 이 호출부 하나뿐이다.

충돌은 `server/channels/app/apperror_baseline.txt` 한 곳이었다. upstream 기준선에는 제외 계보 함수 항목(`getCallerGraphOptionIDs` 등)이 있고 포크에는 없어서 hunk 문맥이 맞지 않았다. upstream 쪽 3-way 결과를 받지 않고 포크 파일(`--ours`)에서 위 8개 함수 줄만 지웠다. 같은 연작 #40086·#40144·#40188을 받을 때와 같은 처리다.

**버린 것.** 없다. 기준선 파일의 upstream 문맥 줄은 포크 기준선에 원래 없는 항목이라 받지 않았다.

**검증(2026-11-23).** 서버 `go build ./...`, `make vet`(appErrorReturn 기준선 검사 포함) 통과. `app -run 'Analytics|SupportPacket'`, `api4 -run Analytics` 통과.

## health findings 내보내기 API — 코드는 다 받고, i18n.go의 locale 계산 줄 충돌만 upstream 줄로 풀었다

**upstream**: [`44d6a1e3`](https://github.com/mattermost/mattermost/commit/44d6a1e339e147c77bcf87d198c2f311de3db7a3)
([MM-72039] Add an API endpoint to export health findings as HTML or Markdown, #40151) — 18파일 +363/-16, 2026-11-23 sync 반영(사용자 결정 adapt)

내보내기 엔드포인트(`api4/health_dashboard.go`), `client4.go`, 감사 이벤트, `health.yaml`·`introduction.yaml`, en.json 5줄, `docs/` 감사 로그 스키마, 리포트 템플릿의 `<html lang>`·`<title>{{.FileName}}</title>`과 골든 testdata 6개는 upstream 그대로 받았다. 템플릿과 골든의 `<div class="product">OKR.BEST</div>`(#40149 adapt)는 자동 병합에서 유지됐다.

충돌은 `server/public/shared/i18n/i18n.go` `GetTranslationsAndLocaleFromRequest`의 한 곳이었다. upstream은 #39221(golangci-lint 유지보수)에서 `headerLocale` 계산을 `strings.Cut(headerLocaleFull, "-")`로 바꿨는데, 포크의 같은 커밋 반영본(`e5799543ef`)에는 결과가 같은 옛 `strings.Cut(strings.Split(...)[0], "-")`이 남아 있었다. upstream 줄을 받고 지역 변수 `defaultLocale := defaultClientLocale`을 지웠다.

**동작 변화(upstream 의도).** 지원하지 않는 Accept-Language로 기본 locale에 떨어질 때 반환 locale이 요청 헤더 값 대신 실제로 쓴 `defaultClientLocale`이 된다. 마지막 대체 분기의 `tfuncWithFallback(defaultLocale)`는 지역 변수 대신 패키지 상수 `"en"`을 가리키게 됐다. 이 분기는 `defaultClientLocale` 번역 파일도 없을 때만 탄다.

**버린 것.** 없다. upstream 결과물과 남은 차이는 지원 locale 목록의 7개 항목(da·cs·hr·lt·nb-NO·pt·fi)으로, 이 커밋 이전부터 포크와 달랐다.

**검증(2026-11-23).** 서버 `go build ./...`, `public/shared/i18n` 테스트, `platform/shared/healthcheck/report` 골든, `api4 -run TestHealth` 통과. 템플릿·골든 7개 파일의 OKR.BEST 표기 유지 확인.

## Site health Export 메뉴 — 트리거 버튼만 compass-ui 대신 shared Button으로 만들었다

**upstream**: [`580d0dab`](https://github.com/mattermost/mattermost/commit/580d0dab33a670f2e3e396cd7275308928c333b0)
([MM-72040] Add an Export menu to Site health, #40231) — 9파일 +461/-3, 2026-11-23 sync 반영(사용자 결정 adapt)

Export 메뉴(HTML·Markdown 다운로드, 숨은 sandbox iframe 인쇄), `manage_system` 권한 표시 조건, `Client4.exportHealthFindings`, 화면 scss·index, en.json, jest, e2e HTML 다운로드 테스트, `docs/main` 설명은 upstream 그대로 받았다. 텍스트 충돌은 없었다. 다만 새 파일 `export_menu.tsx`가 제외한 Compass UI 계보(`@mattermost/compass-ui`)를 import해서 jest가 `Cannot find module '@mattermost/compass-ui/components/button'`로 스위트를 불러오지 못했다. 같은 화면의 즉시 실행 버튼(`f3624d99`, #39648)과 같은 방식으로 고쳤다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `export_menu.tsx` import | `Button`(`@mattermost/compass-ui/components/button`), `Icon`(`@mattermost/compass-ui/components/icon`) | `Button`(`@mattermost/shared/components/button`). compass-icons의 `ChevronDownIcon` 등은 그대로 쓴다 | Compass UI 계보를 들일 때 upstream 값으로 되돌린다 |
| `export_menu.tsx` `ExportMenuTrigger` | `size='small'`, `trailingIcon={<Icon glyph={<ChevronDownIcon/>}/>}` | `type='button'`, `size='sm'`, 자식 끝에 `<ChevronDownIcon size={16}/>`. shared `Button`에는 `trailingIcon` prop이 없다. `forwardRef`라 메뉴 트리거 ref 전달은 같다 | 같다 |

**검증(2026-11-23).** 수정 전 jest `export_menu`가 모듈 해석 실패로 0건 실행. 수정 후 jest `admin_console/health_dashboard` 5 스위트 101건 통과, 변경 디렉터리 eslint 오류 0, webapp `check-types` 오류 7건은 master 기준선과 같다, Playwright `tsc` 오류 11건도 기준선과 같다.

## 요청 경로 로거 전환 — 제외한 Scheduled Recap·Global Attributes 계보의 hunk를 버렸다

**upstream**: [`72bef7f8`](https://github.com/mattermost/mattermost/commit/72bef7f84497e86c6000500571284e5e30ac2d78)
([MM-71981] Use request-scoped loggers instead of global mlog calls in request paths, #40096) — 10파일 +93/-45, 2026-11-26 sync 반영(사용자 결정 adapt)

`api4/scheduled_post.go`·`system.go`(`postLog`의 `user_id` 필드 제거 포함)·`system_test.go`(`TestPostLog` 서브테스트 2건과 헬퍼), `app/access_control.go`·`channel.go`·`post.go`·`email/email.go`·`users/users.go`는 upstream 그대로 받았다. `app/migrations.go`는 포크에 있는 `doAdvancedPermissionsMigration`·`doEmojisPermissionsMigration`·`doSetupCPADisplayNameBackfill`의 로거 hunk 4개만 받았다.

**버린 것.**

| 위치 | upstream | 버린 이유 | 되살릴 조건 |
|---|---|---|---|
| `jobs/scheduled_recap/scheduler.go` | `ScheduleJob`의 `mlog.Error/Warn/Debug` 3곳 → `rctx.Logger()` | 파일이 포크에 없다(Scheduled Recaps `25f3a75c` 보류성 제외) | `25f3a75c`를 들일 때 upstream 최신본을 받으면 함께 온다 |
| `app/migrations.go` `doSetupCPAToGlobalAttributesMigration` | `mlog.Info/Warn` 3곳 → `rctx.Logger()` | 함수가 포크에 없다(Global Attributes 계보 `38b66d22` 등 제외). 3-way 병합이 함수 본문 전체를 문맥으로 끌어와 충돌로 보였다 | Global Attributes 계보를 들일 때 |
| `app/migrations.go` `doSetupPropertyPermissionsBackfill` | `mlog.Info/Error` 2곳 → `rctx.Logger()` | 함수가 포크에 없다(property v2 계보 제외). 같은 충돌 블록에 `cacheManagedCategoryIDs`도 문맥으로 섞여 있었고 함께 버렸다 | property v2 계보를 들일 때 |

**검증(2026-11-26).** 서버 `go build ./channels/...`, 접촉 패키지 `go vet`, `api4 -run TestPostLog`(신규 2건 포함), `app/users`·`app/email` 테스트 통과.

## 온보딩 Site URL 단계 — compass-ui 일러스트를 compass-icons GlobeIcon으로 바꾸고, Organization 단계 그림 교체를 버렸다

**upstream**: [`4b9313df`](https://github.com/mattermost/mattermost/commit/4b9313dfbbca32c21817b8a1baab4de86ceb3c70)
([MM-71867] Add a Site URL step to the onboarding wizard, #40033) — 11파일 +1134/-12, 2026-11-26 sync 반영(사용자 결정 adapt)

Site URL 단계(`site_url.tsx`·`site_url_status.tsx`·`site_url.scss`·테스트 2개), `preparing_workspace.tsx`의 단계 배선, `steps.ts`, `platform/types/src/setup.ts`의 `site_url`, en.json 48줄은 upstream 그대로 받았다. en.json 문구의 "Mattermost" 3곳은 rebrand.md 기준 en.json 영문 변경이 미착수라 그대로 뒀다. 서버 쪽 짝(#40022 저장, #40094 타임아웃)은 이미 반영했다. 텍스트 충돌은 없었지만 새 파일이 제외한 Compass UI 계보(`@mattermost/compass-ui`)를 import해 그대로는 모듈 해석에 실패한다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `site_url.tsx` 일러스트 | `Illustration`(`@mattermost/compass-ui/components/illustration`) 180x124 안에 `GlobeSvg`(`@mattermost/compass-ui/illustrations/globe`) | `GlobeIcon`(`@mattermost/compass-icons/components`, size 96)을 `SiteUrl__illustration`(180x124, flex 가운데, `--button-bg` 색) div에 넣었다. 상자 크기가 같아 연결선 위치(`left: -40px`)는 그대로 맞는다 | Compass UI 계보를 들일 때 upstream 값으로 되돌린다 |
| `organization.tsx` | `CompanySVG`(205x180)를 compass-ui `OfficeSvg`(180x139)로 교체 | 기존 `CompanySVG` 유지 | 같다 |
| `organization.scss` `__progress-path` | `left: -55px` → `-40px`(180px 그림을 x=50에 맞춤) | `-55px` 유지 — `CompanySVG`가 205px라 기존 값이 맞다 | 같다 |

**검증(2026-11-26).** jest `components/preparing_workspace` 5 스위트 71건 통과(신규 site_url·preparing_workspace 테스트 포함), 새 파일 eslint 경고·오류 0, stylelint 통과, webapp `check-types` 오류 7건은 master 기준선과 같다(전부 변경 무관 파일).

## macOS Support Packet 진단 — 제외한 a0850b9b의 cgroupV2Info 타입 이동을 함께 받았다

**upstream**: [`cdf96172`](https://github.com/mattermost/mattermost/commit/cdf96172f0c363b4ca26c8aefcf42db5af2eee5b)
([MM-72211] Collect load average, swap, and available memory in macOS Support Packets, #40280) — 7파일 +350/-15, 2026-11-26 sync 반영(사용자 결정 adapt)

커밋 내용(`container_limits_darwin.go`·테스트, `_other` 파일의 빌드 태그 `!linux && !darwin`, `support_packet.go`·테스트·testdata)은 upstream 그대로 받았다. merge-tree는 CLEAN이었지만 `GOOS=darwin` 빌드가 `cgroupV2Info redeclared`로 깨졌다. upstream은 제외한 [`a0850b9b`](https://github.com/mattermost/mattermost/commit/a0850b9b03d9af7197ace06082094530a7990017)(Feature access channel policy, #39570 — ABAC 채널 접근 정책)에서 `cgroupV2Info`를 공통 `container_limits.go`에서 `container_limits_linux.go`로 옮기고 `container_limits_other.go`에 빈 struct를 뒀는데, 포크에는 이 이동이 없어 새 darwin 파일의 빈 struct와 겹쳤다.

**더 받은 것.** `a0850b9b`의 `container_limits.go`·`container_limits_linux.go`·`container_limits_other.go` hunk(3파일 +8/-5, 타입 이동만)를 그대로 적용했다. ABAC 기능 코드는 들어오지 않는다. `a0850b9b` 제외 행은 그대로 둔다 — 나중에 그 커밋을 들이면 이 3파일은 이미 같은 상태다.

**버린 것.** 없다.

**검증(2026-11-26).** `go vet ./channels/app/platform/`를 linux·darwin·windows에서 통과(수정 전 darwin은 redeclared 오류), `platform` 패키지 테스트 통과.

## office 문서 텍스트 추출 — 주석 충돌은 upstream 쪽으로, 포크에 남은 테스트 헬퍼를 새 슬롯 API에 맞췄다

**upstream**: [`e09cb338`](https://github.com/mattermost/mattermost/commit/e09cb338213d5a28cccc7be026d97b6a63ea0634)
(MM-71575: update office document text extraction, #39633) — 5파일 +1423/-26, 2026-11-26 sync 반영(사용자 결정 adapt)

`office.go`(신규), `concurrency.go`(`tryAcquireExtractionSlot`이 해제 함수를 돌려주고 `releaseExtractionSlot` 제거), `documents.go`, `docextractor_test.go`의 새 office 테스트는 upstream 그대로 받았다.

충돌은 `docextractor.go`의 주석 3곳(`ExtractSettings.Ctx`·`Timeout`, `Extract` 함수 설명)이었다. 포크 주석은 "context-aware 추출기는 pdfExtractor뿐"이라는 설명이었고, upstream은 office 추출기도 context를 지키게 되어 "추출 context를 지켜보는 추출기는 읽기를 멈춘다"로 일반화했다. 새 동작에 맞는 upstream 주석을 받았다.

**포크에서 더 고친 것.** 포크 `docextractor_test.go`에는 upstream이 #38009(`73562bd0`)에서 지운 `waitForExtractionSlotsIdle` 헬퍼가 남아 있다(포크 반영본 `78ce507702`가 #37527의 헬퍼를 유지, 테스트 3곳에서 사용). 옛 API(`tryAcquireExtractionSlot() bool` + `releaseExtractionSlot()`)를 써서 vet가 깨졌으므로, 새 API에 맞춰 받은 해제 함수를 모았다가 호출하도록 고쳤다.

**버린 것.** 포크 쪽 옛 주석 3곳뿐이다.

**검증(2026-11-26).** `go vet`·`go test ./platform/services/docextractor/` 통과(`-run TestExtract -count=3` 반복 포함), 서버 `go build ./...` 통과.

## 채널 시스템 메시지의 error 반환 전환 — 코드는 다 받고, vet 기준선 충돌만 포크 파일에서 줄을 지워 풀었다

**upstream**: [`61db2a76`](https://github.com/mattermost/mattermost/commit/61db2a76fcb505339001cd68a381b4ec8068401e)
(drip: AppError -> error: channel system messages, #40268) — 2파일 +20/-29, 2026-11-26 sync 반영(사용자 결정 adapt)

`channel.go`의 9개 함수 반환 타입 전환과 호출부 수정은 자동 병합으로 그대로 받았다. 포크 자체 기능 `6fb605eab9`(채널별 입장·퇴장 시스템 메시지 끄기)도 같은 파일이지만 호출부가 모두 `channel.go` 안이라 함께 맞았다.

충돌은 `apperror_baseline.txt` 한 곳이었다. 포크 기준선은 포크 코드로 다시 만든 것이라 upstream과 몇 줄 다르다 — 충돌 블록의 upstream 쪽 문맥 줄 `preCreateSSOUser`는 포크 기준선에 원래 없다. 블록을 통째로 지워 upstream이 지우는 9줄을 모두 빼고, 포크에 없던 줄은 넣지 않았다.

**버린 것.** 없다.

**검증(2026-11-26).** 서버 `go build ./...`, `make vet`(appErrorReturn 기준선 검사 포함) 통과, `make update-apperror-baseline`으로 다시 만든 기준선이 해소본과 같음, 채널 관련 app 테스트와 포크 입장·퇴장 메시지 테스트(`post_membership_messages_test.go`·`notification_history_join_leave_test.go`) 통과.

## Site health 읽기 전용 위임 관리자 — Re-run 버튼은 shared Button을 유지하고 tooltip·권한 조건만 옮겼다

**upstream**: [`989be0bf`](https://github.com/mattermost/mattermost/commit/989be0bf157e0ad1629cbb45aea9087618749ab2)
([MM-71992] Read-only Site health for delegated admins who can read Site Statistics, #40114) — 20파일 +545/-116, 2026-11-26 sync 반영(사용자 결정 adapt)

서버(`api4/health_dashboard.go`의 `sysconsole_read_reporting_site_statistics` 허용·mute는 `manage_system` 유지, `jobs/jobs.go`·`app/job_permissions.go`), API 문서 yaml, `docs/main`, Playwright, webapp의 `admin_definition.tsx`·`finding_row.tsx`·`finding_section.tsx`·`empty_state.tsx`·`muted_findings.tsx`·테스트, en.json(키 1 추가·문구 3 변경)은 upstream 그대로 받았다.

충돌은 `health_dashboard.tsx`의 2곳이었다. 포크는 즉시 실행 버튼을 제외한 Compass UI 대신 `@mattermost/shared` Button으로 만들어 두었고(#39648 adapt), upstream은 그 버튼을 compass-ui 기준으로 고치며 `WithTooltip`으로 감싸고 `disabled={running || !canManage}`를 더했다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `health_dashboard.tsx` import | `Button`·`Icon`(`@mattermost/compass-ui/...`) | `Button`(`@mattermost/shared/components/button`) 유지, `WithTooltip`(`@mattermost/shared/components/tooltip`)은 upstream대로 추가 | Compass UI 계보를 들일 때 |
| `runButton` | compass-ui `size='small'`·`loading`·`leadingIcon` | shared `size='sm'`·`type='button'`·자식 `RefreshIcon` 유지. upstream의 `WithTooltip`(`title={runNotAllowedMessage}`, `disabled={canManage}`)과 `disabled={running \|\| !canManage}`는 그대로 옮겼다 | 같다 |

**검증(2026-11-26).** 서버 `go build ./...`, `api4 -run 'TestHealth|TestGetJob|TestJob'`, `jobs`, `app -run 'Job|Health'` 통과. jest `admin_console/health_dashboard`·`admin_definition`·`admin_sidebar` 21 스위트 200건 통과, 변경 파일 eslint 오류 0.

---

## Site health 자동 검사 끄기 — compass-ui Switch를 네이티브 switch 체크박스로 바꿨다

**upstream**: [`24c2194e`](https://github.com/mattermost/mattermost/commit/24c2194ef700111fc463a6e9a3647e6a298d02f2)
([MM-72279] Add a "Run checks automatically" setting, #40365). 2026-12-01 sync에서 adapt.

**받은 것.** 서버 `SiteHealthSettings.EnableAutomaticChecks`(기본 `true`, scheduler만 막는다), 권한 태그, api4·app·jobs·mmctl
테스트, 보고서 testdata, `docs/main` 2파일, 웹앱 툴바 스위치·꺼짐 배너·저장 실패 배너, jest 약 210줄, Playwright 스펙,
`en.json` 키 7개 추가와 `admin.health_dashboard.empty.body` 원문 변경.

**바꾼 것.**

| 위치 | upstream | okrbest |
|---|---|---|
| `automatic_checks.tsx` | `@mattermost/compass-ui/components/switch`의 `Switch size='small'` | `<label>` 안의 `<input type="checkbox" role="switch">` + 장식용 track `span`. `data-testid`·`checked`·`disabled`·`aria-describedby`·`onChange`는 upstream과 같다 |
| `health_dashboard.scss` | — | `&__switch`·`&__switchInput`·`&__switchTrack` 추가(28×16 small 크기, `--button-bg` 켜짐 색) |
| `health_dashboard.tsx` 충돌 | 신규 `automaticChecksSwitch` 블록 | 우리 `runButton` 위 `// okrbest:` 주석과 신규 블록을 둘 다 남겼다(문맥 충돌) |
| `e2e .../ui/components/switch.ts` | 2400aa0a(#39372, 제외)가 만든 파일 | 파일째 들였다(47줄, 변경 없음). 새 page object가 import한다. 우리 체크박스도 label이 클릭을 받는 같은 구조라 그대로 동작한다 |

포크 `Toggle`(`aria-pressed` 버튼)을 쓰지 않은 이유: upstream jest와 Playwright 스펙이 `getByRole('switch')`·`toBeChecked()`·
접근성 설명으로 검증한다. 네이티브 switch를 쓰면 테스트를 하나도 고치지 않아 이후 이 파일의 upstream 커밋과 덜 충돌한다.

**재검토 조건.** compass-ui를 수용하면 `automatic_checks.tsx`를 upstream 것으로 되돌리고 SCSS 세 블록을 지운다.
2400aa0a를 들일 때 `switch.ts`는 이미 같은 내용이다.

**검증(2026-12-02).** 서버 `go build ./...`, `model -run Config`, `jobs`·`jobs/health_check`·`platform/shared/healthcheck/...`,
`api4 -run TestSiteHealthAutomaticChecksPermissions|TestGetConfig$|TestUpdateConfig$|TestPatchConfig`, `app -run TestHealthCheck`,
`platform -run SupportPacket`, mmctl `TestMmctlUnitSuite/TestHealth` 통과. jest `admin_console/health_dashboard` 5 스위트 118/118 통과.

---

## 번역 실행 자동화 — 제거한 로캘 용어집을 버리고, baseline은 upstream 값을 그대로 뒀다

**upstream**: [`fa151da3`](https://github.com/mattermost/mattermost/commit/fa151da3c64c912da505decef87a07a2be6ee3b9)
(MM-72296: Automate translation runs for the monorepo's catalogs, #40379). 2026-12-02 adapt.

**받은 것.** `i18n/scripts/` 파이프라인(plan·validate·finalize·check_changes 등)과 테스트, `i18n/baseline.json`,
`i18n/AGENTS.md`·`README.md`·`eslint.config.mjs`, `server/i18n/AGENTS.md`·`webapp/channels/src/i18n/AGENTS.md`,
`.claude/agents/i18n-*.md` 3개와 `.claude/skills/translate-i18n/`, `i18n-ci-template.yml`의 `check-changes` 잡,
`server/Makefile` `i18n-verify-all`, `check_icu.mjs`의 `exitCode` 전환, 남은 로캘 21개 용어집의 새 용어.

**버린 것·바꾼 것.**

| 위치 | upstream | okrbest |
|---|---|---|
| `i18n/glossary/{cs,da,fi,hr,lt,nb-NO,pt}.json` | 새 용어 12줄씩 추가 | 버렸다. 실험 로캘을 제거해 파일이 없다(modify/delete) |
| `i18n/glossary/README.md` | 파이프라인 설명 문장 교체 | 새 문장을 받고 그 뒤의 `**okrbest:**` 리브랜드 문단을 지켰다 |

**새 CI 잡 실측.** `check-changes`는 PR이 더하거나 바꾼 번역을 `lib/rules.mjs` 규칙(포크 `ko.json` 용어집 포함)으로
검사하고, 새 `en.json` 키에 description을 요구한다. 시험 worktree에서 과거 포크 자체 i18n 커밋 5개
(3d3dcda244·14d1483e0c·be581e3aa0·df61a5c5c0·e91ab7fb1b)를 PR로 보고 돌려 전부 0 error·0 warning이었다.
포크 en.json 키 332개는 description이 없지만, 검사는 PR이 새로 더한 키만 본다. **앞으로 포크가 새 en.json 키를
만들면 description을 함께 쓴다.**

**남은 일 — 포크에서 translation run을 쓰려면.** `i18n/baseline.json`의 기준 커밋 `0d4385d1`(upstream #39113)은
포크 master의 조상이 아니다(우리는 cherry-pick으로 받는다). 일반 PR 검사는 baseline을 움직일 때만 읽어 영향이 없다.
`plan_translations.mjs`로 ko를 돌리기 전에 baseline을 포크 커밋으로 다시 잡아야 하고, 제거한 로캘 7개
(cs·da·fi·hr·lt·nb-NO·pt) 항목도 정리해야 한다. upstream이 baseline을 옮기는 커밋(translation run 결과)은 이 파일에서
계속 충돌하므로, 그때마다 포크 값 유지 여부를 판단한다.

**검증(2026-12-02).** `node --test 'i18n/scripts/**/*.test.mjs'` 89/89, `check_glossary` 통과(132 terms, 21 locales),
`i18n` eslint 통과, `check_changes --upstream origin/master` 0 error, jest `scripts/check_icu.test.js` 64/64.
`check_icu.mjs src/i18n` 178 error는 master와 같은 수다(기준선).

---

## `cmp.Or` 0값 기본값 치환 — 제외 계보의 치환 지점을 버렸다

**upstream**: [`85de0da4`](https://github.com/mattermost/mattermost/commit/85de0da47aa0f635ecd9132bb7ec1337a81425e7)
(Adopt cmp.Or for zero-value fallbacks, #40295). 99파일 +257/-576, 동작 불변. 2026-12-02 adapt.

**받은 것.** 자동 병합된 87파일의 치환. 파일별 numstat이 upstream과 같다.

**버린 것.**

| 위치 | upstream 치환 | 버린 이유 |
|---|---|---|
| `app/entities/card_cache.go`·`detect.go`, `app/entities_card.go`, `entities_page_bench_test.go` | 각 1~2곳 | 우리 트리에 없다(entities/card 계보, Integrated Boards 쪽) |
| `model/property_permissions.go` | 1곳 | 없다(property v2 계보) |
| `model/scheduled_recap.go` | 1곳 | 없다(Scheduled Recaps 25f3a75c 계보) |
| `app/properties/migrations.go` slug `"_copy"` | 1곳 | 충돌. 우리 판에 그 코드가 없다(property v2 복제 기능) |
| `app/user.go` 스레드 `PageSize` → `defaultThreadsPageSize` | 1곳 | 충돌. 우리 판에 그 코드가 없다 |
| `sqlstore/property_value_store.go` `CreateAt` | 1곳 | 충돌. 우리 판에 그 코드가 없다(property v2 upsert) |
| `testlib/store.go` property 그룹 `Version` | 1곳 | 충돌. 우리 판에 그 코드가 없다 |
| `model/property_group.go` `pg.Version` | 1곳 | 충돌. 우리 판에 그 코드가 없다 |

**우리 판에 직접 치환한 것.** 충돌 파일은 우리 판을 두고, 같은 패턴이 있는 곳만 바꿨다.
`app/user.go` `CreateOAuthUser`의 `user.AuthService` 기본값, `cmd/mmctl/commands/import.go`의 `maxPostSize` 기본값.

제외 계보를 받을 때 위 치환 지점도 `cmp.Or` 형태로 받는다.

---

## 서버 업그레이더 제거 — 우리 판에서 업그레이드 경로만 지웠다

**upstream**: [`ddd55f3c`](https://github.com/mattermost/mattermost/commit/ddd55f3cd00bb2c50f26c54107330e8efbc0801d)
(MM-71845: Remove server upgrader, #40447). 22파일 +94/-1761. 2026-12-02 adapt.

**왜 받았나.** Team Edition의 "Upgrade to Enterprise Edition"은 Mattermost가 서명한 EE 바이너리를 내려받아 실행 중인
서버 바이너리를 바꾼다. 포크에서는 이 버튼 하나로 OKR.BEST 서버가 Mattermost EE로 교체된다. upstream의 제거가 우리에게 이득이다.

**그대로 받은 것.** `platform/services/upgrader/` 패키지 삭제, api4 `/upgrade_to_enterprise`·`/status`·`/allowed` 삭제,
`server.go` 업그레이드 재시작 처리, 감사 이벤트, OpenAPI `system.yaml`, `docs/main` 2파일, `admin_actions`·Client4 메서드,
`Unique` 상수 2개, server `en.json` 10키 삭제.

**충돌 해소.**

| 파일 | upstream | okrbest |
|---|---|---|
| `server.go` import | `sync/atomic` 유지 | `syscall`·`sync/atomic` 둘 다 쓰는 곳이 없어 지웠다 |
| `team_edition_right_panel.tsx` | compass-ui `Button asChild` + ExternalLink | upstream 구조로 줄이고 링크는 `buttonClassNames({emphasis: 'primary'})`. 장점 목록은 포크 i18n 키(`admin.license.upgradeAdvantage.*`) 유지 |
| `trial_banner.tsx` | compass-ui `Button` | upstream 결과 파일에서 import만 shared `Button`으로 바꿨다. 남은 enterprise 분기 문구는 원래 upstream과 같다(OKR.BEST 문구는 지운 업그레이드 분기에만 있었다) |
| `license_settings.tsx` | `useIntl`·`JSX` import 제거 | 같다 |
| `license_settings.test.tsx` | 업그레이드 테스트 삭제, panel-card·banner 테스트 2개 | upstream 테스트 2개 + 포크 `defaultIntl` 유지 + Team Edition이 "Learn more" 링크만 보이는지 확인하는 테스트 1개 추가 |
| `team_edition.scss` | `button, p a` | 우리 `button, a.btn` 유지 |
| `constants.tsx` `UNSUPPORTED_UPGRADE_LINK` | 앵커를 `#upgrade-manually`로 | 도메인은 `docs.okrbest.com` 유지, 앵커만 바꿨다 |
| webapp `en.json` | 업그레이드 키 삭제 | 업그레이드 키 7개를 지우고, 포크 코드가 쓰는 `admin.licenseSettings.teamEdition.*` 5키는 남겼다 |

**i18n.** en에서 빠진 server 10키·webapp 14키가 ko.json에 남아 orphaned가 된다. 같은 세션의 정리 커밋에서 지운다.

**검증(2026-12-02).** server `go build`·vet, `model` 전체, api4 `TestSystem*`, app 서버 테스트 통과. jest `license_settings` 7 스위트 50/50,
eslint 0 error, `check-types`는 master 기준선(7건)과 같다.

## job_updated 이벤트 권한을 job 권한 표로 — 없는 테스트 파일 3개를 버리고, 새 테스트의 훅 호출 한 줄을 뺐다

**upstream**: [`20b88019`](https://github.com/mattermost/mattermost/commit/20b88019b5667943d59d3ef9d13de13cf9638224)
([MM-71991] Use the job permission table for job_updated WebSocket events, #40462) — 12파일 +107/-82, 2026-12-03 sync 반영(사용자 결정 adapt)

`JobServer.publishJobStatus`의 자체 권한 `switch`를 없애고, `NewJobServer`가 받는 조회 함수(`readPermission`)로 app의
`jobPermissions` 표를 쓰게 한 변경은 upstream 그대로 받았다. `access_control_team_sync` 읽기 권한을 `manage_team_access_rules`로
바꾼 것도 같다. 그 결과 `switch`에 없던 내부 job(`post_persistent_notifications`·`delete_expired_posts` 등)의 이벤트에도 표의
읽기 권한이 붙는다. upstream 의도대로다.

`NewJobServer` 호출을 고치지 않은 `resend_invitation_email/worker_test.go`는 upstream도 후속 `e5318abe`(#40547)로 고쳤다.
같은 세션에서 cherry-pick했다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `server/channels/jobs/export_process/worker_test.go` | `NewJobServer` 호출에 `nil` 인자 추가(+1) | 파일이 없다. spec으로 넘긴 41c482b4(단일 팀·채널 인스턴스 간 이전) 계보가 만든 테스트다 | 41c482b4 spec을 구현할 때 6인자 호출로 쓴다 |
| `server/channels/jobs/import_process/worker_test.go` | 같다 | 같다(41c482b4·4527f4c1 계보) | 같다 |
| `server/channels/jobs/scheduled_recap/scheduler_test.go` | 같다 | 디렉터리째 없다. 보류성 제외한 25f3a75c(Scheduled Recaps) 계보다 | Scheduled Recap 계보를 들일 때 같다 |
| `server/channels/app/job_test.go` `TestJobUpdatedEventsRequireJobReadPermission` | 테스트 pre-publish 훅 첫 줄에서 `th.App.attachChannelReadAccessHook(message)` 호출 | 그 줄을 뺐다. upstream은 이 함수를 서버 기본 pre-publish 훅으로 등록해 두므로 테스트가 훅을 갈아 끼우면서 원래 훅도 부른다. 이 함수와 기본 훅 등록은 제외한 a0850b9b(#39570 Feature access channel policy, 비공개 모듈 의존)에만 있어 포크 서버에는 기본 훅이 없다. 빼도 테스트의 의미는 같다 | a0850b9b 계보를 들일 때 그 줄을 되살린다 |

**검증(2026-12-03).** 서버 `go build ./...` 통과. `go test ./channels/jobs/ ./channels/jobs/health_check/ ./channels/jobs/extract_content/`,
app `-run 'TestGetJob|Permission.*Job|TeamSync|AccessControlSync|TestJob|JobByType|JobsByTypes'` 통과. 새 테스트는 모든 job 타입
서브테스트가 PASS였다. `e5318abe` 반영 뒤 `resend_invitation_email` 패키지 테스트도 통과했다.

## bulk export 팀·채널·리액션의 error 반환 전환 — 팀·채널 이름 필터 분기를 버렸다

**upstream**: [`bff0ab41`](https://github.com/mattermost/mattermost/commit/bff0ab4116e92967806e681143be437579f7119d)
(drip: AppError -> error: bulk export teams, channels and reactions, #40542) — 3파일 +26/-31, 2026-12-03 sync 반영(사용자 결정 adapt)

`exportAllTeams`·`exportAllChannels`·`buildPostReplies`·`BuildPostReactions` 4개 함수를 `error` 반환으로 바꾸고, 호출부
(`BulkExport`·`exportAllPosts`·`exportAllDirectPosts`)에서 `model.AsAppError(err)`로 감싸는 변경은 모두 받았다.
`apperror_baseline.txt` 4줄 삭제와 `export_test.go` 수정(`require.Nil` → `require.NoError`)도 그대로다.

충돌은 `export.go`에서 났다. upstream의 두 함수는 41c482b4 계보에서 팀·채널 이름 필터 인자를 받는다. 3-way 결과를 받지 않고
포크 `export.go`(`--ours`)에서 출발해 upstream이 바꾼 줄만 옮겼다. 포크 `exportAllPosts`는 필터별 클로저
(`exportPostsForFilter`)로 나뉘기 전 구조라, 같은 두 지점(`buildPostReplies`·`BuildPostReactions` 호출)을 그 자리에서 고쳤다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `export.go` `exportAllTeams` | 시그니처에 `teamNameFilters []string`, 필터가 있으면 `GetByName`으로 팀을 골라 내보내는 분기. 그 분기 안의 `exportWriteLine` 실패도 `return nil, err`로 바꿈 | 인자와 분기가 없다. spec으로 넘긴 41c482b4(단일 팀·채널 인스턴스 간 이전) 계보 코드다 | 41c482b4 spec을 구현할 때 `error` 반환 판으로 들인다 |
| `export.go` `exportAllChannels` | 시그니처에 `channelNameFilters []string`(필터 처리 본문 포함) | 인자가 없다. 같은 계보다 | 같다 |
| `export.go` `BulkExport` | `exportAllTeams(…, teamNames)`·`exportAllChannels(…, channelNames)`에 필터 전달, 결과 변수 `exportedTeamNames` | 필터 없이 호출하고 결과 변수는 `teamNames` 그대로 | 같다 |
| `export.go` `exportAllPosts` | 수정 지점이 필터별 클로저 `exportPostsForFilter` 안에 있다 | 클로저가 없는 단일 루프에서 같은 두 줄을 고쳤다 | 같다 |

upstream 결과물과 비교하면 반환 타입 관련 차이는 없다. 남은 차이는 위 필터 코드뿐이다.

**검증(2026-12-03).** `go build ./channels/app/`, `go vet ./channels/app/`, appErrorReturn 기준선 vet 검사(`mattermost-govet -appErrorReturn`,
exit 0) 통과. app `-run 'Export|BuildPostReplies|ReactionsOfPost'` 통과.

## 테스트 서버 cleanup 뒤 메모리 해제 — app 헬퍼에서 untagged property 검사 두 줄을 버렸다

**upstream**: [`8803b885`](https://github.com/mattermost/mattermost/commit/8803b885d76a6e2b339d69bd0dd5b4defa958fe9)
(Release test servers once their test's cleanup shuts them down, #40537) — 4파일 +78/-52, 2026-12-03 sync 반영(사용자 결정 adapt)

`api4/apitestlib.go`·`app/helper_test.go`·`app/platform/helper_test.go`·`jobs/helper_test.go`의 cleanup 본문을 `tearDown`으로 뽑고
끝에서 `*th = TestHelper{}`로 헬퍼를 비우는 변경은 받았다. 병렬 테스트의 cleanup 클로저가 종료한 서버를 패키지 실행 끝까지
붙잡지 않게 한다. 세 파일은 자동 병합됐고, 충돌은 `app/helper_test.go` 한 곳이었다. 포크 파일(`--ours`)에서 출발해 같은
`tearDown`을 손으로 옮겼다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `server/channels/app/helper_test.go` `setupTestHelper` | `tb.Cleanup` 앞의 `th.observeUntaggedPropertyCalls()` | 없다. 메서드 자체가 포크에 없다(grep 0건). property 시스템 v2 계보의 "출처 태그 없는 property 호출" 감시 장치다 | property v2 계보를 들일 때 함께 들인다 |
| `server/channels/app/helper_test.go` `tearDown` | `th.ShutdownApp()` 다음의 `th.checkNoUntaggedPropertyCaller(tb)` | 없다. 같은 이유다 | 같다 |

**검증(2026-12-03).** `go vet`(app·api4·platform·jobs) 통과. `channels/jobs`·`channels/app/platform` 패키지 전체,
app `-run 'TestGetJob|TestJob|Export|TestCreatePost$|TestUpdateChannel'`, api4 `-run 'TestGetJob|TestCreatePost$|TestGetUser$'` 통과.

## 압축 파일 본문 검색 제거 — 없는 로캘 7개를 버리고, 포크 테스트 헬퍼를 옮겼다

**upstream**: [`59809da3`](https://github.com/mattermost/mattermost/commit/59809da398a9e613c49efd4d609934f8d98ec881)
(Remove archive content search, #40444) — 49파일 +38/-660, 2026-12-03 sync 반영(사용자 결정 adapt)

`FileSettings.ArchiveRecursion`과 ZIP 안 문서 본문 추출(`docextractor/archive.go`), `github.com/mholt/archives`와 간접 의존성 13개,
NOTICE.txt 항목, 콘솔 토글, `docs/main` 2파일 설명, 테스트 픽스처 `server/tests/Fake_Team_Import.{rar,tar.gz,zip}` 삭제를 받았다.
기존 설정 파일의 `ArchiveRecursion` 키는 무시된다.

**충돌 해소.**

| 파일 | upstream | okrbest |
|---|---|---|
| `admin_definition.tsx` | `FileSettings.ArchiveRecursion` 토글 블록 삭제 | 포크 블록(`defaultMessage` 끝 공백만 다름)을 통째로 지웠다 |
| webapp `en.json`·`it.json`·`ko.json` | `admin.image.archiveRecursion{Title,Description}` 삭제 | 포크 문구째 키를 지웠다(it는 1키만 있었다). ko는 우리 번역이라 문맥이 달랐다 |
| `server/go.sum` | 의존성 줄 삭제 | `enterprise/external_imports.go`를 치우고 `GOTOOLCHAIN=go1.27.3 go mod tidy`로 다시 만들었다. 포크 `go.mod`에서 archives 계열만 쓰던 `github.com/hashicorp/golang-lru/v2 // indirect`도 함께 빠졌다(upstream은 다른 코드가 직접 써서 남는다) |
| `docextractor/archive.go`·`archive_test.go` | 삭제 | 삭제(포크 쪽 수정은 반영한 upstream 커밋의 문맥 차이뿐) |

**버린 것·옮긴 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| webapp `i18n/{cs,da,fi,hr,lt,nb-NO,pt}.json` | 같은 키 2개 삭제 | 파일이 없다. 포크가 지운 로캘이다 | 로캘을 되살릴 때 해당 없음(키가 이미 없다) |
| `docextractor/docextractor_test.go` `contextErrorExtractor` | 정의가 지운 `archive_test.go`에 있었다(upstream은 이 헬퍼를 쓰는 combine 테스트가 없다) | 포크에 남은 `TestCombineExtractorStopsOnContextError`가 쓰므로 `docextractor_test.go`로 옮겼다 | upstream이 combine 컨텍스트 처리 테스트를 들이면 그쪽 정의로 맞춘다 |

**검증(2026-12-03).** `go build ./...`, `go vet`(docextractor·app·model), `docextractor` 패키지 전체, `model -run Config`,
`platform -run SupportPacket`(sanitized_config 픽스처 포함), app 추출 테스트 통과. webapp `i18n-check-empty` exit 0(orphaned 없음),
`admin_definition.tsx` eslint 0 error. admin_definition jest는 /mnt/d에서 500초 안에 끝나지 않아 세션 마감 게이트(/tmp worktree)로 넘겼다.

## Shared Channel 동기화 게스트 역할 유지 — mock을 다시 생성해 제외 계보 메서드를 들이지 않았다

**upstream**: [`cb70a33b`](https://github.com/mattermost/mattermost/commit/cb70a33b4137d1beeb9133d839d64643465bebbc)
(MM-72235 Preserve guest role for shared channel synced users, #40346) — 12파일 +539/-12, 2026-12-03 sync 반영(사용자 결정 adapt)

동기화 사용자의 `system_guest` 유지, 게스트 여부 변경 시 승격·강등, `syncAllUsers`의 역할 정리, 게스트 계정 비활성 서버의
비활성 저장, `SyncMsg.GuestRolesSynced` 플래그는 upstream 그대로 받았다. 11파일은 자동 병합됐다.

충돌은 생성 파일 `platform/services/sharedchannel/mock_AppIface_test.go` 한 곳이었다. 3-way 결과를 받지 않고
`GOTOOLCHAIN=go1.27.3 make sharedchannel-mocks`(mockery v2.53.8)로 포크 `AppIface`에서 다시 만들었다. 결과는 upstream과 같은
+72줄(메서드 3개)이고 `mock_ServerIface_test.go`는 바뀌지 않았다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `mock_AppIface_test.go` `SetupBroadcastHookForChannelReadAccess` | 충돌 hunk 문맥에 함께 있던 mock 메서드(이 커밋이 추가한 것이 아니다) | 없다. `AppIface`에 이 메서드가 없다. 제외한 a0850b9b(#39570 Feature access channel policy, 비공개 모듈 의존) 계보다 | a0850b9b 계보를 들일 때 `make sharedchannel-mocks`로 함께 생긴다 |

**검증(2026-12-03).** `go build ./...`, `go vet`(sharedchannel·app·model) 통과. `sharedchannel` 패키지 전체, `model -run 'SyncMsg|SharedChannel'`,
app `-run 'SharedChannel|GlobalUserSync|SelfReferential'` 통과.

## 10월 이후 문구 일괄 번역 — 선례 조건으로 키 단위 반영, ko 리브랜드, baseline은 포크 값 유지

**upstream**: [`c1bc93ad`](https://github.com/mattermost/mattermost/commit/c1bc93ad9b619cafdecd3edf43e3c56cfc36b4de)
(Translate the strings added and changed since October, #40382) — 88파일 +82023/-13138, 2026-12-03 sync 반영(사용자 결정 adapt)

upstream translation run(`fa151da3` 파이프라인)의 첫 결과물이다. 위 "새·수정 문구 일괄 번역"(`5c246f54`) 절의 조건으로 받았다.
카탈로그 41개(server 21·webapp 21, en 제외)를 3-way로 풀지 않고 포크 파일에서 출발해 키 단위로 반영했다.

- **추가**: upstream 새 키 중 우리 en에 있고, 우리 로캘에 없고, en 원문이 같은 것.
- **수정**: 우리 값 = upstream 옛 값이고 en 원문이 같은 것.
- **삭제**: upstream이 지운 키 중 우리 en에 없는 것.

**반영 수.**

| 범위 | 추가 | 수정 | 삭제 | 버림 |
|---|---|---|---|---|
| server 로캘 20개(ko 제외) | 각 435 | 각 12~52 | 각 36 | 우리 en에 없는 키 81(제외 계보), en 원문 다름 0~13 |
| webapp 로캘 20개(ko 제외) | 각 203 | 각 28~154 | 각 197~218 | 우리 en에 없는 키 513, en 원문 다름 11~22 |
| server ko | 174 | 8 | 1 | 우리 값 유지 4 |
| webapp ko | 124 | 22 | 0 | 우리 값 유지 6, en 원문 다름 13 |

en.json은 description 변경 중 우리 키에 해당하는 2건만 받았다(webapp `admin.health_dashboard.run.not_allowed`,
server `app.import.validate_reaction_import_data.emoji_name_invalid.error`). 용어집 21개 로캘·`en.json`의 새 용어는 자동 병합 그대로다.

**ko 처리.**

| 처리 | 키 |
|---|---|
| 수정 받음(우리 = 옛 값) | server 8: 팀당 최대 채널·사용자 0(무제한), Site health 라이선스 문구(Professional 이상), 로그 경로 오류, `health.reason.rule_panicked`, `push_test_proxy.remediation`, `site_url_http.message`·`.title`("SiteURL" → "사이트 URL"). webapp 22: Site health 용어 통일("평가" → "점검", "발생 중" → "미해결", "알 수 없음" → "실행할 수 없음"), 로그 버튼·형식 라벨, STARTTLS·SMTP 설명, 팀 최대값 예시, `search_bar.search_files` |
| 우리 값 유지(우리 ≠ 옛 값) | server `web.error.unsupported_browser.min_browser_version.{firefox,edge,chrome}`, `health.rule.site_url_http.remediation`(우리 값이 이미 OKR.BEST). webapp `admin.service.useLetsEncryptDescription`·`.disabled`, `admin.team.maxChannelsDescription`·`maxUsersDescription`, `admin.webserverModeHelpText`, `search_bar.search_messages` |
| 신규 키 리브랜드(Mattermost → OKR.BEST, 14) | server `health.rule.filestore_disk_full.remediation`·`filestore_disk_low.remediation`·`node_container_memory_pressure.remediation`·`node_cpu_throttled.message`·`node_host_memory_low.message`·`.remediation`·`node_not_responding.remediation`·`oauth_probe_failed.message`·`open_signup_unverified.message.restricted`·`push_proxy_unreachable.remediation`·`tls_verify_outgoing_off.remediation`. webapp `onboarding_wizard.site_url.description`·`.hint_loopback`·`.test_unsuccessful` |
| 신규 키 Mattermost 유지(5) | server `app.admin.get_latest_version.disabled.app_error`(Mattermost GitHub 릴리스 조회), `health.rule.cluster_not_enabled.message`·`cluster_not_enabled_at_scale.message`(Mattermost 참조 아키텍처 문서), `health.rule.push_test_proxy.message.hosted`(Mattermost사 푸시 서비스). webapp `admin.notices.enableSecurityFixAlertDescription`(Mattermost 보안 공지·릴리스 조회) |

수정 건 `health.rule.push_test_proxy.remediation`의 "자체 호스팅 Mattermost Push Proxy"는 소프트웨어 이름이라 그대로 뒀다.

**버린 것.**

| 위치 | upstream | okrbest | 되살릴 조건 |
|---|---|---|---|
| `server/i18n`·`webapp/channels/src/i18n`·`i18n/glossary`의 `{cs,da,fi,hr,lt,nb-NO,pt}.json` 21파일 | 번역·용어 추가 | 버렸다. 포크가 지운 로캘이다(modify/delete) | 해당 없음 |
| `i18n/baseline.json` | 모든 로캘 기준 커밋을 `0d4385d1` → `236fb5cd`로 이동 | 포크 값(`0d4385d1`) 유지 | 포크에서 translation run을 돌릴 때 포크 커밋으로 다시 잡는다 |

`baseline.json`을 옮기면 `check_changes.mjs`가 이 PR을 translation run으로 판정해 174 error가 났다. 코드 변경이 섞임 75,
`archiveRecursion` 키 41, baseline 이동 기준 불일치 등이다. 포크 값으로 두니 0 error였다. 12-02 `fa151da3` 절의 "그때마다 판단"에 따른 결정이다.

**알려진 경고.** `check_changes` soft 경고는 334건이다. 대부분 upstream 번역에 남은 영어 단어 경고다(gossip·localhost 등).
ko의 "leaves out \"Mattermost\"" 14건은 위 리브랜드 키다. en 용어집의 `doNotTranslate`가 ko 용어집의 `OKR.BEST` 대상어를
보지 않아서 나며, 포크 리브랜드 기준으로는 예상된 경고다. server `nl.json`의 중복 id 3개는 반영 전 HEAD에도 있다
(`84e17bc134` Weblate). 이번에 손대지 않았다.

**검증(2026-12-03).** 반영 로그(ADD/MOD/REM) 밖의 키 변경 0건(41파일 전수 비교, 리브랜드 외 값은 upstream 새 값과 일치).
`check_glossary` 143 terms·21 locales 통과, `node --test 'i18n/scripts/**/*.test.mjs'` 89/89, webapp `i18n-check-empty` exit 0,
`check_icu` 오류 12117 → 7933(새 오류 줄 0), server `make i18n-check` 통과, `public/shared/i18n`·app `TestHealth*` 통과,
`check_changes --upstream origin/master` 0 error.

**ko 후속 후보.** 우리 값을 지킨 키 중 en이 뜻을 바꾼 것이 있다. 팀 최대 채널·사용자 설명에 "0이면 무제한"이 없고,
Let's Encrypt 설명이 "여러 도메인 작동"으로 남았으며(en은 사이트 URL 호스트만), 브라우저 최소 버전이 옛 숫자다.
별도 i18n 작업에서 다시 번역한다.

## 그룹 syncable 권한 강화 — 소스는 다 받고, 제외한 TileButton 테스트 블록과 북마크 prop을 버렸다

**upstream**: [`57c9785e`](https://github.com/mattermost/mattermost/commit/57c9785ecd10682caee53f5073c33eb0bcb9466a)
(MM-71576: Update group syncable handling, #39632) — 14파일 +1542/-64, 2026-12-08 sync 반영(사용자 결정 adapt)

소스 13파일은 upstream 그대로 받았다. 그룹을 팀에 연결·해제할 때 `invite_user` 대신 `manage_team`을 요구하고, 채널 연결 때
팀 syncable이 없거나 지워졌으면 그 팀의 `manage_team`을 요구한다. 시스템 콘솔 그룹 쓰기 권한이 없는 사람은
`manage_channel_roles`도 있어야 한다. 팀 syncable을 지울 때 그 팀 채널의 syncable만 지운다. webapp 그룹 메뉴·"Add groups"·
"Add other groups to this team"도 같은 권한으로 막는다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/src/components/post_view/channel_intro_message/add_members_button.test.tsx` | "Add people button (more than limit)" describe 블록의 group-constrained 테스트에 `manage_channel_roles` 상태를 주고, 권한 없는 경우 테스트를 추가 | 블록이 없다. 제외한 cd3a263d(#39030 Compass TileButton 이관)가 만든 블록이다. 포크 파일을 유지하고 같은 검증 2건(권한 있으면 "Add groups" 표시, 없으면 미표시)을 `ToggleModalButton`·텍스트 조회로 새로 썼다 | compass-ui 계보(70658e18)를 들일 때 upstream 블록으로 바꾼다 |
| `webapp/channels/src/components/channel_header_menu/channel_header_menu_items/channel_header_public_private_menu.test.tsx`(신규) | `defaultProps`에 `isChannelBookmarksEnabled: false` | 그 줄을 뺐다. 포크가 `b1914c9d66`(Slack식 채널 헤더 재구성)에서 이 메뉴의 prop을 없앴다. 남기면 DOM 속성 경고로 테스트가 실패한다 | 포크 헤더가 북마크 prop을 되살리면 함께 되살린다 |

**검증(2026-12-08).** 새 add_members_button 테스트 2건은 변경 전 소스에서 실패하고 변경 후 통과했다. webapp jest
`channel_intro_message`·`channel_header_menu` 22스위트 77건 통과. 서버 `go build ./...`, api4 `-run Group`, sqlstore
`TestGroupStore`, app `-run Group`(`0b70e677` 반영 뒤) 통과.

## MS Calendar 번들 2.1.0 — 포크가 뺀 이웃 줄을 지키고 mscalendar 줄만 올렸다

**upstream**: [`d5f4c8e6`](https://github.com/mattermost/mattermost/commit/d5f4c8e6478151e9f1be22df34b5d5b838c6f5d8)
(Bumping MS Calendar release to 2.1.0, #40551) — 1파일 +1/-1, 2026-12-08 sync 반영(사용자 결정 adapt)

`server/Makefile`의 `PLUGIN_PACKAGES`에서 `mattermost-plugin-mscalendar`를 v2.0.0 → v2.1.0으로 올렸다. 충돌은 문맥 때문이다.
upstream 문맥에는 playbooks·agents·boards 줄이 있는데 포크는 spec 034(`45dbe838f1`)에서 이 셋을 뺐다.

번들 플러그인 버전 올림은 라이선스를 확인하고 받는다(Legal Hold 2ba31db3·MS Teams Meetings b20499b5·Dataminr 47725455 제외 기준).
`mattermost/mattermost-plugin-mscalendar`는 공개 저장소이고, v2.0.0·v2.1.0 태그의 `LICENSE.txt` 원문이 모두 Apache License 2.0이다.
`min_server_version`은 두 태그 모두 12.0.0이다. 포크 플러그인과 ID가 겹치지 않는다(spec 034 대상은 playbooks·boards·agents·Google Calendar).

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `server/Makefile` `PLUGIN_PACKAGES` 문맥 | playbooks-v2.12.1·agents-v2.13.0·boards-v10.2.0 줄이 mscalendar 위에 있다 | 세 줄이 없다(spec 034, 포크 플러그인과 ID가 같아 공식판이 포크를 덮어쓴다) | 해당 없음. spec 034 결정을 유지한다 |

**검증(2026-12-08).** `make -pn`의 `PLUGIN_PACKAGES`에 `mattermost-plugin-mscalendar-v2.1.0`이 들어가고 세 플러그인은 없다.
`https://plugins.releases.mattermost.com/release/mattermost-plugin-mscalendar-v2.1.0.tar.gz`와 `.sig` 모두 HTTP 200이다.

## 번역 불가 영어 원문 수정 — 문구·복수형은 받고, product switcher 에디션 배지를 버렸다

**upstream**: [`20c5bcfe`](https://github.com/mattermost/mattermost/commit/20c5bcfe6890779188560fd0a0f6de993c00ac44)
(MM-71005: Fix English source strings that cannot be translated correctly, #40601) — 10파일 +61/-27, 2026-12-08 sync 반영(사용자 결정 adapt)

server 토큰 만료 DM 두 개를 복수형 키(`app.notify_expiring_access_tokens.bot_dm_days`·`dm_days`, one/other)로 바꾸고
`T(id, bucket, …)`로 고르는 변경, Global Relay 포트 오류 문구, Plugin Management의 하드코딩 `'Plugin disabled by feature flag'`를
`admin.plugin.disabled_by_feature_flag` 키로 감싼 변경, 부재 경고 "is out of office." 소문자화(테스트·Cypress 기대값 포함)는
upstream 그대로 받았다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/src/components/global_header/left_controls/switch_product_menu/switch_product_edition_menuitem.tsx`·`.test.tsx` | 에디션 배지 "Team Edition"·"Entry Edition" 하드코딩을 i18n 키로 | 파일이 없다. 포크가 spec 017(`f95ba5a8d7`, Slack식 레일·팀 드롭다운)에서 product switcher를 없앴다. 이 파일을 만든 913291dd(#38561)도 같은 사유로 제외했다 | 해당 없음. spec 017 결정을 유지한다 |
| `webapp/channels/src/components/global_header/left_controls/left_controls.scss` | 배지 스타일 1줄 | 파일이 없다. 같은 이유다 | 같다 |
| `webapp/channels/src/i18n/en.json` | `globalHeader.productSwitcherMenu.editionMenuitem.entryEditionBadge`·`teamEditionBadge` 추가 | 넣지 않았다. 포크 en.json에는 `globalHeader.productSwitcherMenu.*` 블록 전체가 없다(충돌은 포크 쪽으로 풀었다) | 같다 |

**ko 후속.** server ko.json의 옛 id `bot_dm`·`dm` 번역은 고아 키가 됐고 새 `*_days`는 미번역(영어 표시)이다.
webapp ko.json에는 `admin.plugin.disabled_by_feature_flag`가 없다. 별도 i18n 작업에서 옮긴다.

**검증(2026-12-08).** 서버 `go build ./...`, app `-run 'AccessToken|Expir'`, `make i18n-check` 통과. webapp `i18n-extract:check`
exit 0(en.json이 코드와 일치), `i18n-check-empty` exit 0, jest `plugin_management`·`out_of_office_warning` 2스위트 30건 통과.

## 복사 버튼 통합 — compass-ui 대신 shim을 쓰고, shim에 x-small·destructive를 더했다

**upstream**: [`efcd3743`](https://github.com/mattermost/mattermost/commit/efcd3743698ae7e810a5b8060e8fd1805c0b121d)
([MM-72376] Unify webapp copy-to-clipboard code and fix token copy button contrast in dark themes, #40467) — 35파일 +597/-302,
2026-12-08 sync 반영(사용자 결정 adapt)

`copyToClipboard` resolve/reject, `useCopyText` 단일 hook, `useClipboardCopy`·`CopyText` 삭제와 호출부 이전, `CopyButton`의
성공 후 "Copied"·실패 시 "Copy failed"(`copy.failed.message`), 호출부의 reject `catch`, `.alert-warning` 밝은 글자색,
봇 토큰 상자 경고 배경·스크린리더 안내는 upstream 그대로 받았다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `webapp/channels/src/components/copy_button.tsx` import | `@mattermost/compass-ui/components/icon`·`icon-button` | `components/compass_shim/icon`·`icon_button`. 본문은 upstream과 같다 | compass-ui 수용 시 import를 되돌린다 |
| `webapp/channels/src/components/compass_shim/icon_button.tsx`·`compass_shim.scss` | (compass-ui `IconButton`의 `size='x-small'`·`destructive`) | shim에 `size: 'x-small'`(24px 버튼, 16px 아이콘)과 `destructive`(`--error-text` 색, `--compass-shim-icon-button--destructive` 클래스, DOM 속성으로 넘기지 않음)를 더했다. 테스트 3건 추가(`icon_button.test.tsx`) | 같다. shim 디렉터리째 지운다 |
| `webapp/channels/src/sass/routes/_backstage.scss` `.bot-list__item` | 배경·hover를 `&:not(.alert)` 안으로 옮기고 값은 `rgba(var(--center-channel-color-rgb), 0.04/0.08)` | 구조(`&:not(.alert)`)만 받고 값은 포크의 `functions.alpha-color(variables.$black, 0.02/0.06)`를 지켰다. 포크 `_backstage.scss`는 upstream의 테마 변수 전환을 받지 않은 상태다 | backstage 테마 변수 전환을 들일 때 upstream 값으로 맞춘다 |
| `webapp/channels/src/utils/utils.test.tsx` import | `copyToClipboard, getFileType, getSuggestionBoxAlgn, makeIsEligibleForClick` | 포크의 `localizeMessage`·`applyTheme` 테스트(spec 028 등)를 유지하고 `copyToClipboard`를 더했다 | 해당 없음 |

**버린 것.** 없다. 포크에 없던 새 파일(`useCopyText.test.ts`·`copy_button.test.tsx`)도 그대로 들였다.

**검증(2026-12-08).** shim 테스트를 먼저 추가해 `destructive`가 DOM으로 새는 실패를 확인한 뒤 구현했다(10/10).
`tsc --noEmit` 오류 7건으로 기준선과 같다(새 오류 0). 변경 모듈 jest 24스위트 371건, 변경 파일 eslint(`--quiet`)·stylelint,
`i18n-extract:check` 통과.

## 번들 Jira 5.1.1 — 포크가 뺀 이웃 줄을 지키고 jira 줄만 올렸다

**upstream**: [`f6355112`](https://github.com/mattermost/mattermost/commit/f63551128cc9fd1392292fc91b3ad639729e4f9f)
(Bumping prepackaged jira version to v5.1.1, #40652) — 1파일 +1/-1, 2026-12-15 sync 반영(사용자 결정 adapt)

`server/Makefile`의 `PLUGIN_PACKAGES`에서 `mattermost-plugin-jira`를 v5.1.0 → v5.1.1로 올렸다. v5.1.1은 webhook 처리 개선(MM-71644)과
webhook secret 검증의 디코딩 깊이·입력 길이 제한을 담은 패치 릴리스다. 충돌은 문맥 때문이다. upstream 문맥에는 playbooks·agents 줄이 있는데
포크는 spec 034(`45dbe838f1`)에서 둘을 뺐다.

라이선스는 v5.1.0과 같다. `mattermost/mattermost-plugin-jira`의 `LICENSE.txt`는 두 태그 모두 Apache License 2.0이고 원문이 같다.
저장소에 `LICENSE.enterprise`(Mattermost Source Available License)도 있지만 readme의 License 절대로 `server/enterprise` 디렉터리에만
적용되며, 이 파일(sha `c3dc0c6e`)과 범위도 v5.1.0과 같다. `plugin.json`의 `min_server_version`은 12.0.0이고 ID `jira`는 포크 플러그인과
겹치지 않는다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `server/Makefile` `PLUGIN_PACKAGES` 문맥 | jira 줄 아래에 playbooks-v2.12.1·agents-v2.13.0 줄이 있다 | 두 줄이 없다(spec 034, 포크 플러그인과 ID가 같아 공식판이 포크를 덮어쓴다) | 해당 없음. spec 034 결정을 유지한다 |

**버린 것.** 없다. upstream 변경 한 줄을 그대로 받았다.

**검증(2026-12-15).** `make -pn`의 `PLUGIN_PACKAGES`에 `mattermost-plugin-jira-v5.1.1`이 들어가고 playbooks·agents는 없다.
`https://plugins.releases.mattermost.com/release/mattermost-plugin-jira-v5.1.1.tar.gz`와 `.sig` 모두 HTTP 200이다.

## 이모지 선택기 Compass popover — 활성 탭 아이콘 색 수정만 받고 compass-ui 감싸기를 버렸다

**upstream**: [`14ded6b2`](https://github.com/mattermost/mattermost/commit/14ded6b28cf9a800fc72f37ab95295ae954a2095)
(Render the composer emoji picker in a Compass popover, #40614) — 6파일 +256/-37, 2026-12-15 sync 반영(사용자 결정 adapt)

`_emoji-picker-tabs.scss`에서 활성 Emojis 탭 아이콘의 `fill`을 `--mention-bg`에서 `--button-bg`로 바꾼 두 줄만 받았다.
Denim·Sapphire 테마는 `mentionBg`와 `centerChannelBg`가 모두 `#ffffff`라 활성 탭 아이콘이 흰 바탕에 흰색으로 칠해져 보이지 않았다.
포크에서도 재현되는 버그이고 compass-ui 없이 적용된다.

**upstream과 다른 것.** 없다. 받은 두 줄은 upstream과 같다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `emoji_picker/use_emoji_picker.tsx` | 선택기를 `@mattermost/compass-ui/components/popover-menu`의 `PopoverMenu`로 감싸 테두리·그림자·확대·페이드 동작을 준다(모바일은 전체 화면 유지) | 기존 popover 그대로. 포크 webapp에 compass-ui 의존이 없다(라이선스 필드 없음, `70658e18`·`e190c0f1` 제외) | compass-ui 수용 시 |
| `emoji_picker/components/emoji_picker_current_results.tsx` | AutoSizer가 popover의 scale 변환을 포함해 목록을 90%로 재던 문제를 layout 크기로 잰다 | 받지 않음. Compass popover의 scale 변환이 없으면 생기지 않는 문제다 | compass-ui popover 도입 시 |
| `_emoji-picker-tabs.scss` `.emoji-picker-popover` 블록 | Compass popover 패딩 제거, 탭 간격 0, 구분선 12% | 받지 않음. 감쌀 popover가 없다 | compass-ui popover 도입 시 |
| `emoji_picker_current_results.test.tsx`·`use_emoji_picker.test.tsx`(신규), `add_reaction_button.test.tsx` | Compass popover·layout 측정 검증 | 받지 않음. 검증 대상이 포크에 없다 | compass-ui popover 도입 시 |

**검증(2026-12-15).** 변경 파일 stylelint 통과, `src/components/emoji_picker` jest 4스위트 29건 통과.
CSS 변경이라 실패 테스트를 먼저 쓰지 않았다. 원인은 테마 값(`preferences.ts`의 Denim·Sapphire `mentionBg: '#ffffff'`)으로 확인했다.

## Browse Channels 유형 필터 라디오 항목 — 테스트 import 문맥의 board 도우미를 버렸다

**upstream**: [`708ee29c`](https://github.com/mattermost/mattermost/commit/708ee29ce31e4d5fb9537107756d9afce218dbd2)
(Expose Browse Channels type filter options as radio menu items, #40625) — 3파일 +49/-2, 2026-12-15 sync 반영(사용자 결정 adapt)

`searchable_channel_list.tsx`의 유형 필터 `Menu.Item` 7개에 `role='menuitemradio'`·`aria-checked`·`forceCloseOnSelect`를 붙인 변경,
새 테스트와 `browse_channels.test.tsx` 선택자 변경은 upstream 그대로 받았다. 포크 `components/menu/menu_item.tsx`가 이미
`role`·`forceCloseOnSelect`를 지원해 제외한 compass 메뉴 이관(`0fd6090b`)과 관계없이 동작한다.

**upstream과 다른 것.** 없다.

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| `searchable_channel_list.test.tsx` import | `import {boardChannelsState} from 'utils/channel_kind_test_utils'`가 `tests/react_testing_utils` import 옆에 있다(충돌 문맥) | 넣지 않았다. `waitFor` import 추가만 받았다. 그 도우미는 제외한 `621cfdf4`(#39463, 플러그인이 채널을 보드로 표시) 산물이라 포크에 없다 | `621cfdf4` 계보를 받을 때 |

**검증(2026-12-15).** 구현을 빼고 새 테스트만 돌려 `menuitemradio` 'All channel types'를 찾지 못하는 실패를 확인한 뒤 구현을 넣었다.
`searchable_channel_list.test.tsx`·`browse_channels` jest 2스위트 43건 통과, 변경 파일 eslint 오류 0.

## 레거시 Integrated Boards 제거 — 포크에 남은 북마크 board 잔재만 지웠다

**upstream**: [`bd8154dc`](https://github.com/mattermost/mattermost/commit/bd8154dc8ee8f564f2b03eceeb72090c544ed44d)
(Remove legacy Integrated Boards code from core, #40297) — 143파일 +265/-13,278, 2026-12-15 sync 반영(사용자 결정 adapt)

upstream은 Integrated Boards MVP 코어를 통째로 지웠다. 포크는 그 계보(`48f2fd08`·`323841e9` 등)를 제외해 대부분이 처음부터 없다
(143파일 중 69파일 부재, `IntegratedBoards` 플래그·BO/BP 채널·Views·`CallerIDBoardsSystem` grep 0건). 포크에 실제로 남아 있던 것은
`623c61b9`(upstream `6ef5d58b` #36572 adapt)로 들인 채널 북마크 `board` 유형뿐이라 그 부분만 upstream과 같게 지웠다.

받은 것: `server/public/model/channel_bookmark.go`·`_test.go`, `storetest/channel_bookmark.go`, `webapp/platform/types/src/channel_bookmarks.ts`는
upstream 결과와 바이트 단위로 같다. `api4/channel_bookmark.go`의 읽기 전용 거부 분기 삭제, webapp `utils.ts`·`utils.test.ts`·`bookmark_icon.tsx`·
`bookmark_dot_menu.tsx`의 board 분기 삭제, OpenAPI `definitions.yaml`의 `enum: [link, file]`·`target_id` 삭제, 서버 en 키 5개
(`api.channel.bookmark.board.readonly.app_error`, `model.channel_bookmark.is_valid.board.{file_id,image_url,link_url,target_id}.app_error`) 삭제.
새 store 테스트 `LinkBookmarkPersistsNullTargetID`·`LegacyBoardBookmarkRowDoesNotBreakOtherBookmarks`도 받았다.
`spec-docs/upstream/upstream-inert-features.md`의 Board 채널 북마크 항목에 제거 사실을 적었다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `api4/channel_bookmark_test.go` 충돌 구간 | `TestBoardChannelBookmarkAPIReadonly` 삭제만 있다 | 그 테스트를 지우면서 바로 앞의 포크 테스트 `TestListChannelBookmarksForChannelAuditsNonMemberAccess`(spec 005 감사 로깅)를 지켰다 | 해당 없음 |
| `webapp/.../channel_bookmarks/utils.ts` | board 분기 삭제 | 같은 삭제를 받았다. 파일은 `efcd3743` adapt의 copy 유틸 경로 차이로 upstream과 원래 다르다 | 해당 없음 |

**버린 것.**

| 위치 | upstream | 포크 | 되살릴 조건 |
|---|---|---|---|
| BO/BP 채널·`/api/v4/boards`·Views API·store·`PostTypeCard`·boards property group·`IntegratedBoards` 플래그·Board Attributes 콘솔·Playwright 스펙·OpenAPI `boards.yaml`·`views.yaml`·`api/Makefile`·생성 레이어(retry/timer/mocks) 등 | 삭제 | 받을 것이 없다. 제외한 Integrated Boards 계보라 포크에 처음부터 없다(merge-tree modify/delete 22건, 내용 충돌 39파일은 지울 대상 부재로 난 충돌) | 해당 없음 |
| en.json에서 함께 지워진 그 밖의 키(서버 59개·webapp 48개) | 삭제 | 북마크 5키만 지웠다. 나머지는 포크에 없거나(Boards 계보), `admin.system_properties.details.saving_changes*`·`app.channel.save_member.app_error`처럼 포크가 다른 곳에서 쓴다 | 해당 없음 |
| `e2e-tests/.ci/server.generate.sh`·`default_feature_flags.ts`의 IntegratedBoards 플래그 | 삭제 | 포크 해당 파일에 플래그가 없다. `e2e-tests/playwright/lib/src/server/default_config.ts:819`의 `IntegratedBoards: false`는 이 커밋이 건드리지 않아 남겼다 | upstream이 그 줄을 지울 때 |

**검증(2026-12-15).** `go build ./...`·`go vet` 통과. `public/model` ChannelBookmark 테스트, `sqlstore` `TestChannelBookmarkStore`
(새 레거시 board 행 테스트 포함) 통과, `api4` ChannelBookmark 테스트 8개 통과. `TestListChannelBookmarksForChannelAuditsNonMemberAccess`는
실패하지만 master(`49d0e789cb`)에서도 같은 오류(`app.channel.bookmark.save.app_error`)로 실패하는 기존 결함이다.
webapp `channel_bookmarks` jest 7스위트 47건 통과, 변경 파일 eslint 오류 0, `tsc` 오류 7건으로 기준선과 같다.

## CJK 검색 하위 필드 선택 — ContainsCJK 사전 검사를 upstream처럼 지웠다

**upstream**: [`a3c9fb48`](https://github.com/mattermost/mattermost/commit/a3c9fb48870bc680a9be30b21c9dc61b67d2d066)
(MM-71371: Fix Korean and Japanese search false positives with CJK analyzers, #40674) — 8파일 +223/-47, 2026-12-15 sync 반영(사용자 결정 adapt)

쿼리의 문자 종류로 CJK 하위 필드를 고르는 `common.CJKFieldVariants()`(한글→`.nori`, 가나·한자 전용→`.kuromoji`, 한자 전용→`.smartcn`)와
ES·OpenSearch `getFieldVariants()` 적용, `searchtest/cjk_plugins.go`·테스트는 upstream 그대로 받았다. smartcn이 한글을 한 글자씩 쪼개
한국어 쿼리가 글자를 포함한 아무 게시물에나 걸리던 오탐이 사라진다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `elasticsearch.go`·`opensearch.go` `getFieldVariants()` 충돌 | 지우는 조건이 `!model.ContainsCJK(query)`다 | 포크 조건은 `!common.ContainsCJK(query)`였고 같은 방식으로 지웠다. 결과 코드는 upstream과 같다 | 해당 없음 |
| `enterprise/elasticsearch/common/common.go` `ContainsCJK` | 함수가 `server/public/model/unicode.go`에 있다(제외한 `60fbce7d` #35260이 옮김) | 포크는 `common.ContainsCJK` 정의를 그대로 두었다. 이제 호출처는 없다 | `60fbce7d` 계보를 받을 때 정리 |

**버린 것.** 없다.

**검증(2026-12-15).** `common.go`를 HEAD 판으로 되돌린 채 테스트를 돌려 `undefined: CJKFieldVariants` 빌드 실패를 확인한 뒤 구현을 넣었다.
`go build ./...`·`go vet ./enterprise/elasticsearch/... ./channels/store/searchtest/` 통과, `common` 패키지 테스트(새 `TestCJKFieldVariants` 포함) 통과.
ES·OpenSearch 통합 테스트는 로컬 클러스터(9200·9201)가 없어 돌리지 못했다.

## nock 15·네이티브 fetch 테스트 전환 — 포크 정렬 변경 탓에 mock 누수를 막았다

**upstream**: [`d8f0cfaf`](https://github.com/mattermost/mattermost/commit/d8f0cfaf62abd19cede646122019a100cdaf4523)
(Upgrade nock to 15 and replace node-fetch with native fetch in tests, #40612) — 14파일 +211/-235, 2026-12-15 sync 반영(사용자 결정 adapt)

nock 13→15 범프, node-fetch 제거, Node 내장 fetch를 넣는 `jsdom_with_fetch_environment.js`, `babel-plugin-transform-import-meta`,
`@mswjs/interceptors` mapper, `fakeTimers.doNotFake`의 `nextTick`, suite마다 `nock.restore()`, redux 테스트의 `delayBody`→`delay`,
`platform/client`의 같은 전환은 upstream 그대로 받았다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `jest.config.js` `transformIgnorePatterns` | upstream 목록(`@tiptap`·`marked`·`memoize-one` 등 포함) 끝에 nock 계열 4개를 붙인다 | 포크 목록(TipTap 계열 없음) 끝에 같은 4개만 붙였다 | 해당 없음 — 포크 의존성 목록 차이 |
| `package-lock.json` | upstream lock diff(stale `react-is` 항목 제거 포함) | 포크 lock 위에서 `npm install`로 다시 만들었다(nock 15.0.7·`@mswjs/interceptors` 0.45.15 추가, node-fetch 제거) | 해당 없음 |
| `channel_categories.test.ts` | 정리 훅이 없다 | 최상위 `afterEach(() => nock.cleanAll())`를 더했다 | 포크가 `moveChannel(s)ToCategory`의 `MODIFIED` 정렬 규칙을 upstream으로 되돌릴 때 |

`cleanAll`을 넣은 이유. 포크의 `moveChannel(s)ToCategory`는 자동 정렬(Alphabetical·Recency) 카테고리로 옮겨도 Manual로 바꾼다(`MODIFIED: Allow DirectMessages to switch to Manual sorting on drag`).
그래서 "if the category was sorted automatically" 테스트 2개의 body 매처(`!== Manual`)가 맞지 않는다. nock 13에서는 이 요청이 실패해 낙관적 갱신이
롤백됐고, 기대값과 같아져 우연히 통과했다. nock 15에서는 앞선 테스트가 남긴 mock이 그 요청에 응답해 롤백이 일어나지 않았다. 그 결과
4개가 순서에 따라 실패했다. `admin`·`users`·`integrations` 테스트가 이미 쓰는 `nock.cleanAll()` 방식을 따랐다. 두 테스트가 포크 동작을 검증하지
못하는 문제는 이 커밋 전부터 있던 것이라 손대지 않았다.

**버린 것.** 없다.

**검증(2026-12-15).** 수정 전 `channel_categories.test.ts` 4건 실패(전체 실행 시만, 단독 실행 통과), `nock.pendingMocks()`로 누수를,
`no match` 이벤트로 매처 불일치를 확인했다. 수정 후 redux actions 25스위트 456건 통과, nock을 쓰는 나머지 19스위트 299건 통과,
`platform/client` 4스위트 80건 통과, `global.fetch`를 직접 바꾸는 6스위트 120건 통과. `org_role_management.test.tsx`는 실패하지만
fetch와 무관하다. 포크 커밋 `e0db4deb19`가 `defaultMessage`를 영문으로 바꾼 뒤에도 테스트가 한국어 문구('사용자 리스트')를 찾는 기존 결함이다.

## SamlResponseXMLLimits 플래그 — OpenID 플래그 문맥과 e2e 파일을 뺐다

**upstream**: [`10bd4645`](https://github.com/mattermost/mattermost/commit/10bd46456aa58c05f226ab1887cc868337c7c7d2)
(MM-72158: Add SamlResponseXMLLimits feature flag, #40675) — 3파일 +12/-1, 2026-12-15 sync 반영(사용자 결정 adapt)

`model.FeatureFlags.SamlResponseXMLLimits`(기본값 `true`)와 지원 패킷 golden 데이터 한 줄을 받았다. 플래그를 읽는 SAML 응답 제한 로직은
비공개 `github.com/mattermost/enterprise/saml`에만 있어 우리 빌드에서는 비활성이다. ledger의 비공개 사설 모듈 표에 올렸다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `model/feature_flags.go`·`sanitized_config.json` 플래그 위치 | `OpenIdAttributeSync` 뒤에 붙는다 | `EnableBrotliCompression` 뒤에 붙였다 | `85b7d85b`(#38939)를 반영할 때 순서를 맞춘다 |

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `e2e-tests/playwright/lib/src/server/default_feature_flags.ts`의 `SamlResponseXMLLimits: 'true'` | Playwright 기본 플래그 목록에 추가 | 파일이 포크에 없다. 제외한 `5dec0b82`(#39091)가 만든 파일이다 | `5dec0b82` 계보를 받을 때 |
| `OpenIdAttributeSync` 필드·기본값·golden 줄 | 충돌 문맥으로 따라온다 | 제외한 `85b7d85b`의 플래그다 | `85b7d85b`를 반영할 때 |

**검증(2026-12-15).** golden JSON을 HEAD 판으로 둔 채 `TestSupportPacketMarshalGolden`이 `SamlResponseXMLLimits` 줄 차이로 실패하는 것을 확인한 뒤
JSON을 넣어 통과시켰다. `go build ./...`·`go vet ./public/model/`·`public/model` FeatureFlag 테스트 통과.

## O'talk 리브랜딩 1차 — 로고·파비콘·탭 제목·사이트 이름·ko 제품명을 바꿨다

**upstream**: 해당 없음(포크 자체 변경). [specs/035-otalk-rebrand-assets](../../specs/035-otalk-rebrand-assets/), 2026-12-21

adapt 커밋은 아니지만, 업스트림 파일을 영구히 다르게 두므로 이후 sync에서 충돌·되돌림이 생길 자리를 여기 적는다.
파일 이름과 경로는 바꾸지 않았다. 내용만 바꿔 충돌 면을 줄였다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 충돌 예상과 재적용 |
|---|---|---|---|
| `webapp/channels/src/images/logo*.png·logo.svg·logo_email_*.png·logo-email.png`, `favicon/` 26개 | Mattermost 로고 | O'talk 로고 | upstream이 이 파일을 바꾸면 바이너리 충돌 → 우리 것을 지키고 `node branding/otalk/build.mjs` |
| `server/templates/partials/style.mjml` `logo` 클래스 | 132×21.76, alt 없음 | 90×22, `alt="O'talk"` | mjml을 바꾸는 커밋이 오면 `npx -y mjml@4.9.0`으로 `*.html` 재컴파일(`server/templates/Makefile`의 `build`와 같은 래퍼) |
| `server/templates/*.html` 손 관리 7개(`email_change_verify_body` 등) | 로고 132·130px, alt 비어 있음 | 90px·`alt="O'talk"` | upstream이 손대면 같은 값으로 다시 맞춘다 |
| `server/templates/unsupported_desktop_app.html` 저작권 | Mattermost Inc. | OKR Best Inc. | `check_rebrand.mjs`가 되돌림을 잡는다 |
| `server/public/model/config.go` `TeamSettingsDefaultSiteName` | `"Mattermost"` | `"O'talk"` | **`webapp/channels/src/root.html`의 `<title>O&#39;talk</title>`과 한 쌍.** 어느 한쪽만 upstream 값으로 돌아가면 `TestRootHTMLTitleMatchesDefaultSiteName`이 실패한다 |
| `webapp/channels/src/root.html` `<title>`·`application-name` | Mattermost | `O&#39;talk`·`O'talk` | 위와 한 쌍 |
| `webapp/channels/webpack.config.js` PWA `name`·`short_name`·`description` | Mattermost | O'talk | 주변 줄을 바꾸는 커밋이 오면 손 병합 |
| `components/header_footer_route/header.tsx` | 사이트 이름이 `Mattermost`일 때 로고 + TEAM/ENTRY EDITION 배지 | 비었거나 `O'talk`이면 워드마크, 배지 없음(`getLicense`·`LicenseSkus` 제거) | 함수 본문 충돌 가능. `header.test.tsx`가 기대 동작을 고정한다 |
| `components/common/svg_images_components/logo_dark_blue_svg.tsx`, `components/widgets/icons/mattermost_logo.tsx` | Mattermost path | O'talk path(`branding/otalk/*.svg`에서 옮김) | export·prop 이름은 같다 |
| `components/initial_loading_screen/initial_loading_screen_template.html` | 나침반·바늘 마스크 | 과녁(바깥 링 마스크 + 가운데 점), 점 그룹에 `transform-origin: 52px 52px` | upstream이 로딩 애니메이션을 바꾸면 손 병합. CSS 규칙은 그대로라 바늘 마스크 클래스 규칙이 대상 없이 남는다 |
| 사이트 이름 대체값 `\|\| 'Mattermost'` 13곳(research R6 목록) | `'Mattermost'` | `"O'talk"` | 한 줄 충돌. `grep -rnE "\|\| ?'Mattermost'" webapp/channels/src`로 되돌림을 찾는다 |
| `server/channels/app/email/email.go` `SendEmailChangeVerifyEmail` | `SupportEmail = "feedback@mattermost.com"` | 설정의 `SupportSettings.SupportEmail` | 한 줄 충돌 |
| `about.copyright`(en·ko·코드 기본 문구), `api.templates.email_footer_v2`(22개 언어) | Mattermost, Inc. | OKR Best Inc. | 번역 일괄 갱신 커밋에서 키 단위로 지킨다 |
| webapp·server `ko.json`의 제품명 | Mattermost·매터모스트(우리 기존 값은 OKR.BEST) | O'talk(받침 조사 은·이·을·과·으로) | **sync 뒤 `node i18n/scripts/check_rebrand.mjs`를 돌린다.** 위반은 O'talk으로 고치고, 남길 이유가 있으면 `i18n/rebrand-exceptions.json`에 이유와 함께 올린다 |
| `i18n/glossary/ko.json`·`i18n/scripts/check_glossary.mjs` `REBRANDED_TARGETS` | Mattermost 그대로 | O'talk | 번역 파이프라인이 새 ko 번역에 O'talk을 쓴다 |
| 메일 템플릿 로고 `src`, `root.html` 기본 파비콘 `href` | 고정 경로 | 끝에 `?v=otalk`(캐시 우회) | upstream이 이 줄을 바꾸면 버전 표시를 다시 붙인다. 파비콘은 `TestRootHTMLFaviconsAreVersioned`가 잡는다 |
| `invite_body.mjml` "Learn more" `href`, `unsupported_browser.html` 문서 링크, `cloud_welcome_email.html` 지원 주소 | mattermost.com | `https://okr.best/`, `docs.okrbest.com`, `help@okr.best` | `check_rebrand.mjs`가 템플릿의 `mattermost.com`을 잡는다 |

**검증(2026-12-21).** `TestOtalk*`(메일 3), `TestTeamSettingsDefaultSiteNameIsOtalk`, `TestRootHTMLTitleMatchesDefaultSiteName`,
`header.test.tsx`(6), `check_rebrand.test.mjs`(7), `check_glossary.test.mjs`(4)를 실패 확인 뒤 통과시켰다.

## O'talk 리브랜딩 2차 — 외부 링크·영문 제품명·설정 기본값을 바꿨다

**upstream**: 해당 없음(포크 자체 변경). [specs/036-otalk-links-en-brand](../../specs/036-otalk-links-en-brand/), 2026-12-22

1차와 같이 파일 이름·경로·키는 그대로 두고 값만 바꿨다. 링크 대응은 [link-map.json](../../specs/036-otalk-links-en-brand/link-map.json)(201개),
영문 판정은 [en-decisions.json](../../specs/036-otalk-links-en-brand/en-decisions.json)(313키)에 남았다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 충돌 예상과 재적용 |
|---|---|---|---|
| `server/public/model/config.go` 지원·앱 다운로드 링크 기본값 8개, `migrateUpstreamLink` | mattermost.com/pl/* | okr.best·docs.okrbest.com, 저장값이 예전 upstream 기본값과 같을 때만 이관 | 기본값 줄 충돌. `upstream*` 상수가 예전 값을 들고 있다. `TestSupportSettingsLinkDefaults`·`TestNativeAppSettingsLinkDefaults`가 잡는다. 운영 전환은 [ops-switch.md](../../specs/036-otalk-links-en-brand/ops-switch.md) |
| 웹앱 코드 링크(`utils/constants.tsx` 등 55개 파일)와 서버 헬스 점검 규칙·`web/unsupported_browser.go`·`email.go` 대체값 | docs.mattermost.com, mattermost.com/pl/* | docs.okrbest.com 같은 경로 또는 대응 페이지, 확정 표 주소 | 줄 단위 충돌. upstream이 새 링크를 들이면 `check_rebrand.mjs`가 잡는다. 대응은 `tools/resolve_links.py`(`--files`로 일부만) → `complete_map.py` → `apply_links.py` |
| 예전 포크가 도메인만 바꾼 `okr.best/pl/*` 개발자 문서·라이선스 계약 링크 | mattermost.com | mattermost.com으로 되돌림(`rule: revert-upstream`) | upstream 값과 같아져 충돌이 줄었다 |
| webapp 코드 기본 문구·`en.json`, `server/i18n/en.json`의 제품명 | Mattermost | O'talk(관사 a → an 포함). 라이선스 계약·HPNS·TPNS·고객 포털·보안 공지·GitLab Mattermost는 유지 | **문구 충돌이 가장 잦다.** sync 뒤 `node i18n/scripts/check_rebrand.mjs`가 en의 Mattermost를 잡는다. 고치는 방법은 `tools/en_finalize.py`의 `rebrand()` 규칙과 같다. 남길 이유가 있으면 `rebrand-exceptions.json`의 `webapp_en`·`server_en`에 올린다 |
| 카탈로그 안 문서 링크(server en·ko, webapp ko) | docs.mattermost.com | docs.okrbest.com | 번역 갱신 커밋에서 키 단위로 지킨다 |
| `i18n/rebrand-exceptions.json` `links` | 없음 | 남기는 upstream 주소 접두사 39개(이유 포함) | 쓰이지 않는 패턴은 검사가 실패시킨다 |
| `i18n/scripts/check_rebrand.mjs` | 없음(포크 검사) | en 제품명, ko·en·웹앱 코드의 mattermost.com 링크까지 검사 | — |
| `i18n/scripts/check_links.mjs` | 없음 | okr.best·docs.okrbest.com 링크 실접속(docs `Redirect` stub은 실패) | sync 마감에서 수동 실행. CI에는 넣지 않는다 |

**검증(2026-12-22).** `TestSupportSettingsLinkDefaults`·`TestNativeAppSettingsLinkDefaults`(16 하위 테스트),
`TestOtalkAppDownloadFallbackInCloudWelcomeEmail`, About 테스트 4건, `check_rebrand.test.mjs` 새 경우 6건,
`check_links.test.mjs` 5건을 실패 확인 뒤 통과시켰다. `node i18n/scripts/check_links.mjs` 링크 67개 모두 200.

## 신고 보고서 SHA-256 알림 — "flagged" 용어와 포크 시그니처를 유지했다

**upstream**: [`aa33c01e`](https://github.com/mattermost/mattermost/commit/aa33c01e1f87cd546b1fb48196b672c7b7f44c88)
(MM-72154: Let reviewers verify downloaded data spillage reports have not been tampered with, #40237) — 16파일 +570/-128, 2026-12-22 sync 반영(사용자 결정 adapt)

보고서·노출 보고서 내려받기 때 서버가 보낸 바이트의 SHA-256과 파일 이름을 모든 검토자 스레드에 게시하는 기능, `X-Report-SHA256` 헤더,
감사 기록의 해시, 검토자 배정·유지·제거 봇 메시지의 i18n화(`postReviewerMessage`가 렌더 함수를 받음), webapp이 서버가 보낸 파일 이름으로
저장하는 변경, OpenAPI·docs 변경은 upstream 그대로 받았다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| server `en.json` 새 문구 4개(`app.data_spillage.report.checksum_notification`·`exposure.checksum_notification`·`reviewer_message.removed`·`reviewer_message.retained`) | "the quarantined message" | "the flagged message" | 포크가 f1b9aa05(#35407, Quarantine for Review 개명)를 받기로 할 때 |
| `content_flagging.go` `postReviewerMessage`의 `GetContentFlaggingMappedFields` 호출 | `(rctx, groupId)` | `(groupId)` — rctx를 더한 upstream 커밋을 아직 받지 않았다 | 그 커밋을 받을 때 |
| `content_flagging_report_test.go` `TestNotifyReviewersOfReportGeneration` | 기대 문구가 "quarantined message", 시그니처에 `th.Context` | 기대 문구를 "flagged message"로, `GetContentFlaggingMappedFields`·`getReviewerPostsForFlaggedPost`는 포크 시그니처로 바꿨다. 포크의 quarantine 문구 재발 방지 테스트를 해시 알림 두 종류에 맞춰 서브테스트로 남겼다 | f1b9aa05를 받을 때 |
| `content_flagging_test.go` 유지·제거 메시지 기대값 | "The quarantined message was …" | "The flagged message was …" | 같음 |
| `api4/content_flagging_report_test.go` | `GetContentFlaggingMappedFields(th.Context, groupID)` | `(groupID)` | rctx 커밋을 받을 때 |
| `platform/client/src/client4.test.ts` 포크 전용 테스트(58f16731d3, spec 011) "should send the reviewer decision when an action is given" | 해당 테스트가 없다 | `result.type`을 `result.blob.type`으로 바꿨다. `generateFlaggedPostReport`가 `{blob, filename}`을 돌려주게 됐기 때문이다 | 해당 없음 |

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `en.json` 충돌 블록의 그 밖의 키(`app.data_spillage.assign_reviewer.*`·`can_flag_post.*`·`create_property_values` 등) | 충돌 문맥으로 따라온다 | 이 커밋이 추가한 키가 아니다. 포크에 없는 키는 제외한 f1b9aa05 계보의 이름 체계다 | f1b9aa05 계보를 받을 때 |

**검증(2026-12-22).** 포크 구현(HEAD 판 `content_flagging.go`·`content_flagging_report.go`)으로 되돌린 채 새 테스트가 시그니처 불일치로
빌드 실패하는 것을 확인한 뒤 구현을 넣었다. `go build ./...`·`go vet ./channels/app/ ./channels/api4/` 통과. app content flagging 관련 테스트
(`TestNotifyReviewersOfReportGeneration` 포함) 통과, api4 content flagging·report 테스트 통과, `TestSessionStoreErrorClassification`·
`TestPostAcknowledgementStoreErrorClassification` 통과. webapp data spillage 보고서·제거 확인 모달 jest 2스위트 33건, `platform/client` client4
32건 통과, 변경 파일 eslint 오류 0. app 패키지 전체를 한 번에 돌린 실행은 go test 기본 10분 제한에 걸려 중단됐다.

## 자동완성 서버 요청 지연 — 채널 멘션 매칭은 포크 필터를 쓴다

**upstream**: [`a99f2d50`](https://github.com/mattermost/mattermost/commit/a99f2d503bffb257c23ed677e2fd9fb084514dda)
([MM-60565] Reduce autocomplete requests sent while typing, #40643) — 34파일 +1363/-200, 2026-12-22 sync 반영(사용자 결정 adapt)

검색 대기 상수 통일·상향(`Constants.SEARCH_TIMEOUT_MILLISECONDS` 100→300ms, redux `General` 사본·browse_channels 로컬 사본 삭제),
SuggestionBox가 키마다 provider를 부르고 provider가 `Provider.debounceServerRequest`로 서버 요청만 미루는 구조, 대기·지난 요청 취소,
새 검색을 기다리는 동안 직전 서버 결과 유지(채널 전환기·`~` 멘션·검색창 `from:`/`in:`), 새 검색창 hooks의 취소, provider별 테스트,
Cypress·Playwright E2E 스펙은 upstream 그대로 받았다. 포크 메시지 작성창(Lexical)의 멘션 플러그인은 SuggestionBox·provider를 쓰지 않고
자체 200ms 타이머를 써서 이 커밋의 영향을 받지 않는다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `suggestion/channel_mention_provider.tsx` 직전 서버 결과(`lastMoreChannels`) 필터 | `channelMatchesWords(channel, words)` — 입력 단어마다 채널 이름 단어의 접두어인지 본다 | `channelMatchesMentionPrefix(channel, prefix)` — 내 채널 목록과 같은 포크 필터(`utils/channel_mention_filter`, a1267c5784 #205)를 쓴다. 그대로 받으면 포크에 없는 `words` 변수 때문에 `ReferenceError`가 난다 | 포크가 채널 멘션 필터를 upstream 단어 매칭으로 되돌릴 때 |
| `channel_mention_provider.tsx` `channelMatchesWords` 함수 | 이 커밋이 추가한다 | 넣지 않았다(사용처 없음) | 같음 |
| `channel_mention_provider.test.tsx` import | `React`·`renderWithContext`·`ChannelMentionSuggestion` 포함 | 셋을 뺐다. 그것을 쓰는 렌더링 테스트가 포크 테스트 파일에 없다 | 해당 없음 |

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `advanced_text_editor/wysiwyg_editor/wysiwyg_suggestion_list.tsx`·`.test.tsx` | TipTap 제안 목록이 교체된 provider의 대기 요청을 취소하고, 언마운트 때 정리한다 | 제외한 TipTap 작성기 계보(0fa2713b)라 파일이 포크에 없다 | TipTap 작성기를 들일 때 |
| `platform/shared/src/types/global/editor.ts`의 `cancelServerRequest?()` | 플러그인 공개 provider 타입에 선택 메서드를 더한다 | 379959ba adapt에서 뺀 플러그인 공개 에디터 타입이라 파일이 없다(b9cea257 제외 계보) | 플러그인 에디터 공개 API를 들일 때 |
| `plugins/published_editor.test.tsx` 1줄 | 위 타입 변경에 맞춘 테스트 | 같음 | 같음 |
| `advanced_text_editor.test.tsx` "staged post attributes" describe의 `beforeAll`/`afterAll`(`Range.prototype.getClientRects` 목) 9줄 | slash command 목록 위치 계산용 jsdom 목 | 해당 describe가 포크에 없다(게시물 속성 계보 제외) | 게시물 속성 계보를 받을 때 |
| `browse_channels.tsx` 충돌 hunk의 `kindMessages`(board 문구) | 충돌 문맥으로 따라온다 | 이 커밋의 변경이 아니고, board 종류는 포크에 없다 | board 계보를 받을 때 |

**검증(2026-12-22).** 충돌 해결 직후 upstream 새 테스트 `should keep showing the other channels the last search found while the next search waits`가
`ReferenceError: words is not defined`로 실패하는 것을 확인하고 필터를 바꿨다. suggestion·new_search·browse_channels jest 24스위트 중 23 통과
(394/395) — 남은 `AtMentionProvider › should suggest for "@h"`는 HEAD에서도 실패한다. at_mention·advanced_text_editor 실패 16건은 HEAD 실패 목록과
diff해 동일했다. 변경 파일 eslint 오류 0, webapp `tsc -b` 오류 7건(기준선과 같은 파일).

## 요청 URL 길이 미들웨어 — 포크에 없는 번들 문서 라우트 테스트를 뺐다

**upstream**: [`c2f2f897`](https://github.com/mattermost/mattermost/commit/c2f2f897f112b1f49f6cf33246a8e687333ae97c)
(Update request URL length handling, #40672) — 6파일 +423/-157, 2026-12-22 sync 반영(사용자 결정 adapt)

`web.Handler`의 `basicSecurityChecks`를 지우고 라우터 전체를 감싸는 `limitURLLength` 미들웨어(`app/server.go`)로 옮긴 변경,
Host 헤더 길이 검사, `/api/` JSON·웹앱 오류 페이지 분기, CORS 헤더 유지, Let's Encrypt 포워더·HTTP 리다이렉트 서버 적용,
local mode 소켓 예외, `web/handlers_test.go` 테스트를 `api4/url_length_test.go`·`app/server_test.go`·`api4/cors_test.go`로 옮긴 것은
upstream 그대로 받았다. 코드 차이는 없다.

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `api4/url_length_test.go` `TestURLLength`의 "documentation trailing-slash redirect" 경우 | `/_documentation` → `/_documentation/?q=abc` 302 리다이렉트도 긴 URL이면 414가 되는지 본다 | `/_documentation` 라우트는 제외한 번들 오프라인 문서 계보(f434bd9d #38957·d2b72e47 #39314, 문서 사이트 리브랜드 불가 — 원칙 IV)라 포크에 없다. 그대로 받으면 404가 나와 실패한다. 경로 정리 리다이렉트는 같은 테이블의 "unclean path redirect"·"static index redirect" 경우가 계속 검증한다 | 번들 문서 계보를 들일 때 |
| `TestURLLengthLeavesSessionAlone`의 `HEAD /_documentation` 경우 | 세션·CSRF 처리를 거치지 않던 리다이렉트 경로가 세션 쿠키를 지우지 않는지 본다 | 같음. `POST /api/v4/unknown_route` 경우는 남겼다 | 같음 |

**검증(2026-12-22).** 그대로 적용하면 위 두 경우만 실패하는 것을 확인했다(`TestURLLength/documentation_trailing-slash_redirect`·
`TestURLLengthLeavesSessionAlone/HEAD_/_documentation`). 두 경우를 뺀 뒤 `go vet`(api4·app·web) 통과, api4 `TestCORS*`·`TestURLLength*`·
`TestLocalModeURLLengthUnrestricted`·`TestHostHeaderLength`·`TestSubpathURLLength`, app `TestHTTPRedirectURLLength`·
`TestURLTooLongErrorPageDoesNotRedirectLoop` 통과. web 패키지 `TestStaticFilesRequest`는 HEAD에서도 실패한다.

## 채널 group_constrained 변경 검사 — 제외한 계보의 충돌 문맥을 뺐다

**upstream**: [`6b04ca5b`](https://github.com/mattermost/mattermost/commit/6b04ca5bcc737a14499f8d960b3f43ef8de5298c)
(MM-71577: adjust channel update handling, #39631) — 20파일 +662/-37, 2026-12-22 sync 반영(사용자 결정 adapt)

`updateChannel`·`patchChannel`에서 `group_constrained` 값을 실제로 바꿀 때 `PermissionManageChannelRoles`를 요구하는 검사,
켜려는데 연결 그룹이 없으면 400을 내는 `requireLinkedGroupsToConstrain`(master DB에서 셈), `App.GetGroupsByChannel`·
`GroupStore.CountGroupsByChannel`의 `rctx` 인자(retry·timer 레이어·mock 포함), 새 en 키
`api.channel.patch_update_channel.group_constrained_no_groups.app_error`, OpenAPI, api4 테스트, Playwright LDAP 그룹 헬퍼
(`createLdapGroup`·`linkLdapGroupToChannel`)와 스펙 수정은 upstream 그대로 받았다. 서버 동작 차이는 없다.

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `api4/channel.go` `patchChannel` 충돌 hunk의 `updatingManagedCategory := patch.ManagedCategoryName != nil`과 `if updatingManagedCategory { … }` 블록 | Managed Channel Categories 라이선스·플래그가 켜졌을 때 관리 카테고리 변경에 `PermissionManageChannelRoles`를 요구한다 | 이 커밋의 변경이 아니라 충돌 문맥으로 따라왔다. Managed Sidebar Categories는 제외한 01219efb(#35935)·69fbaece(#36289) 계보라 포크 `ChannelPatch`에 `ManagedCategoryName` 필드가 없어 빌드가 깨진다. `updatingProperties`의 `DefaultCategoryName` 조건도 같은 이유로 포크 쪽(없음)을 유지했다 | Managed Sidebar Categories 계보를 받을 때 |
| `e2e-tests/playwright/lib/src/test_fixture.ts` 충돌 hunk의 `requireSubpathServer`·`listMattermostDataFiles` 등 import·필드·대입 | upstream fixture 목록(알파벳순) 전체 | 이 커밋이 더한 것은 `createLdapGroup`·`linkLdapGroupToChannel` 둘뿐이다. 나머지는 제외한 subpath E2E(d430bb29) 등 다른 계보 헬퍼라 포크 lib에 없다. 포크 목록 순서를 유지하고 두 헬퍼만 세 곳에 넣었다 | 해당 계보를 받을 때 |

**검증(2026-12-22).** `go build ./...`, `go vet`(api4·app·store) 통과. api4 `TestChannelGroupConstrainedMember`(신규)·`TestPatchChannel`·
`TestUpdateChannel`·`TestGetGroupsByChannel`, app Group 테스트, sqlstore `TestGroupStore` 통과. Playwright 스펙은 실행하지 않았다(브라우저 스펙 기준선 red).

## 플러그인 API HasPermissionToChannelAction — 채널 접근 액션 분기를 뺐다

**upstream**: [`0694f66c`](https://github.com/mattermost/mattermost/commit/0694f66c1f80ede1ea70e8355a8bd8a013557f34)
(Add HasPermissionToChannelAction to server plugin API, #40618) — 9파일 +803/-33, 2026-12-22 sync 반영(사용자 결정 adapt, private-module 태그)

새 플러그인 API `HasPermissionToChannelAction(sessionID, channelID, action)`의 인터페이스·RPC 생성 코드·timer 레이어·plugintest mock,
`HasPermissionToFileAction`과 공유하는 `resolveValidSession`(형식·만료·빈 토큰·유휴 시간 초과·비활성 사용자 거부), soft delete 파일 거부,
`App.isSessionIdleTimedOut` 추출(GetSession 동작 동일), docs 문서는 upstream 그대로 받았다. 포크에는 ABAC 판정 엔진이 없어
(`ch.AccessControl` nil) 올바른 세션·채널·액션이면 true를 돌려준다 — 기존 `HasPermissionToFileAction`과 같은 동작이다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `app/plugin_api.go` `hasPermissionToChannelAction` | `switch action`으로 `channel_read_access`→`HasChannelReadAccess`, `channel_write_access`→`channelWriteAccessDecision`, `channel_management_access`→`channelManagementAccessDecision`(모두 `WithChannelAccessMemo`), 그 밖의 채널 권한 액션은 `IsChannelPermissionAction`이면 false, 나머지는 `App.HasPermissionToChannelAction` | 곧바로 `App.HasPermissionToChannelAction`을 부른다. 채널 접근 액션 이름은 포크 `IsPermissionAction`(upload·download file, burn-on-read 3개)에서 걸러져 false(fail closed) | a0850b9b를 받을 때 upstream 분기로 바꾼다 |

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| 위 채널 접근 3종 분기 | 코어 채널 접근 판정(DM/GM 면제, 시스템 관리자 management 면제)을 플러그인에 그대로 노출 | 쓰는 심볼(`model.AccessControlPolicyActionChannel*Access`·`HasChannelReadAccess`·`channelWriteAccessDecision`·`channelManagementAccessDecision`·`WithChannelAccessMemo`·`IsChannelPermissionAction`)이 모두 제외한 a0850b9b(#39570, 판정 엔진이 비공개 `mattermost/enterprise/access_control`)에만 있어 빌드가 깨진다 | a0850b9b를 받을 때 |
| `TestPluginAPIHasPermissionToChannelAction`의 "channel permission actions follow core channel-access enforcement" 서브테스트 전체(약 100줄) | 채널 접근 3종의 DM/GM 면제·정책 판정·관리자 면제를 mock으로 검증 | 같음(`ChannelPermissionActions` 플래그·`ActionHasPermissionPolicy` mock도 a0850b9b 소산) | 같음 |
| 같은 테스트의 표 경우 "channel_read_access allowed when ChannelPermissionActions flag is off", 파일 API 서브테스트의 channel_read_access 단언 1줄, `cfg.FeatureFlags.ChannelPermissionActions = false` | 플래그가 꺼졌을 때 채널 접근 액션 허용 | 같음 | 같음 |
| 같은 테스트의 `enableSessionAttributesCollection`·`enableSessionAttributeFields` 호출, `SessionAttribute().Refresh` 시드, 첫 matcher의 `req.Subject.Session[...]` 조건 3줄(network_interface_type 전달, tls_device_id·ip_address 미전달) | 요청 밖 평가에서 캐시된 클라이언트 세션 속성만 전달되는지 검증 | 제외한 Session Attributes MVF(684ddb32 #36934) 계보라 store·헬퍼·상수가 포크에 없다. 표 경우 이름 "upload policy allow with cached client session attribute only"는 "upload policy allow"로 바꿨다 | Session Attributes 계보를 받을 때 |

**검증(2026-12-22).** 그대로 적용하면 `channels/app` 빌드가 위 심볼 미정의로 실패하는 것을 확인했다. 분기와 테스트를 손본 뒤
`go build ./...`, `go vet ./channels/app/ ./public/plugin/...` 통과, app `TestPluginAPIHasPermissionToChannelAction`·
`TestPluginAPIHasPermissionToFileAction`·Session 테스트, public plugin `TestHasPermissionToChannelActionRPC` 통과.

## 2026-12-07 주간 번역 실행 — 선례 조건으로 키 단위 반영, ko는 우리 번역을 지켰다

**upstream**: [`b675b9c2`](https://github.com/mattermost/mattermost/commit/b675b9c2ec3e0ccf1ade04b7e1f1fa67cb3b8d6a)
(Translations (2026-12-07): weekly run for master, #40695) — 86파일 +13776/-14049, 2026-12-22 sync 반영(사용자 결정 adapt)

위 "10월 이후 문구 일괄 번역"(`c1bc93ad`) 절과 같은 조건으로 받았다. 카탈로그 41개(server 21·webapp 20, en 제외 — webapp ko는 변경 0)를
3-way로 풀지 않고 포크 파일에서 출발해 키 단위로 반영했다.

- **추가**: upstream 새 키 중 우리 en에 있고, 우리 로캘에 없고, en 원문이 같은 것. server는 upstream 순서에서 앞 키 뒤에 넣고, webapp은 키 정렬을 유지했다.
- **수정**: 우리 값 = upstream 옛 값이고 en 원문이 같은 것.
- **삭제**: upstream이 지운 키 중 우리 en에 없는 것.

server 수정 141건은 대부분 `76bbbec2`가 en 설정 이름에 씌운 백틱을 번역문에도 맞춘 것이다.

**반영 수.**

| 범위 | 추가 | 수정 | 삭제 | 받지 않음 |
|---|---|---|---|---|
| server 로캘 20개(ko 제외) | 각 20 | 각 141 | 각 9~65(nl 49·pl 57·zh-CN 65, 나머지 9~17) | 우리 en에 없는 키 추가 35·수정 2(제외 계보), en 원문 다름 추가 4·수정 30, 삭제했지만 우리 en에 남은 `app.channel.save_member.app_error` 1 |
| server ko | 9 | 50 | 5 | **우리 값 유지 91**, 이미 있는 키 11, 그 밖은 위와 같음 |
| webapp 로캘 20개(ko 제외) | 각 4(`admin.plugin.disabled_by_feature_flag`·`apps_form.header.scrollHint`·`.scrollableTable`·`copy.failed.message`) | en-AU·es·it·vi만 1(`advanced_create_post.outOfOfficeWarning`) | 0 | 우리 en에 없는 키 추가 44·수정 4~5, 삭제했지만 우리 en에 남은 키 9(`accessibility.button.attachment`·`.formatting`·`file_upload.menuAriaLabel`·`generic_icons.format_letter_case`·`yourcomputer` 등 — upstream이 spec 전환한 f8fa9df9(작성창 + 메뉴)·제외한 da6f83e3(compass-ui SectionNotice)과 bd8154dc(포크가 en 키를 남겼다)에서 지운 키) |
| webapp ko | 0 | 0 | 0 | 추가 4건은 우리 번역이 이미 있다 |

**ko 처리.**

| 처리 | 키 |
|---|---|
| 추가(9) | `health.rule.cluster_no_name.{message,remediation,title}`, `health.rule.cluster_not_licensed.{message,title}`, `health.rule.es_cjk_plugins_missing.{message,message.unavailable,title}`, `model.channel_bookmark.is_valid.display_name.too_long.app_error`. Mattermost 표기 없음 |
| 삭제(5) | `api.channel.bookmark.board.readonly.app_error`, `model.channel_bookmark.is_valid.board.{file_id,image_url,link_url,target_id}.app_error` — bd8154dc 반영으로 en에서 사라진 orphaned 키 5개라 i18n 후속 목록에서 빠진다 |
| 수정 받음(50, 우리 = 옛 값) | 대부분 백틱 추가. `health.rule.push_test_proxy.{message,remediation,message.hosted}`의 "Mattermost"는 Mattermost사 테스트 푸시 서비스·Mattermost Push Proxy 소프트웨어를 가리켜 선례대로 그대로 뒀다 |
| 우리 값 유지(91, 우리 ≠ 옛 값) | 포크가 직접 번역한 Site Health 문구(`health.rule.cluster_*`·`audit_log_off.remediation` 등)와 `api.admin.test_email.reenter_password` 등. upstream 백틱·문구 갱신을 받지 않았으므로 i18n 후속 "changed"로 남는다 |

용어집 `en.json`의 새 용어 3개("app node"·"Entry Edition"·"message options")와 포크에 있는 로캘 21개의 대상어는 `git apply --3way`로 그대로 받았다(ko: 앱 노드·Entry Edition·메시지 옵션).

**버린 것.**

| 위치 | upstream | okrbest | 되살릴 조건 |
|---|---|---|---|
| `server/i18n`·`webapp/channels/src/i18n`·`i18n/glossary`의 `{cs,da,fi,hr,lt,nb-NO,pt}.json` 21파일 | 번역·용어 갱신 | 버렸다. 포크가 지운 로캘이다(modify/delete) | 해당 없음 |
| `i18n/baseline.json` | 로캘별 기준 커밋 이동 | 포크 값 유지 | 포크에서 translation run을 돌릴 때 포크 커밋으로 다시 잡는다(`c1bc93ad` 절과 같은 이유 — 옮기면 `check_changes`가 이 PR을 translation run으로 판정해 실패) |
| 위 "받지 않음" 열의 키 | 추가·수정·삭제 | 반영하지 않음 | 해당 계보를 받거나, en 원문이 upstream과 같아질 때 다음 번역 실행에서 들어온다 |

**검증(2026-12-22).** 반영 로그(ADD/MOD/REM) 밖의 키 변경 0건, ADD·MOD 값은 upstream 새 값과 일치(41파일 전수 비교).
`check_glossary` 146 terms·21 locales 통과, `node --test i18n/scripts/*.test.mjs` 69/69, webapp `i18n-check-empty` exit 0, server `make i18n-check` 통과,
`check_changes --upstream origin/master` 0 error·84 warning(upstream 번역에 남은 영어 단어 경고 — vacuum·autovacuum·goroutine 등), `public/shared/i18n`·app `TestHealth*` 통과.

## 번역 실행 밖 카탈로그 변경 차단 — 장치는 받고 포크 기본값은 "모든 브랜치 허용"이다

**upstream**: [`5d6aad4e`](https://github.com/mattermost/mattermost/commit/5d6aad4efc3dbc3f8ebc8c4345b127131a143ed8)
(MM-72533: Block non-English catalog changes outside translation runs, #40678) — 21파일 +415/-107, 2026-12-22 sync 반영(사용자 결정 adapt)

upstream은 비영어 카탈로그와 `i18n/baseline.json`을 `translations/*` 브랜치(번역 실행)만 고치게 한다. 다른 브랜치가 고치면
`check_changes.mjs`가 파일마다 오류를 내고, 번역 실행이 아니면 en.json만 검사한다. 포크는 원칙 V에 따라 ko를 기능 브랜치·`i18n:` 후속 커밋·
sync의 번역 커밋 adapt에서 고치므로 이 정책을 그대로 받을 수 없다. 그대로 받으면 이 sync PR부터 41 error로 실패한다(`b675b9c2` adapt가 로캘 41개를 바꿨다).

판정 함수 `i18n/scripts/lib/translation_run.mjs`, `check_changes.mjs`의 차단·검사 분기, `lib/repo.mjs`(`currentBranch`, 이름 변경을 두 경로로 세기),
`mmgotool i18n verify --source-only`, webapp `check_icu.mjs --source-only`와 각 테스트는 받았다. 후속 `2d1518cf`·`50e99ac7`이 이 구조 위에서 `check_changes.mjs`를 고친다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `i18n/scripts/lib/translation_run.mjs` `isTranslationRun` | `I18N_TRANSLATION_RUN`이 없으면 브랜치 이름이 `translations/`로 시작할 때만 번역 실행 | 없으면 항상 번역 실행(차단 없음, 모든 브랜치의 번역 변경을 규칙으로 검사 — 이 커밋 전과 같은 동작). 값 `branch`를 더해 upstream 판정을 고를 수 있게 했다. `true`·`false`는 upstream과 같다 | 포크가 ko 변경을 `translations/*` 브랜치로만 하기로 정하고 원칙 V를 고칠 때 |
| `i18n/scripts/lib/fixture.mjs` `runWith` | 테스트가 `I18N_TRANSLATION_RUN: ''`(브랜치 이름 판정)로 스크립트를 돌린다 | `'branch'`로 돌린다. upstream `check_changes.test.mjs`는 고치지 않고 그대로 통과한다 | 같음 |
| `i18n/scripts/lib/translation_run.test.mjs` | "unset이면 브랜치 이름으로 판정" 테스트 | 그 테스트를 `branch` 값 기준으로 바꾸고, "unset이면 모든 브랜치가 번역 실행" 테스트를 더했다 | 같음 |
| `server/Makefile` `I18N_TRANSLATION_RUN` 기본값 | `git symbolic-ref`로 브랜치 이름을 보고 true/false | `true`(모든 카탈로그 검사). `false`를 주면 `--source-only`가 붙는다 | 같음 |

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `.github/workflows/i18n-ci-template.yml` 변경(보호 경로) | 같은 저장소의 `translations/*` PR만 `I18N_TRANSLATION_RUN=true`로 표시하고 `make i18n-verify-all`에 넘긴다. "비영어 파일 변경 알림" 잡(`check-files`)을 지운다 | 포크 CI는 env를 주지 않아 포크 기본값(허용)으로 돈다. 알림 잡은 지금도 맞는 안내라 남겼다 | 포크가 차단 정책을 받을 때 |
| `AGENTS.md`·`i18n/AGENTS.md`·`i18n/README.md`·`server/AGENTS.md`·`server/i18n/AGENTS.md`·`webapp/AGENTS.md`·`webapp/channels/src/i18n/AGENTS.md`·`.claude/skills/translate-i18n/SKILL.md`의 지침 변경 | "비영어 카탈로그는 `translations/*` 브랜치만 고친다. en에서 빠진 키 제거도 다음 실행에 맡긴다" | 원칙 V(en·ko 동시 갱신)와 반대 지침이라 에이전트가 ko를 고치지 않게 된다. 8파일 모두 포크 판을 유지했다 | 같음 |
| `.cursor/cursor.md` | 같은 지침 4줄 | 포크에 없는 파일이다(modify/delete) | 해당 없음 |

**검증(2026-12-22).** 새 테스트 2건이 구현 전에 실패하는 것을 확인한 뒤 기본값을 바꿨다. `node --test 'i18n/scripts/**/*.test.mjs'` 122/122,
`i18n` eslint 통과, jest `scripts/check_icu.test.js` 66/66, `tools/mmgotool` `go vet`·`go test ./commands/` 통과.
이 브랜치에서 `check_changes --upstream origin/master`는 0 error·84 warning이고, `I18N_TRANSLATION_RUN=branch`(upstream 판정)로는 41 error다.
`make -n i18n-verify`는 기본값에서 `--source-only` 없이, `I18N_TRANSLATION_RUN=false`에서 `--source-only`와 함께 돈다.

## Intune MAM 헬스 규칙 — 문서 링크를 문서 첫 화면으로 바꿨다

**upstream**: [`db01fd09`](https://github.com/mattermost/mattermost/commit/db01fd09d59cd8bb5d47096f75c034643e568ed1)
([MM-72651] Add health rules for Intune MAM with SAML ID attributes that don't match the Entra ID object ID, #40627) — 7파일 +594/-20, 2026-12-22 sync 반영(사용자 결정 adapt)

Site Health 인증 영역의 새 규칙 3개(`INTUNE_SAML_NO_ID_ATTRIBUTE`·`INTUNE_SAML_ID_NOT_OBJECT_ID`·`INTUNE_LDAP_ID_NOT_AAD_OBJECT_ID`),
`SupportPacketLicense.MinimumEnterpriseAdvanced`, en 키 9개, `health.rule.saml_id_mutable.remediation` 문구 보강과 테스트는 upstream 그대로 받았다.
새 en 문구에 Mattermost 표기는 없다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `server/platform/shared/healthcheck/rules/auth/intune.go` `intuneDocsURL`(규칙 3개의 `DocsURL`) | `https://docs.mattermost.com/deployment-guide/mobile/configure-microsoft-intune-mam.html` | `https://docs.okrbest.com/` — docs.okrbest.com에 Intune MAM 페이지가 없다(404). spec 036 `link-map.json`이 같은 주소를 `docs-root` 규칙으로 문서 첫 화면에 보낸 것을 따랐다. upstream 주소를 두면 포크 가드 테스트 `TestBuiltinRuleDocsURLsOpenOtalkDocs`가 실패한다 | okrbest-docs에 Intune MAM 페이지가 생기면 그 주소로 바꾼다(`spec-docs/rebrand-followups.md` 9항) |

버린 것은 없다.

**검증(2026-12-22).** 링크를 바꾸기 전 `TestBuiltinRuleDocsURLsOpenOtalkDocs`가 새 규칙 3개에서 실패하는 것을 확인했다. 바꾼 뒤
`go build ./...`, `go vet ./platform/shared/healthcheck/...`, `healthcheck` 전 패키지 테스트, public model `SupportPacket` 테스트,
app `TestHealth*` 통과, `node i18n/scripts/check_rebrand.mjs` OK.

## Support Packet 읽기·DB 버전 판정 — MySQL 규칙의 링크와 제목 문구를 포크 것으로 바꿨다

**upstream**: [`617a3a98`](https://github.com/mattermost/mattermost/commit/617a3a9840b205563e62522f5e97a15077ec72dc)
([MM-72763] Read re-zipped and unzipped Support Packets, and judge the database by the packet's version, #40760) — 19파일 +487/-160, 2026-12-22 sync 반영(사용자 결정 adapt)

최상위 폴더로 감싸진 zip(Finder 압축, `__MACOSX` 무시)과 압축을 푼 디렉터리 읽기(`os.Root`), `mmctl health check/export --packet`의 디렉터리 입력,
`DB_POSTGRES_UNSUPPORTED`를 패킷 서버 버전의 최소 PostgreSQL로 판정하는 릴리스별 표, 새 규칙 `DB_MYSQL_UNSUPPORTED`, 릴리스 라인 파서의
`rules/internal/versions` 이동, mmctl 문서·docs 2개는 upstream 그대로 받았다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `server/platform/shared/healthcheck/rules/database/server.go` `postgresMigrationDocsURL`(`DB_MYSQL_UNSUPPORTED`의 `DocsURL`) | `https://docs.mattermost.com/administration-guide/manage/admin/postgres-migration.html` | `https://docs.okrbest.com/deploy/postgres-migration.html`(같은 주제 페이지, 200 확인). upstream 주소를 두면 포크 가드 테스트 `TestBuiltinRuleDocsURLsOpenOtalkDocs`가 실패한다 | okrbest-docs가 새 구조를 배포해 경로가 바뀔 때 다시 맞춘다 |
| server `en.json` `health.rule.db_mysql_unsupported.title` | "Database runs on MySQL, which Mattermost no longer supports" | "… which O'talk no longer supports"(spec 035 제품명 규칙) | 해당 없음 |
| `i18n/rebrand-exceptions.json` `server_en` | 없음(포크 파일) | `health.rule.db_mysql_unsupported.message`를 `upstream-service`로 올렸다. 문구의 "Mattermost v11 and later run only on PostgreSQL"은 upstream 버전 번호를 가리킨다 — `model.config.is_valid.atmos_camo_image_proxy_removed.app_error`("removed in Mattermost v12.0")와 같은 처리 | 포크가 자체 버전 표기를 정하면 문구를 다시 쓴다 |

버린 것은 없다.

**검증(2026-12-22).** 그대로 적용하면 `check_rebrand`가 위 두 문구를 위반 2건으로 잡는 것을 확인했다. 고친 뒤 `check_rebrand` OK(예외 48개),
`check_rebrand.test.mjs` 17/17, `go build ./...`, `go vet`(healthcheck·mmctl), healthcheck 18개 패키지 테스트, public model Config 테스트,
app `TestHealth*`, api4 헬스 테스트 통과. mmctl 단위 테스트 `TestHealthCheckPacket`의 3건은 기대 문구가 "Mattermost"라 실패하는데 HEAD에서도
같은 목록으로 실패한다(리브랜딩 후속 — `spec-docs/rebrand-followups.md`).

## 코드 테마 되돌아감 수정 — import 문맥 충돌만 풀었다

**upstream**: [`1e4efec3`](https://github.com/mattermost/mattermost/commit/1e4efec3f7ddde43889b45a37850c5b39263d813)
(Fix code theme reverting to GitHub after reload in Firefox, #40592) — 2파일 +147/-4, 2026-12-22 sync 반영(사용자 결정 adapt)

`updateCodeTheme`의 수정 본문(진행 중 요청을 `pendingCodeThemeRequest`로 기억해 뒤처진 응답 무시, `link.getAttribute('href')` 비교,
`onerror`에서 코드 블록 다시 표시, 적용된 테마로 되돌아갈 때 정리)과 새 테스트 6건은 upstream 그대로 받았다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `webapp/channels/src/utils/utils.test.tsx` 상단 | `Constants`·`FileTypes`·`applyTheme` 등 import만 있다 | 포크의 `Utils.localizeMessage` 테스트 3건과 `selectors/i18n` import를 그대로 두고 `Constants` import만 더했다 | 해당 없음(포크 테스트) |

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `utils.tsx` 충돌 hunk의 `import type {MessageDescriptor} from 'react-intl';` | 이 커밋의 변경이 아니라 `LinkHTMLAttributes` import 삭제의 문맥으로 따라왔다 | 포크 `utils.tsx`는 `MessageDescriptor`를 쓰지 않는다. 넣으면 미사용 import로 eslint가 실패한다. `LinkHTMLAttributes` import 삭제는 받았다 | 포크가 `MessageDescriptor`를 쓰는 upstream 변경을 받을 때 |

**검증(2026-12-22).** 새 테스트 6건(`Utils.applyTheme code theme`)이 HEAD 구현에서 실패하고 수정 뒤 통과하는 것을 확인했다.
jest `utils.test.tsx` 34/34, 두 파일 eslint 오류 0, `tsc -b`에서 두 파일 오류 없음.

## Go 1.27.4 범프 — `.cursor/Dockerfile`만 뺐다

**upstream**: [`a6f4fcf2`](https://github.com/mattermost/mattermost/commit/a6f4fcf28351d39fcf3fcad2066e7c7d53df5015)
(Bump Go version to v1.27.4, #40741) — 11파일 +13/-11, 2026-12-22 sync 반영(사용자 결정 adapt)

`server/.go-version`, `go.mod` 6개(server·server/public·api/server·tools 3개)의 `go` 줄, `Dockerfile.buildenv`(golang:1.27.4-bookworm),
`Dockerfile.buildenv-fips`(go-openssl-fips 1.27.4와 `OPENSSL_CONF_INCLUDE=/etc/ssl`), `buildenv-tag.sh` 주석은 upstream 그대로 받았다.

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `.cursor/Dockerfile`의 `ARG GO_VERSION=1.27.4` | Cursor 에이전트 이미지의 Go 버전을 올린다 | 포크에 없는 파일이다(modify/delete). `03aee2e347`(Go 1.27.3 범프)에서도 `.cursor/` 파일을 뺐다 | 포크가 `.cursor/` 구성을 들일 때 |

**함께 한 일(커밋 밖).** 로컬 `server/go.work`는 gitignore 대상이라 커밋에 없다. `go 1.27.3` → `go 1.27.4`로 손으로 올렸다.
올리지 않으면 `module public listed in go.work file requires go >= 1.27.4`로 빌드가 거부된다. 각 개발자 체크아웃에서도 같은 작업이 필요하다.

**검증(2026-12-22).** `go.work`를 올리기 전 빌드가 위 메시지로 거부되는 것을 확인했다. 올린 뒤 Go 1.27.4 툴체인으로 `go build ./...`,
`go vet`(app/platform·public/model), `tools/mmgotool`·`tools/mattermost-govet` 빌드, public `model`·`app/platform` 테스트 통과.
Docker 빌드 이미지는 만들어 보지 않았다.

## 플러그인 업로드 크기 제한 분리 — `.cursor/` 2파일만 뺐다

**upstream**: [`f6da6481`](https://github.com/mattermost/mattermost/commit/f6da64819250e7f0a4f1490f2aa50b943051836d)
([MM-66559] Stop MaxFileSize from capping plugin uploads, #40637) — 13파일 +136/-43, 2026-12-22 sync 반영(사용자 결정 adapt)

`web.Handler.FileAPI`를 `BodyLimit` 열거형으로 바꾸고 플러그인 업로드 두 경로에 `max(MaxFileSize, 1 GiB)`를 주는 변경,
413 오류 문구(`api.plugin.upload.file_too_large.app_error` 계열 en 1개), docs 4개, 테스트(`TestUploadPluginSizeLimit`·`TestBodyLimitMaxBytes`)는 upstream 그대로 받았다.

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `.cursor/cursor.md`·`.cursor/scripts/super-env.sh` | 개발 환경에서 플러그인 배포용으로 올려 두던 `MaxFileSize` 덮어쓰기를 지운다 | 포크에 없는 파일이다(modify/delete). `5d6aad4e`·`a6f4fcf2`에서도 `.cursor/` 파일을 뺐다 | 포크가 `.cursor/` 구성을 들일 때 |

**검증(2026-12-22).** `go build ./...`, `go vet`(api4·web) 통과. api4 `TestUploadPlugin*`·`TestURLLength*`·`TestCreateUpload`·`TestSetProfileImage`,
web `TestBodyLimitMaxBytes`·`TestHandler*` 통과, `check_rebrand` OK. 사전 시험의 넓은 묶음 실행에서 `TestPluginWebSocketSession`이 한 번 실패했으나
단독 실행과 같은 묶음 재실행 2회에서 통과했고 HEAD에서도 단독 통과한다(이 커밋이 건드리지 않는 테스트). web `TestStaticFilesRequest`는 HEAD에서도 실패한다.

## Cypress 채널 스펙 1차 Playwright 이관 — 타입 검사를 넘지 못하는 스펙 26개를 뺐다

**upstream**: [`249a11f6`](https://github.com/mattermost/mattermost/commit/249a11f66cfbede088f96537844e4cc971b222e8)
(Migrate batch 1 Cypress channel specs to Playwright, #40686) — 379파일 +21528/-24514, 2026-12-22 sync 반영(사용자 결정 adapt)

E2E만 바꾸는 이관이다. Cypress 스펙 182개 삭제, Playwright 스펙·헬퍼·자산 158개 추가, Playwright lib(POM) 13개 수정을 받았다.
받은 이유는 "Playwright 이관 스펙 — 받았지만 우리 포크에서 돌지 않는다" 절과 같다 — POM과 스펙 트리가 뒤따르는 이관·수정 커밋의 토대다.
브라우저 스펙은 Lexical 입력창에 `data-testid`가 없어 포크에서 여전히 돌지 않는다.

Cypress 삭제 중 25개는 modify/delete 충돌이었다. 포크 판이 달랐던 것은 포크 고유 수정이 아니라 그 스펙을 고친 upstream 커밋 일부를
받지 않아서였다(마지막 변경 커밋이 모두 upstream). 삭제를 그대로 받았다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `e2e-tests/playwright/lib/src/ui/components/channels/post.ts` | `getId(attempts)`가 쓰는 `import {duration, wait} from '@/util'`와 `SUFFIXED_POST_ID_RE`는 앞선 `fe9a36e8`(rolling upgrade tests)가 넣었다 | 충돌한 `getId`를 upstream 쪽으로 풀고, 포크에 없던 그 import와 상수를 이 커밋에서 함께 넣었다. 넣지 않으면 lib 빌드 오류 4건(TS2304)이 난다 | `fe9a36e8`을 받으면 중복 없이 같아진다 |

**버린 것.** 새 Playwright 스펙 26개(`e2e-tests/playwright/specs/functional/channels/` 아래). 포크 lib에 없는 헬퍼를 써서 타입 검사를 넘지 못한다.
넣으면 스펙 tsc 오류가 11건에서 49건으로 는다. 대응하는 Cypress 스펙은 삭제를 받았으므로 이 테스트들은 포크 트리에 남지 않는다.

| 빠진 헬퍼 | 스펙 |
|---|---|
| `AdminConfig.restore` (16개) | `channel/leave_channel`, `channel/restrict_dm`, `channel/rhs_system_console`(`openChannelInfo`도 씀), `messaging/automatic_replies`, `messaging/bot_dm_header`, `messaging/channel_header_menu`, `messaging/delete_parent_message`, `messaging/focus_move`, `messaging/message_reply`, `messaging/message_reply_bot_post`, `messaging/message_reply_gm`, `messaging/message_reply_part2`, `messaging/message_with_gif`, `messaging/pasted_image_url_preview`, `messaging/quick_reactions`, `messaging/remove_gif` |
| `ChannelsPage.openChannelInfo` (3개) | `channel/channel_info_rhs`, `channel/channel_members_rhs`, `messaging/pinned_posts_2` |
| `ChannelsPage.openConvertGmModal` (1개) | `channel/convert_gm` |
| lib export `assetPath` (5개) | `keyboard_shortcuts/up_arrow_edit`, `messaging/image_attachment_preview`, `messaging/long_post_attachments`, `messaging/mention_autocomplete_overlap`, `messaging/message_draft_with_attachment` |
| `ThreadsPage.selectThread` (1개) | `message_forwarding/forward_public_channel_more` |

다시 받을 조건: 해당 헬퍼를 넣은 upstream 커밋(채널 속성 `75a266320e`, GM 변환 `32f0945b95`, 스레드 헤더 `f1cf534107` 등)을 받거나, 포크 E2E 재가동 과제에서 POM을 정렬할 때.
그때 `git show 249a11f6:<경로>`로 스펙을 꺼내 넣는다.

**함께 고친 것(별도 커밋 `fix(e2e)`).** `6b04ca5b` adapt가 `lib/src/test_fixture.ts`에 `createLdapGroup` import를 두 번 넣어 TS2300이 났다.
이 이관을 시험하다 찾았고 한 줄을 지웠다.

**검증(2026-12-22).** 같은 방법(worktree에서 lib을 빌드하고 `tsc -b`)으로 기준선과 비교했다. 기준선은 lib 빌드 오류 6건·스펙 tsc 오류 11건(7파일),
반영 뒤에도 6건·11건이고 파일 목록이 같다. 26개를 빼기 전에는 10건·49건(33파일)이었다. 추가·수정한 Playwright 파일 164개 eslint 오류 0, prettier 통과.
스펙은 실행하지 않았다.

## 최신 마이너 버전 12.3.0 — Compass와 앞선 의존성 문맥을 뺐다

**upstream**: [`5bff7c42`](https://github.com/mattermost/mattermost/commit/5bff7c4213d8971b4e7911a91d445bfe058ed6c3)
(Update latest minor version to 12.3.0, #40805) — 8파일 +29/-28, 2026-12-22 sync 반영(사용자 결정 adapt)

**우리 맞춤.** 위 "최신 마이너 버전 12.2.0" 절과 같은 처리다. `version.go`의 버전 목록 맨 앞에 `"12.3.0"`을 넣고, `package.json` 6개와
`package-lock.json`에서 워크스페이스 `version`과 `@mattermost/{client,shared,types}` 줄만 12.2.0 → 12.3.0으로 고쳤다.
파일별 변경 줄 수는 upstream과 같다. lockfile은 재생성하지 않았다.

**버린 것.** 모두 이 커밋의 변경이 아니라 충돌 구간의 문맥이다.

| 위치 | upstream 값 | 포크 값 | 되살릴 조건 |
|---|---|---|---|
| `webapp/channels/package.json`·lock | `@mattermost/compass-ui` 0.1.0-alpha.37 | 없음(라이선스 문제로 제외) | Compass 제외를 풀 때 |
| `webapp/channels/package.json`·lock | `@atlaskit/pragmatic-drag-and-drop` 4.0.0, `@giphy/react-components` 10.2.0, `@mattermost/desktop-api` 6.3.0-2 | 1.8.1, 10.1.2, 6.2.0-1 | 해당 의존성 커밋을 들일 때 |
| `webapp/platform/components/package.json`·lock | `@mattermost/compass-icons` 0.1.67, `compass-ui` | 0.1.61, 없음 | `4ca793bd` 등 의존성 갱신을 들일 때 |
| `webapp/platform/mattermost-redux/package.json`·lock | `@redux-devtools/extension` 4.0.1, `lodash` ^4.18.1 | 3.3.0, ^4.17.21 | 같음 |

**검증(2026-12-22).** 치환 뒤 웹앱 `package.json`·lockfile에 `"12.2.0"`이 남지 않는다. CI `check-lockfile`과 같은 명령
(`npm install --package-lock-only --ignore-scripts --no-audit --no-fund`, npm 11.6.2)을 돌려 lockfile이 바뀌지 않음을 확인했다.
public model `Version` 테스트 통과.

## 봇 계정 목록의 봇 수 표시 — 받지 않은 커밋의 문맥을 뺐다

**upstream**: [`a767c311`](https://github.com/mattermost/mattermost/commit/a767c3114f9de5cb73ed6ea488df665e94c7b913)
([MM-70904] Show bot account counts on the Bot Accounts list, #40807) — 6파일 +274/-29, 2026-12-22 sync 반영(사용자 결정 adapt)

봇 수 요약 줄(`renderSummary`, 검색 중이면 "N of M"), "Enabled (n)"·"Disabled (n)" 구역 제목, `BackstageList`의 `hideFooter` prop과
봇 계정 화면에서의 사용, `_backstage.scss` 변경, en 키 4개 추가(`bots.manage.count`·`count_filtered`·`enabled_count`·`disabled_count`)와
`bots.disabled` 삭제는 upstream 그대로 받았다.

**upstream과 다른 것.**

| 위치 | upstream | 포크 | 되돌릴 조건 |
|---|---|---|---|
| `components/backstage/components/backstage_list.tsx` footer | 이전·다음 버튼이 `PaginationButtons` 컴포넌트다 | 포크의 `<button>` 두 개를 그대로 두고 `{!remainingProps.hideFooter && (…)}`로 감쌌다. `PaginationButtons`를 넣은 upstream 커밋을 받지 않았다 | 그 커밋을 받을 때 |
| `components/integrations/bots/bots.tsx` `BackstageList`의 `error` prop | `this.renderBanners()`(봇 생성 경고 배너 + 로드 오류) | `this.renderLoadError()`를 두고 `hideFooter={true}`만 더했다 | 봇 생성 경고 배너(`bot_create_warnings`) 커밋을 받을 때 |
| `components/backstage/components/backstage_list.test.tsx` | 기존 파일에 footer 테스트 2건을 더한다 | 포크에 없던 파일이라 footer 테스트 2건만 담아 새로 만들었다. 버튼 이름 기대값은 포크의 "Next"다(upstream은 `PaginationButtons`의 "Next page") | 위 두 커밋을 받을 때 upstream 파일로 바꾼다 |

**버린 것.** 모두 이 커밋의 변경이 아니라 충돌 구간의 문맥이다.

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `bots.test.tsx`의 `describe('create warnings')` 묶음과 `TITLE`·`TOKEN`·`ATTRS` 상수, `bot_create_warnings`·`getHistory` import | 봇 생성 경고 배너 테스트 | 포크에 그 배너가 없다. 이 커밋의 "counts"·"counts on the connected page" 묶음과 필요한 import(`Client4`·`userEvent`·`within`·`ConnectedBots`)만 받았다 | 봇 생성 경고 배너 커밋을 받을 때 |
| `backstage_list.test.tsx`의 빈 상태 일러스트 테스트 3건 | `emptyIllustration` prop 검사 | 포크 `BackstageList`에 그 prop이 없다 | 해당 커밋을 받을 때 |
| `en.json` 충돌 구간의 `bots.attributes.*` 8개·`bots.create_warnings.*` 5개 | 봇 속성·생성 경고 문구 | 포크 코드가 쓰지 않는 키다. 넣으면 `i18n-extract:check`가 어긋난다. HEAD 판에서 `bots.disabled`만 지우고 새 키 4개만 넣었다 | 해당 커밋을 받을 때 |

**i18n 후속.** `bots.disabled`가 en에서 빠져 ko에 고아 키로 남는다(`i18n-check-empty`가 CI에서 실패한다 — PR 전에 정리). 새 키 4개는 ko 번역이 필요하다.

**검증(2026-12-22).** jest backstage·bots 6스위트 78건 통과, 변경 파일 eslint 오류 0, `i18n-extract:check` exit 0, `check_rebrand` OK, 해당 파일 tsc 오류 없음.

## api4 테스트의 승격 필드 리터럴 — 포크에 없는 테스트 3파일을 뺐다

**upstream**: [`f289fa9b`](https://github.com/mattermost/mattermost/commit/f289fa9bb8025a91a86d96de0c77f44842d111aa)
(drip: go 1.27: promoted struct literal fields in api4 tests (MM-70633), #40761) — 8파일 +42/-58, 2026-12-22 sync 반영(사용자 결정 adapt)

Go 1.27의 승격 필드 구조체 리터럴(`model.ScheduledPost{UserId: …}`처럼 내장 구조체 필드를 바로 쓰기)로 테스트를 줄이는 리팩터다. 동작 변화는 없다.
`abac_file_metadata_test.go`·`ip_filtering_test.go`·`post_burn_on_read_abac_test.go`·`report_test.go`·`team_test.go` 5파일은 upstream 그대로 받았다.

**버린 것.**

| 버린 것 | upstream 동작 | 버린 이유 | 다시 받을 조건 |
|---|---|---|---|
| `server/channels/api4/delivery_tracking_test.go` | 같은 리터럴 정리 | 게시물 전달 추적 계보를 받지 않아 파일이 없다(modify/delete) | 그 계보를 받을 때 |
| `server/channels/api4/post_property_values_create_test.go` | 같음 | 제외한 property 시스템 v2 계보(48f2fd08)의 테스트라 파일이 없다 | property v2 계보를 받을 때 |
| `server/channels/api4/properties_global_attributes_test.go` | 같음 | 제외한 Global Attributes 계보(38b66d22)의 테스트라 파일이 없다 | 그 계보를 받을 때 |

**검증(2026-12-22).** `go vet ./channels/api4/` 통과, gofmt 차이 없음. 바뀐 5파일의 테스트(ABAC 파일 메타데이터·IP 필터링·burn-on-read ABAC·
사용자 보고서·팀) 통과.

## 오역 삭제(다음 번역 실행 재번역용) — ko는 하나도 지우지 않았다

**upstream**: [`492f1759`](https://github.com/mattermost/mattermost/commit/492f1759684d0297a79d65f37a18e7258ea4f3e2)
(MM-72853, MM-72752, MM-72755, MM-72361: Remove wrong translations so the next run translates them again, #40830) — 69파일 +119/-358, 2026-12-28 sync 반영(사용자 결정 adapt)

upstream이 번역 검토에서 찾은 오역(반대 동작을 보여 주는 번역, "Revoke"를 Cancel과 같은 말로 옮긴 번역 등)을 카탈로그에서 지워
다음 자동 번역 실행이 다시 번역하게 한다. 용어집에 `revoke`를 더한다. "2026-12-07 주간 번역 실행"(`b675b9c2`) 절과 같은 키 단위 방식으로 받았다.

**받은 것.**

| 범위 | 처리 |
|---|---|
| server 로캘 10개(bg·es·fa·hu·it·ja·nl·ro·sv·vi) | 우리 값 = upstream 옛 값인 키 삭제, 로캘당 1~5개(합 32) |
| webapp 로캘 18개(bg·es·fa·fr·hu·it·ja·nl·pl·pt-BR·ro·ru·sv·tr·uk·vi·zh-CN·zh-TW) | 같은 조건으로 삭제, 로캘당 1~11개(합 102) |
| 용어집 `en.json`과 포크에 있는 로캘 21개 | `revoke` 용어를 `git apply --3way`로 그대로 받았다(ko 대상어 "해지", "취소" 금지 주석) |

ko 이외 로캘에서 upstream이 지운 키는 모두 우리 값이 upstream 옛 값과 같았다. server `ro`의 1개는 포크에 이미 없었다.

**ko 처리 — 삭제 0건.** upstream은 ko에서 24개(server 2, webapp 22)를 지운다.

| 구분 | 키 | 처리 |
|---|---|---|
| 포크가 이미 바르게 고친 번역(webapp 15) | `channel_header.unmute`·`sidebar_left.sidebar_channel_menu.unmuteChannel`("채널 알림 켜기"), `mobile.set_status.online.icon`, `modal.manual_status.auto_responder.message_offline`·`message_online`, `modal.manual_status.button_offline`·`button_online`·`message_offline`, `revoke_user_sessions_modal.desc`·`revoke`("해지"), `admin.permissions.group.convert_private_channel_to_public.name`·`convert_public_channel_to_private.name`, `admin.permissions.permission.convert_private_channel_to_public.name`·`convert_public_channel_to_private.name`, `admin.license.enterprise.upgrade` | 유지(원칙 V) |
| 포크에 없는 키(webapp 1) | `admin.accesscontrol.enforceDeviceIdConsistency.desc` | 해당 없음 |
| 포크 값 = upstream 옛(오역) 값(9) | server `app.user_access_token.revoke_non_compliant.no_policy.app_error`·`partial.app_error`("취소할 정책 위반 토큰"). webapp `about.teamEditiont0`·`about.teamEditiont1`, `admin.mobileSecurity.ephemeralMode.enableDescription`, `admin.system_users.revokeAllSessions`·`revoke_all_sessions_button`·`revoke_all_sessions_modal_message`("모든 세션 취소"), `revoke_user_sessions_modal.title` | **유지**. 지우면 한국어 화면에 영어 원문이 보인다. i18n 후속에서 용어집 "해지"에 맞춰 다시 번역한다 |

**버린 것.**

| 위치 | upstream | okrbest | 되살릴 조건 |
|---|---|---|---|
| ko 카탈로그의 삭제 9건(위 표 마지막 행) | 오역을 지워 재번역 대상으로 만든다 | 지우지 않았다 | 포크 i18n 작업에서 다시 번역할 때 |
| `server/i18n`·`webapp/channels/src/i18n`·`i18n/glossary`의 `{cs,da,fi,hr,lt,nb-NO,pt}.json` | 오역 삭제·용어 추가 | 버렸다. 포크가 지운 로캘이다(modify/delete) | 해당 없음 |

**검증(2026-12-28).** 반영 로그(REM 134건)는 삭제뿐이고, 스크립트가 upstream 변경이 삭제만임을 단언했다. `check_glossary` 147 terms·21 locales 통과,
`check_changes --upstream origin/master` 0 error·0 warning, server `make i18n-check` 통과, `public/shared/i18n` 테스트 통과, `check_rebrand` OK.
webapp `i18n-check-empty`는 실패하는데 원인은 `a767c311`에서 생긴 ko 고아 키 `bots.disabled` 하나이고 이 커밋과 무관하다.

## react-intl injectIntl을 로컬 HOC로 — 충돌 17파일은 포크 코드를 두고 import 출처만 바꿨다

**upstream**: [`fbc2e25a`](https://github.com/mattermost/mattermost/commit/fbc2e25ab9f592a0ffebde24069277434168ac3a)
(Replace react-intl injectIntl with a local HOC ahead of react-intl 12, #40615) — 84파일 +382/-163, 2026-12-31 sync 반영(사용자 결정 adapt)

react-intl 10이 `injectIntl`·`WrappedComponentProps`·`WithIntlProps`를 없앤 데 대비한 리팩터다. 같은 동작의 HOC `utils/inject_intl.tsx`(와 테스트)를 더하고,
클래스 컴포넌트는 import 출처만 그쪽으로 옮기고, `injectIntl`로 감쌌던 함수 컴포넌트는 `useIntl`로 바꾼다. 포크의 react-intl은 7.1.14라 동작 변화는 없다.
충돌하지 않은 67파일과 새 파일 2개는 upstream 그대로 받았다.

**upstream과 다른 것.** 충돌 17파일은 포크 쪽 코드를 그대로 두고 아래 규칙만 적용했다.

- `react-intl`에서 가져오던 `injectIntl`·`WrappedComponentProps`를 빼고 `utils/inject_intl`에서 가져온다.
- upstream이 `useIntl`로 바꾼 함수 컴포넌트에서는 포크 쪽에 남은 `props.intl`을 `intl`로 바꾼다
  (`searchable_sync_job_channel_list.tsx`·`searchable_sync_job_team_list.tsx`·`channel_invite_modal.tsx`, `channel_invite_modal.tsx`의 `export default`에서 `injectIntl` 래퍼 제거).

| 추가로 한 것 | 이유 |
|---|---|
| `components/admin_console/data_retention_settings/custom_policy_form/custom_policy_form.tsx`도 같은 방식으로 옮겼다 | upstream은 이 파일을 건드리지 않지만(다른 커밋에서 이미 바뀜) 포크에는 `react-intl`의 `injectIntl`을 쓰는 코드가 남아 있었다. 반영 뒤 `react-intl`에서 직접 가져오는 파일은 0개다 |

**버린 것.** 모두 이 커밋의 변경이 아니라 충돌 구간의 문맥이다.

| 위치 | upstream 문맥 | 포크 | 다시 받을 조건 |
|---|---|---|---|
| `channel_invite_modal.tsx`, `combined_system_message.tsx`·`last_users.tsx`, `channel_header.tsx`·`edit_channel_header_modal.tsx`·`edit_channel_purpose_modal.tsx`·`rename_channel_modal.tsx`·`searchable_channel_list.tsx` | board용 문구 묶음(`messages.alreadyMember[channelKind]`, `KindMessages`, `ChannelKind`, `defineMessage` import 등) | 포크의 채널 문구 그대로 | board 계보를 받을 때 |
| `channel_header.tsx` | `@mattermost/compass-ui` `Icon`·`IconButton`, `ChannelAttributeLabels`, `useChannelLabels` import | 없음(compass-ui·채널 속성 계보 제외) | 해당 계보를 받을 때 |
| `searchable_sync_job_channel_list.tsx`·`searchable_sync_job_team_list.tsx` | 빈 상태 클래스 `sync-job-empty-state`, 검색 aria-label 키 `filtered_channels_list.search` | 포크 클래스·키 그대로 | 해당 스타일 커밋을 받을 때 |
| `system_user_detail.tsx`, `user_settings_general.tsx`, `file_upload.tsx`, `user_guide_dropdown.tsx`, `team_sidebar.tsx`, `channel_filter.tsx`, `channel_selector_modal.tsx` | 포크가 받지 않은 커밋의 import 차이(`ZIndex`, `TouchEvent` 제거, `FormattedMessage` 유무 등) | 포크 import 그대로 | 해당 커밋을 받을 때 |

**검증(2026-12-31).** 변경 파일 전체 eslint 오류 0(import 순서 포함), `tsc -b` 오류 7건(기준선과 같은 파일). 변경한 컴포넌트 옆의 테스트와 `inject_intl.test.tsx`
67스위트 중 66 통과(1,475/1,476) — 남은 `toast_wrapper.test.tsx`의 "since" 날짜 표시 1건은 HEAD에서도 실패한다.
처음 돌린 `--findRelatedTests` 전체 실행은 도중에 컴퓨터가 잠들어 시간 초과가 쏟아졌으므로 버리고 다시 돌렸다.
