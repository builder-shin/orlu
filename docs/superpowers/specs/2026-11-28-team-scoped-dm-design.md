# 팀스페이스별 개인 메시지 분리 설계

작성일: 2026-11-28

## 의도와 이유

orlu의 팀스페이스(팀)는 서로 독립적이어야 한다. 지금은 개인 메시지(1:1 DM)와 그룹 메시지(GM)가 서버 전체에 하나씩만 있어서, 두 팀에 함께 속한 두 사람의 대화가 양쪽 팀에 똑같이 보인다. 예를 들어 비긴버디에서 나눈 대화가 카드피디아의 개인 메시지에도 보인다.

PR #26(웹)과 #27(모바일)은 "지금 팀에 없는 사람과의 대화"를 목록에서 숨기기만 했다. 두 팀에 모두 속한 사람과의 대화는 막지 못한다. 아직 실제 고객사와 쓰기 전이라 문제가 된 적은 없지만, 고객사와 쓰기 전에 고친다.

## 목표

- 1:1·그룹 메시지 방을 팀 단위로 만든다. 같은 두 사람이라도 팀마다 별도의 방이 생긴다.
- 한 팀에서 보낸 개인 메시지는 다른 팀의 목록, 검색, 안 읽은 수, 알림 이동 어디에서도 보이지 않는다.
- "나와의 대화"(본인 1인 DM)도 팀별로 따로 둔다.
- 웹(데스크톱 앱 포함)과 모바일 모두 같은 동작을 한다.

## 하지 않는 것

- 봇과의 대화는 팀에 묶지 않는다. 시스템 봇, 콘텐츠 검토 봇, 플러그인 봇 등이 보내는 메시지는 지금처럼 팀이 없는 방(TeamId '')에 두고 모든 팀에서 보인다. 서버가 팀을 모르는 상태에서 보내는 경우가 대부분이기 때문이다.
- 대화를 다른 팀으로 옮기거나 복사하는 기능은 만들지 않는다.
- Elasticsearch/Bleve 검색 인덱스, 공유 채널(Shared Channels), 데이터 내보내기·가져오기 기능의 팀별 처리는 동작이 깨지지 않는 선까지만 맞춘다.
- "닫은 개인 메시지" 설정(`direct_channel_show` 환경설정)은 지금처럼 상대방 기준으로 저장된다. 한 팀에서 어떤 사람과의 대화를 닫으면 다른 팀의 같은 사람과의 대화도 목록에서 닫힌다. 다시 열면 모두 보인다. 이 결합은 이번에 고치지 않는다(아래 "알려진 한계").

## 실패로 보는 것

- 다른 팀의 개인 메시지가 어떤 화면이든(목록, 빠른 전환, 검색, 안 읽은 배지, 알림을 눌렀을 때) 보이면 실패다.
- 기존 대화 기록이 사라지면 실패다.
- 개인 메시지를 보내거나 받는 기본 동작(실시간 수신, 푸시 알림, 읽음 처리)이 깨지면 실패다.

## 제약

- 서버는 Mattermost 포크다. `Channels` 테이블의 고유 인덱스가 `(Name, TeamId)`라서, DM 이름(`<id1>__<id2>`)을 바꾸지 않고 팀마다 같은 이름의 방을 둘 수 있다. 인덱스 변경은 필요 없다.
- 서버의 팀 채널 조회는 대부분 `TeamId = 팀 OR TeamId = ''` 형태다. DM에 팀이 붙으면 그 팀에서만 조회된다. 채널 목록, 게시물 검색, 파일 검색, 임시글, 스레드가 여기에 해당한다.
- SQL 마이그레이션에서는 전체 테이블 갱신이나 잠금을 금지한다(`channels/db/migrations/README.md`). 기존 데이터 이관은 앱 레벨 마이그레이션(`app/migrations.go`의 `doAppMigrations`, `System` 키로 1회 실행 보장)으로 한다.
- 이미 배포된 구버전 앱(iOS TestFlight 2.46.0, 이번 세션에 빌드한 Android APK)은 방을 만들 때 팀 정보를 보내지 않는다. 서버는 이 요청도 받아 줘야 한다.
- 운영 서버 설정은 `RestrictDirectMessage = team`이다.

