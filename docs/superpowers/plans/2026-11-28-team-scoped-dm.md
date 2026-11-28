# 팀스페이스별 개인 메시지 분리 구현 계획

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 1:1·그룹 메시지와 "나와의 대화"를 팀 단위 방으로 바꿔, 한 팀의 개인 메시지가 다른 팀 어디에도 보이지 않게 한다.

**Architecture:** 서버가 D/G 채널의 `Channels.TeamId`에 팀을 저장하고(봇 DM만 `''`), 팀 단위로 찾고 만든다. 기존 팀 조회(`TeamId = 팀 OR ''`)가 검색·목록을 자동으로 가른다. 웹·모바일은 "이름으로 DM 찾기"를 "이름 + 팀"으로 바꾸고, PR #26/#27의 팀 멤버 기반 필터를 `team_id` 필터로 바꾼다. 팀을 떠난 멤버가 있는 팀 DM은 기존 "restricted DM"(읽기 전용) 장치를 재사용한다.

**Tech Stack:** Go(Mattermost 서버, squirrel, testify), TypeScript/React/Redux(웹), React Native + WatermelonDB(모바일), Go MCP 서버.

**Spec:** `docs/superpowers/specs/2026-11-28-team-scoped-dm-design.md`

## Global Constraints

- 사람끼리의 DM·GM·"나와의 대화"는 `TeamId = 팀 id`, 참여자 중 봇이 있는 DM은 `TeamId = ''`.
- DM 이름 규칙(`model.GetDMNameFromIds`, `model.GetGroupNameFromUserIds`)과 `UNIQUE(name, teamid)` 인덱스는 바꾸지 않는다.
- 사람끼리의 DM·GM은 **정확히 그 팀**으로만 찾는다(`TeamId = 팀`). `getByName`의 `TeamId = 팀 OR ''`를 DM 조회에 쓰지 않는다.
- 팀 미지정 시 팀 결정 규칙: 참여자(봇 제외)가 모두 속한, 삭제되지 않은 팀 중 `Teams.CreateAt`이 가장 이른 팀. 공통 팀이 없으면 `RestrictDirectMessage=team`일 때 기존처럼 403, 그 외에는 요청자(creator)가 속한 팀 중 가장 이른 팀, 그것도 없으면 `''`. "나와의 대화"는 본인의 가장 이른 팀.
- 팀 DM(`TeamId != ''`)은 봇이 아닌 멤버 중 하나라도 그 팀의 활성 멤버가 아니면 읽기 전용(설정값과 무관).
- `POST /api/v4/channels/direct`, `/channels/group`은 선택 쿼리 파라미터 `team_id`를 받는다. 요청 본문은 그대로.
- SQL 마이그레이션 파일로 전체 테이블 갱신 금지. 기존 데이터 이관은 `app/migrations.go`의 앱 마이그레이션으로 1회.
- 커밋: Conventional Commits, type/scope 영어, 요약·본문 한국어, AI 언급 금지, 작성자 `builder-shin <root.jwshin@gmail.com>`.
- 새 서버 오류 문자열은 `server/i18n/en.json`과 `server/i18n/ko.json`에 id 정렬 위치로 추가. 웹 문구는 `webapp/channels/src/i18n/en.json`, `ko.json`, 모바일 문구는 `mobile/assets/base/i18n/en.json`, `ko.json`.

## Review Focus

1. **같은 두 사람이 두 팀에 함께 속한 경우**: 팀 A에서 보낸 DM이 팀 B의 사이드바, 빠른 전환, 검색, 팀 배지, `/messages/@user` 이동에서 안 보여야 한다. → Task 2, 4, 10, 11, 14 테스트.
2. **봇 DM**: 시스템 봇·플러그인 봇 DM은 모든 팀에서 계속 보여야 하고 `team_id`를 넘겨도 `''`로 만들어져야 한다. → Task 2 `TestGetOrCreateDirectChannelInTeam/bot_dm_is_teamless`, Task 10 `keeps teamless bot DM in every team`.
3. **구버전 클라이언트**(`team_id` 없이 생성): 가장 이른 공통 팀에 만들어지고, 이미 있으면 그 방을 돌려줘야 한다(중복 생성 금지). → Task 3 `TestCreateDirectChannel/without_team_id_uses_earliest_common_team`.
4. **팀을 떠난 뒤 다시 들어온 경우**: 떠나 있는 동안 읽기 전용, 다시 들어오면 쓰기 가능. → Task 5 `TestCheckIfChannelIsRestrictedDM/team_dm_member_left_then_rejoined`.
5. **이관 중 충돌**: 같은 이름의 팀 DM이 이미 있는 상태에서 `''` DM을 그 팀으로 옮기려 하면 실패 없이 건너뛰고 로그를 남겨야 한다. → Task 7 `TestTeamScopedDMsMigration/skips_on_conflict`.

## 실행 준비

- 서버 테스트는 Postgres가 필요하다. 처음 한 번 `cd platform/server && make start-docker`. 테스트는 `cd platform/server && go test ./channels/<pkg> -run <Test> -count=1`.
- 웹 테스트: `cd platform/webapp/channels && npx jest <path> -t "<name>"`.
- 모바일 테스트: `cd mobile && npx jest <path> -t "<name>"`.
- 브랜치: PR1은 `feat/team-scoped-dm-channels`(이미 설계 문서 커밋 있음), PR2는 PR1 머지 후 main에서 `feat/mobile-team-scoped-dm-channels`.

---

## PR1: 서버 + 웹 + MCP

### Task 1: 모델·스토어 — 팀이 붙은 DM 저장과 정확한 팀 조회

