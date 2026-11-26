# orlu MCP 연결 안내

Claude가 내 orlu 계정으로 메시지를 검색하고, 읽고, 보낼 수 있게 하는 커넥터입니다. 슬랙 MCP와 같은 방식으로 동작합니다.

- 주소: `https://orlu-mcp.beginbuddy.com/mcp`
- 로그인: 처음 연결할 때 브라우저에서 orlu에 로그인하고 "허용"을 누릅니다. Claude는 **내 권한으로만** 동작하므로, 내가 볼 수 없는 채널은 Claude도 볼 수 없습니다.

## 연결하기

### claude.ai, Claude Desktop

1. claude.ai에서 **설정 → 커넥터 → 커스텀 커넥터 추가**를 엽니다.
2. 이름은 `orlu`, 주소는 `https://orlu-mcp.beginbuddy.com/mcp`를 넣습니다.
3. **연결**을 누르고, 열린 orlu 화면에서 로그인한 뒤 **허용**을 누릅니다.

claude.ai에서 추가한 커넥터는 같은 계정의 Claude Desktop에도 나타납니다.

### Claude Code

```bash
claude mcp add --transport http --scope user orlu https://orlu-mcp.beginbuddy.com/mcp
```

`--scope user`를 빼면 명령을 실행한 폴더에서만 orlu가 보입니다. 윈도우는 PowerShell에서 같은 명령을 실행합니다.

Claude Code에서 `/mcp`를 열고 `orlu`를 골라 인증합니다. 브라우저가 열리면 orlu에 로그인하고 허용을 누릅니다.

## 도구 15개

| 도구 | 하는 일 |
|---|---|
| `orlu_search_public` | 공개 채널의 메시지·파일 검색 |
| `orlu_search_public_and_private` | 비공개 채널, DM, 그룹 DM까지 포함한 검색 |
| `orlu_search_channels` | 채널 이름으로 채널 찾기 |
| `orlu_search_users` | 이름, 아이디, 이메일, 직책으로 사람 찾기 |
| `orlu_search_emojis` | 커스텀 이모지 찾기 |
| `orlu_read_user_profile` | 사람의 프로필, 시간대, 상태 보기(기본은 나) |
| `orlu_list_channel_members` | 채널·그룹 DM의 멤버 목록 |
| `orlu_read_channel` | 채널이나 DM의 최근 메시지 읽기(user_id를 넣으면 그 사람과의 DM) |
| `orlu_read_thread` | 스레드 전체 읽기(원글 먼저, 답글은 오래된 순) |
| `orlu_read_file` | 첨부 파일 읽기(10MB까지, 이미지는 이미지로) |
| `orlu_get_reactions` | 메시지에 달린 이모지 반응과 누른 사람 |
| `orlu_send_message` | 메시지 보내기, 스레드에 답하기 |
| `orlu_send_message_draft` | 메시지를 초안으로 저장(orlu에서 확인하고 직접 보냄) |
| `orlu_create_conversation` | 채널 만들기, DM·그룹 DM 열기 |
| `orlu_add_reaction` | 이모지 반응 달기 |

메시지를 보내거나 채널을 만들 때 Claude는 실행 전에 확인을 받습니다. 보낸 메시지는 내 이름으로 올라갑니다.

## 슬랙 MCP와 다른 점

- 검색은 **내가 참여한 채널**에서만 됩니다. 참여하지 않은 공개 채널의 글은 검색되지 않습니다(채널 찾기는 됩니다).
- 예약 전송과 캔버스는 없습니다.
- 메시지는 슬랙의 `ts` 대신 orlu의 `post_id`로 가리킵니다.

## 다시 로그인해야 할 때

로그인은 **30일** 동안 유지됩니다. 그 뒤에는 도구가 `orlu session expired; reconnect the orlu connector`라고 답합니다. 커넥터 설정(claude.ai) 또는 `/mcp`(Claude Code)에서 orlu를 다시 연결하면 됩니다.

## 개인정보

MCP 서버의 로그에는 도구 이름, user_id, 걸린 시간, 성공 여부만 남습니다. 메시지 본문, 검색어, 파일 내용, 토큰은 남기지 않습니다.