## 검토한 방법

1. **개인 메시지 방에 팀을 붙인다 (선택)**: 방을 만들 때 팀을 `Channels.TeamId`에 저장한다. 서버의 기존 팀 조회가 그대로 팀별 분리를 해 준다. 바꿔야 할 곳은 방 생성·조회 API, 사이드바 카테고리, 안 읽은 수, 웹·모바일의 "이름으로 방 찾기"다.
2. **팀 안에 2인 비공개 채널을 만들어 개인 메시지처럼 보이게 한다**: 서버 변경은 적다. 대신 모든 메시지 알림, 멤버 추가·나가기 금지, 상대 이름 표시 같은 DM 동작을 웹과 모바일에서 다시 흉내 내야 하고, 어긋나는 곳이 계속 생긴다.
3. **메시지에 팀 표시를 붙이고 화면에서만 거른다**: 가장 싸지만 검색, 알림, API로는 다른 팀 대화가 여전히 보인다. "팀스페이스는 독립적"이라는 요구에 맞지 않는다.

사용자가 1번을 골랐다.

## 결정된 내용

### 데이터

- 사람끼리의 DM·GM과 "나와의 대화"는 `Channels.TeamId`에 팀 id를 저장한다. 이름 규칙은 그대로다.
- 참여자 중 봇이 있는 DM은 `TeamId = ''`로 둔다.
- 같은 두 사람이 같은 팀에 가진 DM은 하나뿐이다. 다른 팀에는 같은 이름으로 별도 방이 생긴다.

### 서버

- **방 생성 API**: `POST /api/v4/channels/direct`와 `POST /api/v4/channels/group`이 쿼리 파라미터 `team_id`를 받는다. 요청 본문(사용자 id 배열)은 바꾸지 않는다.
  - `team_id`가 있으면 요청자와 모든 참여자(봇 제외)가 그 팀의 멤버여야 한다. 아니면 403.
  - `team_id`가 없으면(구버전 앱, 플러그인 API, 가져오기 등) 참여자들이 함께 속한 팀 중 가장 먼저 만들어진 팀(`Teams.CreateAt` 최소, 삭제되지 않은 팀)을 쓴다. 공통 팀이 없으면 지금처럼 403(`RestrictDirectMessage=team`)이다.
  - "나와의 대화"에서 `team_id`가 없으면 본인이 속한 팀 중 가장 먼저 만들어진 팀을 쓴다.
