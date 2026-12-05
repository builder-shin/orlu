# 허들 1단계(웹·데스크톱 음성) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 채널에서 버튼 하나로 음성 허들을 시작·참여·퇴장하고, 참여자와 말하는 사람을 실시간으로 보는 기능을 웹과 데스크톱에 넣는다.

**Architecture:** 오를루 서버(Go)가 허들 상태를 Postgres에 저장하고, Cloudflare Realtime SFU API 호출을 대신한다. 클라이언트는 `RTCPeerConnection` 하나로 Cloudflare SFU와 미디어를 직접 주고받고, 참여자 변화는 기존 WebSocket 이벤트로 받는다. 데스크톱 앱은 webapp을 그대로 띄우므로 별도 코드가 없다.

**Tech Stack:** Go(api4·app·sqlstore), Postgres 마이그레이션, React·Redux(webapp), 브라우저 WebRTC와 Web Audio API, Cloudflare Realtime SFU·TURN HTTPS API.

**Spec:** `docs/superpowers/specs/2026-12-04-huddle-cloudflare-design.md`

## Global Constraints

- 브랜치: `feat/huddle-voice`. 커밋 메시지는 `feat(huddle): <한국어 요약>` 형식.
- 기능 스위치 `ServiceSettings.EnableHuddles` 기본값은 `false`. 이 계획의 PR에서는 켜지 않는다.
- Cloudflare 비밀값(`HuddleCloudflareAppSecret`, `HuddleCloudflareTurnKeyApiToken`)은 설정 API 응답과 클라이언트 설정에 절대 나가지 않는다.
- 클라이언트는 Cloudflare 세션 id를 보거나 보내지 않는다. 구독 대상은 `user_id`와 `track_name`으로만 지정한다.
- Cloudflare 기본 URL: `https://rtc.live.cloudflare.com/v1`. SFU 경로는 `/apps/{appId}/sessions/...`, TURN은 `/turn/keys/{keyId}/credentials/generate-ice-servers`.
- TURN 자격증명 TTL은 4시간(14400초). 포트 53 URL은 걸러낸다.
- 트랙 이름: 1단계는 `mic`만 쓴다.
- 하트비트 15초, 정리 작업 15초마다, 45초 넘게 하트비트가 없으면 내보낸다.
- `HuddleMaxParticipants` 기본값은 50.
- 마이그레이션 번호는 `000254`.
- 화면 문구는 webapp `i18n/en.json`과 `ko.json`, 서버 `i18n/en.json`과 `ko.json`에 함께 넣는다.

## Review Focus

1. **같은 채널에서 두 사람이 동시에 허들을 시작하는 경우**: 허들이 둘 생기면 안 되고, 두 사람 모두 같은 허들에 들어가야 한다. Task 4의 `TestJoinHuddleConcurrentStart`가 맡는다.
2. **허들에 있던 사람이 채널에서 나가거나 강퇴되는 경우**: 그 사람은 허들에서도 빠져야 한다. 1단계에서는 다음 요청을 403으로 막고, 정리 작업이 내보낸다. Task 5의 `TestHuddleOpsRequireChannelMembership`가 맡는다.
3. **브라우저 탭을 그냥 닫는 경우**: `leave`가 호출되지 않아도 45초 안에 목록에서 빠져야 한다. Task 4의 `TestHuddleSweeperRemovesStaleParticipants`가 맡는다.
4. **다른 허들에 있는 상태에서 새 허들에 참여하는 경우**: 이전 허들에서 먼저 나가야 하고, 이전 허들이 비면 끝나야 한다. Task 4의 `TestJoinHuddleLeavesPreviousHuddle`가 맡는다.
5. **SDP 교환 도중 다음 변경이 들어오는 경우**: 구독 응답을 처리하기 전에 다른 사람이 들어와도 연결이 깨지면 안 된다. Task 8의 `serializes operations` 테스트가 맡는다.

---

### Task 1: 설정 항목

**Files:**
- Modify: `platform/server/public/model/config.go` (`ServiceSettings` 구조체, `SetDefaults`, `Sanitize`)
- Modify: `platform/server/config/client.go`
- Test: `platform/server/config/huddle_test.go`

**Interfaces:**
- Produces: `ServiceSettings.EnableHuddles *bool`, `HuddleCloudflareAppId *string`, `HuddleCloudflareAppSecret *string`, `HuddleCloudflareTurnKeyId *string`, `HuddleCloudflareTurnKeyApiToken *string`, `HuddleMaxParticipants *int`. 클라이언트 설정 키는 `EnableHuddles`(`"true"`/`"false"`) 하나다.
- 환경변수는 기존 규칙대로 `ORLU_SERVICESETTINGS_ENABLEHUDDLES` 등으로 자동 매핑된다.

- [ ] **Step 1: 실패하는 테스트 작성**

`TestHuddleConfigDefaultsAndSanitize`:
- `SetDefaults` 후 `EnableHuddles == false`, `HuddleMaxParticipants == 50`, 문자열 항목은 `""`.
- 두 비밀값을 채우고 `cfg.Sanitize(...)` 호출 시 두 값이 `model.FakeSetting`이 되고, `HuddleCloudflareAppId`는 그대로다.
- `GenerateClientConfig` 결과에 `EnableHuddles`만 있고 `HuddleCloudflare`로 시작하는 키는 없다.

