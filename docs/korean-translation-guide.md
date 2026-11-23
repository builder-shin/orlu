# 한국어 번역 기준

orlu(웹, 서버, 데스크톱, 모바일)의 한국어 문구는 이 기준을 따른다. upstream에서 새 문구가 들어오면 같은 기준으로 번역한다.

번역 파일:

| 앱 | 파일 | 원문 |
|---|---|---|
| 웹 | `platform/webapp/channels/src/i18n/ko.json` | `en.json`의 `defaultMessage` (`description`은 번역자용 설명) |
| 서버 | `platform/server/i18n/ko.json` | `en.json`의 `translation` |
| 데스크톱 | `desktop/i18n/ko.json` | `en.json` |
| 모바일 | `mobile/assets/base/i18n/ko.json` | `en.json` |

## 원칙

1. **처음부터 한국어로 쓴 것처럼 쓴다.** 영어 문장 구조를 따라가지 말고, 같은 상황에서 한국어 앱이 보여 줄 문장을 쓴다. 뜻을 빠뜨리거나 더하지 않는다.
2. **말투는 합니다체.**
   - 안내·설명: `~합니다`, `~했습니다`, `~할 수 있습니다`
   - 사용자에게 권하는 말: `~하세요` (`~하십시오`, `~하시기 바랍니다`는 쓰지 않는다)
   - 확인 질문: `~하시겠습니까?`
   - 오류: `~하지 못했습니다`, `~할 수 없습니다`
3. **버튼, 메뉴, 탭, 제목, 설정 이름은 명사형**으로 쓰고 마침표를 찍지 않는다. 예: `저장`, `채널 만들기`, `알림 설정`, `읽음으로 표시`.
4. **짧게 쓴다.** 화면 공간이 좁다. 같은 뜻이면 짧은 쪽을 고른다.

## 피할 표현

| 피할 것 | 쓸 것 |
|---|---|
| 당신, 당신의 | 생략하거나 `내` (예: `내 계정`) |
| ~하는 것이 가능합니다 | ~할 수 있습니다 |
| ~에 의해, ~을 통해 (남용) | 능동문으로: `관리자가 설정했습니다` |
| ~되어집니다, ~하여지다 | ~됩니다 |
| 성공적으로 저장되었습니다 | 저장했습니다 / 저장되었습니다 |
| 해당 (불필요한 경우) | 이, 그 또는 생략 |
| ~하십시오 | ~하세요 |
| ~에 대해 더 알아보기 | 자세히 알아보기 |
| 정말로 ~하시겠습니까? | ~하시겠습니까? (되돌릴 수 없는 작업에만 `정말`) |
| 매터모스트, Mattermost | orlu (코드·URL·라이선스 이름은 그대로) |

## 자리표시자와 서식

- `{name}`, `{count}` 같은 ICU 인자, `{{.Name}}` 같은 Go 템플릿, `<b>…</b>`, `<link>…</link>` 같은 태그, `**굵게**`, `[텍스트](url)`, `\n`은 **이름과 개수를 그대로** 둔다. 위치는 한국어 어순에 맞게 옮긴다.
- 변수 바로 뒤에 받침에 따라 바뀌는 조사(`을/를`, `이/가`, `은/는`, `와/과`, `으로/로`)를 붙이지 않는다. 받침이 정해지지 않기 때문이다. 명사를 넣거나 문장을 바꾼다.
  - `{channel}을 나가시겠습니까?` → `{channel} 채널을 나가시겠습니까?`
  - `{username}가 참여했습니다` → `{username} 님이 참여했습니다`
- 복수형: 한국어는 단수·복수 구분이 없다. `{count, plural, one {...} other {...}}`는 구조를 유지하되 `other` 하나로 줄여도 된다. 단, `=0`, `=1`처럼 뜻이 다른 분기는 남긴다. `#`은 그대로 쓴다. 예: `{count, plural, =0 {메시지 없음} other {메시지 #개}}`.
- 서버의 복수형 항목(`{"one": ..., "other": ...}`)은 `other`만 채운다.

## 영어로 두는 것

제품·회사 이름(GitHub, GitLab, Google, Microsoft Entra ID, Jira, Zoom), 표준·프로토콜(SAML 2.0, LDAP, AD/LDAP, OAuth 2.0, OpenID Connect, SMTP, TLS, S3, API, URL, JSON, CSV), 설정 키·환경 변수·CLI 명령·코드·파일 확장자, 에디션 이름(`orlu Enterprise`, `orlu Professional`, `Team Edition`), 테마 이름(Denim, Sapphire, Quartz, Indigo, Onyx).

단 `Email`, `Password`, `Username`처럼 일반 단어는 번역한다.

## 용어집