**Files:**
- Modify: `platform/server/public/model/channel.go` (ChannelOption 근처 `:315`)
- Modify: `platform/server/public/model/client4.go:2922-2940`
- Modify: `platform/server/channels/store/sqlstore/channel_store.go:718-735` (`SaveDirectChannel`)
- Modify: `platform/server/channels/store/store.go` (ChannelStore 인터페이스)
- Regenerate: `platform/server/channels/store/{retrylayer,timerlayer,searchlayer?}`, `storetest/mocks` (`make store-layers store-mocks`)
- Test: `platform/server/channels/store/storetest/channel_store.go`, `platform/server/public/model/channel_test.go`

**Interfaces:**
- Produces:
  - `func WithTeamID(teamID string) ChannelOption` — `channel.TeamId = teamID`.
  - `func (c *Client4) CreateDirectChannelInTeam(ctx context.Context, teamID, userId1, userId2 string) (*Channel, *Response, error)` — `POST /channels/direct?team_id=<teamID>`.
  - `func (c *Client4) CreateGroupChannelInTeam(ctx context.Context, teamID string, userIds []string) (*Channel, *Response, error)` — `POST /channels/group?team_id=<teamID>`.
  - `ChannelStore.GetDirectOrGroupByName(teamID, name string) (*model.Channel, error)` — `Name = name AND TeamId = teamID AND Type IN ('D','G') AND DeleteAt = 0`, 없으면 `*store.ErrNotFound`.
  - `SaveDirectChannel`은 `directChannel.TeamId`를 그대로 저장한다(`''` 강제 삭제).

- [ ] **Step 1: 실패 테스트 작성** — storetest에 `testGetDirectOrGroupByName`(등록: `t.Run("GetDirectOrGroupByName", ...)`):
  - 같은 두 사용자로 `CreateDirectChannel(rctx, u1, u2, model.WithTeamID(teamA))`, `(…, model.WithTeamID(teamB))` 두 번 저장 → 둘 다 성공, `Id`가 다름.
  - `GetDirectOrGroupByName(teamA, name).Id == chA.Id`, `(teamB, name).Id == chB.Id`.
  - `GetDirectOrGroupByName("", name)` → `ErrNotFound`.
  - `''` 팀 DM(옵션 없음)을 따로 만든 뒤 `GetDirectOrGroupByName(teamA, name)`은 여전히 `chA`.
- [ ] **Step 2: 실행해 실패 확인** — `go test ./channels/store/sqlstore -run TestChannelStore/GetDirectOrGroupByName -count=1` → 컴파일 실패(메서드 없음).
- [ ] **Step 3: 구현** — `WithTeamID`, `SaveDirectChannel`에서 `directChannel.TeamId = ""` 줄 삭제, `GetDirectOrGroupByName` 추가, Client4 두 함수 추가(기존 `CreateDirectChannel`/`CreateGroupChannel`은 그대로). `make store-layers store-mocks` 실행.
- [ ] **Step 4: 통과 확인** — 같은 명령 PASS. `go build ./...` 통과.
- [ ] **Step 5: 커밋** — `feat(server): DM 채널에 팀을 저장하고 팀으로 조회`

### Task 2: 앱 — 팀 단위 DM·GM 생성과 조회, 팀 결정 규칙

**Files:**
- Modify: `platform/server/channels/app/channel.go` (`GetOrCreateDirectChannel :405`, `getOrCreateDirectChannelWithUser :458`, `createDirectChannel :498`, `createDirectChannelWithUser :531`, `CreateGroupChannel :601`, `createGroupChannel :626`, `GetGroupChannel :781`, `getDirectChannel :4270`, `Server.getDirectChannel :4541`)
- Modify: `platform/server/i18n/en.json`, `ko.json`
- Test: `platform/server/channels/app/channel_test.go`

**Interfaces:**
- Consumes: Task 1의 `WithTeamID`, `GetDirectOrGroupByName`.
- Produces:
  - `func (a *App) ResolveDirectChannelTeamID(rctx request.CTX, creatorID string, userIDs []string) (string, *model.AppError)` — Global Constraints의 팀 결정 규칙. 참여자 중 봇이 있으면 `""`.
  - `func (a *App) GetOrCreateDirectChannelInTeam(rctx request.CTX, teamID, userID, otherUserID string, channelOptions ...model.ChannelOption) (*model.Channel, *model.AppError)`
  - `func (a *App) CreateGroupChannelInTeam(rctx request.CTX, teamID string, userIDs []string, creatorID string, channelOptions ...model.ChannelOption) (*model.Channel, *model.AppError)`
  - `func (a *App) GetGroupChannelInTeam(rctx request.CTX, teamID string, userIDs []string) (*model.Channel, *model.AppError)`
  - 기존 `GetOrCreateDirectChannel`, `CreateGroupChannel`, `GetGroupChannel`은 시그니처 유지, 내부에서 `ResolveDirectChannelTeamID` 후 `...InTeam` 호출. (22개 호출부는 바꾸지 않는다.)
  - `getDirectChannel(rctx, teamID, userID, otherUserID string)` — `teamID == ""`이면 `GetByName("", name)` 결과 중 `TeamId == ""`인 것만, 아니면 `GetDirectOrGroupByName(teamID, name)`.
  - `...InTeam` 공통 규칙: 참여자 중 봇이 있으면 `teamID`를 무시하고 `""`. `teamID != ""`이면 봇이 아닌 모든 참여자가 팀의 활성 멤버(`TeamMembers.DeleteAt = 0`)여야 하며 아니면 403 `api.channel.create_channel.direct_channel.team_member.app_error`(en: "All participants must be members of this team.", ko: "모든 참여자가 이 팀의 멤버여야 합니다.").

