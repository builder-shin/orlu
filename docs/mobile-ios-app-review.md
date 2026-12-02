# iOS 정식 심사 및 링크 배포

2026-12-02(KST) 기준이다. 정식 App Review는 **통과**했다. Unlisted 신청은 Apple 회신을 기다리고 있고, 버전은 수동 출시라 아직 App Store에 공개되지 않았다.

## 배포 방식

목표는 **Unlisted App**이다. App Store 검색·추천에 표시되지 않고 직접 링크로 설치한다. 링크를 가진 사람은 설치할 수 있으므로 서비스 이용은 기존 계정과 서버 권한으로 제한한다.

App Store Connect의 **비공개** 선택지는 Apple Business/School Manager용 맞춤형 앱 배포다. 일반 설치 링크를 원하는 이번 배포와 다르다. 현재 앱의 공개 배포 설정을 유지한 상태에서 정식 App Review 제출과 별도의 Unlisted 신청을 진행한다. Unlisted 승인 전 공개 출시를 방지하려고 버전 출시를 **수동**으로 설정했다.

개정 개인정보처리방침은 2026-12-01에 공지했고 2026-12-08부터 시행한다. 그래서 출시는 Unlisted 승인 후, 2026-12-08 이후에 한다.

공식 절차: [Unlisted app distribution](https://developer.apple.com/support/unlisted-app-distribution/), [배포 방식 설정](https://developer.apple.com/help/app-store-connect/manage-your-apps-availability/set-distribution-methods/).

## 심사 이력

| 시각(KST) | 내용 |
|---|---|
| 2026-12-01 12:59 | 정식 App Review 제출. 버전 `2.46.0`, 빌드 `202612011053`, 접수 ID `fe1d5c2d-a12d-4720-b33a-f770cf34a46f` |
| 2026-12-01 13:25 | Apple이 Unlisted 신청 접수 메일 발송. 영업일 3일 안에 회신한다고 안내 |
| 2026-12-02 05:00 | 정식 심사 완료 메일("eligible for distribution")과 승인 메일("approved for distribution") 수신 |

2026-12-02 16:00 기준 Unlisted 회신은 오지 않았다. 같은 날 Apple 공개 조회 API(`itunes.apple.com/lookup`, 한국·미국)에서 앱이 검색되지 않아 미공개 상태임을 확인했다.

## 확인된 상태

| 항목 | 확인 결과 |
|---|---|
| App Store Connect 앱 | [orlu / 6839862460](https://appstoreconnect.apple.com/apps/6839862460/distribution) |
| 번들 ID / SKU | `com.orlu.rnbeta` / `orlu-ios` |
| 개발자 팀 | `JUNWON SHIN`, 로컬 프로젝트 팀 ID `34R3YQTSH8` |
| 정식 버전 | `2.46.0`, 빌드 `202612011053`. 심사 통과 |
| 버전 출시 | 수동. 아직 출시하지 않음 |
| 가격·배포 국가 | 무료, 대한민국만 |
| 플랫폼 | iPhone·iPad. Apple Silicon Mac과 Vision Pro 배포는 끔 |
| 연령 등급 | 대한민국 12+. 사용자 생성 콘텐츠·메시징 "예" |
| 콘텐츠 권한 | "예"(권한 있는 업무 자료로 이용 제한) |
| 개인정보처리방침 URL | `https://orlu.beginbuddy.com/static/privacy.html?v=20261201`, HTTP 200 |
| 지원 URL | `https://orlu.beginbuddy.com/static/support.html`, HTTP 200 |
| App Privacy 데이터 공개 | 14개 데이터 유형 게시. 모두 앱 기능 목적, 사용자와 연결됨, 추적 안 함 |
| 스크린샷 | 한국어 iPhone 4장, iPad 3장 |
| 심사용 계정 | 기본 계정 `appreview`(관리자 아님, `앱 심사` 팀에만 소속)와 탈퇴·영구 삭제 시험용 별도 계정 |
| 심사 연락처 | 이름·전화번호·`sjw@beginbuddy.com` 입력 |
| 외부 TestFlight 링크 | [orlu TestFlight](https://testflight.apple.com/join/vaWhNdj5), HTTP 200 |

정식 심사·Unlisted 결과는 Apple 메일 원문으로 확인했다. 나머지 App Store Connect 값은 2026-11-30~12-01 제출 작업 때 저장한 뒤 다시 불러와 확인한 기록이다. 정책·지원 URL과 TestFlight 링크는 2026-12-02에 다시 요청해 확인했다.

심사 계정 비밀번호와 개인 전화번호는 이 문서에 기록하지 않는다.

## 운영 서버와 앱 준비 상태

운영 서버 `https://orlu.beginbuddy.com`의 클라이언트 설정을 2026-12-02에 다시 확인했다. 모바일의 `DefaultServerUrl`은 이 주소로 고정되어 있다.

| 설정 | 현재 값 |
|---|---|
| `SupportSettings.PrivacyPolicyLink` | `https://orlu.beginbuddy.com/static/privacy.html?v=20261201` |
| `SupportSettings.TermsOfServiceLink` | `https://orlu.beginbuddy.com/static/terms.html` |
| `SupportSettings.SupportEmail` | `sjw@beginbuddy.com` |
| `SupportSettings.HelpLink` | `https://orlu.beginbuddy.com/static/support.html` |
| `SupportSettings.ReportAProblemType` / `ReportAProblemLink` | `link` / `https://orlu.beginbuddy.com/static/support.html` |
| `TeamSettings.EnableOpenServer` | `false`. 초대 기반 계정 운영 사실을 심사 메모에 설명 |
| `TeamSettings.EnableUserCreation` / `EmailSettings.EnableSignUpWithEmail` | `true` / `true` |

메시지·파일 자동 삭제는 2026-11-30 확인 때 둘 다 꺼져 있었다. 클라이언트 설정에는 나오지 않는 값이라 이번에는 다시 확인하지 않았다.

계정 삭제·신고·차단은 [PR #52](https://github.com/builder-shin/orlu/pull/52)(`feat(safety): 계정 관리와 사용자 보호 기능 추가`)로 추가했다. 모바일 화면은 `mobile/app/screens/`의 `deletion_status`, `report_post`, `safety_reports`, `blocked_users`다. 사용 경로는 다음과 같다.

- 다른 사람의 메시지를 길게 눌러 **메시지 신고**를 한다.
- 설정 → **내 신고**에서 처리 상태를 본다.
- 프로필에서 **사용자 차단**을 하고, 설정 → **차단한 사용자**에서 해제한다.
- 설정 → 계정 관리에서 조직 탈퇴와 영구 삭제를 한다.

`mobile/ios/PrivacyInfo.xcprivacy`와 확장용 manifest는 존재하고 Xcode 리소스에도 포함된다. 이 파일의 API 접근 사유 선언은 개인정보처리방침이나 App Privacy 응답을 대신하지 않는다. 저장소 기본 설정의 Sentry와 네트워크 지표 수집은 꺼져 있다.

## 제출한 심사 메모 요약

실제 메모(약 2,600자)는 App Store Connect 2.46.0 버전의 앱 심사 정보에 있다. 삭제 시험용 계정의 비밀번호가 들어 있어 원문은 이 문서에 옮기지 않는다. 담은 내용은 다음과 같다.

- Unlisted 배포가 목적이며, 정식 심사 제출 뒤 Unlisted를 신청하니 수동 출시를 유지해 달라는 요청
- 공개는 개정 개인정보처리방침 시행일인 2026-12-08 이후 수동으로 함
- 참여 고객사 구성원만 쓰는 초대제 업무 메신저이며 대한민국에서 무료로 제공
- 기본 심사 계정과, 탈퇴·영구 삭제 시험용 별도 계정
- 메시지 신고, 내 신고, 사용자 차단·해제 경로와 운영자 처리 방식
- 지원·개인정보처리방침 URL과 운영자 연락처

## 스토어 설명 초안

제출 전에 쓴 초안이다. 실제 저장한 설명·키워드·카테고리는 App Store Connect 값이 기준이다.

```text
orlu는 조직 구성원이 업무 대화를 나누고 파일을 공유하는 메신저입니다.

• 팀과 채널에서 업무별로 대화하기
• 구성원과 다이렉트 메시지 주고받기
• 사진과 파일 공유하기
• 새 메시지 알림 받기

이 앱은 초대받은 구성원을 위한 서비스입니다. 이용하려면 조직에서 발급하거나 초대한 계정이 필요합니다.
```

- 제안 카테고리: 비즈니스
- 키워드 초안: `업무,메신저,협업,팀,채팅,파일공유`

## 제출·출시 순서

1. ~~공개 개인정보처리방침과 지원 페이지를 마련하고 앱의 링크·문의 경로를 연결한다.~~ 완료
2. ~~전용 심사 계정과 스크린샷을 준비한다.~~ 완료
3. ~~검증한 Release 빌드를 [기존 업로드 절차](mobile-ios-testflight.md)로 올리고 선택한다.~~ 완료(`202612011053`)
4. ~~정식 버전 메타데이터·App Privacy·연락처를 입력하고 수동 출시로 설정한다.~~ 완료
5. ~~심사 메모에 Unlisted 배포 의도를 적고 정식 App Review에 제출한다.~~ 완료, 2026-12-02 통과
6. ~~[Apple Unlisted 신청](https://developer.apple.com/contact/request/unlisted-app/)을 제출한다.~~ 완료, 회신 대기
7. Unlisted 승인 메일을 받으면 App Store Connect에서 배포 방식이 `Unlisted App`으로 바뀌고 링크가 생성됐는지 확인한다.
8. 2026-12-08 이후 App Store Connect에서 버전을 수동으로 출시한다.
9. 생성된 링크로 실제 기기에서 설치되는지 확인하고, 그 링크를 고객사 구성원에게 전달한다.

Unlisted 승인 전에는 출시하지 않는다. 승인 전에 출시하면 검색에 노출되는 일반 공개 앱이 된다.
