package tools

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/orlu/orlu-mcp/internal/orlu"
)

type searchInput struct {
	Keywords       []string `json:"keywords,omitempty" jsonschema:"Lexical search terms. Each element is a single word or an exact phrase in double quotes. All elements are AND'd."`
	Filters        string   `json:"filters,omitempty" jsonschema:"orlu search modifiers, e.g. 'from:username in:channel-name on:2026-11-01 before:2026-11-30 after:2026-11-01'. Use usernames and channel names (not IDs)."`
	After          string   `json:"after,omitempty" jsonschema:"Only results after this date (YYYY-MM-DD)."`
	Before         string   `json:"before,omitempty" jsonschema:"Only results before this date (YYYY-MM-DD)."`
	ContentTypes   string   `json:"content_types,omitempty" jsonschema:"Comma-separated: messages, files. Default: messages."`
	Limit          int      `json:"limit,omitempty" jsonschema:"Number of results, 1-20. Default 20."`
	Cursor         string   `json:"cursor,omitempty" jsonschema:"next_cursor from a previous response."`
	ResponseFormat string   `json:"response_format,omitempty" jsonschema:"'detailed' (default) or 'concise'."`
}

type searchAllInput struct {
	searchInput
	ChannelTypes string `json:"channel_types,omitempty" jsonschema:"Comma-separated: public_channel, private_channel, mpim (group DMs), im (DMs). Default: all four."`
}

var channelTypeNames = map[string]model.ChannelType{
	"public_channel":  model.ChannelTypeOpen,
	"private_channel": model.ChannelTypePrivate,
	"mpim":            model.ChannelTypeGroup,
	"im":              model.ChannelTypeDirect,
}

const searchTips = " Split the query into keywords (subject terms) and filters (people, channels, dates). Requires at least one of keywords or filters. Semantic search is not available. If there are 0 results, broaden by removing filters or simplifying keywords."

func registerSearch(s *mcp.Server, sess *orlu.Session, logger *slog.Logger) {
	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_search_public",
		Description: "Searches messages and files in public orlu channels. Searches only public channels the current user has joined (orlu search does not cover channels you are not a member of). Does not generally require user consent." + searchTips + rawDataNotice,
		Annotations: readOnly,
	}, func(ctx context.Context, in searchInput) (string, error) {
		return search(ctx, sess, in, map[model.ChannelType]bool{model.ChannelTypeOpen: true})
	})

	addTool(s, logger, sess, &mcp.Tool{
		Name:        "orlu_search_public_and_private",
		Description: "Searches messages and files in public channels, private channels, DMs and group DMs the current user is a member of. Request and wait for user consent before using this tool." + searchTips + rawDataNotice,
		Annotations: readOnly,
	}, func(ctx context.Context, in searchAllInput) (string, error) {
		types, err := parseChannelTypes(in.ChannelTypes)
		if err != nil {
			return "", err
		}
		return search(ctx, sess, in.searchInput, types)
	})
}

func parseChannelTypes(s string) (map[model.ChannelType]bool, error) {
	out := map[model.ChannelType]bool{}
	if strings.TrimSpace(s) == "" {
		for _, t := range channelTypeNames {
			out[t] = true
		}
		return out, nil
	}
	for _, name := range strings.Split(s, ",") {
		t, ok := channelTypeNames[strings.TrimSpace(name)]
		if !ok {
			return nil, fmt.Errorf("unknown channel type %q; use public_channel, private_channel, mpim, im", strings.TrimSpace(name))
		}
		out[t] = true
	}
	return out, nil
}

func searchTerms(in searchInput) (string, error) {
	var parts []string
	for _, k := range in.Keywords {
		if k = strings.TrimSpace(k); k != "" {
			parts = append(parts, k)
		}
	}
	if f := strings.TrimSpace(in.Filters); f != "" {
		parts = append(parts, f)
	}
	if len(parts) == 0 {
		return "", errors.New("keywords or filters is required")
	}
	if in.After != "" {
		parts = append(parts, "after:"+in.After)
	}
	if in.Before != "" {
		parts = append(parts, "before:"+in.Before)
	}
	return strings.Join(parts, " "), nil
}

// clamp는 0(미지정)이면 def, 아니면 1..max로 자른다.
func clamp(n, def, max int) int {
	if n <= 0 {
		return def
	}
	return min(n, max)
}

func search(ctx context.Context, sess *orlu.Session, in searchInput, allowed map[model.ChannelType]bool) (string, error) {
	terms, err := searchTerms(in)
	if err != nil {
		return "", err
	}
	page, err := decodeCursor(in.Cursor)
	if err != nil {
		return "", err
	}
	limit := clamp(in.Limit, 20, 20)
	detailed := in.ResponseFormat != "concise"
	_, offset := time.Now().In(location(sess)).Zone()
	params := &model.SearchParameter{Terms: &terms, IsOrSearch: new(false), TimeZoneOffset: &offset, Page: &page, PerPage: &limit}

	wantMessages, wantFiles := true, false
	if ct := strings.TrimSpace(in.ContentTypes); ct != "" {
		wantMessages, wantFiles = strings.Contains(ct, "messages"), strings.Contains(ct, "files")
		if !wantMessages && !wantFiles {
			return "", errors.New("content_types must include messages and/or files")
		}
	}

	visible := func(channelID string) *model.Channel {
		ch, err := sess.Channel(ctx, channelID)
		if err != nil || !allowed[ch.Type] {
			return nil
		}
		return ch
	}

	var blocks []string
	more := false
	if wantMessages {
		list, _, err := sess.Client.SearchPostsWithParams(ctx, "", params)
		if err != nil {
			return "", err
		}
		more = more || len(list.Order) >= limit
		var posts []*model.Post
		for _, p := range ordered(list) {
			if visible(p.ChannelId) != nil {
				posts = append(posts, p)
			}
		}
		if len(posts) > 0 {
			blocks = append(blocks, formatPosts(ctx, sess, posts, detailed))
		}
	}
	if wantFiles {
		list, _, err := sess.Client.SearchFilesWithParams(ctx, "", params)
		if err != nil {
			return "", err
		}
		more = more || len(list.Order) >= limit
		creators := make([]string, 0, len(list.Order))
		for _, id := range list.Order {
			if fi := list.FileInfos[id]; fi != nil {
				creators = append(creators, fi.CreatorId)
			}
		}
		_, _ = sess.Users(ctx, creators) // 캐시만 채운다. 실패하면 formatFile이 하나씩 다시 시도한다
		for _, id := range list.Order {
			if fi := list.FileInfos[id]; fi != nil {
				if ch := visible(fi.ChannelId); ch != nil {
					blocks = append(blocks, formatFile(ctx, sess, fi, ch))
				}
			}
		}
	}

	out := "no results"
	if len(blocks) > 0 {
		out = strings.Join(blocks, "\n\n")
	}
	if more {
		out += "\n\nnext_cursor: " + encodeCursor(page+1)
	}
	return out, nil
}

func formatFile(ctx context.Context, sess *orlu.Session, fi *model.FileInfo, ch *model.Channel) string {
	by := "user_id=" + fi.CreatorId
	if u, err := sess.User(ctx, fi.CreatorId); err == nil {
		by = userLabel(u)
	}
	return fmt.Sprintf("[%s] file %s (file_id=%s, %d bytes, %s) by %s in %s (channel_id=%s) post_id=%s",
		formatTime(sess, fi.CreateAt), untrustedInline(fi.Name), fi.Id, fi.Size, fi.MimeType, by, channelLabel(ctx, sess, ch), ch.Id, fi.PostId)
}
