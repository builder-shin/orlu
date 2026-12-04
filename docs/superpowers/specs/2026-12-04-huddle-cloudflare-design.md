# 허들(채널 음성 대화) 설계: Cloudflare Realtime

작성일: 2026-12-04

## 의도와 이유

슬랙 허들처럼 채널에서 버튼 하나로 바로 음성 대화를 시작하고, 같은 채널 사람이 자유롭게 들어오고 나가는 기능을 오를루에 넣는다. 사용 경험은 허들과 최대한 같게 만든다.

통화(Calls)는 Mattermost 플러그인 시스템과 함께 PR #39에서 걷어냈다. 그 코드는 플러그인 시스템 위에서만 돌아가므로 되살리지 않고 새로 만든다.

가장 중요한 기준은 **월 지출**이다. 슬랙도 미디어 서버를 직접 운영하지 않는다. 2020년부터 Amazon Chime SDK 위에 허들(전신은 Slack Calls)을 올렸다. 오를루도 미디어 전송은 관리형 서비스에 맡기고, 허들 상태와 화면은 오를루가 직접 만든다.

## 목표

슬랙 허들과 같은 사용 경험을 단계로 나눠 만든다(아래 "단계").

- 채널 헤더 버튼 한 번으로 허들을 시작하거나 참여한다. 채널마다 진행 중인 허들은 하나뿐이다.
- 사이드바와 채널 헤더에서 허들 진행 여부와 참여자를 실시간으로 볼 수 있다.
- 허들을 시작하면 채널에 "허들" 게시물이 올라간다. 이 게시물의 스레드를 허들 안 채팅으로 쓴다. 허들이 끝나면 게시물이 "허들 종료, N분" 요약으로 바뀐다.
- 음소거, 말하는 사람 표시, 입장·퇴장 효과음, 마이크와 스피커 선택을 지원한다.
- 화면 공유, 영상, 이모지 리액션, 화면 위 그리기, 다른 사람 초대(DM이면 전화처럼 울림)를 지원한다.
- 웹, 데스크톱, 모바일에서 모두 같은 허들에 들어온다.

## 하지 않는 것

- 녹음과 녹화, 자막, AI 회의 요약은 하지 않는다. 분당 요금이 붙어 월 지출이 크게 늘기 때문이다.
- 미디어 서버(SFU)와 TURN 서버를 직접 운영하지 않는다.
- 외부 사용자(게스트 링크)와 전화(SIP) 연결은 지원하지 않는다.
- 여러 채널 허들에 동시에 참여할 수 없다. 사용자 한 명은 허들 하나에만 들어간다.

## 실패로 보는 것

- 채널 멤버가 아닌 사람이 허들 소리를 듣거나 참여자 목록을 보면 실패다.
- 회사망이나 모바일망처럼 직접 연결이 안 되는 환경에서 참여가 안 되면 실패다(TURN 중계로 해결한다).
- 네트워크가 끊긴 사람이 계속 "참여 중"으로 남으면 실패다.
- Cloudflare 장애가 메시지 기능에 영향을 주면 실패다. 허들만 실패해야 한다.
- Cloudflare 비밀값이 클라이언트에 노출되면 실패다.

## 제약

- 서버는 Railway에서 돌아간다. Railway는 외부에서 들어오는 UDP를 받지 못하므로 미디어는 Railway를 거치지 않는다. 오를루 서버는 HTTPS로 Cloudflare API만 호출한다.
- Cloudflare SFU는 저수준 서비스다. "방"이나 "참여자" 개념이 없고 세션(WebRTC 연결 하나)과 트랙만 있다. 누가 어느 허들에 있는지, 어떤 트랙을 보내는지는 오를루 서버가 관리한다.
- SFU 요금: SFU와 TURN을 합쳐 월 1,000GB까지 무료이고, 넘는 부분은 GB당 $0.05다. Cloudflare에서 사용자에게 내려보내는 트래픽에만 요금이 붙는다.
- 한 세션에서 SDP 교환이 끝나기 전에는 다음 변경(트랙 추가·구독·닫기)을 시작하면 안 된다. 클라이언트는 세션 변경을 하나씩 순서대로 처리해야 한다.
- 데스크톱 앱에는 마이크 권한 처리가 이미 있다(`desktop/src/main/security/permissionsManager.ts`). 화면 공유용 `setDisplayMediaRequestHandler`와 화면 선택 창은 없다.
- 모바일에는 WebRTC 라이브러리가 없다(`mobile/package.json`). `mobile/ios/build` 아래에 남은 옛 빌드 산출물의 calls 흔적은 현재 의존성이 아니다.
- 마이그레이션 번호는 `000254`부터 쓴다(현재 최대 `000253`). 전체 테이블 잠금은 금지다.

