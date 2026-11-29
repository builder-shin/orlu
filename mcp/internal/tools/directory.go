package tools

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/orlu/orlu-mcp/internal/orlu"
)

type searchChannelsInput struct {
	Keywords        []string `json:"keywords" jsonschema:"Terms matching channel names or display names. All AND'd."`
	ChannelTypes    string   `json:"channel_types,omitempty" jsonschema:"Comma-separated: public_channel, private_channel. Default: public_channel."`
	IncludeArchived bool     `json:"include_archived,omitempty" jsonschema:"Include archived channels."`
	Limit           int      `json:"limit,omitempty" jsonschema:"Number of results, 1-20. Default 20."`
	ResponseFormat  string   `json:"response_format,omitempty" jsonschema:"'detailed' (default) or 'concise'."`
}

type searchUsersInput struct {
	Keywords       []string `json:"keywords" jsonschema:"Names, usernames, emails, nicknames or positions."`
	Limit          int      `json:"limit,omitempty" jsonschema:"Number of results, 1-20. Default 20."`
	ResponseFormat string   `json:"response_format,omitempty" jsonschema:"'detailed' (default) or 'concise'."`
}

type searchEmojisInput struct {
	Query string `json:"query" jsonschema:"Case-insensitive substring of custom emoji names. Comma-separated for several, e.g. 'party,ship'."`
}

type userProfileInput struct {
	UserID         string `json:"user_id,omitempty" jsonschema:"orlu user ID. Defaults to the current user."`
	ResponseFormat string `json:"response_format,omitempty" jsonschema:"'detailed' (default) or 'concise'."`
}

type listMembersInput struct {
	ChannelID      string `json:"channel_id" jsonschema:"ID of a channel or group DM."`
	Cursor         string `json:"cursor,omitempty" jsonschema:"next_cursor from a previous response."`
	Limit          int    `json:"limit,omitempty" jsonschema:"Members per page, 1-30. Default 30."`
	ResponseFormat string `json:"response_format,omitempty" jsonschema:"'detailed' (default), 'concise' or 'ids_only' (no filtering, no profiles)."`
	IncludeBots    bool   `json:"include_bots,omitempty" jsonschema:"Include bots."`
	IncludeDeleted bool   `json:"include_deleted,omitempty" jsonschema:"Include deactivated users."`
}

func registerDirectory(s *mcp.Server, sess *orlu.Session, logger *slog.Logger) {
	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_search_channels",
		Description: "Search for orlu channels by name or display name. Returns names, IDs, purposes and archive status. Searches public channels by default; private channels are limited to ones the current user is a member of. Use orlu_read_channel to read messages from a known channel." + rawDataNotice,
		Annotations: readOnly,
	}, func(ctx context.Context, in searchChannelsInput) (string, error) {
		return searchChannels(ctx, sess, in)
	})

	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_search_users",
		Description: "Search for orlu users by name, username, email, nickname or position. Use orlu_read_user_profile for details on a known user ID." + rawDataNotice,
		Annotations: readOnly,
	}, func(ctx context.Context, in searchUsersInput) (string, error) {
		term := strings.TrimSpace(strings.Join(in.Keywords, " "))
		if term == "" {
			return "", errors.New("keywords is required")
		}
		limit := clamp(in.Limit, 20, 20)
		users, _, err := sess.Client.SearchUsers(ctx, &model.UserSearch{Term: term, Limit: limit})
		if err != nil {
			return "", err
		}
		var lines []string
		for _, u := range users[:min(len(users), limit)] {
			lines = append(lines, formatUser(u, nil, in.ResponseFormat != "concise"))
		}
		return joinOr(lines, "\n", "no users found"), nil
	})

	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_search_emojis",
		Description: "Search custom emojis in this orlu server by name. Standard Unicode emojis (e.g. thumbsup, heart) are always available and don't need to be searched. Returns up to 200 results.",
		Annotations: readOnly,
	}, func(ctx context.Context, in searchEmojisInput) (string, error) {
		seen := map[string]bool{}
		var names []string
		for _, term := range strings.Split(in.Query, ",") {
			if term = strings.TrimSpace(term); term == "" {
				continue
			}
			emojis, _, err := sess.Client.SearchEmoji(ctx, &model.EmojiSearch{Term: term})
			if err != nil {
				return "", err
			}
			for _, e := range emojis {
				if !seen[e.Name] && len(names) < 200 {
					seen[e.Name] = true
					names = append(names, ":"+e.Name+":")
				}
			}
		}
		if len(seen) == 0 && strings.TrimSpace(in.Query) == "" {
			return "", errors.New("query is required")
		}
		return joinOr(names, "\n", "no custom emojis found"), nil
	})

	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_read_user_profile",
		Description: "Retrieves profile information for an orlu user: name, username, nickname, position, email (when visible), timezone and status. Defaults to the current user. Use orlu_search_users to find a user ID." + rawDataNotice,
		Annotations: readOnly,
	}, func(ctx context.Context, in userProfileInput) (string, error) {
		if err := checkIDs("user_id", in.UserID); err != nil {
			return "", err
		}
		id := in.UserID
		if id == "" {
			id = sess.Me.Id
		}
		u, err := sess.User(ctx, id)
		if err != nil {
			return "", err
		}
		status, _, err := sess.Client.GetUserStatus(ctx, id, "")
		if err != nil {
			status = nil // 상태를 못 읽어도 프로필은 보여 준다
		}
		return formatUser(u, status, in.ResponseFormat != "concise"), nil
	})

	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_list_channel_members",
		Description: "Lists members of an orlu channel or group DM, 30 per page. Does not support DMs. Filters out bots and deactivated users unless asked (ids_only returns all member IDs without filtering). Use the cursor from next_cursor for the next page." + rawDataNotice,
		Annotations: readOnly,
	}, func(ctx context.Context, in listMembersInput) (string, error) {
		return listMembers(ctx, sess, in)
	})
}

