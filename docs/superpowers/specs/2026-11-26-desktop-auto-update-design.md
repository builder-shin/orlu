# orlu 데스크톱 자동 업데이트 설계

- 날짜: 2026-11-26
- 상태: 초안(승인 전)
- 전제: PR #18(`ci/desktop-windows-build`)이 먼저 머지된다. 그 PR의 집중 지원 예외 처리, 윈도우 창 아이콘, 인증서 없을 때 DLL 서명 건너뛰기를 그대로 쓴다.

## 1. 왜

main에 데스크톱 코드를 푸시하면, 동료들의 윈도우·맥 orlu 앱이 각자 손대지 않아도 새 버전으로 바뀌게 한다. 지금은 새 버전을 낼 때마다 zip을 만들어 한 사람씩 전달하고, 받은 사람이 직접 압축을 풀어야 한다.

## 2. 목표, 비목표, 실패로 보는 것

목표
- main에 `desktop/` 변경이 들어가면 윈도우(x64)와 맥(arm64, x64) 빌드가 자동으로 만들어져 업데이트 저장소에 올라간다.
- 앱은 켤 때와 일정 간격으로 새 버전을 확인하고, 백그라운드로 받아 두었다가 다음에 다시 켤 때 설치한다.
- 맥 앱은 Developer ID로 서명하고 공증을 받아, 맥 동료도 경고 없이 설치하고 업데이트를 받는다.

비목표
- 리눅스, Mac App Store, MSI 자동 업데이트
- 윈도우 코드 서명(인증서가 없다)
- 일부 사용자에게만 먼저 배포하기(단계적 배포), 베타 채널
- GitHub Actions 사용(계정 결제 문제로 막혀 있다)

실패로 보는 것(기술적으로 동작해도)
- 업데이트 뒤 로그인이 풀리거나 서버·설정이 사라진다.
- 통화나 입력 중에 앱이 갑자기 재시작된다. 설치는 사용자가 앱을 끌 때나 "재시작" 버튼을 누를 때만 한다.
- 잘못된 빌드가 나갔을 때 되돌릴 방법이 없다.
- 업데이트 확인이 실패할 때마다 오류 창이 뜬다. 자동 확인의 실패는 로그만 남긴다.

## 3. 제약

- 맥 앱은 맥에서만 빌드·서명·공증할 수 있다. 맥 빌더는 사용자의 맥(이 맥)이다.
- 윈도우 앱은 리눅스 x86 컨테이너에서 wine으로 만든다(Railway). 네이티브 모듈은 다시 컴파일할 수 없다. PR #18의 맥 스크립트와 같은 방식으로 `registry-js`만 공식 윈도우 바이너리를 받고 `windows-focus-assist`는 뺀다.
- 윈도우 파일 버전은 각 자리가 0~65535다. 버전 번호의 모든 자리가 이 범위 안이어야 한다.
- 현재 앱 버전은 6.4.0이고, 설치된 앱은 업데이트 기능이 없다. 지금 설치된 앱(윈도우 zip, 맥 임시 서명 앱)은 한 번은 직접 다시 설치해야 한다.
- 맥 권한 설정(`resources/mac/entitlements.mac.plist`)에 `com.apple.developer.usernotifications.communication`이 있다. 이 권한은 해당 기능이 켜진 App ID와 Developer ID용 프로비저닝 프로파일이 있어야 앱이 실행된다.
- `electron-updater`의 윈도우 자동 업데이트는 NSIS 설치 파일만 지원한다. zip은 안 된다.

## 4. 고려한 방식과 고른 것

맥 서명
- **Developer ID 서명 + 공증 + 표준 업데이트(Squirrel.Mac, `electron-updater`)**: 고름. 직접 짤 코드가 적고, macOS가 업데이트 파일의 서명을 검사한다.
- 서명 없이 앱이 스스로 zip을 받아 바꿔치기: 버림. 직접 짤 코드가 많고, 처음 설치할 때 경고를 우회해야 하며, 업데이트 경로 보안이 HTTPS뿐이다.