- [ ] **Step 1: 실패 테스트 작성** — `TestGetOrCreateDirectChannelInTeam` 하위 테스트:
  - `separate_channel_per_team`: user1·user2를 team1, team2에 모두 넣고 각 팀으로 생성 → `ch1.TeamId == team1.Id`, `ch2.TeamId == team2.Id`, `ch1.Id != ch2.Id`; 같은 팀으로 다시 호출하면 같은 `Id`.
  - `bot_dm_is_teamless`: 봇과 team1로 생성 → `TeamId == ""`.
  - `rejects_non_member`: team2에 없는 user3와 team2로 생성 → 403, id `api.channel.create_channel.direct_channel.team_member.app_error`.
  - `self_dm_per_team`: user1, user1로 team1·team2 → 서로 다른 채널.
  - `TestResolveDirectChannelTeamID`: 공통 팀 두 개(CreateAt 이른 쪽 team1) → team1; 삭제된 팀은 제외; 봇 포함 → `""`; 공통 팀 없음 + `RestrictDirectMessage=team` → 403; 공통 팀 없음 + `any` → creator의 가장 이른 팀.
  - `TestCreateGroupChannelInTeam/separate_channel_per_team`: 3명 GM을 team1, team2로 → 다른 채널, `GetGroupChannelInTeam(team2, ids).Id == gm2.Id`.
  - `TestGetOrCreateDirectChannel/legacy_signature_uses_earliest_common_team`: 시그니처 그대로 호출 → `TeamId == team1.Id`.
- [ ] **Step 2: 실패 확인** — `go test ./channels/app -run 'TestGetOrCreateDirectChannelInTeam|TestResolveDirectChannelTeamID|TestCreateGroupChannelInTeam|TestGetOrCreateDirectChannel' -count=1` → 컴파일 실패.
- [ ] **Step 3: 구현** — 위 Interfaces대로. GM 생성은 `Store().Channel().Save(rctx, group, max, append(opts, model.WithTeamID(teamID))...)`. `Save`의 팀 채널 수 제한(`MaxChannelsPerTeam`)이 GM을 세지 않는지 확인하고, 센다면 D/G는 제한에서 빼는 테스트를 추가해 고친다. `getOrCreateDirectChannelWithUser`(봇 전용 호출부 `bot.go:152`)는 `""`로 조회·생성.
- [ ] **Step 4: 통과 확인** — 같은 명령 PASS, 기존 `go test ./channels/app -run 'Channel' -count=1`도 PASS.
- [ ] **Step 5: 커밋** — `feat(server): 개인 메시지를 팀 단위로 만들고 찾기`

### Task 3: API·팀을 아는 호출부 — `team_id` 전달

**Files:**
- Modify: `platform/server/channels/api4/channel.go` (`createDirectChannel :795`, `createGroupChannel :928`)
- Modify: `platform/server/channels/app/webhook.go:1048`, `app/slashcommands/command_msg.go:77-85`, `command_groupmsg.go:112-118`, `command_loadtest.go:443`, `app/post.go:2350`
- Test: `platform/server/channels/api4/channel_test.go`, `app/slashcommands/command_msg_test.go`

**Interfaces:**
- Consumes: Task 2의 `...InTeam` 함수.
- Produces: API가 `r.URL.Query().Get("team_id")`를 받아, 값이 있으면 `model.IsValidId` 검사 후 요청자 세션이 그 팀에 `PermissionViewTeam`이 있는지 확인(없으면 403)하고 `...InTeam` 호출. 없으면 기존 함수 호출.

- [ ] **Step 1: 실패 테스트** — `TestCreateDirectChannel/with_team_id_creates_team_scoped_channel`(`CreateDirectChannelInTeam`으로 두 팀 → 다른 `Id`, 각 `TeamId`), `/with_team_id_not_member_forbidden`(403), `/without_team_id_uses_earliest_common_team`(두 번 호출해도 같은 `Id`), `TestCreateGroupChannel/with_team_id`. `TestMsgCommand/uses_current_team`: team2에서 `/msg @user` → 생성된 채널 `TeamId == team2.Id`.
- [ ] **Step 2: 실패 확인** — `go test ./channels/api4 -run 'TestCreateDirectChannel|TestCreateGroupChannel' -count=1`, `go test ./channels/app/slashcommands -run TestMsgCommand -count=1`.
- [ ] **Step 3: 구현** — 핸들러와 팀을 아는 호출부 5곳을 `...InTeam`으로.
- [ ] **Step 4: 통과 확인** — 같은 명령 PASS.
- [ ] **Step 5: 커밋** — `feat(api): 개인 메시지 생성 API에 team_id 추가`

### Task 4: 사이드바·안 읽은 수·권한·내보내기에서 팀 DM 처리

**Files:**
- Modify: `platform/server/channels/store/sqlstore/channel_store_categories.go:399-450` (`getOrphanedSidebarChannels`)
- Modify: `platform/server/channels/store/sqlstore/channel_store.go:2381` (`GetDirectMessagesWithUnreadAndMentions`), `app/channel.go:3672` (`MarkAllDirectAndGroupMessagesViewed`), `api4/channel.go:891`
- Modify: `platform/server/channels/app/authorization.go:135,219,350`
- Modify: `platform/server/channels/store/sqlstore/compliance_store.go:277`, `post_store.go:636`
- Test: `storetest/channel_store_categories.go`, `storetest/channel_store.go`, `storetest/compliance_store.go`, `app/authorization_test.go`