## 검토한 방법

| 방법 | 월 지출(30명, 1인 하루 2시간 기준 추정) | 탈락 이유 |
|---|---|---|
| P2P(mesh)와 TURN | 거의 0원 | 음성 6~8명, 화면 공유 3~4명 이상에서 품질이 떨어져 허들과 같은 경험을 낼 수 없다 |
| LiveKit을 Railway에 배포 | 서버, Redis, 트래픽 요금 | UDP가 없어 TCP로만 보내야 하고, 불안정한 망에서 끊긴다 |
| LiveKit을 VPS에 배포 | 약 1~2만 원 | 서버를 따로 운영해야 한다 |
| LiveKit Cloud | 무료 구간 이후 사용량 요금 | 지출 기준에서 Cloudflare보다 불리하다 |
| Cloudflare RealtimeKit | 음성 참여자 분당 $0.0005, 약 $40 | 개발은 쉽지만 분당 요금이 붙는다 |
| **Cloudflare SFU 직접 사용(선택)** | 월 1TB 이하라 0원 | 개발량이 가장 많고 Cloudflare 전용 API에 묶인다 |

트래픽 어림: 음성은 1인 1시간에 약 70MB, 30명 기준 한 달 약 100GB다. 화면 공유를 더해도 월 200GB 안팎이라 무료 한도 안에 들어간다.

## 구조

```
클라이언트(웹·데스크톱·모바일)            오를루 서버(Railway)                 Cloudflare
  RTCPeerConnection 1개  ── REST ──▶  허들 API, 상태 저장(Postgres) ── HTTPS ──▶ SFU API, TURN 자격증명
        │                  ◀── WebSocket 이벤트(참여자 변화) ──
        └──────────────── 미디어(UDP, 안 되면 TURN) ─────────────────────────────▶ SFU
```

- 클라이언트는 Cloudflare를 직접 호출하지 않는다. 모든 SFU 호출은 오를루 서버가 대신한다. 비밀값을 숨기고, 다른 허들의 트랙을 구독하지 못하도록 서버에서 막기 위해서다.
- 참여자 한 명은 Cloudflare 세션 하나와 `RTCPeerConnection` 하나를 쓴다. 보내기와 받기를 같은 연결에서 처리한다.
- 트랙 이름 규칙: `mic`, `screen`, `screen-audio`, `camera`.

### 데이터

새 테이블 두 개(마이그레이션 `000254`).

- `Huddles`: `Id`, `ChannelId`, `TeamId`, `CreatorId`, `PostId`(허들 게시물), `CreateAt`, `EndAt`(진행 중이면 0)
  - `ChannelId`에 `EndAt = 0` 조건의 부분 고유 인덱스를 둔다. 채널마다 진행 중인 허들이 하나뿐임을 DB가 보장한다.
- `HuddleParticipants`: `HuddleId`, `UserId`, `SfuSessionId`, `JoinAt`, `LeaveAt`, `LastSeenAt`, `Muted`, `Tracks`(JSON: 트랙 이름별 공개 여부)
  - `UserId`에 `LeaveAt = 0` 조건의 부분 고유 인덱스를 둔다. 사용자 한 명은 허들 하나에만 들어간다.

허들 상태를 서버 메모리가 아니라 DB에 두는 이유는 Railway 재배포로 서버가 재시작돼도 허들이 이어지게 하기 위해서다. 미디어는 Cloudflare에 연결된 채 유지되므로 재시작 중에도 소리는 끊기지 않는다.

### 서버 설정

`ServiceSettings`에 항목을 추가한다(기존 `EnableBasicSafety`와 같은 방식). 환경변수는 기존 규칙대로 `ORLU_SERVICESETTINGS_*`를 쓴다.

- `EnableHuddles`(기본 false)
- `HuddleCloudflareAppId`, `HuddleCloudflareAppSecret`: SFU 앱
- `HuddleCloudflareTurnKeyId`, `HuddleCloudflareTurnKeyApiToken`: TURN 키
- `HuddleMaxParticipants`(기본 50)

비밀값 두 개는 설정 API 응답과 클라이언트 설정에서 가린다.

### 서버 API

모든 요청은 로그인 사용자 기준이다. 채널 읽기 권한과 해당 허들 참여 여부를 매번 확인한다.

