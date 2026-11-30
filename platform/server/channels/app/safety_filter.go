// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"context"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/markdown"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

const SafetyContentBlockedErrorID = "app.safety_filter.blocked"

type safetyRules struct {
	phrases []string
	hosts   map[string]bool
}

type safetyRulesContextKey struct{}
type scheduledSafetyActorKey struct{}

// A true marker withholds internal previews. A post ID permits only the
// source checked at publication, even if preview settings later select another link.
// Older posts without a marker keep their existing preview behavior.
const suppressSafetyPermalink = "suppress_safety_permalink"

func normalizeSafetyText(text string) string {
	return strings.Join(strings.Fields(cases.Fold().String(norm.NFKC.String(text))), " ")
}

func (a *App) safetyRules(r request.CTX) *safetyRules {
	if rules, ok := r.Context().Value(safetyRulesContextKey{}).(*safetyRules); ok {
		return rules
	}
	cfg := a.Config().ServiceSettings
	if !model.SafeDereference(cfg.EnableBasicSafety) {
		return nil
	}
	rules := &safetyRules{hosts: make(map[string]bool, len(cfg.BasicSafetyBlockedDomains))}
	for _, p := range cfg.BasicSafetyBlockedPhrases {
		if phrase := normalizeSafetyText(p); phrase != "" {
			rules.phrases = append(rules.phrases, phrase)
		}
	}
	for _, h := range cfg.BasicSafetyBlockedDomains {
		if host := model.BasicSafetyHostname(h); host != "" {
			rules.hosts[host] = true
		}
	}
	return rules
}

// Use one immutable rule set for a logical publish that can write several posts.
func (a *App) withSafetyRules(r request.CTX) request.CTX {
	return r.WithContext(context.WithValue(r.Context(), safetyRulesContextKey{}, a.safetyRules(r)))
}

func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

func safetyPhraseMatches(text, phrase string) bool {
	for start := 0; start < len(text); {
		i := strings.Index(text[start:], phrase)
		if i < 0 {
			return false
		}
		i += start
		before, _ := utf8.DecodeLastRuneInString(text[:i])
		after, _ := utf8.DecodeRuneInString(text[i+len(phrase):])
		if !wordRune(before) && !wordRune(after) {
			return true
		}
		_, step := utf8.DecodeRuneInString(text[i:])
		start = i + step
	}
	return false
}

func (s *safetyRules) blockedURL(dest string) bool {
	u, err := url.Parse(dest)
	if err != nil || u.Host == "" {
		return false
	}
	for host := model.BasicSafetyHostname(u.Hostname()); host != ""; {
		if s.hosts[host] {
			return true
		}
		_, rest, _ := strings.Cut(host, ".")
		host = rest
	}
	return false
}

func (s *safetyRules) blocks(text string) bool {
	if text == "" {
		return false
	}
	normalized := normalizeSafetyText(text)
	for _, phrase := range s.phrases {
		if safetyPhraseMatches(normalized, phrase) {
			return true
		}
	}
	if len(s.hosts) == 0 {
		return false
	}
	if s.blockedURL(text) {
		return true
	}
	blocked := false
	markdown.Inspect(text, func(node any) bool {
		if blocked {
			return false
		}
		var target string
		switch v := node.(type) {
		case *markdown.Autolink:
			target = v.Destination()
		case *markdown.InlineLink:
			target = v.Destination()
		case *markdown.InlineImage:
			target = v.Destination()
		case *markdown.ReferenceLink:
			if v.ReferenceDefinition != nil {
				target = v.ReferenceDefinition.Destination()
			}
		case *markdown.ReferenceImage:
			if v.ReferenceDefinition != nil {
				target = v.ReferenceDefinition.Destination()
			}
		}
		blocked = target != "" && s.blockedURL(target)
		return !blocked
	})
	return blocked
}

func safetyBlocked() *model.AppError {
	return model.NewAppError("ValidateSafetyContent", SafetyContentBlockedErrorID, nil, "", http.StatusBadRequest)
}

func (a *App) validateSafetyFilename(r request.CTX, name string) *model.AppError {
	if rules := a.safetyRules(r); rules != nil && rules.blocks(filepath.Base(name)) {
		return safetyBlocked()
	}
	return nil
}

