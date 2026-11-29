package tools

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/orlu/orlu-mcp/internal/orlu"
)

const channelExistsError = "store.sql_channel.save_channel.exists.app_error"

type sendInput struct {
	ChannelID    string `json:"channel_id" jsonschema:"Channel ID, or a user ID to message that user in a DM."`
	Message      string `json:"message" jsonschema:"Message text. Markdown is supported."`
	ThreadPostID string `json:"thread_post_id,omitempty" jsonschema:"Reply in the thread of this post (the root or any reply in it)."`
	TeamID       string `json:"team_id,omitempty" jsonschema:"Team for the direct message. Defaults to the earliest team you share. Only used when channel_id is a user ID."`
}

type createConversationInput struct {
	ChannelName string   `json:"channel_name,omitempty" jsonschema:"Create a channel with this display name. Omit to open a DM or group DM with user_ids."`
	IsPrivate   bool     `json:"is_private,omitempty" jsonschema:"Create a private channel instead of a public one."`
	UserIDs     []string `json:"user_ids,omitempty" jsonschema:"Users to add to the new channel, or the 1-7 other people in the DM or group DM."`
	TeamID      string   `json:"team_id,omitempty" jsonschema:"Team for the new channel (required only when you belong to several teams), or for the DM or group DM. DMs default to the earliest team you share."`
}

type reactionInput struct {
	PostID string `json:"post_id" jsonschema:"orlu post ID."`
	Emoji  string `json:"emoji" jsonschema:"Emoji name without colons, e.g. thumbsup. Custom emojis work too."`
}

func registerWrite(s *mcp.Server, sess *orlu.Session, logger *slog.Logger) {
	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_send_message",
		Description: "Sends a message as the current user to an orlu channel, DM or group DM, or as a reply in a thread. Pass a user_id as channel_id to DM that user. Returns a link to the message.",
		Annotations: writeAnnotations(false),
	}, func(ctx context.Context, in sendInput) (string, error) {
		ch, root, err := sendTarget(ctx, sess, in)
		if err != nil {
			return "", err
		}
		p, _, err := sess.Client.CreatePost(ctx, &model.Post{ChannelId: ch.Id, RootId: root, Message: in.Message})
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("sent to %s (channel_id=%s)\npost_id=%s link=%s", channelLabel(ctx, sess, ch), ch.Id, p.Id, permalink(ctx, sess, p, ch)), nil
	})

	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_send_message_draft",
		Description: "Saves a message as a draft in an orlu channel, DM or thread so the current user can review and send it in orlu. Refuses to overwrite an existing draft there.",
		Annotations: writeAnnotations(false),
	}, func(ctx context.Context, in sendInput) (string, error) {
		return saveDraft(ctx, sess, in)
	})

	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_create_conversation",
		Description: "Creates an orlu channel (give channel_name; public unless is_private) and optionally adds user_ids to it, or opens a DM (1 user) or group DM (2-7 users) when channel_name is omitted.",
		Annotations: writeAnnotations(false),
	}, func(ctx context.Context, in createConversationInput) (string, error) {
		if err := checkIDs("team_id", in.TeamID); err != nil {
			return "", err
		}
		for _, id := range in.UserIDs {
			if err := checkIDs("user_ids", strings.TrimSpace(id)); err != nil {
				return "", err
			}
		}
		if strings.TrimSpace(in.ChannelName) != "" {
			return createChannel(ctx, sess, in)
		}
		return openDM(ctx, sess, in.UserIDs, in.TeamID)
	})

	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_add_reaction",
		Description: "Adds an emoji reaction from the current user to an orlu message. Succeeds if the reaction is already there.",
		Annotations: writeAnnotations(true),
	}, func(ctx context.Context, in reactionInput) (string, error) {
		emoji := strings.Trim(strings.TrimSpace(in.Emoji), ":")
		if in.PostID == "" || emoji == "" {
			return "", errors.New("post_id and emoji are required")
		}
		if err := checkIDs("post_id", in.PostID); err != nil {
			return "", err
		}
		if _, _, err := sess.Client.SaveReaction(ctx, &model.Reaction{UserId: sess.Me.Id, PostId: in.PostID, EmojiName: emoji}); err != nil {
			return "", err
		}
		return fmt.Sprintf("added :%s: to post_id=%s", emoji, in.PostID), nil
	})
}