| 요청 | 하는 일 |
|---|---|
| `POST /api/v4/channels/{channel_id}/huddle/join` | 진행 중인 허들이 없으면 만들고(허들 게시물도 올림) 참여시킨다. Cloudflare 세션을 만들고 TURN 자격증명(TTL 4시간)과 함께 돌려준다. 다른 허들에 있으면 먼저 그 허들에서 나가게 한다 |
| `POST /api/v4/huddles/{huddle_id}/publish` | 클라이언트의 offer와 `{mid, trackName}` 목록을 받아 Cloudflare `tracks/new`(local)를 호출하고 answer를 돌려준다 |
| `POST /api/v4/huddles/{huddle_id}/subscribe` | `{user_id, track_name}` 목록을 받는다. 서버가 `user_id`를 그 허들의 `SfuSessionId`로 바꿔 `tracks/new`(remote)를 호출하고 SFU의 offer와 mid 대응표를 돌려준다. 클라이언트는 Cloudflare 세션 id를 직접 보내지 않는다 |
| `PUT /api/v4/huddles/{huddle_id}/renegotiate` | 클라이언트 answer를 Cloudflare `renegotiate`로 넘긴다 |
| `PUT /api/v4/huddles/{huddle_id}/tracks/close` | 트랙을 닫는다(화면 공유 끄기, 구독 해제) |
| `PUT /api/v4/huddles/{huddle_id}/me` | 음소거, 손들기 같은 내 상태를 바꾼다 |
| `POST /api/v4/huddles/{huddle_id}/heartbeat` | 15초마다 호출해 `LastSeenAt`을 갱신한다 |
| `POST /api/v4/huddles/{huddle_id}/leave` | 나간다. 마지막 사람이 나가면 허들을 끝내고 게시물을 요약으로 바꾼다 |

정리 작업: 서버 작업 하나가 15초마다 `LastSeenAt`이 45초 넘게 갱신되지 않은 참여자를 내보낸다. 이때 Cloudflare 트랙은 `force: true`로 닫는다. 참여자가 0명이 되면 허들을 끝낸다.

Cloudflare 호출 코드는 `app/huddle_sfu.go` 한 파일에 모은다. 나중에 LiveKit 같은 다른 서비스로 옮길 때 이 파일과 클라이언트 미디어 모듈만 바꾸면 되도록 하기 위해서다.

### WebSocket 이벤트

채널 멤버에게 보낸다(`App.Publish`, `platform/server/channels/app/web_hub.go`).

- `huddle_started`, `huddle_ended`
- `huddle_participant_joined`, `huddle_participant_left`
- `huddle_participant_updated`: 음소거, 공개 트랙 변화(화면 공유 시작 등)
- `huddle_reaction`: 이모지 리액션. 저장하지 않고 전달만 한다
- `huddle_annotation`: 화면 공유 위 그리기와 커서. 허들 참여자에게만 보낸다

새 참여자가 들어오면 다른 참여자는 `huddle_participant_joined`를 받고 그 사람의 `mic`를 구독한다. 화면 공유도 같은 방식이다.

채널에 들어오지 않은 사용자도 사이드바 표시를 위해 `huddle_started`와 `huddle_ended`를 받아야 한다. 처음 접속할 때는 `GET /api/v4/users/me/huddles`로 한 번에 받아온다.

### 허들 게시물과 스레드

- 게시물 타입은 `system_huddle`. props에 `huddle_id`를 넣는다.
- 웹과 모바일은 이 타입을 전용 카드로 그린다. 진행 중이면 참여자 얼굴과 "참여" 버튼을 보여 주고, 끝나면 "허들 종료, 참여자 N명, M분"을 보여 준다.
- 허들 안 채팅은 이 게시물의 스레드를 그대로 쓴다. 기존 스레드, 알림, 검색을 다시 만들 필요가 없다.

### 클라이언트(웹, 데스크톱 공용)

`platform/webapp/channels/src/components/huddle/` 아래에 둔다.

- **미디어 모듈(`huddle/media.ts`)**: `RTCPeerConnection` 하나, 세션 변경 작업 직렬 큐, 트랙 publish·subscribe·close, 재연결. 브라우저 표준 WebRTC만 쓴다.
- **상태(redux)**: 채널별 진행 중인 허들, 참여자, 내 허들 상태.
- **화면**
  - 채널 헤더 헤드폰 버튼(`components/channel_header/channel_header.tsx`)
  - 사이드바 채널 옆 허들 아이콘과 참여자 수(`components/sidebar/sidebar_channel/sidebar_channel.tsx`)
  - 사이드바 아래 허들 바: 참여자 얼굴, 말하는 사람 테두리, 음소거, 화면 공유, 나가기, 스레드 열기. 다른 채널로 이동해도 허들은 유지된다
  - 확장 창: 화면 공유와 영상, 그리기 도구