맥 빌드 위치
- **이 맥에서 launchd로 5분마다 main 확인**: 고름. 추가 비용이 없다. 맥이 꺼져 있으면 맥 업데이트만 늦어진다.
- 클라우드 맥 임대: 버림. 매달 비용이 들고, 서명 인증서를 외부에 둬야 한다.
- 맥만 수동 실행: 버림. "푸시하면 자동"이라는 목표에서 맥이 빠진다.
- GitHub 셀프 호스티드 러너: 버림. 지금 결제 상태에서 돌지 확인되지 않는다.

윈도우 빌드 위치
- **Railway 서비스(리눅스 + wine)**: 고름. 맥이 꺼져 있어도 윈도우 업데이트가 나가고, wine이 돌아 exe 아이콘과 버전 정보도 넣을 수 있다.
- 이 맥에서 같이 빌드: 버림. 애플 실리콘 맥에는 wine이 돌지 않아 exe 아이콘을 못 넣고, 윈도우 업데이트까지 맥 전원에 묶인다.

업데이트 저장소
- **Cloudflare R2 공개 버킷 + `updates.beginbuddy.com`**: 고름. DNS를 이미 Cloudflare에서 쓰고, 다운로드 요금이 없다.
- Railway 버킷 + 파일 서버: 버림. Railway 버킷은 외부 공개가 안 돼 파일 서버를 하나 더 둬야 하고, 다운로드 트래픽 요금이 나온다.

## 5. 전체 흐름

```
main에 푸시 (desktop/ 변경)
 ├─ Railway 서비스 orlu-desktop-win: 커밋을 받아 윈도우 NSIS 설치 파일 빌드 → R2 win/에 올림
 └─ 이 맥 launchd (5분마다): 새 desktop/ 커밋이면 맥 빌드·서명·공증 → R2 mac/에 올림
                     ↓
        R2 버킷 (https://updates.beginbuddy.com/win, /mac)
                     ↓
 앱: 켤 때 + 6시간마다 latest.yml 확인 → 새 버전이면 백그라운드로 받기
     → "재시작하면 업데이트됩니다" 알림과 메뉴 → 앱을 끌 때 또는 버튼을 누르면 설치
```

## 6. 구성 요소

### 6.1 버전 번호

- 형식: `6.4.N`. `N`은 그 커밋에서 `git rev-list --count <커밋> -- desktop`의 값이다. 2026-11-26 기준 main에서 15다.
- 같은 커밋이면 두 빌더가 같은 번호를 만든다. `desktop/`이 바뀔 때마다 N이 커져서 새 버전이 항상 더 크다.
- `package.json`은 고치지 않는다. 빌드할 때 electron-builder의 `extraMetadata.version`으로 넣는다.
- 되돌리기도 새 커밋(revert)이므로 번호가 커진다. 옛 버전으로 내려가는 업데이트(`allowDowngrade`)는 쓰지 않는다.
- main의 히스토리를 고쳐 쓰면(force push) N이 줄어 업데이트가 멈춘다. main에는 force push를 하지 않는다.

### 6.2 업데이트 저장소 (Cloudflare R2)

- 버킷 하나. 커스텀 도메인 `updates.beginbuddy.com`으로 누구나 읽을 수 있다.
- 경로: 윈도우는 `win/`, 맥은 `mac/`.
  - `win/latest.yml`, `win/orlu-desktop-Setup-6.4.N.exe`, `.blockmap`
  - `mac/latest-mac.yml`, `mac/orlu-desktop-6.4.N-mac-arm64.zip`, `...-mac-x64.zip`, `.dmg`, `.blockmap`