| 영어 | 한국어 | 비고 |
|---|---|---|
| orlu | orlu | 소문자. 조사는 모음으로 끝나는 말처럼 (`orlu는`, `orlu를`, `orlu에서`) |
| channel / public channel / private channel | 채널 / 공개 채널 / 비공개 채널 | |
| Town Square / Off-Topic | 일반 / 잡담 | 기본 채널 이름 |
| team / workspace | 팀 / 워크스페이스 | |
| message, post (명사) | 메시지 | `게시물`, `게시글` 대신 |
| post (동사) | 보내다, 올리다 | `메시지 보내기` |
| reply / replies | 답글 | `댓글` 대신 |
| thread / Threads | 스레드 | `글타래` 대신 |
| follow / unfollow (thread) | 팔로우 / 팔로우 취소 | |
| mention / @mention | 멘션 | `언급` 대신 |
| direct message (DM) | 개인 메시지 | |
| group message (GM) | 그룹 메시지 | |
| member / members | 멤버 | `구성원` 대신 |
| user | 사용자 | |
| guest | 게스트 | |
| admin / System Admin / Team Admin / Channel Admin | 관리자 / 시스템 관리자 / 팀 관리자 / 채널 관리자 | |
| System Console | 시스템 콘솔 | |
| settings / preferences | 설정 | |
| notification | 알림 | |
| mute / unmute | 음소거 / 음소거 해제 | |
| Do Not Disturb / Away / Online / Offline | 방해 금지 / 자리 비움 / 온라인 / 오프라인 | |
| custom status | 사용자 지정 상태 | |
| save / saved messages | 저장 / 저장된 메시지 | |
| pin / pinned | 고정 / 고정된 메시지 | |
| archive / unarchive | 보관 / 보관 해제 | 보관된 채널 |
| favorite | 즐겨찾기 | |
| unread / mark as read / mark as unread | 읽지 않음 / 읽음으로 표시 / 읽지 않음으로 표시 | |
| draft | 임시 저장 | 화면 이름 `임시 저장` |
| scheduled message | 예약 메시지 | |
| emoji / custom emoji / reaction | 이모지 / 사용자 지정 이모지 / 반응 | |
| file / attachment | 파일 / 첨부 파일 | |
| search | 검색 | |
| invite | 초대 | |
| sign in, log in / sign out, log out / sign up | 로그인 / 로그아웃 / 가입 | |
| account / password / username / nickname | 계정 / 비밀번호 / 사용자 이름 / 닉네임 | |
| email | 이메일 | `전자우편` 대신 |
| profile / profile picture | 프로필 / 프로필 사진 | |
| integration | 연동 | |
| incoming webhook / outgoing webhook | 수신 웹훅 / 발신 웹훅 | |
| slash command | 슬래시 명령어 | |
| bot / bot account | 봇 / 봇 계정 | |
| plugin / Marketplace / app | 플러그인 / 마켓플레이스 / 앱 | |
| permission / role / permission scheme | 권한 / 역할 / 권한 체계 | |
| license / trial / upgrade | 라이선스 / 체험판 / 업그레이드 | |
| compliance / export / import | 컴플라이언스 / 내보내기 / 가져오기 | |
| data retention | 데이터 보존 | |
| sidebar / category | 사이드바 / 카테고리 | |
| Desktop App / mobile app | 데스크톱 앱 / 모바일 앱 | `데스크탑` 대신 |
| server | 서버 | |
| enable / disable | 사용 / 사용 안 함 (설정 값), 켜기 / 끄기 (토글 동작) | |
| true / false (설정 값) | 사용 / 사용 안 함 | |
| Save / Cancel / Delete / Remove | 저장 / 취소 / 삭제 / 제거 | 목록에서 빼는 건 `제거` |
| Edit / Close / Done / Confirm, OK | 편집 / 닫기 / 완료 / 확인 | |
| Back / Next / Skip | 뒤로 / 다음 / 건너뛰기 | |
| Learn more | 자세히 알아보기 | |
| Try again / Retry | 다시 시도 | |
| Copy link | 링크 복사 | |
| Join / Leave (channel) | 참여 / 나가기 | |
| Browse channels | 채널 둘러보기 | |
| Playbooks / Boards / Calls | 플레이북 / 보드 / 통화 | |
| Recap | 요약 | |
| Agents (AI) | 에이전트 | |
| persistent notification | 반복 알림 | |
| burn-on-read | 읽은 후 삭제 | 기능 이름 |
| seats (라이선스) | 사용자 수, 사용자 n명 | `시트` 대신 |
| access rule / access policy / access control | 액세스 규칙 / 액세스 정책 / 액세스 제어 | 동사 "접근하다"는 그대로 |
| classification marking / level | 분류 표시 / 분류 수준 | |
| view (화면 보기 방식) | 보기 | DB의 view는 `뷰` |
| channel header / channel purpose | 채널 헤더 / 채널 목적 | |
| health dashboard / mute (점검 결과) | 상태 대시보드 / 숨기기, 숨김 해제 | |
| content flagging | 콘텐츠 신고 | |
| production | 운영 환경 | |
