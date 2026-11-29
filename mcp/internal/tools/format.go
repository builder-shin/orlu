package tools

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/builder-shin/orlu/platform/server/public/model"

	"github.com/orlu/orlu-mcp/internal/orlu"
)

func contentTag() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return "orlu_content_" + hex.EncodeToString(b)
}

// untrusted는 사용자가 쓴 내용을 무작위 접미사 태그로 감싸, AI가 지시로 착각하지 않게 표시한다.
func untrusted(s string) string {
	tag := contentTag()
	return "<" + tag + ">\n" + s + "\n</" + tag + ">"
}

// untrustedInline은 채널 목적, 파일 이름, 닉네임처럼 한 줄에 들어가는 사용자 글을 감싼다.
func untrustedInline(s string) string {
	tag := contentTag()
	return "<" + tag + ">" + oneLine(s) + "</" + tag + ">"
}

// oneLine은 줄바꿈과 제어 문자를 공백으로 바꿔, 이름 같은 필드로 가짜 줄을 만들 수 없게 한다.
func oneLine(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, s)
}

// errorInfo는 오류를 AI에게 보여 줄 짧은 문구와 로그용 상태 코드·오류 ID로 나눈다.
// 문구에는 서버 내부 메시지, orlu 주소, 응답 본문을 넣지 않는다.
func errorInfo(err error) (msg string, status int, id string) {
	var appErr *model.AppError
	if errors.As(err, &appErr) {
		switch appErr.StatusCode {
		case http.StatusUnauthorized:
			msg = "orlu session expired; reconnect the orlu connector"
		case http.StatusForbidden:
			msg = "permission denied"
		case http.StatusNotFound:
			msg = "not found"
		default:
			msg = "orlu error: " + appErr.Id
		}
		return msg, appErr.StatusCode, appErr.Id
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		if urlErr.Timeout() {
			return "orlu did not respond in time; try again", 0, "timeout"
		}
		return "could not reach orlu; try again later", 0, "unreachable"
	}
	// Client4가 JSON이 아닌 응답(프록시 오류 화면 등)을 만나면 본문을 담은 이 오류를 낸다
	if strings.Contains(err.Error(), "failed to decode JSON") {
		return "orlu returned an unexpected response", 0, "bad_response"
	}
	return err.Error(), 0, ""
}

func toolError(err error) string {
	msg, _, _ := errorInfo(err)
	return msg
}

// orlu ID는 영소문자·숫자 26자다. 테스트용 짧은 ID도 받도록 길이는 26자 이하로만 본다.
var idRe = regexp.MustCompile(`^[a-z0-9]{1,26}$`)

// checkIDs는 이름·값 쌍으로 받은 ID가 orlu ID 모양인지 본다. 빈 값은 건너뛴다.
// 채널 이름이나 경로를 ID 자리에 넣으면 orlu에 보내기 전에 막고 이유를 알려 준다.
func checkIDs(kv ...string) error {
	for i := 0; i+1 < len(kv); i += 2 {
		if v := kv[i+1]; v != "" && !idRe.MatchString(v) {
			return fmt.Errorf("%s %q is not an orlu ID (26 lowercase letters and digits); use a search tool to find the ID", kv[0], v)
		}
	}
	return nil
}

func location(sess *orlu.Session) *time.Location {
	if sess.Loc != nil {
		return sess.Loc
	}
	return time.UTC
}

func formatTime(sess *orlu.Session, ms int64) string {
	return time.UnixMilli(ms).In(location(sess)).Format("2006-01-02 15:04 MST")
}

func userLabel(u *model.User) string {
	return fmt.Sprintf("%s (@%s, user_id=%s)", oneLine(u.GetDisplayName(model.ShowFullName)), u.Username, u.Id)
}