- 올리는 순서: 설치 파일을 먼저 올리고 `latest*.yml`을 마지막에 올린다. 앱이 아직 없는 파일을 가리키는 yml을 보지 않게 하기 위해서다.
- `latest*.yml`은 Cloudflare가 캐시하지 않게 한다(업로드할 때 `Cache-Control: no-cache` 또는 Cloudflare 캐시 규칙). 설치 파일은 캐시해도 된다.
- 보관: 플랫폼마다 최근 3개 버전만 남긴다. 각 빌더가 올리기에 성공한 뒤 자기 경로의 오래된 파일을 지운다. 날짜 기준 자동 삭제 규칙은 쓰지 않는다. 오래 새 버전이 없으면 최신 파일까지 지워지기 때문이다.
- 쓰기 키: 이 버킷에만 읽기·쓰기가 되는 R2 API 토큰 하나. Railway 변수와 이 맥의 키체인에만 둔다.

### 6.3 윈도우 빌더 (Railway 서비스 `orlu-desktop-win`)

- 기존 Railway 프로젝트에 서비스를 하나 추가한다. Dockerfile은 `deploy/desktop-windows/Dockerfile`이다(기존 `deploy/<서비스>/Dockerfile` 구조를 따름).
- 감시 경로는 `desktop/**`와 `deploy/desktop-windows/**`다. main에 이 경로가 바뀔 때만 배포(=빌드)된다.
- 이미지에는 도구만 넣는다: Node 24, git, wine(x86_64).
- 컨테이너가 켜지면 다음을 한 번 하고 끝난다(재시작 정책: 안 함).
  1. 읽기 전용 GitHub 토큰으로 저장소를 받아 `RAILWAY_GIT_COMMIT_SHA` 커밋을 꺼낸다. N 계산에 git 히스토리가 필요하기 때문이다.
  2. 그 버전이 이미 `win/latest.yml`에 있으면 끝낸다(같은 커밋 재배포 대비).
  3. `npm ci` → `registry-js` 윈도우 바이너리 받기 → `windows-focus-assist` 등 맥·리눅스용 바이너리 빼기 → `npm run build-prod`
  4. `electron-builder --win nsis --x64 --publish always -c.npmRebuild=false -c.extraMetadata.version=6.4.N`
     - wine이 돌므로 exe 아이콘과 버전 정보를 넣는다(`signAndEditExecutable`를 끄지 않는다). 서명은 하지 않는다.
  5. 오래된 버전을 정리한다.
- 실패하면 Railway 배포가 실패로 표시된다. 다음 `desktop/` 푸시 때 다시 돈다.

### 6.4 맥 빌더 (이 맥의 launchd)

- 사용자의 작업 폴더와 따로 쓰는 전용 복제본: `~/Library/Application Support/orlu-desktop-builder/orlu`. 사용자의 작업 트리와 node_modules는 건드리지 않는다.
- LaunchAgent `com.beginbuddy.orlu-desktop-builder`가 5분마다 `desktop/scripts/mac-builder/run.sh`를 실행한다. 사용자가 로그인해 있을 때만 돈다(키체인 접근 때문).
- 한 번 실행할 때 하는 일
  1. 이미 다른 실행이 돌고 있으면 끝낸다(잠금 디렉터리).
  2. `git fetch` 후 main의 마지막 `desktop/` 커밋과 그 N을 구한다. 그 버전이 이미 `mac/latest-mac.yml`에 있으면 끝낸다.
  3. 그 커밋으로 checkout → `npm ci`(lock 파일이 바뀐 경우만) → `npm run build-prod`
  4. `electron-builder --mac zip dmg --x64 --arm64 --publish always -c.extraMetadata.version=6.4.N`
     - Developer ID Application 인증서(로그인 키체인)로 서명한다.
     - 프로비저닝 프로파일: Developer ID용 파일을 쓴다(3장의 통신 알림 권한 때문).
     - 공증: `xcrun notarytool store-credentials`로 키체인에 저장한 프로필 이름을 쓴다. 암호를 파일에 두지 않는다.
  5. 오래된 버전을 정리한다.