**Interfaces:**
- Produces:
  - 사이드바 DM 필터: D/G는 `Channels.TeamId IN (teamId, '')`인 것만.
  - `GetDirectMessagesWithUnreadAndMentions(rctx, userID, teamID string, userNotifyProps)` — `teamID != ""`이면 `Channels.TeamId IN (teamID, '')`. `MarkAllDirectAndGroupMessagesViewed`에 `teamID string` 인자 추가, API는 선택 쿼리 `team_id` 전달.
  - 권한: `channel.TeamId != ""`로 팀 권한에 넘어가는 분기에 `&& !channel.IsGroupOrDirect()` 추가.
  - compliance DM 조건: `Channels.Type IN ('D','G')`.
  - `post_store.go:636`: `AND (B.TeamId = ? OR B.TeamId = '')`.

- [ ] **Step 1: 실패 테스트**
  - `testSidebarCategoriesDMsPerTeam`: team1 DM, team2 DM, 팀 없는 봇 DM을 가진 사용자 → team1의 DM 카테고리 `Channels` = [team1 DM, 봇 DM], team2 = [team2 DM, 봇 DM].
  - `testGetDirectMessagesWithUnreadAndMentionsByTeam`: team1·team2 DM 모두 안 읽음 → `teamID=team1`이면 team1 DM만.
  - `testComplianceExportIncludesTeamDMs`: 팀 DM 게시물이 DM 내보내기에 포함.
  - `TestSessionHasPermissionToChannel/team_dm_member_left_team_keeps_channel_permission`: DM 멤버가 팀을 떠나도 `PermissionReadChannelContent` 유지.
  - 팀 DM 멤버 역할이 `channel_user`로 그대로인지(`GetMember` 후 `Roles`) 확인하는 테스트 1개.
- [ ] **Step 2: 실패 확인** — `go test ./channels/store/sqlstore -run 'TestChannelStoreCategories|TestChannelStore|TestComplianceStore' -count=1`, `go test ./channels/app -run TestSessionHasPermissionToChannel -count=1`.
- [ ] **Step 3: 구현** — 위 Interfaces대로.
- [ ] **Step 4: 통과 확인** — 같은 명령 PASS.
- [ ] **Step 5: 커밋** — `fix(server): 사이드바와 안 읽은 수에서 다른 팀 개인 메시지 제외`

### Task 5: 팀을 떠난 멤버가 있는 팀 DM을 읽기 전용으로

**Files:**
- Modify: `platform/server/channels/app/channel.go:4555` (`CheckIfChannelIsRestrictedDM`)
- Test: `platform/server/channels/app/channel_test.go`

**Interfaces:**
- Produces: `CheckIfChannelIsRestrictedDM`가 `channel.IsGroupOrDirect() && channel.TeamId != ""`이면 설정과 무관하게 `GetDirectOrGroupMessageMembersCommonTeams` 결과에 `channel.TeamId`가 없을 때 `true`. 그 외는 기존 로직. (게시·수정·삭제·업로드·예약 게시가 이미 이 함수를 쓰므로 알림도 막힌다.)

- [ ] **Step 1: 실패 테스트** — `TestCheckIfChannelIsRestrictedDM/team_dm_member_left_then_rejoined`: team1 DM 생성 → false; user2를 team1에서 제거 → true, `CreatePost` 실패(id `api.post.create_post.can_not_post_in_restricted_dm.error`); 다시 추가 → false. `/team_dm_restricted_even_when_setting_any`: `RestrictDirectMessage=any`에서도 true. `/teamless_bot_dm_unchanged`.
- [ ] **Step 2: 실패 확인** — `go test ./channels/app -run TestCheckIfChannelIsRestrictedDM -count=1`.
- [ ] **Step 3: 구현**.
- [ ] **Step 4: 통과 확인**.
- [ ] **Step 5: 커밋** — `feat(server): 팀을 떠난 멤버가 있는 개인 메시지를 읽기 전용으로`

### Task 6: 웹소켓 이벤트에 팀 추가

**Files:**
- Modify: `platform/server/channels/app/channel.go:491` (`handleCreationEvent`의 `direct_added`), `:611` (`group_added`)
- Test: `platform/server/channels/app/channel_test.go`

**Interfaces:**
- Produces: `direct_added`, `group_added` 이벤트 data에 `team_id`(= `channel.TeamId`).

- [ ] **Step 1: 실패 테스트** — `TestCreateGroupChannelInTeam/group_added_event_has_team_id`, `TestGetOrCreateDirectChannelInTeam/direct_added_event_has_team_id`: 웹소켓 수신 채널(`th.App.Srv().Platform()`의 테스트 훅 또는 `api4` 웹소켓 클라이언트 패턴)로 이벤트 data `team_id` 확인.
- [ ] **Step 2–4**: 실패 확인 → `message.Add("team_id", channel.TeamId)` → 통과.
- [ ] **Step 5: 커밋** — `feat(server): 개인 메시지 생성 이벤트에 팀 포함`

### Task 7: 기존 DM·GM 이관 마이그레이션

**Files:**
- Modify: `platform/server/channels/app/migrations.go` (`m2` 목록 `:1444`)
- Modify: `platform/server/public/model/migration.go` (키 상수)
- Modify: `platform/server/channels/store/store.go`, `sqlstore/channel_store.go` (+ `make store-layers store-mocks`)
- Test: `platform/server/channels/app/migrations_test.go`, `storetest/channel_store.go`