func joinOr(lines []string, sep, empty string) string {
	if len(lines) == 0 {
		return empty
	}
	return strings.Join(lines, sep)
}

func formatUser(u *model.User, status *model.Status, detailed bool) string {
	line := userLabel(u)
	if status != nil {
		line += " status=" + status.Status
	}
	if !detailed {
		return line
	}
	var extra []string
	for _, kv := range [][2]string{{"nickname", u.Nickname}, {"position", u.Position}} {
		if kv[1] != "" {
			extra = append(extra, kv[0]+"="+untrustedInline(kv[1]))
		}
	}
	for _, kv := range [][2]string{{"email", u.Email}, {"timezone", u.GetPreferredTimezone()}} {
		if kv[1] != "" {
			extra = append(extra, kv[0]+"="+oneLine(kv[1]))
		}
	}
	if u.IsBot {
		extra = append(extra, "bot")
	}
	if u.DeleteAt > 0 {
		extra = append(extra, "deactivated")
	}
	if len(extra) > 0 {
		line += " " + strings.Join(extra, " ")
	}
	return line
}

func searchChannels(ctx context.Context, sess *orlu.Session, in searchChannelsInput) (string, error) {
	term := strings.TrimSpace(strings.Join(in.Keywords, " "))
	if term == "" {
		return "", errors.New("keywords is required")
	}
	wantPublic, wantPrivate := true, false
	if ct := strings.TrimSpace(in.ChannelTypes); ct != "" {
		types, err := parseChannelTypes(ct)
		if err != nil {
			return "", err
		}
		wantPublic, wantPrivate = types[model.ChannelTypeOpen], types[model.ChannelTypePrivate]
		if !wantPublic && !wantPrivate {
			return "", errors.New("channel_types must be public_channel and/or private_channel")
		}
	}
	limit := clamp(in.Limit, 20, 20)
	teams, err := sess.Teams(ctx)
	if err != nil {
		return "", err
	}

	seen := map[string]bool{}
	var found []*model.Channel
	add := func(c *model.Channel) {
		if !seen[c.Id] && (in.IncludeArchived || c.DeleteAt == 0) {
			seen[c.Id] = true
			found = append(found, c)
		}
	}
	for _, t := range teams {
		if wantPublic {
			chs, _, err := sess.Client.SearchChannels(ctx, t.Id, &model.ChannelSearch{Term: term, IncludeDeleted: in.IncludeArchived})
			if err != nil {
				return "", err
			}
			for _, c := range chs {
				if c.Type == model.ChannelTypeOpen {
					add(c)
				}
			}
		}
		if wantPrivate {
			chs, _, err := sess.Client.AutocompleteChannelsForTeamForSearch(ctx, t.Id, term)
			if err != nil {
				return "", err
			}
			for _, c := range chs {
				if c.Type == model.ChannelTypePrivate {
					add(c)
				}
			}
		}
	}

	teamName := map[string]string{}
	for _, t := range teams {
		teamName[t.Id] = t.DisplayName
	}
	var lines []string
	for _, c := range found[:min(len(found), limit)] {
		line := fmt.Sprintf("#%s (channel_id=%s)", oneLine(c.DisplayName), c.Id)
		if in.ResponseFormat != "concise" {
			kind := "public"
			if c.Type == model.ChannelTypePrivate {
				kind = "private"
			}
			line += fmt.Sprintf(" name=%s type=%s team=%s", c.Name, kind, teamName[c.TeamId])
			if c.DeleteAt > 0 {
				line += " archived"
			}
			if c.Purpose != "" {
				line += " purpose=" + untrustedInline(c.Purpose)
			}
		}
		lines = append(lines, line)
	}
	return joinOr(lines, "\n", "no channels found"), nil
}

func listMembers(ctx context.Context, sess *orlu.Session, in listMembersInput) (string, error) {
	if err := checkIDs("channel_id", in.ChannelID); err != nil {
		return "", err
	}
	ch, err := sess.Channel(ctx, in.ChannelID)
	if err != nil {
		return "", err
	}
	if ch.Type == model.ChannelTypeDirect {
		return "", errors.New("DMs are not supported")
	}
	page, err := decodeCursor(in.Cursor)
	if err != nil {
		return "", err
	}
	limit := clamp(in.Limit, 30, 30)
	members, _, err := sess.Client.GetChannelMembers(ctx, ch.Id, page, limit, "")
	if err != nil {
		return "", err
	}
	ids := make([]string, 0, len(members))
	for _, m := range members {
		ids = append(ids, m.UserId)
	}

	var lines []string
	if in.ResponseFormat == "ids_only" {
		lines = ids
	} else {
		users, err := sess.Users(ctx, ids)
		if err != nil {
			return "", err
		}
		for _, id := range ids {
			u := users[id]
			if u == nil || (u.IsBot && !in.IncludeBots) || (u.DeleteAt > 0 && !in.IncludeDeleted) {
				continue
			}
			lines = append(lines, formatUser(u, nil, in.ResponseFormat != "concise"))
		}
	}
	out := joinOr(lines, "\n", "no members")
	if len(members) >= limit {
		out += "\n\nnext_cursor: " + encodeCursor(page+1)
	}
	return out, nil
}