- [ ] **Step 2: 실패 확인**

Run: `cd platform/server && go test ./config -run TestHuddleConfigDefaultsAndSanitize`
Expected: FAIL(필드 없음으로 컴파일 오류)

- [ ] **Step 3: 구현**

`EnableBasicSafety`와 같은 방식으로 필드, 기본값, 클라이언트 설정을 추가한다. 비밀값 두 개는 `Sanitize`에서 `FakeSetting`으로 바꾼다(`AmazonS3SecretAccessKey` 처리 옆).

- [ ] **Step 4: 통과 확인**

Run: `cd platform/server && go test ./config -run TestHuddleConfigDefaultsAndSanitize`
Expected: PASS

- [ ] **Step 5: 커밋** `feat(huddle): 허들 설정 항목 추가`

---

### Task 2: 모델, 마이그레이션, 저장소

**Files:**
- Create: `platform/server/public/model/huddle.go`
- Create: `platform/server/channels/db/migrations/postgres/000254_create_huddles.up.sql`, `.down.sql`
- Modify: `platform/server/channels/db/migrations/migrations.list`
- Modify: `platform/server/channels/store/store.go` (`Huddle() HuddleStore`, 인터페이스)
- Create: `platform/server/channels/store/sqlstore/huddle_store.go`
- Modify: `platform/server/channels/store/sqlstore/store.go` (`func (ss *SqlStore) Huddle() store.HuddleStore`)
- Regenerate: `retrylayer`, `timerlayer`, `storetest/mocks` (`make store-layers store-mocks`)
- Test: `platform/server/channels/store/sqlstore/huddle_store_test.go`

**Interfaces:**
- Produces (모델, `public/model/huddle.go`):
  - 모든 모델의 json 키는 snake_case다(`user_id`, `track_name`, `session_description`, `requires_immediate_renegotiation`).
  - `Huddle{Id, ChannelId, TeamId, CreatorId, PostId string; CreateAt, EndAt int64}`. `TeamId`는 채널의 `TeamId`를 그대로 쓴다.
  - `HuddleParticipant{HuddleId, UserId string; SfuSessionId string \`json:"-"\`; JoinAt, LeaveAt, LastSeenAt int64; Muted bool; Tracks StringInterface \`json:"tracks"\`}`. `Tracks`는 트랙 이름 → 공개 여부(bool).
  - `HuddleWithParticipants{Huddle *Huddle; Participants []*HuddleParticipant}`
  - `SessionDescription{Type string \`json:"type"\`; SDP string \`json:"sdp"\`}`
  - `HuddleICEServer{URLs []string \`json:"urls"\`; Username, Credential string \`json:",omitempty"\`}`
  - `HuddleJoinResponse{Huddle *Huddle; Participants []*HuddleParticipant; IceServers []HuddleICEServer}`
  - `HuddleLocalTrack{Mid, TrackName string}`, `HuddleRemoteTrack{UserId, TrackName string}`
  - `HuddlePublishRequest{SessionDescription SessionDescription; Tracks []HuddleLocalTrack}`
  - `HuddleSubscribeRequest{Tracks []HuddleRemoteTrack}`
  - `HuddleCloseRequest{Mids []string; SessionDescription *SessionDescription}`
  - `HuddleTrackResult{Mid, TrackName, UserId, Error string}`
  - `HuddleSDPResponse{SessionDescription *SessionDescription; Tracks []HuddleTrackResult; RequiresImmediateRenegotiation bool}`
  - `HuddleParticipantPatch{Muted *bool}`
  - 상수 `PostTypeHuddle = "system_huddle"`, WebSocket 이벤트 `WebsocketEventHuddleStarted = "huddle_started"`, `WebsocketEventHuddleEnded = "huddle_ended"`, `WebsocketEventHuddleParticipantJoined = "huddle_participant_joined"`, `WebsocketEventHuddleParticipantLeft = "huddle_participant_left"`, `WebsocketEventHuddleParticipantUpdated = "huddle_participant_updated"` (상수는 `websocket_message.go`에 둔다).
- Produces (`store.HuddleStore`, 모든 메서드 첫 인자 `rctx request.CTX`):
  - `Start(h *model.Huddle) (*model.Huddle, error)`: 진행 중 허들이 이미 있으면 `store.ErrConflict` 종류 오류
  - `Get(id string) (*model.Huddle, error)`
  - `GetActiveForChannel(channelID string) (*model.Huddle, error)`: 없으면 `store.ErrNotFound`
  - `GetActiveForUserChannels(userID string) ([]*model.HuddleWithParticipants, error)`: 사용자가 멤버인 채널의 진행 중 허들과 참여자
  - `SetPostId(huddleID, postID string) error`
  - `End(huddleID string, endAt int64) (bool, error)`: 실제로 끝냈으면 true
  - `Join(p *model.HuddleParticipant) error`: 이미 다른 허들에 있으면 `ErrConflict`
  - `Leave(huddleID, userID string, at int64) (bool, error)`
  - `GetParticipant(huddleID, userID string) (*model.HuddleParticipant, error)`: 진행 중 참여만
  - `GetActiveParticipantForUser(userID string) (*model.HuddleParticipant, error)`
  - `GetParticipants(huddleID string) ([]*model.HuddleParticipant, error)`: 진행 중 참여만
  - `CountParticipants(huddleID string) (int64, error)`
  - `UpdateParticipant(p *model.HuddleParticipant) error`: `Muted`, `Tracks`
  - `Touch(huddleID, userID string, at int64) error`
  - `GetStaleParticipants(before int64, limit int) ([]*model.HuddleParticipant, error)`