**Interfaces:**
- Consumes: Task 2의 `ResolveDirectChannelTeamID` 규칙(공통 팀 없을 때는 설계의 이관 규칙: `CreatorId`, 없으면 첫 멤버의 가장 이른 팀).
- Produces:
  - `const MigrationKeyTeamScopedDMs = "team_scoped_dms_migration"`
  - `ChannelStore.GetTeamlessDirectAndGroupChannels(afterID string, limit int) ([]*model.Channel, error)` — `TeamId = '' AND Type IN ('D','G')`, `Id > afterID` 순.
  - `ChannelStore.AssignTeamToDirectOrGroupChannel(channelID, teamID string) error` — 한 트랜잭션에서 `Channels.TeamId`, `Threads.ThreadTeamId`(해당 채널) 갱신, `SidebarChannels` 중 카테고리 팀이 `teamID`가 아닌 행 삭제. 고유 인덱스 충돌은 `*store.ErrConflict`.
  - `func (s *Server) doTeamScopedDMsMigration(rctx request.CTX) error` — System 키가 있으면 즉시 반환. 100개씩 돌며 봇 멤버가 있으면 건너뛰고, 팀을 정해 `AssignTeamToDirectOrGroupChannel`; `ErrConflict`면 경고 로그 후 계속. 끝나면 System 키 저장, 채널 캐시 무효화.

- [ ] **Step 1: 실패 테스트** — `TestTeamScopedDMsMigration` 하위: `assigns_earliest_common_team`, `bot_dm_stays_teamless`, `no_common_team_uses_creator_team`, `moves_thread_team_id`(DM 스레드의 `ThreadTeamId` 갱신), `removes_sidebar_rows_of_other_teams`, `skips_on_conflict`, `runs_once`(키 저장 후 재실행 시 변경 없음). 스토어 테스트 `testAssignTeamToDirectOrGroupChannel`.
- [ ] **Step 2: 실패 확인** — `go test ./channels/app -run TestTeamScopedDMsMigration -count=1`.
- [ ] **Step 3: 구현**.
- [ ] **Step 4: 통과 확인**.
- [ ] **Step 5: 커밋** — `feat(server): 기존 개인 메시지를 팀으로 이관하는 마이그레이션`

### Task 8: orlu MCP 도구에 팀 지정

**Files:**
- Modify: `mcp/internal/tools/write.go:252-265` (`openDM`), DM을 열거나 읽는 도구 입력 구조체
- Modify: `mcp/internal/orlu/session.go:150-165`
- Test: `mcp/internal/tools/write_test.go`, `read_test.go`

**Interfaces:**
- Consumes: Task 1의 `CreateDirectChannelInTeam`, `CreateGroupChannelInTeam`.
- Produces: `user_ids`로 DM/GM을 여는 도구(`orlu_send_message`, `orlu_read_channel` 등)가 기존 `team_id` 입력 필드(없으면 추가, 설명: "Team for the direct message. Defaults to the earliest team you share.")를 받아, 값이 있으면 `pickTeam` 후 `...InTeam` 호출, 없으면 기존 호출(서버 기본 규칙). `Session`의 DM 캐시 키는 `teamID + userID`.

- [ ] **Step 1: 실패 테스트** — `TestSendMessageToUserInTeam`: 가짜 서버(기존 `testutil_test.go` 패턴)에 `POST /channels/direct?team_id=T`가 오는지 확인. `TestSendMessageToUserWithoutTeam`: 쿼리 없음.
- [ ] **Step 2: 실패 확인** — `cd mcp && go test ./internal/tools -run 'TestSendMessageToUser' -count=1`.
- [ ] **Step 3: 구현**.
- [ ] **Step 4: 통과 확인** — `cd mcp && go test ./... -count=1`.
- [ ] **Step 5: 커밋** — `feat(mcp): 개인 메시지 도구에 팀 지정 추가`

### Task 9: 웹 — 생성 API와 이름+팀 조회

**Files:**
- Modify: `platform/client/src/client4.ts:1830-1842`
- Modify: `webapp/channels/src/packages/mattermost-redux/src/actions/channels.ts:111,187`
- Modify: `webapp/channels/src/packages/mattermost-redux/src/selectors/entities/channels.ts:401`
- Modify: `webapp/channels/src/actions/channel_actions.ts:25-62`, `components/suggestion/switch_channel_provider.tsx:~949,~935-972,~985`, `components/profile_popover/profile_popover_call_button_wrapper/index.tsx:56`, `components/channel_layout/channel_identifier_router/actions.ts:87,350`, `actions/views/channel.ts:72-78,184`, `actions/global_actions.tsx:331`
- Test: `mattermost-redux/src/selectors/entities/channels.test.ts`, `actions/channel_actions.test.ts`, `mattermost-redux/src/actions/channels.test.ts`

**Interfaces:**
- Produces:
  - `Client4.createDirectChannel(userIds: string[], teamId?: string)`, `createGroupChannel(userIds: string[], teamId?: string)` — `teamId`가 있으면 `?team_id=`.
  - 리덕스 액션 `createDirectChannel`, `createGroupChannel`은 시그니처 그대로, 내부에서 `getCurrentTeamId(getState())`를 넘긴다.
  - 셀렉터 `getDirectOrGroupChannelByName(state: GlobalState, name: string, teamId: string): Channel | undefined` — `name` 일치하고 `team_id === teamId`인 것을 우선, 없으면 `team_id === ''`인 것.
  - 위 Files의 DM·GM 이름 조회는 모두 `getDirectOrGroupChannelByName(state, name, currentTeamId)`로.

- [ ] **Step 1: 실패 테스트** — `getDirectOrGroupChannelByName`: 같은 이름 team1·team2 채널이 있을 때 team2 → team2 채널, 팀 없는 봇 DM만 있을 때 → 그 채널, 둘 다 있으면 팀 채널 우선. `openDirectChannelToUserId`: 다른 팀에 같은 상대 DM만 있으면 `createDirectChannel`이 호출된다(재사용하지 않음). `createDirectChannel` 액션이 `Client4.createDirectChannel([...], 'team2')`로 호출된다.
- [ ] **Step 2: 실패 확인** — `npx jest src/packages/mattermost-redux/src/selectors/entities/channels.test.ts src/actions/channel_actions.test.ts src/packages/mattermost-redux/src/actions/channels.test.ts`.
- [ ] **Step 3: 구현**.
- [ ] **Step 4: 통과 확인** — 같은 명령 PASS, `npm run check-types` 통과.
- [ ] **Step 5: 커밋** — `feat(webapp): 개인 메시지를 현재 팀 기준으로 만들고 찾기`

