# 데스크톱 앱 자동 업데이트 운영 안내

`desktop/`을 바꾼 커밋이 `main`에 들어가면 다음이 자동으로 일어난다.

- 윈도우: Railway 서비스 `orlu-desktop-win`이 한 번 돌며 NSIS 설치 파일을 만들어 R2에 올린다.
- 맥: 이 맥의 launchd 빌더가 5분 안에 알아채고, 서명·공증한 zip/dmg(arm64, x64)를 만들어 R2에 올린다.
- 동료 앱: 켤 때와 6시간마다 `https://updates.beginbuddy.com/<win|mac>/`를 확인해 새 버전을 받아 둔다. 받기가 끝나면 "재시작해서 업데이트" 알림을 띄운다. 누르면 바로 설치하고, 누르지 않으면 앱을 끝낼 때 설치한다.
  - 윈도우는 창을 닫으면 트레이로 숨을 뿐이고, 트레이에 둔 채 PC를 끄면 Electron이 종료 이벤트를 받지 못해 설치되지 않는다. 트레이 메뉴에서 종료하거나 알림·다운로드 목록의 "재시작해서 업데이트"를 눌러야 설치된다. 알림은 앱을 켤 때마다 다시 뜬다.

버전은 `6.4.N`이다. N은 그 커밋까지 `desktop/`을 바꾼 커밋 수다(`desktop/scripts/autoupdate/version.sh`, 머지 커밋도 센다). 두 빌더는 서버에 올라간 버전보다 새 버전일 때만 빌드한다.

## 1. 처음 한 번 설정

비밀값(암호, 토큰, 키)은 모두 본인이 직접 입력한다. 이 문서와 저장소에는 넣지 않는다.

### 1.1 Apple(개인 팀 `34R3YQTSH8`)

`desktop/resources/mac/entitlements.mas.plist`의 `UQ8HT4Q2XM`은 원본 Mattermost 팀이다. 쓰지 않는다.