- [ ] **Step 1: 마이그레이션 작성**

`Huddles`(Id PK, ChannelId, TeamId, CreatorId, PostId default '', CreateAt, EndAt default 0)와 부분 고유 인덱스 `idx_huddles_active_channel ON Huddles(ChannelId) WHERE EndAt=0`.
`HuddleParticipants`(HuddleId, UserId, SfuSessionId, JoinAt, LeaveAt default 0, LastSeenAt, Muted bool default false, Tracks jsonb default '{}', PK(HuddleId, UserId, JoinAt))와 `idx_huddle_participants_active_user ON HuddleParticipants(UserId) WHERE LeaveAt=0`, `idx_huddle_participants_last_seen ON HuddleParticipants(LastSeenAt) WHERE LeaveAt=0`. down은 두 테이블 DROP. `migrations.list`에 두 파일을 추가한다.

- [ ] **Step 2: 실패하는 저장소 테스트 작성**

`TestHuddleStore` 하위 테스트:
- `StartRejectsSecondActiveHuddle`: 같은 채널에 `Start` 두 번 → 두 번째가 `ErrConflict`. `End` 후에는 다시 `Start` 성공.
- `JoinRejectsSecondActiveHuddleForUser`: 사용자가 허들 A에 있을 때 B에 `Join` → `ErrConflict`. `Leave` 후 성공.
- `GetActiveForUserChannels`: 멤버인 채널의 허들만 나오고, 참여자는 `LeaveAt=0`인 사람만 나온다.
- `GetStaleParticipants`: `LastSeenAt < before`이고 `LeaveAt=0`인 사람만 나온다.
- `EndIsIdempotent`: 두 번째 `End`는 `false, nil`.

- [ ] **Step 3: 실패 확인**

Run: `cd platform/server && make start-docker && go test ./channels/store/sqlstore -run TestHuddleStore`
Expected: FAIL(컴파일 오류)

- [ ] **Step 4: 구현**

`safety_report.go`의 squirrel 쿼리 스타일을 따른다. 고유 인덱스 위반(`23505`)은 `store.NewErrConflict`로 바꾼다. 인터페이스를 추가한 뒤 `make store-layers store-mocks`로 생성 코드를 갱신한다.

- [ ] **Step 5: 통과 확인**

Run: `cd platform/server && go test ./channels/store/sqlstore -run TestHuddleStore && go build ./...`
Expected: PASS, 빌드 성공

- [ ] **Step 6: 커밋** `feat(huddle): 허들 모델과 저장소 추가`

---

### Task 3: Cloudflare SFU·TURN 클라이언트

**Files:**
- Create: `platform/server/channels/app/huddle_sfu.go`
- Test: `platform/server/channels/app/huddle_sfu_test.go`

**Interfaces:**
- Produces:
  ```go
  type huddleSFU interface {
      NewSession(ctx context.Context) (string, error)
      PublishTracks(ctx context.Context, sessionID string, offer model.SessionDescription, tracks []model.HuddleLocalTrack) (*model.HuddleSDPResponse, error)
      PullTracks(ctx context.Context, sessionID string, remote []cloudflareRemoteTrack) (*model.HuddleSDPResponse, error)
      Renegotiate(ctx context.Context, sessionID string, answer model.SessionDescription) error
      CloseTracks(ctx context.Context, sessionID string, mids []string, offer *model.SessionDescription, force bool) (*model.HuddleSDPResponse, error)
      ICEServers(ctx context.Context) ([]model.HuddleICEServer, error)
  }
  type cloudflareRemoteTrack struct{ SessionID, TrackName string }
  func newCloudflareSFU(baseURL string, s *model.ServiceSettings, client *http.Client) huddleSFU
  var cloudflareRealtimeBaseURL = "https://rtc.live.cloudflare.com/v1"
  ```
- `App`에 `huddleSFUFactory func() huddleSFU` 필드를 두고, 기본값은 현재 설정으로 `newCloudflareSFU`를 만든다. 테스트에서 가짜로 바꿔 끼운다.

- [ ] **Step 1: 실패하는 테스트 작성**

`httptest.Server`로 Cloudflare를 흉내 낸다.
- `TestCloudflareSFUNewSession`: `POST /apps/APPID/sessions/new`, 헤더 `Authorization: Bearer SECRET`, 응답 `{"sessionId":"S1"}` → `"S1"`.
- `TestCloudflareSFUPublish`: 본문이 `{"sessionDescription":{...},"tracks":[{"location":"local","mid":"0","trackName":"mic"}]}`인지 확인하고, 응답 answer를 그대로 돌려준다.
- `TestCloudflareSFUPull`: 본문 `tracks[].location == "remote"`, `sessionId`, `trackName`. 응답의 `requiresImmediateRenegotiation`과 트랙별 `mid`, `errorCode`가 `HuddleSDPResponse`로 옮겨진다.
- `TestCloudflareSFUErrorBody`: 200이어도 최상위 `errorCode`가 있으면 오류를 돌려준다.
- `TestCloudflareICEServersFiltersPort53`: TURN 응답에 `:53` URL이 있으면 빠진다. 요청 본문 `{"ttl":14400}`.