- 기록: `~/Library/Logs/orlu-desktop-builder/`에 실행마다 남긴다.
- 실패하면 macOS 알림을 띄운다. 같은 커밋으로는 한 번만 알린다. 다음 실행 때 다시 시도한다.
- 맥이 자거나 꺼져 있던 동안의 커밋은 다음 실행에서 마지막 것 하나만 빌드한다.
- 설치와 제거: `desktop/scripts/mac-builder/install.sh`, `uninstall.sh`. 복제본 만들기, plist 등록(`launchctl bootstrap`)을 한다.

### 6.5 앱 쪽 변경

- `electron-updater`를 의존성에 추가한다.
- electron-builder `publish` 설정은 두 항목으로 둔다.
  - 첫 번째 `generic`(`https://updates.beginbuddy.com/win` 또는 `/mac`): 앱이 업데이트를 확인할 주소. 설치된 앱의 `app-update.yml`에 들어간다.
  - 두 번째 `s3`(R2 `endpoint`, `path` `win`/`mac`): 빌더가 파일을 올릴 곳. 앱은 이 주소를 쓰지 않는다.
- `src/main/updateNotifier.ts`
  - 지금의 `latest.txt` 확인(`performUpdateCheck`)을 `electron-updater`의 `autoUpdater`로 바꾼다.
  - `autoDownload`와 `autoInstallOnAppQuit`를 켠다.
  - 켤 때 한 번, 그 뒤 6시간마다 확인한다.
  - 받기가 끝나면(`update-downloaded`) 이미 있는 `NotificationManager.displayRestartToUpgrade`와 메뉴 표시를 쓴다. 누르면 `quitAndInstall`.
  - 수동 다운로드 페이지 열기(`DOWNLOAD_UPDATE_MANUALLY`, Mattermost 주소)는 쓰지 않게 정리한다.
  - "업데이트 확인" 메뉴로 직접 확인했을 때만 결과를 창으로 보여 준다. 자동 확인의 실패는 로그만 남긴다.