// sendTarget은 보낼 채널과 스레드 원글 ID를 정한다. 답글에 답해도 원글에 달린다.
func sendTarget(ctx context.Context, sess *orlu.Session, in sendInput) (*model.Channel, string, error) {
	if in.ChannelID == "" || strings.TrimSpace(in.Message) == "" {
		return nil, "", errors.New("channel_id and message are required")
	}
	if err := checkIDs("channel_id", in.ChannelID, "thread_post_id", in.ThreadPostID, "team_id", in.TeamID); err != nil {
		return nil, "", err
	}
	teamID, err := dmTeamID(ctx, sess, in.TeamID)
	if err != nil {
		return nil, "", err
	}
	ch, err := sess.ResolveChannel(ctx, in.ChannelID, teamID)
	if err != nil {
		return nil, "", err
	}
	if in.ThreadPostID == "" {
		return ch, "", nil
	}
	p, _, err := sess.Client.GetPost(ctx, in.ThreadPostID, "")
	if err != nil {
		return nil, "", err
	}
	if p.ChannelId != ch.Id {
		return nil, "", errors.New("thread_post_id is not in this channel")
	}
	if p.RootId != "" {
		return ch, p.RootId, nil
	}
	return ch, p.Id, nil
}

func saveDraft(ctx context.Context, sess *orlu.Session, in sendInput) (string, error) {
	ch, root, err := sendTarget(ctx, sess, in)
	if err != nil {
		return "", err
	}
	teamID := ch.TeamId
	if teamID == "" { // DM·그룹 DM 초안은 어느 팀으로 물어도 함께 나온다
		teams, err := sess.Teams(ctx)
		if err != nil {
			return "", err
		}
		if len(teams) == 0 {
			return "", errors.New("you are not a member of any team")
		}
		teamID = teams[0].Id
	}
	drafts, _, err := sess.Client.GetDrafts(ctx, sess.Me.Id, teamID)
	if err != nil {
		return "", err
	}
	for _, d := range drafts {
		if d.ChannelId == ch.Id && d.RootId == root {
			return "", errors.New("a draft already exists for this channel/thread; edit or delete it in orlu first")
		}
	}
	if _, _, err := sess.Client.UpsertDraft(ctx, &model.Draft{UserId: sess.Me.Id, ChannelId: ch.Id, RootId: root, Message: in.Message}); err != nil {
		return "", err
	}
	return fmt.Sprintf("draft saved in %s (channel_id=%s); open orlu to review and send it", channelLabel(ctx, sess, ch), ch.Id), nil
}

var channelNameStrip = regexp.MustCompile(`[^a-z0-9_-]+`)

// sanitizeChannelName은 표시 이름을 orlu 채널 name 규칙(소문자·숫자·-·_, 64자)에 맞춘다. 남는 글자가 없으면(한글 이름 등) 무작위 이름을 쓴다.
func sanitizeChannelName(display string) string {
	s := strings.Join(strings.Fields(strings.ToLower(display)), "-")
	s = strings.Trim(channelNameStrip.ReplaceAllString(s, ""), "-_")
	if len(s) > model.ChannelNameMaxLength {
		s = strings.TrimRight(s[:model.ChannelNameMaxLength], "-_")
	}
	if len(s) < 2 {
		return "ch-" + model.NewId()[:12]
	}
	return s
}

func pickTeam(ctx context.Context, sess *orlu.Session, teamID string) (*model.Team, error) {
	teams, err := sess.Teams(ctx)
	if err != nil {
		return nil, err
	}
	if teamID != "" {
		for _, t := range teams {
			if t.Id == teamID {
				return t, nil
			}
		}
		return nil, errors.New("you are not a member of team_id " + teamID)
	}
	switch len(teams) {
	case 0:
		return nil, errors.New("you are not a member of any team")
	case 1:
		return teams[0], nil
	}
	names := make([]string, len(teams))
	for i, t := range teams {
		names[i] = fmt.Sprintf("%s (team_id=%s)", oneLine(t.DisplayName), t.Id)
	}
	return nil, errors.New("you belong to several teams; pass team_id, one of: " + strings.Join(names, ", "))
}