- [ ] **Step 2: 실패 확인**

Run: `cd platform/server && go test ./channels/app -run 'TestCloudflare' -count=1`
Expected: FAIL

- [ ] **Step 3: 구현**

`net/http`와 `encoding/json`만 쓴다. 요청 타임아웃은 10초다.

- [ ] **Step 4: 통과 확인**

Run: `cd platform/server && go test ./channels/app -run 'TestCloudflare' -count=1`
Expected: PASS

- [ ] **Step 5: 커밋** `feat(huddle): Cloudflare SFU 클라이언트 추가`

---

### Task 4: 허들 참여, 퇴장, 종료, 정리 작업

**Files:**
- Create: `platform/server/channels/app/huddle.go`
- Modify: `platform/server/channels/app/server.go` (`runHuddleSweeper` 등록)
- Modify: `platform/server/i18n/en.json`, `ko.json`
- Test: `platform/server/channels/app/huddle_test.go`

**Interfaces:**
- Consumes: Task 2 저장소와 모델, Task 3 `huddleSFU`.
- Produces:
  - `func (a *App) JoinHuddle(rctx request.CTX, userID, channelID string) (*model.HuddleJoinResponse, *model.AppError)`
  - `func (a *App) LeaveHuddle(rctx request.CTX, userID, huddleID string) *model.AppError`
  - `func (a *App) TouchHuddle(rctx request.CTX, userID, huddleID string) *model.AppError`
  - `func (a *App) GetMyHuddles(rctx request.CTX, userID string) ([]*model.HuddleWithParticipants, *model.AppError)`
  - `func runHuddleSweeper(s *Server)`

동작:
- 참여: 채널 읽기 권한을 확인한다(`SessionHasPermissionToChannel`, 아카이브된 채널 거부). 사용자가 다른 허들에 있으면 먼저 `LeaveHuddle`을 호출한다. 진행 중 허들이 없으면 `Start`하고, `ErrConflict`가 나면 진행 중 허들을 다시 읽는다. 새로 만든 경우에는 `PostTypeHuddle` 게시물(props `huddle_id`, 메시지는 i18n `app.huddle.post.started`)을 올리고 `SetPostId` 후 `huddle_started`를 보낸다. 참여 인원이 `HuddleMaxParticipants` 이상이면 403(`app.huddle.full`). `NewSession`과 `ICEServers` 호출 후 `Join`하고 `huddle_participant_joined`를 보낸다.
- 퇴장: 참여자의 트랙을 `CloseTracks(force=true)`로 닫고(실패해도 계속 진행) `Leave`한 뒤 `huddle_participant_left`를 보낸다. 남은 인원이 0이면 `End`하고, 게시물 props에 `end_at`, `participant_count`(누적 참여자 수)를 넣어 갱신한 뒤 `huddle_ended`를 보낸다.
- WebSocket 이벤트는 모두 채널 브로드캐스트(`ChannelId`)로 보낸다. 데이터: started는 `huddle`(JSON), joined·updated는 `participant`(JSON)와 `channel_id`, left는 `huddle_id`, `user_id`, `channel_id`, ended는 `huddle_id`, `channel_id`.
- 정리 작업: `model.CreateRecurringTask("Huddle Sweeper", ..., 15*time.Second)`. `GetStaleParticipants(now-45s, 100)`의 각 참여자에 `LeaveHuddle`. `EnableHuddles=false`면 아무것도 하지 않는다.

- [ ] **Step 1: 실패하는 테스트 작성** (가짜 `huddleSFU` 사용)
  - `TestJoinHuddleCreatesHuddleAndPost`: 첫 참여에서 허들 1개, `system_huddle` 게시물 1개, 응답에 ICE 서버와 참여자 1명.
  - `TestJoinHuddleConcurrentStart`: 같은 채널에 두 사용자가 고루틴으로 동시에 `JoinHuddle` → 허들 id가 같고 게시물은 1개.
  - `TestJoinHuddleLeavesPreviousHuddle`: A 채널 허들에 혼자 있다가 B 채널 허들에 참여 → A 허들 `EndAt > 0`.
  - `TestJoinHuddleRejectsNonMember`: 채널 멤버가 아니면 403.
  - `TestJoinHuddleFull`: `HuddleMaxParticipants=1`에서 두 번째 사람은 403.
  - `TestLeaveHuddleEndsWhenEmpty`: 마지막 사람이 나가면 `EndAt > 0`, 게시물 props `end_at` 존재.
  - `TestHuddleSweeperRemovesStaleParticipants`: `LastSeenAt`을 50초 전으로 만든 참여자를 정리 함수 한 번 실행으로 내보낸다.
  - `TestJoinHuddleDisabled`: `EnableHuddles=false`면 501(`app.huddle.disabled`).

- [ ] **Step 2: 실패 확인**

