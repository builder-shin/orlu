# orlu

웹에이전시 내부용 메신저. Orlu 오픈소스를 기반으로 한다.

- **MVP**: 메신저 기능만 (서버, 웹, 데스크톱, 모바일, 푸시)
- **이후**: 티켓 관리, 프로젝트 관리 (지라 유사 기능)

## 구조

| 디렉터리 | upstream | 기준 버전 | 스택 | 라이선스 |
|---|---|---|---|---|
| `platform/` | [orlu/orlu](https://github.com/orlu/orlu) | `v12.1.0` | Go 서버 + React 웹앱 | AGPLv3 (웹앱 등 일부 Apache 2.0) |
| `desktop/` | [orlu/desktop](https://github.com/orlu/desktop) | `v6.4.0` | Electron | Apache 2.0 |
| `mobile/` | [orlu/orlu-mobile](https://github.com/orlu/orlu-mobile) | `v2.46.0` | React Native | Apache 2.0 |
| `push-proxy/` | [orlu/orlu-push-proxy](https://github.com/orlu/orlu-push-proxy) | `v6.6.0` | Go | Apache 2.0 |

각 디렉터리는 upstream의 빌드 도구와 Node/Go 버전을 그대로 쓴다. 앱마다 의존성 버전이 달라서 루트 통합 워크스페이스(npm/pnpm workspaces, go.work)는 두지 않았다. 빌드와 개발 방법은 각 디렉터리의 README를 따른다.

## upstream 업데이트

각 디렉터리는 `git subtree --squash`로 가져왔다. upstream 히스토리 없이 기준 버전 스냅샷만 들어 있고, 우리 수정 사항을 유지한 채 새 버전을 3-way merge로 반영할 수 있다.

예: `platform/`을 `v12.1.0`에서 `v12.2.0`으로 올릴 때

```bash
URL=https://github.com/orlu/orlu.git
git fetch --depth=1 --no-tags "$URL" refs/tags/v12.1.0:refs/upstream/old refs/tags/v12.2.0:refs/upstream/new
git subtree merge --prefix=platform 'refs/upstream/new^{commit}' --squash -m "chore(platform): orlu v12.2.0 반영"
git update-ref -d refs/upstream/old && git update-ref -d refs/upstream/new
```

- `old`에는 반드시 **현재 기준 버전** 태그를 넣는다. subtree가 이전 스냅샷 커밋을 찾을 때 필요하다.
- 반영 후 위 표의 기준 버전을 갱신한다.
- upstream 반영 PR은 **squash 말고 merge commit으로** 머지한다. squash하면 subtree 메타데이터가 끊겨 다음 업데이트가 깨진다.
- 서버, 웹, 모바일, 데스크톱은 서로 호환되는 버전 조합으로 맞춰 올린다.
- 반영 후 `python3 scripts/rebrand.py`를 다시 실행한다(아래 "브랜딩" 참고). 번역 JSON에서 충돌이 나면 upstream 쪽을 받고 스크립트를 다시 돌리면 된다.

## 브랜딩 (Orlu → orlu)

화면에 보이는 이름은 모두 `orlu`다.

- 번역 문구와 소스의 기본 문구(`defaultMessage`, `localizeMessage`)는 [`scripts/rebrand.py`](scripts/rebrand.py)가 바꾼다. 다시 실행해도 안전하고, 새로 들어온 문구만 바뀐다.
- 데스크톱 앱은 서버 주소를 묻지 않고 `https://orlu.beginbuddy.com`에 바로 연결한다(`desktop/src/common/config/buildConfig.ts`의 `defaultServers`). 서버 추가·편집 메뉴는 껐다(`enableServerManagement: false`). 서버 주소가 바뀌면 이 값을 고치고 앱을 다시 빌드한다.
- 모바일 앱도 처음 켜면 서버 주소를 묻지 않고 `https://orlu.beginbuddy.com` 로그인 화면으로 간다(`mobile/assets/base/config.json`의 `DefaultServerUrl`, `DefaultServerName`, `AutoSelectServerUrl`). 서버 주소가 바뀌면 이 값을 고치고 앱을 다시 빌드한다.
- 그 밖의 화면 문구는 손으로 고쳤다: 하드코딩된 사이트 이름 기본값, 저작권 줄, 로그인/로딩 화면 로고, 파비콘·앱 아이콘·메일 로고 이미지(임시로 글자 'orlu'), 서버 기본 사이트 이름(`TeamSettingsDefaultSiteName`), 데스크톱·모바일 앱 표시 이름. upstream 반영 때 이 줄들이 충돌하면 orlu 쪽을 유지한다.
- 그대로 둔 것
  - 코드 식별자, 패키지·모듈 경로, URL, 헤더 이름, 번들 ID·appId, URL 스킴(`orlu://`).
  - User-Agent 토큰 `Orlu/<버전>`(데스크톱)과 `Orlu Mobile/<버전>`(모바일). 서버와 웹앱은 이 토큰으로 앱을 구분한다.
  - 소스 파일의 저작권 헤더와 `LICENSE`/`NOTICE` 파일(라이선스 조건), EE 라이선스 본문과 라이선스 이름("Orlu MIT Compiled License").
  - 운영용 CLI(`orlu`, `orluctl`) 도움말과 로그 문구.
  - 데스크톱·모바일의 네이티브 앱 아이콘과 스플래시 이미지. 로고 파일이 생기면 교체한다.
- 운영 DB에 이미 저장된 사이트 이름은 코드 기본값과 별개다. 바꾸려면 System Console의 Site Name이나 `orluctl --local config set TeamSettings.SiteName orlu`를 쓴다.

## 언어와 폰트

- 기본 언어는 한국어이고, 고를 수 있는 언어는 한국어와 영어뿐이다.
  - 웹·모바일: 서버 설정 `LocalizationSettings`를 따른다. 사용자는 웹 설정(표시 → 언어)에서 영어로 바꿀 수 있고, 모바일도 같은 사용자 설정을 따른다.
  - 데스크톱: 앱 자체 메뉴와 설정 창은 `desktop/src/main/i18nManager.ts`의 목록(`ko`, `en`)을 쓰고, 고르지 않으면 한국어다.
- 서버 코드의 기본값은 upstream 그대로(`en`)다. 바꾸면 서버 테스트 다수가 영어 문구를 기대해서 깨진다. 새 환경을 만들면 아래 명령으로 DB 설정을 바꾼다.

  ```bash
  orluctl --local config set LocalizationSettings.DefaultServerLocale ko
  orluctl --local config set LocalizationSettings.DefaultClientLocale ko
  orluctl --local config set LocalizationSettings.AvailableLocales ko,en
  ```

  `DefaultClientLocale`은 새로 만드는 계정에만 적용된다. 이미 있는 계정은 각자 설정에서 바꾼다.
- 번역은 [`docs/korean-translation-guide.md`](docs/korean-translation-guide.md)의 말투(합니다체)와 용어집을 따른다. 빠진 문구는 영어로 나온다.
- upstream을 반영한 뒤에는 `python3 scripts/check_ko_i18n.py`로 빠진 키, 자리표시자·태그 오류, 피할 표현을 확인하고 기준에 맞게 번역한다.
- 폰트는 모두 [Pretendard](https://github.com/orioncactus/pretendard) 1.3.9(OFL-1.1)다. 코드 블록 같은 고정폭 글꼴과 아이콘 폰트는 그대로다.
  - 웹: `platform/webapp/channels/src/fonts/PretendardVariable.woff2`. upstream 컴포넌트가 직접 쓰는 `Open Sans`, `Metropolis`도 같은 파일을 가리킨다(`_typography.scss`).
  - 데스크톱: `desktop/src/assets/fonts/PretendardVariable.woff2`.
  - 모바일: `Pretendard-*.otf`를 iOS·Android에 등록했다.

## 배포 (Railway)

`platform/`은 Railway 프로젝트 `orlu`(워크스페이스 "개인")에 GitHub 연결로 배포된다. `main`에 push하면 자동으로 다시 배포된다.

- 빌드: [`deploy/platform/Dockerfile`](deploy/platform/Dockerfile)로 소스에서 빌드한다(Team Edition). 컨텍스트는 레포 루트다.
- 자동 배포 범위: `platform/server/**`, `platform/webapp/**`, `deploy/platform/**`가 바뀔 때만 다시 배포한다.
- DB: 같은 프로젝트의 `Postgres`를 쓴다. 설정(config)도 `ORLU_CONFIG`로 DB에 저장해서 재배포해도 유지된다.
- 파일: Railway 버킷 `platform-files`(싱가포르)에 저장한다. `ORLU_FILESETTINGS_*` 변수가 버킷의 키와 이름을 `${{platform-files.*}}`로 참조하므로, 키를 재발급해도 변수는 고칠 필요가 없다.
  - 예전 볼륨 `platform-data`(마운트 경로 `/orlu/data`, 예전에는 `/mattermost/data`)에는 버킷으로 옮기기 전(2026-11-26) 파일이 그대로 남아 있다. 서버는 더 이상 읽지 않는다.
- `ORLU_*` 환경변수로 지정한 값(DB 접속, SiteURL 등)은 System Console에서 바꿀 수 없다. Railway 변수에서 바꾼다.

앱 배포는 따로 문서가 있다.

- 데스크톱(맥·윈도우) 자동 업데이트: [`docs/desktop-auto-update.md`](docs/desktop-auto-update.md)
- iOS(TestFlight)와 iOS 푸시: [`docs/mobile-ios-testflight.md`](docs/mobile-ios-testflight.md)

## 주의

- 하위 디렉터리의 `.github/workflows`는 동작하지 않는다. GitHub Actions는 루트 `.github/`만 읽는다. CI가 필요하면 루트에 새로 만든다.
- `mobile/libraries/@orlu/intune`(Microsoft Intune, 비공개 레포)과 `platform/docs/vendor/orlu-plugin-agents` 서브모듈 링크는 제거했다. 메신저 빌드에는 필요 없다.
- `platform/server/enterprise/`는 Orlu Source Available License다. 유료 라이선스 없이 프로덕션에서 쓰거나 수정하지 않는다.
- 서버를 수정해 사내에서 운영하면 AGPLv3에 따라 사용자(직원)에게 수정한 소스를 제공할 수 있어야 한다.
- "Orlu" 이름과 로고는 상표다. 화면 이름과 웹 아이콘은 orlu로 바꿨다(위 "브랜딩"). 앱 스토어에 배포하기 전에 네이티브 앱 아이콘과 번들 ID도 바꾼다.