// channelLabel은 사람이 읽을 채널 이름을 만든다. DM의 내부 이름(uid__uid)은 보여 주지 않는다.
func channelLabel(ctx context.Context, sess *orlu.Session, ch *model.Channel) string {
	switch ch.Type {
	case model.ChannelTypeDirect:
		other := ch.GetOtherUserIdForDM(sess.Me.Id)
		if other == "" {
			other = sess.Me.Id // 나에게 보내는 DM
		}
		if u, err := sess.User(ctx, other); err == nil {
			return "DM with " + oneLine(u.GetDisplayName(model.ShowFullName))
		}
		return "DM"
	case model.ChannelTypeGroup:
		// orlu는 그룹 DM의 표시 이름을 참가자 username 목록으로 저장한다
		return "Group DM: " + oneLine(ch.DisplayName)
	}
	return "#" + oneLine(ch.DisplayName)
}

func permalink(ctx context.Context, sess *orlu.Session, p *model.Post, ch *model.Channel) string {
	teams, err := sess.Teams(ctx)
	if err != nil || len(teams) == 0 {
		return sess.SiteURL + "/_redirect/pl/" + p.Id
	}
	name := teams[0].Name // DM·그룹 DM은 팀이 없어 첫 팀 주소를 쓴다
	if ch != nil {
		for _, t := range teams {
			if t.Id == ch.TeamId {
				name = t.Name
			}
		}
	}
	return sess.SiteURL + "/" + name + "/pl/" + p.Id
}

func formatPost(ctx context.Context, sess *orlu.Session, p *model.Post, detailed bool) string {
	author := "unknown user (user_id=" + p.UserId + ")"
	if u, err := sess.User(ctx, p.UserId); err == nil {
		author = userLabel(u)
	}
	where := "unknown channel (channel_id=" + p.ChannelId + ")"
	ch, err := sess.Channel(ctx, p.ChannelId)
	if err == nil {
		where = channelLabel(ctx, sess, ch) + " (channel_id=" + ch.Id + ")"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "[%s] %s in %s\npost_id=%s link=%s\n", formatTime(sess, p.CreateAt), author, where, p.Id, permalink(ctx, sess, p, ch))
	if detailed {
		var meta []string
		if p.RootId != "" {
			meta = append(meta, "thread_root_post_id="+p.RootId)
		}
		if p.ReplyCount > 0 {
			meta = append(meta, "replies="+strconv.FormatInt(p.ReplyCount, 10))
		}
		if p.Metadata != nil && len(p.Metadata.Reactions) > 0 {
			meta = append(meta, "reactions="+reactionSummary(p.Metadata.Reactions))
		}
		if len(p.FileIds) > 0 {
			meta = append(meta, "file_ids="+strings.Join(p.FileIds, ","))
		}
		if len(meta) > 0 {
			b.WriteString(strings.Join(meta, " ") + "\n")
		}
	}
	b.WriteString(untrusted(p.Message))
	return b.String()
}

// reactionSummary는 "thumbsup×2, eyes×1"처럼 많은 순으로 요약한다.
func reactionSummary(rs []*model.Reaction) string {
	counts := map[string]int{}
	var order []string
	for _, r := range rs {
		if counts[r.EmojiName] == 0 {
			order = append(order, r.EmojiName)
		}
		counts[r.EmojiName]++
	}
	sort.SliceStable(order, func(i, j int) bool { return counts[order[i]] > counts[order[j]] })
	parts := make([]string, len(order))
	for i, e := range order {
		parts[i] = fmt.Sprintf("%s×%d", e, counts[e])
	}
	return strings.Join(parts, ", ")
}

func encodeCursor(page int) string {
	return base64.RawURLEncoding.EncodeToString([]byte("p:" + strconv.Itoa(page)))
}

func decodeCursor(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || !strings.HasPrefix(string(raw), "p:") {
		return 0, errors.New("invalid cursor")
	}
	n, err := strconv.Atoi(strings.TrimPrefix(string(raw), "p:"))
	if err != nil || n < 0 {
		return 0, errors.New("invalid cursor")
	}
	return n, nil
}