Run: `cd platform/server && go test ./channels/app -run 'TestJoinHuddle|TestLeaveHuddle|TestHuddleSweeper' -count=1`
Expected: FAIL

- [ ] **Step 3: 구현** (위 동작대로. 정리 함수는 테스트에서 부를 수 있게 `func (a *App) sweepHuddles(rctx request.CTX, now int64)`로 분리한다)

- [ ] **Step 4: 통과 확인** (Step 2 명령) Expected: PASS

- [ ] **Step 5: 커밋** `feat(huddle): 허들 참여와 종료 처리 추가`

---

### Task 5: 트랙 publish, subscribe, renegotiate, close, 내 상태

**Files:**
- Modify: `platform/server/channels/app/huddle.go`
- Test: `platform/server/channels/app/huddle_tracks_test.go`

**Interfaces:**
- Consumes: Task 4 참여 상태, Task 3 `huddleSFU`.
- Produces:
  - `func (a *App) PublishHuddleTracks(rctx request.CTX, userID, huddleID string, req *model.HuddlePublishRequest) (*model.HuddleSDPResponse, *model.AppError)`
  - `func (a *App) SubscribeHuddleTracks(rctx request.CTX, userID, huddleID string, req *model.HuddleSubscribeRequest) (*model.HuddleSDPResponse, *model.AppError)`
  - `func (a *App) RenegotiateHuddle(rctx request.CTX, userID, huddleID string, answer model.SessionDescription) *model.AppError`
  - `func (a *App) CloseHuddleTracks(rctx request.CTX, userID, huddleID string, req *model.HuddleCloseRequest) (*model.HuddleSDPResponse, *model.AppError)`
  - `func (a *App) PatchHuddleMe(rctx request.CTX, userID, huddleID string, patch *model.HuddleParticipantPatch) *model.AppError`

규칙:
- 모든 요청에서 요청자가 그 허들의 진행 중 참여자이고 채널 읽기 권한이 있는지 확인한다. 아니면 403.
- 트랙 이름은 `mic`만 허용한다(1단계). 그 외는 400.
- publish가 성공하면 해당 트랙을 `Tracks[name]=true`로 저장하고 `huddle_participant_updated`를 보낸다. close가 성공하면 false로 바꾸고 같은 이벤트를 보낸다.
- subscribe는 `UserId`마다 같은 허들의 진행 중 참여자이고 그 트랙이 공개돼 있어야 한다. 아니면 그 항목만 `Error: "not_published"`로 돌려주고 Cloudflare에는 보내지 않는다. 결과의 `UserId`와 `TrackName`을 채워서 돌려준다.
- 사용자별 변경은 프로세스 안 잠금(`sync.Map`에 `*sync.Mutex`)으로 한 번에 하나만 처리한다. 코드 주석: `// shortcut: 인스턴스 하나 기준 잠금, 서버를 여러 대로 늘리면 DB 잠금으로 바꾼다`.
- `PatchHuddleMe`는 `Muted`만 바꾸고 `huddle_participant_updated`를 보낸다.

- [ ] **Step 1: 실패하는 테스트 작성**
  - `TestPublishHuddleTracksMarksTrack`: publish 후 `Tracks["mic"] == true`, 가짜 SFU가 받은 세션 id가 그 참여자의 것.
  - `TestSubscribeHuddleTracksMapsUserToSession`: B를 구독하면 가짜 SFU가 B의 세션 id를 받는다.
  - `TestSubscribeRejectsOtherHuddle`: 다른 허들의 사용자를 요청하면 `Error == "not_published"`이고 SFU 호출이 없다.
  - `TestHuddleOpsRequireChannelMembership`: 참여 후 채널에서 제거된 사용자의 publish, subscribe, renegotiate는 403.
  - `TestPublishRejectsUnknownTrackName`: `camera`는 400.
  - `TestPatchHuddleMeMuted`: `Muted` 저장.

- [ ] **Step 2: 실패 확인**

Run: `cd platform/server && go test ./channels/app -run 'TestPublishHuddle|TestSubscribe|TestHuddleOps|TestPublishRejects|TestPatchHuddleMe' -count=1`
Expected: FAIL

- [ ] **Step 3: 구현**

- [ ] **Step 4: 통과 확인** (Step 2 명령) Expected: PASS

- [ ] **Step 5: 커밋** `feat(huddle): 허들 트랙 송수신 API 처리 추가`

---

### Task 6: REST 경로

**Files:**
- Create: `platform/server/channels/api4/huddle.go`
- Modify: `platform/server/channels/api4/api.go` (`api.InitHuddles()`)
- Test: `platform/server/channels/api4/huddle_test.go`

**Interfaces:**
- Consumes: Task 4·5의 App 메서드.
- Produces (모두 `APISessionRequired`, 응답 헤더 `Cache-Control: no-store`, `EnableHuddles=false`면 404):