- **조회**: `GetOrCreateDirectChannel`, `getDirectChannel`, `CreateGroupChannel`, `GetGroupChannel`이 팀 id를 인자로 받는다. 사람끼리의 DM·GM은 **정확히 그 팀**(`TeamId = 팀`)으로만 찾는다. 봇 DM만 `TeamId = ''`로 찾는다. 기존 `getByName`의 `TeamId = 팀 OR ''` 조회를 그대로 쓰면 `''`로 남은 방이 모든 팀에서 재사용되므로 쓰지 않는다. (빌더 확인 후 정한 내 판단)
- **팀 id를 아는 호출부**는 그 팀을 넘긴다. 웹훅(`hook.TeamId`), `/msg`와 `/groupmsg` 슬래시 명령(`args.TeamId`), 검색의 `in:@user` 필터가 여기에 해당한다.
- **팀을 모르는 호출부**(플러그인 API, 공유 채널 초대, 가져오기, 리마인더, 테스트 메시지)는 위의 "가장 먼저 만들어진 공통 팀" 규칙을 쓴다. 봇이 보내는 DM은 `''`로 둔다.
- **저장**: `SqlChannelStore.SaveDirectChannel`이 `TeamId`를 `''`로 덮어쓰지 않는다.
- **사이드바**: `getOrphanedSidebarChannels`(`channel_store_categories.go`)가 D/G 채널을 `Channels.TeamId IN (팀, '')`로 거른다. 지금은 모든 DM이 모든 팀의 개인 메시지 카테고리에 들어간다.
- **안 읽은 수**: `GetDirectMessagesWithUnreadAndMentions`에 팀 조건을 추가한다. 팀 배지 계산(`GetChannelUnreadsForTeam`, `GetChannelUnreadsForAllTeams`)은 DM에 팀이 붙으면 자동으로 그 팀에 더해진다.
- **권한**: DM·GM의 권한은 지금처럼 채널 멤버십으로만 판단한다. `channel.TeamId != ""`이면 팀 권한으로 넘어가는 코드(`app/authorization.go` 등)는 D/G 채널을 예외로 둔다. 채널 멤버 역할 조회가 팀 스킴을 따라가지 않는지도 확인한다.
- **이벤트**: `direct_added`, `group_added` 웹소켓 이벤트에 `team_id`를 넣는다. 게시물(`posted`) 이벤트와 푸시 알림은 이미 `channel.TeamId`를 쓰므로 자동으로 팀이 들어간다.
- **팀 삭제·보관**: 팀을 완전히 삭제하면 그 팀의 DM·GM도 같이 삭제된다. 팀을 보관하면 그 팀의 DM도 보이지 않는다. 팀이 독립적이라는 의도에 맞으므로 그대로 둔다.
- **compliance 내보내기**: `compliance_store.go`의 DM 조건을 `TeamId = ''`에서 `Type IN ('D','G')`로 바꾼다. 안 바꾸면 팀이 붙은 DM이 내보내기에서 빠진다.

### 팀을 떠난 사람과의 대화 (사용자 결정: 기록은 두고 읽기 전용)

- 팀에 속한 DM·GM에서 봇이 아닌 멤버 중 한 명이라도 그 팀의 활성 멤버가 아니면(팀을 떠났거나 제거됨, 또는 비활성화됨) 그 방은 **읽기 전용**이다.
- 서버는 그런 방에 새 게시물을 만들려는 요청을 거부한다(403, 전용 오류 id). 따라서 떠난 사람에게 알림도 가지 않는다. 기존 게시물 조회, 검색, 읽음 처리는 그대로 된다.
- 남은 사람은 기존 대화를 볼 수 있다. 입력창 대신 "상대가 이 팀을 떠나 메시지를 보낼 수 없습니다"(GM은 "팀을 떠난 멤버가 있어…") 안내가 보인다. Mattermost에 이미 있는, 비활성화된 사용자와의 DM이나 보관된 채널의 읽기 전용 표시 방식을 재사용한다.
- 떠난 사람에게는 그 팀 자체가 보이지 않으므로 대화도 보이지 않는다. 다시 팀에 들어오면 대화가 다시 보이고 이어서 보낼 수 있다.
- 서버의 `leaveTeam`이 DM·GM 멤버십을 건드리지 않는 현재 동작은 그대로 둔다.
- 클라이언트가 "상대가 팀에 있는지"를 아는 방법(대화를 열 때 상대의 팀 멤버십 조회, 웹소켓 `leave_team`/`added_to_team` 이벤트 반영 등)은 빌더에게 맡긴다.

### 기존 데이터 이관 (앱 레벨 마이그레이션, 1회)

1. `TeamId = ''`인 D/G 채널 중 봇 멤버가 없는 것을 찾는다.
2. 멤버들이 함께 속한(삭제되지 않은) 팀 중 가장 먼저 만들어진 팀을 고른다. 공통 팀이 없으면 채널을 만든 사람(`CreatorId`, 없으면 첫 멤버)이 속한 팀 중 가장 먼저 만들어진 팀을 고른다. 어느 팀에도 속하지 않은 사람뿐이면 `''`로 둔다. 사람끼리의 DM이 `''`로 남으면 모든 팀에서 보이기 때문이다. (빌더 확인 후 정한 내 판단)
3. 채널의 `TeamId`를 그 팀으로 바꾼다.
4. 그 채널의 `Threads.ThreadTeamId`를 같은 팀으로 맞춘다.
5. `SidebarChannels`에서 카테고리의 팀과 채널의 팀이 다른 행(사용자가 DM을 직접 만든 카테고리나 즐겨찾기로 옮긴 경우)을 지운다.

