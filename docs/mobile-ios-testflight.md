# iOS 앱 TestFlight 배포 안내

iOS 앱의 테스트 배포는 TestFlight를 쓴다. 클라이언트는 TestFlight 앱을 깔고 초대 링크를 열면 orlu를 설치할 수 있다. 새 빌드를 올리면 TestFlight가 알아서 업데이트를 알려 준다.

- 현재 외부 테스트 설치 링크: [orlu TestFlight](https://testflight.apple.com/join/vaWhNdj5)
- 테스트 빌드는 90일 후 만료된다. 정식 버전을 검색 노출 없이 링크로 배포하려면 **Unlisted App**을 신청한다. 현재 심사 준비 상태와 절차는 [iOS 정식 심사 및 링크 배포](mobile-ios-app-review.md)를 따른다.

- 팀: 개인 팀 `34R3YQTSH8`(데스크톱 맥 앱과 같다)
- 번들 ID: `com.orlu.rnbeta`(Android `applicationId`와 같다). 확장 두 개는 `com.orlu.rnbeta.NotificationService`, `com.orlu.rnbeta.OrluShare`
- 앱 그룹 `group.com.orlu.rnbeta`, iCloud 컨테이너 `iCloud.com.orlu.rnbeta`

비밀값(.p8 키 파일)은 저장소에 넣지 않는다. 아래에서 본인이 직접 만들고 보관한다.

## 1. 처음 한 번 설정

### 1.1 식별자 등록

[Identifiers](https://developer.apple.com/account/resources/identifiers/list)에서 다음을 등록한다. 번들 ID가 이미 다른 팀에 등록돼 있다고 나오면 멈추고 번들 ID를 새로 정해야 한다(Xcode 프로젝트, entitlements, push-proxy 설정의 `ApplePushTopic`을 함께 바꾼다).

1. **App Groups**: `group.com.orlu.rnbeta`
2. **iCloud Containers**: `iCloud.com.orlu.rnbeta`
3. **App IDs**(App 유형)
   - `com.orlu.rnbeta`: Push Notifications, App Groups(1번 그룹), iCloud(2번 컨테이너 연결), Access Wi-Fi Information, Communication Notifications
   - `com.orlu.rnbeta.NotificationService`: App Groups(1번 그룹)
   - `com.orlu.rnbeta.OrluShare`: App Groups(1번 그룹), Access Wi-Fi Information

인증서와 프로비저닝 프로파일은 만들지 않아도 된다. 업로드 스크립트가 자동 서명으로 만든다.

### 1.2 App Store Connect 앱 만들기

[App Store Connect](https://appstoreconnect.apple.com/apps) → 앱 → ＋ → 신규 앱.

- 플랫폼 iOS, 기본 언어 한국어, 번들 ID `com.orlu.rnbeta`, SKU는 아무 값(예: `orlu-ios`)
- 이름은 App Store 전체에서 겹치면 안 된다. `orlu`가 이미 쓰이면 `orlu 메신저`처럼 바꾼다. 홈 화면에 보이는 이름은 앱 안의 `CFBundleDisplayName`(`orlu`)이라 이 이름과 상관없다.

### 1.3 업로드 계정

Xcode(설정 → Accounts)에 팀 `34R3YQTSH8`의 Apple ID가 로그인돼 있으면 따로 할 일이 없다. 스크립트가 그 계정으로 서명하고 올린다.

Xcode 로그인이 없는 곳(CI 등)에서 올리려면 App Store Connect → 사용자 및 액세스 → 통합 → App Store Connect API에서 **관리자(Admin)** 권한 팀 키를 만든다. `.p8`은 한 번만 받을 수 있으니 저장소 밖에 두고 키 ID와 Issuer ID를 적어 둔다.

### 1.4 iOS 푸시(APNs)

1. [Keys](https://developer.apple.com/account/resources/authkeys/list)에서 새 키를 만들고 **Apple Push Notifications service (APNs)**를 켠다. 환경은 Production(TestFlight·App Store 빌드용). 받은 `.p8`과 키 ID를 보관한다.
   - 현재 키: `orlu push proxy APNs`(키 ID `AQQ3N95G32`), 파일은 만든 사람의 맥 `~/.orlu-ios/`에 있다.
2. Railway의 push-proxy 서비스에 변수 두 개를 넣는다.
   - `APNS_KEY_ID`: 키 ID(영문·숫자 10자리)
   - `APNS_AUTH_KEY`: `.p8` 파일 내용 전체. 줄바꿈을 지키려면 파일에서 바로 넣는다.

     ```bash
     railway variable set APNS_AUTH_KEY --stdin -p <프로젝트 ID> -e production -s push-proxy < ~/.orlu-ios/AuthKey_<키 ID>.p8
     ```
3. 다시 배포된 뒤 로그에 `Initializing apple notification server with AuthKey ... target_type=apple_rn`이 보이면 된다. 변수가 없으면 시작할 때 `apple push notifications not configured ... type=apple_rn` 오류가 한 줄 찍히고 Android 푸시만 보낸다.

TestFlight 빌드는 운영(Production) APNs를 쓴다. 그래서 설정의 `ApplePushUseDevelopment`는 `false`다. Xcode로 기기에 직접 깐 디버그 빌드는 Sandbox를 써서 푸시가 오지 않는다.

## 2. 빌드 올리기

`mobile/`에서 의존성(`npm install`, `npm run pod-install`)이 설치된 상태로 실행한다.

```bash
mobile/scripts/ios-testflight.sh
```

- API 키로 올릴 때는 `ASC_KEY_PATH`, `ASC_KEY_ID`, `ASC_ISSUER_ID`를 붙인다.
- 터미널 인코딩이 UTF-8이 아니면 CocoaPods가 실패한다. `LANG=en_US.UTF-8`을 붙인다.
- 빌드 번호는 실행 시각(`YYYYMMDDHHMM`)이다. 정하고 싶으면 `BUILD_NUMBER=...`를 붙인다.
- 앱 버전(`2.46.0`)은 `Orlu/Info.plist`와 `NotificationService/Info.plist`의 `CFBundleShortVersionString`, 그리고 공유 확장의 `MARKETING_VERSION`(`project.pbxproj`, OrluShare 타깃)이다. 바꿀 때는 셋을 함께 바꾼다. 같은 버전으로 계속 올려도 된다.
- 결과물은 `mobile/ios/build/testflight/<빌드 번호>/`에 남는다(git 무시 경로).
- Xcode로 해도 된다: `Orlu.xcworkspace`를 열고 Product → Archive → Distribute App → App Store Connect.

처리가 끝나면(보통 10~30분) App Store Connect → TestFlight에 빌드가 보인다. 수출 규정 질문은 `ITSAppUsesNonExemptEncryption = false`라 뜨지 않는다.

## 3. 클라이언트에게 나눠 주기

App Store Connect 사용자가 아닌 사람에게는 **외부 테스트**로 나눠 준다.

1. TestFlight → 외부 테스트 → 그룹 추가(예: `클라이언트`), 빌드를 그룹에 넣는다.
2. 테스트 정보에 연락처와 **심사용 로그인 계정**을 넣는다. orlu는 로그인해야 쓸 수 있어서, 심사자가 쓸 테스트 계정을 orlu 서버에 하나 만들어 둔다.
3. 그룹의 첫 빌드는 Apple 베타 심사를 받는다(보통 하루 안). 같은 버전의 다음 빌드는 대개 바로 나간다.
4. 그룹에 이메일로 초대하거나 **공개 링크**를 켜서 클라이언트에게 보낸다.
5. 클라이언트는 App Store에서 TestFlight 앱을 설치하고 링크를 연다.

- 빌드는 올린 날부터 90일이 지나면 만료된다. 그 전에 새 빌드를 올린다.
- 외부 테스터는 최대 10,000명이다.