// Walk only keys rendered by the supported interactive payloads. Query, cookie,
// integration context, submitted form data, and arbitrary properties are private.
func blockDisplayStrings(out []string, v any) []string {
	switch obj := v.(type) {
	case []any:
		for _, item := range obj {
			out = blockDisplayStrings(out, item)
		}
	case []map[string]any:
		for _, item := range obj {
			out = blockDisplayStrings(out, item)
		}
	case map[string]any:
		for k, item := range obj {
			switch k {
			case "text", "title", "label", "tooltip", "placeholder", "alt_text", "altText", "url", "image_url":
				if str, ok := item.(string); ok {
					out = append(out, str)
				} else {
					out = blockDisplayStrings(out, item)
				}
			case "cards", "content", "items", "body", "columns", "header", "fields", "elements", "accessory", "actions", "options", "choices", "facts", "selectAction", "card":
				out = blockDisplayStrings(out, item)
			}
		}
	}
	return out
}

func safetyDisplayStrings(p *model.Post) []string {
	texts := p.AllStrings(model.AllStringsOptions{})
	for _, k := range []string{model.PostPropsOverrideUsername, model.PostPropsWebhookDisplayName, model.PostPropsOverrideIconURL, model.PostPropsOverrideIconEmoji, "card"} {
		if v, ok := p.GetProp(k).(string); ok {
			texts = append(texts, v)
		}
	}
	if strings.HasPrefix(p.Type, model.PostSystemMessagePrefix) {
		for _, k := range []string{"username", "addedUsername", "removedUsername", "old_header", "new_header", "old_purpose", "new_purpose", "old_displayname", "new_displayname", model.PostPropsSharedChannelWorkspaceName} {
			if v, ok := p.GetProp(k).(string); ok {
				texts = append(texts, v)
			}
		}
	}
	for _, k := range []string{model.PostPropsMmBlocks, model.PostPropsBlockKitBlocks, model.PostPropsAdaptiveCards} {
		texts = blockDisplayStrings(texts, p.GetProp(k))
	}
	if actions, ok := p.GetProp(model.PostPropsMmBlocksActions).(map[string]any); ok {
		for _, value := range actions {
			if action, ok := value.(map[string]any); ok && action["type"] == "external" {
				if u, ok := action["url"].(string); ok {
					texts = append(texts, u)
				}
			}
		}
	}
	texts = append(texts, p.InteractiveBlocksImageURLs(true)...)
	for _, at := range p.Attachments() {
		if at == nil {
			continue
		}
		texts = append(texts, at.Fallback, at.AuthorLink, at.TitleLink)
		for _, action := range at.Actions {
			if action != nil {
				texts = append(texts, action.Name, action.Tooltip)
				for _, opt := range action.Options {
					if opt != nil {
						texts = append(texts, opt.Text)
					}
				}
			}
		}
	}
	return texts
}

func (a *App) validateSafetyPostFields(r request.CTX, rules *safetyRules, p *model.Post, creator, existingPostID string, restore bool) *model.AppError {
	for _, text := range safetyDisplayStrings(p) {
		if rules.blocks(text) {
			return safetyBlocked()
		}
	}
	for _, name := range p.Filenames {
		if rules.blocks(filepath.Base(name)) {
			return safetyBlocked()
		}
	}
	if len(p.FileIds) == 0 || len(rules.phrases)+len(rules.hosts) == 0 {
		return nil
	}
	files, err := a.Srv().Store().FileInfo().GetByIds(p.FileIds, restore, false, true)
	if err != nil {
		return model.NewAppError("ValidateSafetyContent", "app.file_info.get.app_error", nil, "", http.StatusInternalServerError)
	}
	for _, f := range files {
		attached := existingPostID != "" && f.PostId == existingPostID
		attachable := f.PostId == "" && (f.CreatorId == creator || f.CreatorId == model.UploadNoUserID)
		if (attached || attachable) && rules.blocks(f.Name) {
			return safetyBlocked()
		}
	}
	return nil
}