| 메서드와 경로 | App 메서드 | 응답 |
|---|---|---|
| `POST /api/v4/channels/{channel_id}/huddle/join` | `JoinHuddle` | `HuddleJoinResponse` |
| `GET /api/v4/users/me/huddles` | `GetMyHuddles` | `[]HuddleWithParticipants` |
| `POST /api/v4/huddles/{huddle_id}/publish` | `PublishHuddleTracks` | `HuddleSDPResponse` |
| `POST /api/v4/huddles/{huddle_id}/subscribe` | `SubscribeHuddleTracks` | `HuddleSDPResponse` |
| `PUT /api/v4/huddles/{huddle_id}/renegotiate` | `RenegotiateHuddle` (본문 `{"session_description":{...}}`) | `StatusOK` |
| `PUT /api/v4/huddles/{huddle_id}/tracks/close` | `CloseHuddleTracks` | `HuddleSDPResponse` |
| `PUT /api/v4/huddles/{huddle_id}/me` | `PatchHuddleMe` | `StatusOK` |
| `POST /api/v4/huddles/{huddle_id}/heartbeat` | `TouchHuddle` | `StatusOK` |
| `POST /api/v4/huddles/{huddle_id}/leave` | `LeaveHuddle` | `StatusOK` |

본문은 `safetyInput`처럼 `MaxBytesReader`(SDP가 있으므로 256KiB)와 `DisallowUnknownFields`로 읽는다.

- [ ] **Step 1: 실패하는 테스트 작성**

`TestHuddleAPI`(가짜 SFU 주입):
- 기능이 꺼져 있으면 join이 404.
- 켜고 BasicUser가 join → 200. 다른 팀 사용자가 같은 채널 join → 403.
- `GET /users/me/huddles`에 그 허들이 나온다.
- 본문에 모르는 필드가 있으면 400.
- leave 후 `GET /users/me/huddles`가 빈 배열.

- [ ] **Step 2: 실패 확인**

Run: `cd platform/server && go test ./channels/api4 -run TestHuddleAPI -count=1`
Expected: FAIL

- [ ] **Step 3: 구현**

- [ ] **Step 4: 통과 확인** (Step 2 명령) Expected: PASS

- [ ] **Step 5: 커밋** `feat(huddle): 허들 REST API 추가`

---

### Task 7: webapp 타입, Client4, 상태, WebSocket 처리

**Files:**
- Create: `platform/webapp/platform/types/src/huddles.ts`
- Modify: `platform/webapp/platform/client/src/client4.ts`, `websocket_events.ts`
- Create: `platform/webapp/channels/src/reducers/views/huddles.ts` (+ `views/index.ts` 등록)
- Create: `platform/webapp/channels/src/actions/huddles.ts`
- Create: `platform/webapp/channels/src/selectors/huddles.ts`
- Modify: `platform/webapp/channels/src/actions/websocket_actions.ts` (`handleEvent`에 다섯 이벤트, 재연결 시 `fetchMyHuddles`)
- Test: `platform/webapp/channels/src/reducers/views/huddles.test.ts`

**Interfaces:**
- Produces (types): 서버 모델과 같은 snake_case 필드의 `Huddle`, `HuddleParticipant`, `HuddleWithParticipants`, `SessionDescription`, `HuddleJoinResponse`, `HuddleSDPResponse`, `HuddleTrackResult`.
- Produces (Client4): `joinHuddle(channelId)`, `getMyHuddles()`, `publishHuddleTracks(huddleId, body)`, `subscribeHuddleTracks(huddleId, body)`, `renegotiateHuddle(huddleId, sessionDescription)`, `closeHuddleTracks(huddleId, body)`, `patchHuddleMe(huddleId, {muted})`, `huddleHeartbeat(huddleId)`, `leaveHuddle(huddleId)`.
- Produces (state `views.huddles`): `{byChannel: Record<channelId, Huddle>; participants: Record<huddleId, Record<userId, HuddleParticipant>>; mine: {huddleId: string; channelId: string} | null}`.
- Produces (actions): `fetchMyHuddles()`, `receivedHuddleStarted(huddle)`, `receivedHuddleEnded(huddleId, channelId)`, `receivedHuddleParticipant(participant, channelId)`, `removedHuddleParticipant(huddleId, userId)`, `setMyHuddle(mine | null)`.
- Produces (selectors): `getHuddleForChannel(state, channelId)`, `getHuddleParticipants(state, huddleId): HuddleParticipant[]`(JoinAt 오름차순), `getMyHuddle(state)`, `isHuddlesEnabled(state)`(클라이언트 설정 `EnableHuddles === 'true'`).

- [ ] **Step 1: 실패하는 reducer 테스트 작성**
  - started → `byChannel[channelId]` 설정. ended → 그 채널 항목, 참여자, 같은 허들이면 `mine`까지 지워진다.
  - joined 두 번(같은 user) → 참여자 1명이고 최신 값으로 바뀐다.
  - left → 그 참여자만 빠진다.
  - `fetchMyHuddles` 결과 → 기존 상태를 통째로 바꾼다(재연결 시 어긋남 정리).

- [ ] **Step 2: 실패 확인**

Run: `cd platform/webapp/channels && npm test -- huddles.test.ts`
Expected: FAIL

- [ ] **Step 3: 구현** (`safety_reports.ts` 액션 스타일, 기존 `views/*` reducer 스타일을 따른다)

- [ ] **Step 4: 통과와 타입 확인**

Run: `cd platform/webapp/channels && npm test -- huddles.test.ts && npm run check-types`
Expected: PASS, 타입 오류 없음

- [ ] **Step 5: 커밋** `feat(huddle): 웹 허들 상태와 이벤트 처리 추가`