func createChannel(ctx context.Context, sess *orlu.Session, in createConversationInput) (string, error) {
	team, err := pickTeam(ctx, sess, in.TeamID)
	if err != nil {
		return "", err
	}
	display := strings.TrimSpace(in.ChannelName)
	if r := []rune(display); len(r) > model.ChannelDisplayNameMaxRunes {
		display = string(r[:model.ChannelDisplayNameMaxRunes])
	}
	typ := model.ChannelTypeOpen
	if in.IsPrivate {
		typ = model.ChannelTypePrivate
	}
	want := &model.Channel{TeamId: team.Id, Name: sanitizeChannelName(display), DisplayName: display, Type: typ}
	ch, _, err := sess.Client.CreateChannel(ctx, want)
	var appErr *model.AppError
	if errors.As(err, &appErr) && appErr.Id == channelExistsError {
		// 이름이 겹치면 짧은 꼬리를 붙여 한 번만 다시 시도한다
		want.Name = strings.TrimRight(want.Name[:min(len(want.Name), model.ChannelNameMaxLength-5)], "-_") + "-" + model.NewId()[:4]
		ch, _, err = sess.Client.CreateChannel(ctx, want)
	}
	if err != nil {
		return "", err
	}

	kind := "public"
	if typ == model.ChannelTypePrivate {
		kind = "private"
	}
	out := fmt.Sprintf("created %s channel #%s (channel_id=%s) name=%s link=%s/%s/channels/%s", kind, oneLine(ch.DisplayName), ch.Id, ch.Name, sess.SiteURL, team.Name, ch.Name)
	if others := otherUsers(sess, in.UserIDs); len(others) > 0 {
		if _, _, err := sess.Client.AddChannelMembers(ctx, ch.Id, "", others); err != nil {
			return "", fmt.Errorf("created channel_id=%s but adding members failed: %s", ch.Id, toolError(err))
		}
		out += fmt.Sprintf("\nadded %d members", len(others))
	}
	return out, nil
}

// otherUsers는 빈 값, 중복, 나를 뺀 user_id 목록이다.
func otherUsers(sess *orlu.Session, ids []string) []string {
	seen := map[string]bool{sess.Me.Id: true, "": true}
	var out []string
	for _, id := range ids {
		if id = strings.TrimSpace(id); !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// dmTeamID는 team_id를 내가 속한 팀으로 확인한다. 비면 ""로 두어 서버가 기본 팀을 고르게 한다.
func dmTeamID(ctx context.Context, sess *orlu.Session, teamID string) (string, error) {
	if teamID == "" {
		return "", nil
	}
	team, err := pickTeam(ctx, sess, teamID)
	if err != nil {
		return "", err
	}
	return team.Id, nil
}

func openDM(ctx context.Context, sess *orlu.Session, ids []string, teamID string) (string, error) {
	teamID, err := dmTeamID(ctx, sess, teamID)
	if err != nil {
		return "", err
	}
	others := otherUsers(sess, ids)
	var ch *model.Channel
	switch {
	case len(others) == 1 && teamID != "":
		ch, _, err = sess.Client.CreateDirectChannelInTeam(ctx, teamID, sess.Me.Id, others[0])
	case len(others) == 1:
		ch, _, err = sess.Client.CreateDirectChannel(ctx, sess.Me.Id, others[0])
	case len(others) >= 2 && len(others) <= 7 && teamID != "":
		ch, _, err = sess.Client.CreateGroupChannelInTeam(ctx, teamID, append(others, sess.Me.Id))
	case len(others) >= 2 && len(others) <= 7:
		ch, _, err = sess.Client.CreateGroupChannel(ctx, append(others, sess.Me.Id))
	default:
		return "", errors.New("give channel_name to create a channel, or 1-7 other user_ids for a DM or group DM")
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("opened %s (channel_id=%s); use orlu_send_message to write in it", channelLabel(ctx, sess, ch), ch.Id), nil
}