### Task 10: 웹 — DM 목록·사이드바·배지를 팀별로

**Files:**
- Modify: `mattermost-redux/src/selectors/entities/channels.ts:88,141-150,475-535,573,731-733,1030,1048,1210`
- Modify: `mattermost-redux/src/selectors/entities/channel_categories.ts:376-460` (PR #26 필터 교체)
- Modify: `mattermost-redux/src/actions/channel_categories.ts:171-196` (`addChannelToInitialCategory`)
- Modify: `webapp/channels/src/components/sidebar/sidebar.tsx`, `sidebar/index.ts` (팀 멤버 조회 제거)
- Test: `channels.test.ts`, `channel_categories.test.ts`(셀렉터·액션), `sidebar.test.tsx`

**Interfaces:**
- Produces:
  - `getDirectChannelsSet`: `channelsInTeam['']` ∪ `channelsInTeam[currentTeamId]` 중 D/G. 이에 기대는 `getAllDirectChannels`, `getGroupChannels`, `getAllDirectChannelIds`, `getAllDirectChannelsNameMapInCurrentTeam`, `getDirectAndGroupChannels`(현재 팀+팀 없는 것만)도 따라온다.
  - "팀 채널" 셋(`getChannelSetInCurrentTeam`, `getChannelsNameMapInTeam`, `getChannelsNameMapInCurrentTeam`)은 O/P만(D/G 제외). `getMyChannels`에 중복이 없어야 하고 DM 표시 이름은 `completeDirectChannelInfo`로 채워진다.
  - `getAllDmChannels`: 키를 `channel.id`로(이름 충돌 방지). 사용처 `utils.ts:17-22` 맞춤.
  - `getTeamsUnreadStatuses`: `team_id`가 있는 D/G는 그 팀으로 계산, 팀 없는 D/G만 건너뜀.
  - `makeFilterDMsOutsideCurrentTeam` 삭제, `makeFilterDMsInOtherTeams()` 추가 — D/G는 `team_id === currentTeamId || team_id === ''`만 남김(안 읽음·현재 채널 예외 없음). CUSTOM 카테고리에도 적용. 설정값(`RestrictDirectMessage`)과 무관.
  - `addChannelToInitialCategory`: D/G에 `team_id`가 있으면 그 팀의 DM 카테고리에만, 없으면 기존처럼 모든 팀.

- [ ] **Step 1: 실패 테스트**
  - `channel_categories.test.ts`: `hides DMs of other teams`(team2 DM은 team1 카테고리에서 제외, 안 읽어도 제외), `keeps teamless bot DM in every team`, `filters custom category too`.
  - `channels.test.ts`: `getDirectChannelsSet returns current team and teamless DMs only`, `getTeamsUnreadStatuses counts team DM toward its team`, `getMyChannels has no duplicates and DM display names`.
  - `actions/channel_categories.test.ts`: `addChannelToInitialCategory adds team DM only to its team`.
  - 기존 PR #26 테스트(`makeFilterDMsOutsideCurrentTeam` 관련)는 삭제.
- [ ] **Step 2: 실패 확인** — `npx jest src/packages/mattermost-redux/src/selectors/entities src/packages/mattermost-redux/src/actions/channel_categories.test.ts src/components/sidebar`.
- [ ] **Step 3: 구현**.
- [ ] **Step 4: 통과 확인** — 같은 명령 PASS, `npm run check-types`.
- [ ] **Step 5: 커밋** — `feat(webapp): 사이드바와 배지에서 다른 팀 개인 메시지 숨김`

### Task 11: 웹 — 팀을 떠난 대화의 읽기 전용 안내

**Files:**
- Modify: `mattermost-redux/src/actions/channels.ts:1511` (`fetchIsRestrictedDM`)
- Modify: `webapp/channels/src/components/channel_view/index.ts:51-52`, `channel_view.tsx:104-106,171-185`
- Modify: `webapp/channels/src/actions/websocket_actions.ts` (팀 멤버 추가·제거 이벤트에서 `restrictedDMs` 캐시 비우기)
- Modify: `webapp/channels/src/i18n/en.json`, `ko.json`
- Test: `channel_view.test.tsx`, `mattermost-redux/src/actions/channels.test.ts`

**Interfaces:**
- Produces:
  - `fetchIsRestrictedDM(channelId: string, teamId?: string)` — `teamId`가 있으면 `isRestricted = !teams.some((t) => t.id === teamId)`, 없으면 기존 `teams.length === 0`.
  - `canRestrictDirectMessage = isDMorGM && (config.RestrictDirectMessage === 'team' || Boolean(channel.team_id))`.
  - 팀 DM이 막혔을 때 문구 id `channel_view.restrictedDM.leftTeam` — en: "A member of this conversation has left this team. New messages cannot be posted.", ko: "이 대화의 참여자가 팀을 떠나 새 메시지를 보낼 수 없습니다." 팀 없는 DM은 기존 문구.
  - 웹소켓 `LEAVE_TEAM`, `ADDED_TO_TEAM`(본인 외 사용자 포함) 수신 시 `restrictedDMs`를 비우는 액션 디스패치(리듀서에 `RESET_IS_DM_RESTRICTED` 또는 기존 타입 재사용).

- [ ] **Step 1: 실패 테스트** — `fetchIsRestrictedDM with team id is restricted when team not common`, `channel_view shows left-team message for team DM`.
- [ ] **Step 2–4**: 실패 확인(`npx jest src/components/channel_view src/packages/mattermost-redux/src/actions/channels.test.ts`) → 구현 → 통과.
- [ ] **Step 5: 커밋** — `feat(webapp): 팀을 떠난 상대와의 대화를 읽기 전용으로 표시`

### Task 12: PR1 전체 검증과 배포 확인

**Files:** 없음(검증만).

- [ ] **Step 1: 전체 테스트** — 서버: `go test ./channels/app ./channels/api4 ./channels/store/sqlstore -run 'Channel|Sidebar|Migration|Restricted|Compliance' -count=1`; 웹: `npx jest src/packages/mattermost-redux src/components/sidebar src/components/channel_view src/actions`; `npm run check-types`; MCP: `cd mcp && go test ./...`. 모두 PASS.
- [ ] **Step 2: PR 생성** — 제목 `feat: 팀스페이스별 개인 메시지 분리`, 본문에 설계 문서 링크와 배포 후 구버전 모바일 앱 영향 명시. 사용자 승인 후 머지.
- [ ] **Step 3: 배포 후 확인** — 배포가 끝나면 서버 로그에 마이그레이션 완료 로그 확인. 데모 계정으로 확인: (사용자 확인을 받은 뒤) 데모용 두 번째 팀을 만들고 `demo.jihyun`, `demo.minsu`를 두 팀에 넣는다 → 팀 1에서 DM 전송 → 팀 2의 사이드바, 빠른 전환(Ctrl+K), 검색, 팀 배지 어디에도 안 보임; 팀 2에서 같은 상대에게 DM → 새 빈 대화; `demo.minsu`를 팀 1에서 제거 → `demo.jihyun` 화면에 읽기 전용 안내, 전송 불가; 다시 추가 → 전송 가능. 시스템 봇 DM은 두 팀 모두에 보임.

---

## PR2: 모바일 (PR1 머지·배포 후)

### Task 13: 모바일 — 생성 API와 이름+팀 조회

**Files:**
- Modify: `mobile/app/client/rest/channels.ts:118,125`
- Modify: `mobile/app/actions/remote/channel.ts:862-1160` (`createDirectChannel`, `makeDirectChannel`, `createGroupChannel`, `makeGroupChannel`)
- Modify: `mobile/app/queries/servers/channel.ts:328` (`getChannelByName`)
- Modify: `mobile/app/utils/deep_link/index.ts:106-118`
- Test: `mobile/app/actions/remote/channel.test.ts`, `queries/servers/channel.test.ts`

**Interfaces:**
- Produces:
  - `client.createDirectChannel(userIds: string[], teamId?: string)`, `createGroupChannel(userIds: string[], teamId?: string)` — `?team_id=`.
  - `createDirectChannel(serverUrl, userId, displayName = '', teamId?: string)`, `makeDirectChannel(serverUrl, userId, displayName = '', shouldSwitchToChannel = true, teamId?: string)`, `createGroupChannel(serverUrl, userIds, teamId?: string)`, `makeGroupChannel(serverUrl, userIds, shouldSwitchToChannel = true, teamId?: string)` — `teamId` 없으면 `getCurrentTeamId(database)`. 생성 후 `switchToChannelById(serverUrl, channel.id, channel.team_id || teamId)`.
  - `getDirectOrGroupChannelByName(database: Database, teamId: string, name: string): Promise<ChannelModel | undefined>` — 정확한 팀 우선, 없으면 `team_id = ''`. 기존 `getChannelByName(db, '', name)` DM 조회를 이것으로 교체.
  - 딥링크 `/messages/@user`: 링크의 팀 이름으로 팀 id를 찾아 `makeDirectChannel(..., teamId)`.

- [ ] **Step 1: 실패 테스트** — `getDirectOrGroupChannelByName prefers exact team then teamless`, `makeDirectChannel creates new channel when only other team's DM exists`, `client.createDirectChannel sends team_id`.
- [ ] **Step 2: 실패 확인** — `cd mobile && npx jest app/actions/remote/channel.test.ts app/queries/servers/channel.test.ts`.
- [ ] **Step 3: 구현**.
- [ ] **Step 4: 통과 확인** — 같은 명령 + `npm run tsc`.
- [ ] **Step 5: 커밋** — `feat(mobile): 개인 메시지를 현재 팀 기준으로 만들고 찾기`

### Task 14: 모바일 — 목록·쿼리·카테고리를 팀별로

**Files:**
- Modify: `mobile/app/queries/servers/channel.ts:253,263,553,631,693,709`, `queries/servers/thread.ts:259-272`, `queries/servers/scheduled_post.ts:21`, `queries/servers/role.ts:46`, `queries/servers/channel.ts:370-380`
- Modify: `mobile/app/utils/categories.ts:34-70`, `screens/home/channel_list/categories_list/categories/helpers/observe_flattened_categories.ts:65-165`, `categories/categories.tsx:116`, `actions/remote/team.ts:540-590` (PR #27 코드 제거)
- Modify: `mobile/app/actions/local/category.ts:74-93` (`addChannelToDefaultCategory`)
- Modify: `mobile/app/screens/find_channels/utils.ts:31`, `screens/permalink/permalink.tsx:251`, `actions/remote/thread.ts:584`, `actions/remote/post.ts:505-520`
- Test: `utils/categories.test.ts`, `queries/servers/channel.test.ts`, `actions/local/category.test.ts`, `actions/remote/team.test.ts`(PR #27 테스트 정리)

**Interfaces:**
- Produces:
  - DM 판단은 `team_id` 대신 채널 종류(`D`, `G`)로. 팀 채널 쿼리의 `team_id IN (teamId, '')`는 유지(팀 없는 봇 DM 포함, 팀 DM은 `team_id = teamId`로 자연히 포함).
  - `observeDirectChannelsByTerm`: `c.team_id IN (현재 팀, '')`.
  - `filterDMsInOtherTeams(channels: ChannelModel[], currentTeamId: string): ChannelModel[]` — D/G는 `teamId === currentTeamId || teamId === ''`만. 개인 메시지·즐겨찾기·사용자 카테고리에 적용. `filterDMsOutsideTeam`, `observeTeamDMVisibility`, `fetchTeamMembersOfDirectChannels` 삭제.
  - `addChannelToDefaultCategory`: D/G에 `team_id`가 있으면 그 팀 DM 카테고리에만.
  - 권한 쿼리: D/G 채널은 팀 역할을 쓰지 않음.

- [ ] **Step 1: 실패 테스트** — `filterDMsInOtherTeams hides other team DM even if unread`, `keeps teamless bot DM`, `observeDirectChannelsByTerm returns current team DMs`, `addChannelToDefaultCategory adds team DM only to its team`.
- [ ] **Step 2: 실패 확인** — `npx jest app/utils/categories.test.ts app/queries/servers app/actions/local/category.test.ts app/actions/remote/team.test.ts`.
- [ ] **Step 3: 구현**.
- [ ] **Step 4: 통과 확인** — 같은 명령 + `npm run tsc`.
- [ ] **Step 5: 커밋** — `feat(mobile): 채널 목록에서 다른 팀 개인 메시지 숨김`

### Task 15: 모바일 — 웹소켓·푸시·엔트리·통화

**Files:**
- Modify: `mobile/app/actions/websocket/channel.ts:239-293` (`handleDirectAddedEvent`), `actions/websocket/posts.ts:~107`
- Modify: `mobile/app/actions/remote/notifications.ts:39,77,105,~175,237`
- Modify: `mobile/app/actions/remote/entry/common.ts:274`, `queries/servers/entry.ts:79`
- Modify: `mobile/app/products/calls/native_call.ts:65`
- Test: `actions/websocket/channel.test.ts`, `actions/remote/notifications.test.ts`, `queries/servers/entry.test.ts`

**Interfaces:**
- Produces:
  - `handleDirectAddedEvent`: 이벤트 `team_id`(없으면 채널의 `team_id`)로 저장·카테고리 추가. `EphemeralStore.creatingDMorGMTeammates` 비교 키에 팀 id 포함.
  - 새 게시물로 처음 보는 DM: 저장 후 `addChannelToDefaultCategory` 호출.
  - 푸시: "DM인가"는 `payload.team_id` 유무가 아니라 채널 종류로 판단. `team_id`가 있으면 그 팀으로 전환.
  - 엔트리: 한 팀 채널만 받아올 때 다른 팀의 DM을 지우지 않는다.
  - 통화: DM 판단을 채널 종류로.

- [ ] **Step 1: 실패 테스트** — `handleDirectAddedEvent stores team DM in its team category`, `openNotification switches to DM's team`, `entry deletion keeps other teams' DMs`.
- [ ] **Step 2–4**: 실패 확인(`npx jest app/actions/websocket app/actions/remote/notifications.test.ts app/queries/servers/entry.test.ts`) → 구현 → 통과.
- [ ] **Step 5: 커밋** — `fix(mobile): 웹소켓과 푸시에서 개인 메시지 팀 반영`

### Task 16: 모바일 — 팀을 떠난 대화의 읽기 전용 안내

**Files:**
- Create: `mobile/app/components/post_draft/restricted_dm/index.tsx`
- Modify: `mobile/app/components/post_draft/post_draft.tsx`, `post_draft/index.ts`
- Modify: `mobile/assets/base/i18n/en.json`, `ko.json`
- Test: `mobile/app/components/post_draft/post_draft.test.tsx`

**Interfaces:**
- Consumes: `client.getGroupMessageMembersCommonTeams(channelId)`(기존 REST 메서드).
- Produces: 팀 DM(`teamId !== ''`, D/G)이면 화면 진입 시 공통 팀을 조회해 `teamId`가 없으면 입력창 대신 `RestrictedDM` 안내. 문구 id `mobile.post_draft.restricted_dm.left_team` — en/ko는 Task 11과 같은 문장. `archived` 컴포넌트의 모양을 따른다.

- [ ] **Step 1: 실패 테스트** — `post_draft shows restricted notice when team not common`, `shows input when team common`.
- [ ] **Step 2–4**: 실패 확인(`npx jest app/components/post_draft`) → 구현 → 통과.
- [ ] **Step 5: 커밋** — `feat(mobile): 팀을 떠난 상대와의 대화를 읽기 전용으로 표시`

### Task 17: PR2 검증과 빌드

- [ ] **Step 1: 전체 테스트** — `cd mobile && npx jest app/utils app/queries app/actions app/components/post_draft && npm run tsc` PASS.
- [ ] **Step 2: 시뮬레이터 확인** — iOS 시뮬레이터에서 Task 12 Step 3과 같은 시나리오(두 팀, 팀 1 DM이 팀 2에 안 보임, 같은 상대에게 팀 2에서 새 대화, 팀을 떠나면 읽기 전용, 봇 DM은 양쪽).
- [ ] **Step 3: PR 생성** — 제목 `feat(mobile): 팀스페이스별 개인 메시지 분리`. 머지 후 iOS TestFlight와 Android 빌드는 사용자에게 진행 여부를 묻는다.