같은 두 사람이 이미 여러 팀에 걸쳐 대화했더라도 기록은 한 팀으로만 간다. 지금 기록에는 어느 팀에서 보냈는지가 없기 때문이다. 아직 실사용 전이라 이 정도로 충분하다고 판단했다.

### 웹 (데스크톱 앱도 웹을 그대로 씀)

- `Client4.createDirectChannel`, `createGroupChannel`이 `team_id`를 보낸다. 액션 `createDirectChannel`, `createGroupChannel`, `openDirectChannelToUserId`, `openGroupChannelToUserIds`는 현재 팀을 넘긴다.
- **이름으로 방 찾기**: `getChannelByName`처럼 팀을 보지 않고 첫 번째로 맞는 방을 고르는 조회를 DM·GM에 쓰는 곳은 "이름 + (현재 팀 또는 '')"로 찾는 selector로 바꾼다. 해당 위치: `openDirectChannelToUserId`, 빠른 전환(`switch_channel_provider`), 프로필 팝오버 통화 버튼, `/:team/messages/@username`과 GM 경로 처리, `goToLastViewedChannel`.
- **DM 모음 selector**: `getDirectChannelsSet`, `getAllDirectChannels`, `getMyChannels`, `getAllDmChannels` 등은 지금 `channelsInTeam['']`만 DM으로 본다. "현재 팀의 D/G + 팀 없는 D/G"를 DM으로 보도록 고친다. 표시 이름(`completeDirectChannelInfo`)도 그대로 채워져야 한다.
- **사이드바**: PR #26의 팀 멤버 기반 필터(`makeFilterDMsOutsideCurrentTeam`)와 팀 멤버 200명 조회를 지우고, `channel.team_id === 현재 팀 || channel.team_id === ''` 필터로 바꾼다. 안 읽은 대화나 보고 있는 대화도 다른 팀 것이면 숨긴다.
- **카테고리 추가**: `addChannelToInitialCategory`는 채널의 팀 카테고리에만 넣는다. 팀이 없으면(봇) 지금처럼 모든 팀에 넣는다.
- **안 읽은 배지**: `getTeamsUnreadStatuses`가 DM·GM을 건너뛰는 부분을 팀이 있는 DM에 한해 없앤다.
- **웹소켓**: `direct_added`, `group_added` 처리에서 받은 팀에 맞춰 카테고리에 넣는다.
- 게시물 전송 시 DM에 `current_team_id`를 붙이는 코드(`MR/actions/posts.ts`)는 봇 DM에만 적용한다.

### 모바일

- `client/rest/channels.ts`의 `createDirectChannel`, `createGroupChannel`이 `team_id`를 보낸다. `createDirectChannel`, `makeDirectChannel`, `createGroupChannel`, `makeGroupChannel`이 팀 id를 받고, 호출부(프로필 "메시지 보내기", 채널 찾기, 새 메시지 화면, 딥링크)는 현재 팀(딥링크는 링크의 팀)을 넘긴다.
- **로컬 조회**: `getChannelByName(db, '', name)`처럼 팀 없이 이름만으로 DM을 찾는 곳은 "이름 + (팀 또는 '')"로 찾는다.
- **`team_id = ''`를 DM으로 가정한 쿼리**: `queryAllMyChannelsForTeam`, `queryMyChannelUnreads`, `observeDirectChannelsByTerm`, `team_id != ''`로 DM을 빼는 쿼리, 스레드, 예약 메시지, 권한(`role.ts`) 쿼리가 대상이다. 채널 종류(D/G)로 판단하도록 고친다.
- **채널 목록**: PR #27의 필터(`filterDMsOutsideTeam`, `observeTeamDMVisibility`, `fetchTeamMembersOfDirectChannels`)를 지우고 팀 id 필터로 바꾼다. 즐겨찾기 카테고리에도 같은 필터를 적용한다.
- **카테고리 추가**: `addChannelToDefaultCategory`는 채널의 팀 카테고리에만 넣는다(팀 없으면 지금처럼).
- **웹소켓·푸시**: `handleDirectAddedEvent`와 새 게시물로 처음 보는 DM을 받는 경로는 채널의 팀으로 저장하고 카테고리에 넣는다. 푸시 알림을 열면 이미 payload의 `team_id`로 팀을 바꾸므로 그대로 동작한다. 다만 "팀 id가 없으면 DM"으로 판단하는 부분은 채널 종류로 바꾼다.
- **엔트리 동기화**: 팀별로 채널을 받을 때, 받지 않은 다른 팀의 DM을 지우지 않는지 확인한다(`queries/servers/entry.ts`).
- **통화**: `products/calls/native_call.ts`의 `!channel.teamId`로 DM을 판단하는 부분을 채널 종류로 바꾼다.