// A client-supplied embed has no server-verified source. Rebuild derived media
// from the checked text and permissions, including on scheduled and ephemeral sends.
func (a *App) prepareSafetyPublication(r request.CTX, p *model.Post) *model.AppError {
	if p.GetProp(suppressSafetyPermalink) != nil {
		p.DelProp(suppressSafetyPermalink)
	}
	if p.Metadata != nil && (len(p.Metadata.Embeds) > 0 || len(p.Metadata.Images) > 0) && a.safetyRules(r) != nil {
		metadata := *p.Metadata
		metadata.Embeds = nil
		metadata.Images = nil
		p.Metadata = &metadata
	}
	return a.ValidateSafetyContent(r, p)
}

// ValidateSafetyContent checks a new publication. Only separately authorized
// updates, thread copies and permalink reads may inspect already attached files.
func (a *App) ValidateSafetyContent(r request.CTX, p *model.Post) *model.AppError {
	return a.validateSafetyContent(r, p, p.UserId, "", false)
}

func (a *App) validateSafetyContent(r request.CTX, p *model.Post, creator, existingPostID string, restore bool) *model.AppError {
	rules := a.safetyRules(r)
	if rules == nil {
		return nil
	}
	if err := a.validateSafetyPostFields(r, rules, p, creator, existingPostID, restore); err != nil {
		return err
	}
	// Decide before reading mutable preview settings. An unverified publisher
	// may post a link, but later readers may not expand an unchecked source.
	p.AddProp(suppressSafetyPermalink, true)
	if p.GetPreviewedPostProp() != "" {
		p.DelProp(model.PostPropsPreviewedPost)
	}
	actor := r.Session().UserId
	if verified, ok := r.Context().Value(scheduledSafetyActorKey{}).(string); ok {
		actor = verified
	}
	site := a.GetSiteURL()
	if actor == "" || site == "" || !model.SafeDereference(a.Config().ServiceSettings.EnablePermalinkPreviews) {
		return nil
	}
	link := resolveMetadataURL(a.getFirstLink(r, p.Message), site)
	if !looksLikeAPermalink(link, site) {
		return nil
	}
	primary := r.With(RequestContextWithMaster)
	ref, readErr := a.Srv().Store().Post().GetSingle(primary, link[len(link)-26:], false)
	if store.IsErrNotFound(readErr) {
		return nil
	}
	if readErr != nil {
		return model.NewAppError("ValidateSafetyContent", "app.post.get.app_error", nil, "", http.StatusInternalServerError)
	}
	if ref.Type == model.PostTypeAccountDeletedRoot || ref.Type == model.PostTypeBurnOnRead {
		return nil
	}
	channel, e := a.GetChannel(primary, ref.ChannelId)
	if e != nil {
		return e
	}
	if allowed, _ := a.HasPermissionToReadChannel(primary, actor, channel); !allowed {
		return nil
	}
	// Use the ordinary read path for suppression and retention only after checking
	// the author's channel access. Never materialize a burn-on-read body here.
	ref, e = a.GetSinglePost(primary, ref.Id, false)
	if e != nil {
		if e.StatusCode == http.StatusNotFound || e.StatusCode == http.StatusForbidden {
			return nil
		}
		return e
	}
	if len(ref.FileIds) > 0 && a.fileAttachmentPoliciesActive() {
		subject, e := a.buildFileDownloadSubject(primary, actor)
		if e != nil {
			return e
		}
		if !a.hasFileDownloadPermission(primary, actor, ref.ChannelId, subject) {
			ref = ref.Clone()
			ref.FileIds = nil
			ref.Filenames = nil
		}
	}
	if err := a.validateSafetyPostFields(primary, rules, ref, "", ref.Id, false); err != nil {
		return err
	}
	p.AddProp(suppressSafetyPermalink, ref.Id)
	return nil
}

func (a *App) validateScheduledSafety(r request.CTX, sp *model.ScheduledPost) *model.AppError {
	if a.safetyRules(r) == nil {
		return nil
	}
	p, err := sp.ToPost()
	if err != nil {
		return model.NewAppError("ValidateSafetyContent", "app.save_scheduled_post.save.app_error", nil, "", http.StatusBadRequest)
	}
	return a.ValidateSafetyContent(r, p)
}