1. [Certificates](https://developer.apple.com/account/resources/certificates/list)에서 **Developer ID Application** 인증서를 만들어 이 맥 키체인에 설치한다. Xcode의 Manage Certificates는 "Account Holder만 가능"이라며 거부할 수 있으니 웹에서 만든다.
   - 키체인 접근 → 인증서 지원 → "인증 기관에서 인증서 요청"으로 CSR을 디스크에 저장해 올리고, 받은 `.cer`을 더블 클릭한다.
   - 확인: `security find-identity -v -p codesigning`에 `Developer ID Application: JUNWON SHIN (34R3YQTSH8)`이 보인다.
   - 처음 `codesign`으로 서명할 때 키 접근 창이 뜨면 로그인 암호를 넣고 **항상 허용**을 누른다. 허용하지 않으면 launchd 빌더가 서명하다 멈춘다.
   - 인증서는 2027-12-26에 만료된다. 그 전에 새로 만들고 프로파일(3번)도 다시 만든다.
2. [Identifiers](https://developer.apple.com/account/resources/identifiers/list)에 macOS App ID `Orlu.Desktop`을 등록하고 **Communication Notifications**를 켠다.
3. [Profiles](https://developer.apple.com/account/resources/profiles/list)에서 그 App ID로 **Developer ID** 프로비저닝 프로파일을 만들어 받는다.
   - 저장 위치: `~/.orlu-desktop-builder/orlu-developer-id.provisionprofile`
4. [appleid.apple.com](https://appleid.apple.com)에서 공증용 앱 암호를 만들고 키체인에 저장한다. 암호는 명령이 물을 때 입력한다.

   ```bash
   xcrun notarytool store-credentials orlu-notary --apple-id <Apple ID 이메일> --team-id 34R3YQTSH8
   ```

### 1.2 Cloudflare R2

1. R2 버킷을 만든다(예: `orlu-desktop-updates`).
2. 버킷 설정 → Custom Domains에서 `updates.beginbuddy.com`을 연결한다. 이 주소는 읽기만 공개된다.
   - `updates.beginbuddy.com`에 "Cache Everything" 같은 캐시 규칙을 걸지 않는다. `latest*.yml`이 캐시되면 새 버전이 늦게 퍼진다.
3. R2 → API 토큰에서 **그 버킷에만** Object Read & Write 권한이 있는 토큰을 만든다. Access Key ID와 Secret Access Key, 그리고 S3 엔드포인트(`https://<계정 ID>.r2.cloudflarestorage.com`)를 적어 둔다.

### 1.3 이 맥의 키체인(맥 빌더용 R2 키)

값은 명령이 물을 때 붙여 넣는다. `-T /usr/bin/security`는 launchd에서 묻는 창 없이 읽게 해 준다.

```bash
security add-generic-password -U -s orlu-desktop-builder -a r2-access-key-id -T /usr/bin/security -w
```

```bash
security add-generic-password -U -s orlu-desktop-builder -a r2-secret-access-key -T /usr/bin/security -w
```

### 1.4 GitHub 토큰(윈도우 빌더용)

[Fine-grained token](https://github.com/settings/personal-access-tokens/new)을 만든다. 저장소는 `builder-shin/orlu` 하나, 권한은 **Contents: Read-only**만 준다.

### 1.5 Railway 서비스 `orlu-desktop-win`

- 소스: GitHub `builder-shin/orlu`, 브랜치 `main`
- Dockerfile 경로: `deploy/desktop-windows/Dockerfile`(빌드 컨텍스트는 저장소 루트)
- 감시 경로(Watch Paths): `desktop/**`, `deploy/desktop-windows/**`
- 재시작 정책: Never(한 번 돌고 끝나는 서비스)
- 변수(5개):
  - `GITHUB_TOKEN`: 1.4의 토큰
  - `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`: 1.2의 R2 키
  - `ORLU_R2_ENDPOINT`: 1.2의 S3 엔드포인트
  - `ORLU_R2_BUCKET`: 버킷 이름
  - 빌드할 커밋은 Railway가 주는 `RAILWAY_GIT_COMMIT_SHA`를 쓴다.

로그 끝에 `latest.yml` 내용이 찍히면 성공이다. 같은 버전이 이미 올라가 있으면 `already published`를 찍고 끝난다.

## 2. 맥 빌더

### 설치

`main`에 이 기능이 들어간 뒤, 저장소에서 실행한다.

```bash
bash desktop/scripts/mac-builder/install.sh
```

- 전용 복제본: `~/.orlu-desktop-builder/orlu`
- 처음 실행하면 `~/.orlu-desktop-builder/config.env`(권한 600)를 만든다. 비밀값이 아닌 다음 네 값을 채운다.

  ```
  ORLU_R2_ENDPOINT=https://<계정 ID>.r2.cloudflarestorage.com
  ORLU_R2_BUCKET=orlu-desktop-updates
  APPLE_KEYCHAIN_PROFILE=orlu-notary
  ORLU_MAC_PROVISIONING_PROFILE=/Users/<사용자>/.orlu-desktop-builder/orlu-developer-id.provisionprofile
  ```

- `run.sh`를 고친 커밋이 들어오면 `install.sh`를 한 번 더 돌린다(launchd는 복사본을 실행한다).
- 맥이 켜져 있고 로그인돼 있을 때만 돈다. 맥 업데이트는 이 맥이 켜질 때 나간다.

### 상태 확인

- 로그: `~/Library/Logs/orlu-desktop-builder/run-YYYYMMDD.log`(14일 지나면 지운다), launchd 자체 출력은 `launchd.log`
- 지금 바로 한 번 돌리기:

  ```bash
  launchctl kickstart gui/$(id -u)/com.beginbuddy.orlu-desktop-builder
  ```

- 빌드가 실패하면 macOS 알림이 한 번 뜬다(같은 커밋은 다시 알리지 않는다). 고쳐서 `main`에 푸시하면 새 커밋으로 다시 시도한다.
- 잠금(`lock`)은 실행 중인 `run.sh`의 PID를 가리킨다. 그 프로세스가 없으면 다음 실행이 지운다.
- 이 맥이 마지막으로 올린 버전은 `last-published`에 남는다. 그 버전 이하는 다시 빌드하지 않는다.
- 빌드할 때마다 복제본의 `desktop/release`를 비운다.

### 제거

```bash
bash desktop/scripts/mac-builder/uninstall.sh
```

복제본과 `config.env`는 남는다. 필요 없으면 직접 지운다.

## 3. 동료 설치 안내(처음 한 번)

지금 쓰는 zip 빌드나 임시 서명 앱은 자동 업데이트가 되지 않는다. 한 번만 새로 설치하면 그 뒤로는 저절로 바뀐다. 최신 버전은 `https://updates.beginbuddy.com/win/latest.yml`(맥은 `mac/latest-mac.yml`)의 `version:`에서 볼 수 있다.

### 윈도우

1. `https://updates.beginbuddy.com/win/orlu-desktop-Setup-<버전>.exe`를 받아 실행한다. 관리자 권한은 필요 없다.
2. 서명이 없어 "Windows의 PC 보호" 창이 뜨면 **추가 정보 → 실행**을 누른다.
3. 예전에 zip을 풀어 쓰던 폴더는 지운다.

### 맥

1. Apple 실리콘은 `https://updates.beginbuddy.com/mac/orlu-desktop-<버전>-mac-arm64.dmg`, 인텔은 `...-mac-x64.dmg`를 받는다.
2. dmg를 열어 `orlu`를 `응용 프로그램`으로 끌어 기존 앱을 덮어쓴다.
3. 처음 켤 때 "orlu Safe Storage" 키체인 접근을 묻는 창이 뜨면 **항상 허용**을 누른다. 거부했으면 한 번 다시 로그인하면 된다. 이 질문은 처음 재설치 때만 나온다.

### 맥에서 업데이트가 계속 실패할 때

로그(`~/Library/Logs/orlu/main.log`)에 `Cannot update while running on a read-only volume`이 있으면, 앱에 quarantine 표시가 남아 macOS가 읽기 전용 임시 경로(App Translocation)에서 실행하고 있는 것이다.

- 앱이 스스로 표시를 지우고 원래 경로로 다시 켠다(`desktop/src/main/appTranslocation.ts`).
- 이 처리가 들어가기 전 버전(6.4.42 이하)으로 자동 업데이트된 앱은 스스로 풀지 못한다. orlu를 완전히 끈 뒤 한 번만 실행하고 다시 켠다.

  ```bash
  xattr -dr com.apple.quarantine /Applications/orlu.app
  ```

## 4. 잘못된 빌드가 나갔을 때

- 고친 커밋이나 revert를 `main`에 푸시한다. N이 커지므로 다음 확인 때 모두 그 버전으로 바뀐다.
- 급하면 R2의 `win/latest.yml`, `mac/latest-mac.yml`을 직전 버전 내용으로 되돌려 새로 받는 사람을 멈춘다. 이미 받은 사람은 그대로다. R2에는 플랫폼마다 최근 3개 버전만 남는다.
  - 맥 빌더는 `last-published`보다 높은 버전만 빌드하므로, 되돌린 버전을 다시 올리지 않는다.
  - 되돌린 뒤 Railway에서 잘못된 배포를 Redeploy하지 않는다. 서버 버전이 낮아져 있어 다시 올라간다.
  - 고친 커밋을 푸시하면 두 빌더 모두 새 번호로 올린다.