---

### Task 8: 미디어 모듈

**Files:**
- Create: `platform/webapp/channels/src/components/huddle/media.ts`
- Create: `platform/webapp/channels/src/components/huddle/level_meter.ts`
- Test: `platform/webapp/channels/src/components/huddle/media.test.ts`

**Interfaces:**
- Consumes: Task 7 Client4 메서드(생성자에 주입).
- Produces:
  ```ts
  type HuddleApi = Pick<Client4Type, 'publishHuddleTracks' | 'subscribeHuddleTracks' | 'renegotiateHuddle' | 'closeHuddleTracks'>;
  class HuddleMedia {
      constructor(api: HuddleApi, huddleId: string, iceServers: RTCIceServer[], createPeer?: (c: RTCConfiguration) => RTCPeerConnection);
      publishMic(stream: MediaStream): Promise<void>;
      subscribe(userId: string): Promise<void>;     // 그 사람의 'mic'
      unsubscribe(userId: string): Promise<void>;
      setMuted(muted: boolean): void;               // track.enabled만 바꾼다
      onRemoteTrack(cb: (userId: string, track: MediaStreamTrack) => void): void;
      onConnectionFailed(cb: () => void): void;
      close(): void;
  }
  function createLevelMeter(track: MediaStreamTrack): {level(): number; stop(): void}; // 0~1, AnalyserNode RMS
  ```

동작:
- 모든 SDP 작업은 내부 `enqueue(fn)` 직렬 큐로 한 번에 하나씩 처리한다.
- publish: `addTransceiver(track, {direction: 'sendonly'})` → offer → ICE 수집 완료 대기 → 서버 publish → answer 적용.
- subscribe: 서버 subscribe → `mid → userId` 매핑을 먼저 저장 → SFU offer 적용 → answer 생성 → ICE 수집 완료 대기 → 서버 renegotiate.
- `track` 이벤트에서 `event.transceiver.mid`로 userId를 찾아 콜백을 부른다.
- `connectionState === 'failed'`이면 `onConnectionFailed`를 부른다.

- [ ] **Step 1: 실패하는 테스트 작성** (가짜 `RTCPeerConnection`과 가짜 API)
  - `serializes operations`: `subscribe('a')`와 `subscribe('b')`를 동시에 부르면 두 번째 `subscribeHuddleTracks`는 첫 번째 `renegotiateHuddle`이 끝난 뒤에 호출된다.
  - `maps mid to user`: 서버가 `{mid:'1', user_id:'a'}`를 돌려준 뒤 mid `1`의 track 이벤트가 오면 콜백이 `('a', track)`으로 불린다.
  - `skips failed track`: 결과에 `error`가 있으면 그 사용자는 매핑하지 않는다.
  - `setMuted toggles enabled`: 보내는 트랙의 `enabled`가 바뀐다.

- [ ] **Step 2: 실패 확인**

Run: `cd platform/webapp/channels && npm test -- components/huddle/media.test.ts`
Expected: FAIL

- [ ] **Step 3: 구현**

- [ ] **Step 4: 통과 확인** (Step 2 명령) Expected: PASS

- [ ] **Step 5: 커밋** `feat(huddle): 허들 WebRTC 미디어 모듈 추가`

---

### Task 9: 화면(헤더 버튼, 사이드바 표시, 허들 바, 허들 게시물)

**Files:**
- Create: `platform/webapp/channels/src/components/huddle/huddle_controller.tsx` (참여 흐름, 하트비트, 효과음, 재연결)
- Create: `platform/webapp/channels/src/components/huddle/huddle_header_button.tsx`
- Create: `platform/webapp/channels/src/components/huddle/sidebar_huddle_indicator.tsx`
- Create: `platform/webapp/channels/src/components/huddle/huddle_bar.tsx`, `huddle_bar.scss`
- Create: `platform/webapp/channels/src/components/huddle/huddle_post.tsx`
- Create: `platform/webapp/channels/src/components/huddle/sounds.ts`
- Modify: `channel_header/channel_header.tsx` (`channel-header__icons` 안 `pinnedButton` 뒤), `sidebar/sidebar_channel/sidebar_channel.tsx`, `sidebar/sidebar.tsx` (`SidebarList` 뒤 `<HuddleBar/>`), `post_markdown/system_message_helpers.tsx` (`systemMessageRenderers`에 `system_huddle`), `packages/redux/src/constants/posts.ts` (`HUDDLE: 'system_huddle'`)
- Modify: `channels/src/i18n/en.json`, `ko.json`
- Test: `components/huddle/huddle_bar.test.tsx`, `components/huddle/huddle_header_button.test.tsx`

**Interfaces:**
- Consumes: Task 7 상태·액션·선택자, Task 8 `HuddleMedia`, `createLevelMeter`.
- Produces: `useHuddleController(): {join(channelId): Promise<void>; leave(): Promise<void>; toggleMute(): void; muted: boolean; speaking: Record<userId, boolean>}`. 컨트롤러는 앱에 하나만 있다(허들 바가 소유하고 버튼은 같은 인스턴스를 context로 쓴다).