### orlu MCP 서버 (`mcp/`)

- MCP 도구도 DM을 팀 없이 만든다(`mcp/internal/tools/write.go`, `mcp/internal/orlu/session.go`). 범위에 넣는다. (빌더 확인 후 정한 내 판단)
- 사용자 id로 DM을 읽고 보내는 도구(`orlu_read_channel`, `orlu_send_message` 등)에 선택 인자 `team`(팀 이름 또는 id)을 추가한다. 없으면 서버의 "가장 먼저 만들어진 공통 팀" 규칙을 따른다.
- Go 클라이언트(`model.Client4`)의 DM 생성 함수는 기존 시그니처를 그대로 두고, 팀을 받는 함수를 새로 추가한다. 플러그인 호환을 깨지 않기 위해서다.

### 배포 순서

1. 서버 + 웹(같은 저장소의 `platform`, 같이 배포됨) + MCP PR. 서버는 `team_id` 없는 요청도 받으므로 구버전 모바일 앱이 바로 깨지지는 않는다.
2. 모바일 PR. iOS TestFlight와 Android 빌드를 새로 낸다.

구버전 모바일 앱은 서버 배포 후 팀 표시가 어긋날 수 있다(예: 다른 팀 DM이 보이거나, DM을 열 때 엉뚱한 팀 방이 열림). 실사용 전이라 감수하고, 새 빌드를 바로 낸다.

## 알려진 한계

- "닫은 개인 메시지" 설정이 상대방 기준이라 팀 간에 같이 움직인다(위 "하지 않는 것").
- 기존 대화 기록은 한 팀으로만 이관된다.
- 플러그인이 팀 없이 만드는 DM은 "가장 먼저 만들어진 공통 팀"에 생긴다.

## 검증

- 서버: DM·GM을 팀별로 만들고 조회하는 단위 테스트, 이관 마이그레이션 테스트, 사이드바 카테고리와 안 읽은 수 테스트. `team_id` 없는 구버전 요청 테스트.
- 웹: selector와 사이드바 필터 단위 테스트. 운영과 같은 구성(두 팀에 함께 속한 두 사용자)에서 브라우저로 확인한다. 비긴버디에서 보낸 DM이 카드피디아에서 목록, 빠른 전환, 검색, 배지 어디에도 보이지 않아야 한다.
- 모바일: 필터·조회 단위 테스트. iOS 시뮬레이터에서 같은 시나리오를 확인한다.

## 빌더에게 맡기는 것

- 위 변경을 PR과 커밋으로 어떻게 나눌지(서버+웹 PR, 모바일 PR 두 개를 기본으로).
- selector와 헬퍼의 이름, 위치.
- 마이그레이션을 배치 잡으로 돌릴지 한 번에 돌릴지(데이터가 적어서 한 번에 돌려도 된다).
- 검색 쿼리의 연산자 우선순위 버그(`post_store.go`의 `AND B.TeamId = ? OR B.TeamId = ''`)처럼 조사 중 발견한, 이번 변경과 맞닿은 작은 버그를 같이 고칠지.
