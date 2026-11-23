# orlu

웹에이전시 내부용 메신저. Mattermost 오픈소스를 기반으로 한다.

- **MVP**: 메신저 기능만 (서버, 웹, 데스크톱, 모바일, 푸시)
- **이후**: 티켓 관리, 프로젝트 관리 (지라 유사 기능)

## 구조

| 디렉터리 | upstream | 기준 버전 | 스택 | 라이선스 |
|---|---|---|---|---|
| `platform/` | [mattermost/mattermost](https://github.com/mattermost/mattermost) | `v12.1.0` | Go 서버 + React 웹앱 | AGPLv3 (웹앱 등 일부 Apache 2.0) |
| `desktop/` | [mattermost/desktop](https://github.com/mattermost/desktop) | `v6.4.0` | Electron | Apache 2.0 |
| `mobile/` | [mattermost/mattermost-mobile](https://github.com/mattermost/mattermost-mobile) | `v2.46.0` | React Native | Apache 2.0 |
| `push-proxy/` | [mattermost/mattermost-push-proxy](https://github.com/mattermost/mattermost-push-proxy) | `v6.6.0` | Go | Apache 2.0 |

각 디렉터리는 upstream의 빌드 도구와 Node/Go 버전을 그대로 쓴다. 앱마다 의존성 버전이 달라서 루트 통합 워크스페이스(npm/pnpm workspaces, go.work)는 두지 않았다. 빌드와 개발 방법은 각 디렉터리의 README를 따른다.

## upstream 업데이트

각 디렉터리는 `git subtree --squash`로 가져왔다. upstream 히스토리 없이 기준 버전 스냅샷만 들어 있고, 우리 수정 사항을 유지한 채 새 버전을 3-way merge로 반영할 수 있다.

예: `platform/`을 `v12.1.0`에서 `v12.2.0`으로 올릴 때

```bash
URL=https://github.com/mattermost/mattermost.git
git fetch --depth=1 --no-tags "$URL" refs/tags/v12.1.0:refs/upstream/old refs/tags/v12.2.0:refs/upstream/new
git subtree merge --prefix=platform 'refs/upstream/new^{commit}' --squash -m "chore(platform): mattermost v12.2.0 반영"
git update-ref -d refs/upstream/old && git update-ref -d refs/upstream/new
```

- `old`에는 반드시 **현재 기준 버전** 태그를 넣는다. subtree가 이전 스냅샷 커밋을 찾을 때 필요하다.
- 반영 후 위 표의 기준 버전을 갱신한다.
- upstream 반영 PR은 **squash 말고 merge commit으로** 머지한다. squash하면 subtree 메타데이터가 끊겨 다음 업데이트가 깨진다.
- 서버, 웹, 모바일, 데스크톱은 서로 호환되는 버전 조합으로 맞춰 올린다.

## 배포 (Railway)

`platform/`은 Railway 프로젝트 `orlu`(워크스페이스 "개인")에 GitHub 연결로 배포된다. `main`에 push하면 자동으로 다시 배포된다.

- 빌드: [`deploy/platform/Dockerfile`](deploy/platform/Dockerfile)로 소스에서 빌드한다(Team Edition). 컨텍스트는 레포 루트다.
- 자동 배포 범위: `platform/server/**`, `platform/webapp/**`, `deploy/platform/**`가 바뀔 때만 다시 배포한다.
- DB: 같은 프로젝트의 `Postgres`를 쓴다. 설정(config)도 `MM_CONFIG`로 DB에 저장해서 재배포해도 유지된다.
- 파일: 볼륨 `platform-data`를 `/mattermost/data`에 마운트한다.
- `MM_*` 환경변수로 지정한 값(DB 접속, SiteURL 등)은 System Console에서 바꿀 수 없다. Railway 변수에서 바꾼다.

## 주의

- 하위 디렉터리의 `.github/workflows`는 동작하지 않는다. GitHub Actions는 루트 `.github/`만 읽는다. CI가 필요하면 루트에 새로 만든다.
- `mobile/libraries/@mattermost/intune`(Microsoft Intune, 비공개 레포)과 `platform/docs/vendor/mattermost-plugin-agents` 서브모듈 링크는 제거했다. 메신저 빌드에는 필요 없다.
- `platform/server/enterprise/`는 Mattermost Source Available License다. 유료 라이선스 없이 프로덕션에서 쓰거나 수정하지 않는다.
- 서버를 수정해 사내에서 운영하면 AGPLv3에 따라 사용자(직원)에게 수정한 소스를 제공할 수 있어야 한다.
- "Mattermost" 이름과 로고는 상표다. 수정 빌드를 배포하기 전에 앱 이름, 아이콘, 번들 ID를 바꾼다.