동작:
- 참여: `getUserMedia({audio: {echoCancellation: true, noiseSuppression: true, autoGainControl: true}})` → `joinHuddle` → `HuddleMedia` 생성 → `publishMic` → 이미 `mic`이 공개된 참여자를 모두 `subscribe` → 하트비트를 15초마다 보낸다. 마이크 권한이 거부되면 참여하지 않고 안내 문구를 보여 준다.
- 다른 사람의 `huddle_participant_updated`에서 `tracks.mic`가 true가 되면 subscribe, `huddle_participant_left`면 unsubscribe.
- 받은 트랙마다 `<audio autoplay>`(화면에 보이지 않음)에 연결하고 `createLevelMeter`로 150ms마다 레벨을 읽는다. 0.04를 넘으면 말하는 중으로 본다.
- 효과음: 내가 들어감, 다른 사람이 들어옴·나감. `sounds.ts`에서 Web Audio 오실레이터로 짧은 톤을 만든다(음원 파일을 추가하지 않는다).
- 연결 실패 시 한 번 자동으로 다시 참여한다. 두 번째도 실패하면 허들 바에 "연결 끊김, 다시 참여" 버튼을 보여 준다.
- 창을 닫을 때(`pagehide`) `navigator.sendBeacon`으로 leave를 보낸다. 실패하면 정리 작업이 처리한다.
- 헤더 버튼: 허들이 없으면 "허들 시작", 있으면 참여자 수와 "참여", 내가 그 허들에 있으면 활성 상태. `isHuddlesEnabled`가 false면 그리지 않는다.
- 사이드바: 진행 중 허들이 있는 채널 이름 옆에 헤드폰 아이콘을 둔다.
- 허들 바: 채널 이름, 참여자 아바타(말하는 사람은 초록 테두리, 음소거는 아이콘), 음소거·나가기·스레드 열기 버튼.
- 허들 게시물: 진행 중이면 참여자 아바타와 "참여" 버튼, 끝났으면 "허들 종료 · N명 · M분".

- [ ] **Step 1: 실패하는 테스트 작성**
  - `huddle_header_button.test.tsx`: 기능이 꺼져 있으면 렌더링 안 됨. 허들 없음 → 라벨 "Start huddle". 참여자 2명 → "Join (2)". 클릭하면 `join(channelId)` 호출.
  - `huddle_bar.test.tsx`: `mine`이 없으면 렌더링 안 됨. 참여자 둘, `speaking[a]=true`면 a에만 speaking 클래스. 음소거 버튼 클릭 → `toggleMute` 호출. 나가기 → `leave` 호출.

- [ ] **Step 2: 실패 확인**

Run: `cd platform/webapp/channels && npm test -- components/huddle`
Expected: FAIL

- [ ] **Step 3: 구현**

- [ ] **Step 4: 통과와 타입·i18n 확인**

Run: `cd platform/webapp/channels && npm test -- components/huddle && npm run check-types && npm test -- i18n.test.ts`
Expected: PASS

- [ ] **Step 5: 커밋** `feat(huddle): 허들 버튼과 허들 바 화면 추가`

---

### Task 10: 실제 환경 수동 확인

자동 테스트로 확인할 수 없는 미디어 동작을 확인한다. 코드 변경은 이 단계에서 발견한 버그 수정만 한다.

- [ ] **Step 1: 로컬 서버에 테스트용 Cloudflare 값 넣기**

사용자에게 Cloudflare Realtime SFU 앱과 TURN 키 발급을 부탁한다(대시보드 작업). 받은 값은 로컬 `config.json`이나 `ORLU_SERVICESETTINGS_*` 환경변수에만 넣고 커밋하지 않는다. `EnableHuddles=true`.

- [ ] **Step 2: 세 클라이언트로 확인**

Chrome 두 창(다른 계정)과 데스크톱 앱 하나로 같은 채널 허들에 들어간다. 확인 항목:
- 서로 소리가 들리고, 말하는 사람 테두리가 켜진다.
- 음소거하면 상대 쪽에서 아이콘이 바뀌고 소리가 끊긴다.
- 사이드바 아이콘과 헤더 참여자 수가 바로 바뀐다.
- 허들 게시물 스레드에 쓴 글이 모두에게 보인다.
- 한 창을 그냥 닫으면 45초 안에 목록에서 빠진다.
- 모두 나가면 게시물이 "허들 종료"로 바뀐다.
- Safari 한 창으로 한 번 더 들어가 소리를 확인한다.

- [ ] **Step 3: TURN 경로 확인**

개발자 도구에서 `RTCPeerConnection` 설정에 `iceTransportPolicy: 'relay'`를 임시로 넣어 TURN만으로 연결되는지 확인한다. 확인 후 되돌린다.

- [ ] **Step 4: 서버 재시작 중 통화 유지 확인**

허들 중에 로컬 서버를 재시작해도 소리가 이어지고, 재시작 뒤 하트비트가 다시 성공하는지 본다.

- [ ] **Step 5: PR 생성**

`feat(huddle): 채널 음성 허들 추가` 제목으로 PR을 만든다. 본문에 기능이 기본으로 꺼져 있다는 점, 켜려면 Railway에 넣어야 할 변수 이름 6개, 수동 확인 결과를 적는다. Railway 변수 설정과 기능 켜기는 사용자 확인 후에 한다.