- **말하는 사람 표시**: 받은 오디오 트랙마다 Web Audio `AnalyserNode`로 음량을 재서 클라이언트에서 판단한다. 서버는 관여하지 않는다.
- **구독 방식**: 1단계에서는 모든 참여자의 `mic`를 구독한다. 50명이면 받는 트래픽이 약 2Mbps라 감당할 만하다. 인원이 늘어 문제가 되면 최근 말한 N명만 구독하도록 바꾼다.
- **재연결**: 연결 상태가 `failed`가 되면 새 세션으로 다시 참여하고 트랙을 다시 publish·subscribe한다.

### 데스크톱

- 마이크 권한은 기존 `permissionsManager`를 그대로 쓴다.
- 화면 공유: `session.setDisplayMediaRequestHandler`와 `desktopCapturer`로 화면·창 선택 창을 만든다.
- 3단계에서 허들 팝아웃 창(항상 위)을 만든다.

### 모바일

- `react-native-webrtc`를 쓴다. 미디어 모듈의 직렬 큐와 서버 API 호출 방식은 웹과 같다.
- iOS: 백그라운드 오디오 모드를 쓴다. 초대 수신을 전화처럼 울리려면 CallKit과 PushKit이 필요하다.
- Android: 마이크 타입 포그라운드 서비스와 오디오 포커스를 처리한다.
- 블루투스와 스피커폰 전환을 지원한다.

## 단계

| 단계 | 범위 | 플랫폼 |
|---|---|---|
| 1 | 음성 허들: 참여와 나가기, 음소거, 참여자 목록, 말하는 사람 표시, 허들 게시물과 스레드, 사이드바 표시, 끊김 정리, 효과음 | 웹, 데스크톱 |
| 2 | 화면 공유(데스크톱 화면 선택 창 포함), 다른 사람 초대(DM이면 울림), 이모지 리액션, 마이크·스피커 선택 | 웹, 데스크톱 |
| 3 | 영상(simulcast), 화면 위 그리기와 커서, 데스크톱 팝아웃 창 | 웹, 데스크톱 |
| 4 | 모바일 참여: 음성, 화면 공유 보기, 초대 수신 | iOS, Android |

단계마다 PR을 따로 올린다. 1단계 서버 PR에는 `HuddleSettings.Enable=false`를 기본값으로 두고, 클라이언트가 준비된 뒤 켠다.

## 시험

- 서버 단위 테스트: 권한(채널 멤버가 아니면 403, 다른 허들 트랙 구독 금지), 채널당 허들 하나, 사용자당 허들 하나, 마지막 참여자가 나갔을 때 허들 종료, 정리 작업. Cloudflare API는 가짜 HTTP 서버로 대신한다.
- 웹 단위 테스트: 직렬 큐(앞 작업이 끝나기 전에 다음 작업이 시작되지 않음), WebSocket 이벤트에 따른 상태 변화.
- 수동 시험: Chrome, Safari, 데스크톱 앱에서 3명 이상이 같은 허들에 들어간다. `iceTransportPolicy: "relay"`로 TURN만 쓰는 경우도 확인한다. 한 사람의 네트워크를 끊었다가 45초 안에 목록에서 빠지는지 본다. 서버를 재배포하는 동안 통화가 유지되는지 본다.

## 비용 관리

- Cloudflare 대시보드에서 월 트래픽을 확인하고, 800GB에 알림을 건다.
- 영상은 기본으로 꺼 둔다. 영상을 많이 쓰면 트래픽이 크게 늘어 무료 한도를 넘을 수 있다.

## 위험

- **Cloudflare 전용 API**: 미디어 호출을 서버 `app/huddle_sfu.go`와 클라이언트 `huddle/media.ts`에만 둬서 교체 범위를 줄인다.
- **Cloudflare 장애**: 허들 참여만 실패하고 메시지 기능은 그대로 동작해야 한다. 참여 실패 시 오류 안내를 보여 준다.
- **SDP 교환 경쟁**: 세션 변경을 동시에 보내면 연결이 깨진다. 클라이언트 직렬 큐로 막고, 서버도 참여자별 잠금으로 한 번 더 막는다.
- **Safari와 모바일 WebRTC 차이**: 단계마다 Safari를 수동 시험에 넣는다.

## 정할 것

- 최대 인원을 50명으로 둘지
- 영상(3단계)이 필요한지, 아니면 음성과 화면 공유까지만 할지
- 모바일(4단계)을 언제 시작할지