- `buildConfig.ts`의 `enableUpdateNotifications`를 다시 `true`로 돌린다. Mattermost 업데이트 주소들은 지운다.
- 업데이트를 하지 않는 경우: 개발 모드, Mac App Store 빌드, 리눅스, `app-update.yml`이 없는 빌드(예: PR #18의 맥에서 만든 zip). 이때는 확인을 건너뛰고 로그만 남긴다.
- 윈도우 기본 배포 형식을 NSIS로 바꾼다: 사용자별 설치(관리자 권한 없이 `%LOCALAPPDATA%\Programs\orlu`), 원클릭 설치, 바탕 화면·시작 메뉴 바로가기.
- 사용자 데이터 위치(`%APPDATA%\orlu`, `~/Library/Application Support/orlu`)는 바뀌지 않는다. 다시 설치해도 로그인과 설정이 남는다.

## 7. 처음 한 번 하는 일

사용자(계정 주인)가 직접 하는 일
1. Apple 개발자 계정(팀 `UQ8HT4Q2XM`)
   - Developer ID Application 인증서를 만들어 이 맥 키체인에 설치한다(계정 소유자만 만들 수 있다).
   - 맥 앱 ID(`Orlu.Desktop`)를 등록하고 Communication Notifications 기능을 켠다. 그 App ID로 Developer ID 프로비저닝 프로파일을 받는다.
   - 공증용 앱 암호를 만들고 `xcrun notarytool store-credentials`로 키체인에 저장한다.
2. Cloudflare: R2 버킷 생성, `updates.beginbuddy.com` 연결, 버킷 한정 API 토큰 생성.
3. GitHub: 이 저장소 읽기 전용 fine-grained 토큰(Railway 윈도우 빌더용).
4. Railway: 새 서비스의 변수에 R2 키와 GitHub 토큰을 넣는다.

빌더(구현하는 쪽)가 하는 일
- Dockerfile, 맥 빌더 스크립트와 설치 스크립트, 앱 코드 변경, 문서(동료용 설치 안내)

동료가 한 번 하는 일
- 윈도우: 새 NSIS 설치 파일로 설치하고, 예전 zip 폴더는 지운다.
- 맥: 새 dmg로 설치해 기존 `/Applications/orlu.app`을 덮어쓴다.
  - 기존 앱이 임시 서명이라, 처음 켤 때 "orlu Safe Storage" 키체인 접근을 묻는 창이 뜰 수 있다. **항상 허용**을 눌러야 로그인이 유지된다. 거부하면 한 번 다시 로그인하면 된다. 이 첫 재설치에 한해서는 재로그인을 실패로 보지 않는다(설계자 판단). 그 뒤 업데이트는 같은 서명이라 묻지 않는다. 동료용 설치 안내에 이 내용을 넣는다.

## 8. 보안

- R2는 읽기만 공개다. 쓰기 키는 Railway 변수와 이 맥 키체인에만 있다.
- 맥 업데이트는 macOS가 Developer ID 서명을 확인하므로, 저장소가 뚫려도 다른 서명의 앱으로 바꿔치기할 수 없다.
- 윈도우 업데이트는 서명이 없어 `latest.yml`의 sha512로 파일이 깨지지 않았는지만 확인한다. R2 쓰기 키나 Railway가 뚫리면 모든 윈도우 PC에 아무 코드나 올라갈 수 있다. 이 위험을 받아들이고, 키를 두 곳에만 둔다.
- 모든 전송은 HTTPS다.

## 9. 잘못된 빌드가 나갔을 때

- 고친 커밋이나 revert를 main에 푸시한다. N이 커지므로 다음 확인 때 모두 그 버전으로 바뀐다.
- 급할 때는 R2의 `latest*.yml`을 직전 버전 내용으로 되돌려 새 설치를 멈출 수 있다. 이미 받은 사람은 그대로다.

## 10. 확인해야 할 가정(구현 초기에 시험)

1. electron-builder `s3` 업로더가 R2 `endpoint`로 올라가는지
2. 리눅스 컨테이너에서 wine으로 NSIS 설치 파일과 exe 아이콘이 만들어지는지
3. Railway 빌드·실행 환경에 `RAILWAY_GIT_COMMIT_SHA`가 있는지, 컨테이너가 한 번 돌고 끝나는 서비스가 정상으로 처리되는지
4. 통신 알림 권한이 있는 맥 앱이 Developer ID 프로비저닝 프로파일로 공증·실행되는지
5. launchd에서 실행할 때 키체인의 인증서와 공증 프로필을 쓸 수 있는지
6. electron-updater의 맥 업데이트가 arm64·x64 zip을 각각 고르는지

가정이 틀렸을 때의 대안(설계자 판단: 멈추지 않고 대안으로 가고, 결과를 알린다)
- 4번이 안 되면: `entitlements.mac.plist`에서 `com.apple.developer.usernotifications.communication`을 뺀다. 알림에 보낸 사람 표시(통신 알림 스타일)가 빠지지만 서명·공증·업데이트는 그대로 된다. 원본 Mattermost가 이 권한으로 Developer ID dmg를 배포하므로 될 가능성이 높다고 본다.
- 3번(한 번 돌고 끝나는 컨테이너)이 안 되면: 빌드가 끝난 뒤 컨테이너가 꺼지지 않고 대기하게 한다. 푸시하면 Railway가 새로 배포하는 구조는 그대로다.
- 2번(리눅스 wine으로 NSIS·아이콘)이 안 되면: 윈도우 설치 파일도 맥 빌더가 만든다. exe 아이콘·버전 정보는 빠지고(PR #18과 같음), 윈도우 업데이트도 맥 전원에 묶인다. Railway 서비스는 만들지 않는다.

## 11. 빌더에게 맡기는 것

- 스크립트 언어(bash 또는 node), 파일 이름, 로그 형식
- 업데이트 확인 간격의 정확한 값(6시간 근처)
- NSIS 세부 옵션(설치 화면 문구 등)
- 오래된 파일 정리를 어느 도구로 할지(electron-builder 밖의 S3 명령 등)
- 테스트 구성
