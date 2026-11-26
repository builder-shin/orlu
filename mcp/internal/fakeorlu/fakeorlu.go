// Package fakeorlu는 테스트용 가짜 orlu REST API다. 미리 넣은 데이터로 응답하고 받은 요청을 기록한다.
package fakeorlu

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
)

type Request struct {
	Method string
	Path   string
	Query  string
	Token  string // Authorization의 Bearer 토큰(스킴 대소문자 무시)
	Body   []byte
}

type Server struct {
	URL string

	mu        sync.Mutex
	requests  []Request
	tokens    map[string]string // token -> user id
	users     map[string]*model.User
	teams     []*model.Team
	channels  map[string]*model.Channel
	posts     map[string]*model.Post
	files     map[string]*model.FileInfo
	fileData  map[string][]byte
	reactions map[string][]*model.Reaction
	drafts    []*model.Draft
	emojis    []*model.Emoji
	members   map[string][]string // channel id -> user ids
	// Fail은 "METHOD /api/v4/..." 경로에 대해 지정한 상태 코드로 실패시킨다.
	Fail map[string]int

	mux *http.ServeMux
}

func New(t *testing.T) *Server {
	t.Helper()
	s := &Server{
		tokens:    map[string]string{},
		users:     map[string]*model.User{},
		channels:  map[string]*model.Channel{},
		posts:     map[string]*model.Post{},
		files:     map[string]*model.FileInfo{},
		fileData:  map[string][]byte{},
		reactions: map[string][]*model.Reaction{},
		members:   map[string][]string{},
		Fail:      map[string]int{},
		mux:       http.NewServeMux(),
	}
	s.routes()
	ts := httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(ts.Close)
	s.URL = ts.URL
	return s
}

func (s *Server) AddUser(u *model.User, token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[u.Id] = u
	if token != "" {
		s.tokens[token] = u.Id
	}
}

// AddTeam은 모든 사용자가 속한 팀을 추가한다.
func (s *Server) AddTeam(t *model.Team) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.teams = append(s.teams, t)
}

func (s *Server) AddChannel(c *model.Channel) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.channels[c.Id] = c
}

func (s *Server) AddPost(p *model.Post) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.posts[p.Id] = p
}

func (s *Server) AddFile(f *model.FileInfo, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[f.Id] = f
	s.fileData[f.Id] = data
}

func (s *Server) AddReaction(r *model.Reaction) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reactions[r.PostId] = append(s.reactions[r.PostId], r)
}

func (s *Server) AddDraft(d *model.Draft) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drafts = append(s.drafts, d)
}

func (s *Server) AddEmoji(e *model.Emoji) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.emojis = append(s.emojis, e)
}

func (s *Server) AddMember(channelID, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.members[channelID] = append(s.members[channelID], userID)
}

func containsFold(hay, needle string) bool {
	return strings.Contains(strings.ToLower(hay), strings.ToLower(needle))
}

// Requests는 받은 요청을 순서대로 돌려준다.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

// Count는 "METHOD /api/v4/path" 요청 수를 센다.
func (s *Server) Count(methodPath string) int {
	n := 0
	for _, r := range s.Requests() {
		if r.Method+" "+r.Path == methodPath {
			n++
		}
	}
	return n
}

// LastBody는 "METHOD /api/v4/path" 마지막 요청 본문이다.
func (s *Server) LastBody(methodPath string) []byte {
	var body []byte
	for _, r := range s.Requests() {
		if r.Method+" "+r.Path == methodPath {
			body = r.Body
		}
	}
	return body
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(strings.NewReader(string(body)))
	s.mu.Lock()
	s.requests = append(s.requests, Request{r.Method, r.URL.Path, r.URL.RawQuery, bearer(r), body})
	code, failing := s.Fail[r.Method+" "+r.URL.Path]
	s.mu.Unlock()

	if failing {
		writeErr(w, code, "fake.forced_failure")
		return
	}
	if s.me(r) == nil {
		writeErr(w, http.StatusUnauthorized, "api.context.session_expired.app_error")
		return
	}
	s.mux.ServeHTTP(w, r)
}

// bearer는 실제 orlu처럼 스킴의 대소문자를 가리지 않는다(Client4는 "BEARER"를 보낸다).
func bearer(r *http.Request) string {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "bearer") {
		return ""
	}
	return token
}

func (s *Server) me(r *http.Request) *model.User {
	token := bearer(r)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.users[s.tokens[token]]
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, id string) {
	writeJSON(w, status, model.NewAppError("fakeorlu", id, nil, "internal detail that must not leak", status))
}

// sortedPosts는 글을 최신순으로 돌려준다. keep이 nil이 아니면 그 조건에 맞는 글만 남긴다.
func (s *Server) sortedPosts(keep func(*model.Post) bool) []*model.Post {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*model.Post
	for _, p := range s.posts {
		if keep == nil || keep(p) {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreateAt != out[j].CreateAt {
			return out[i].CreateAt > out[j].CreateAt
		}
		return out[i].Id < out[j].Id
	})
	return out
}

func pageOf[T any](items []T, page, perPage int) []T {
	if perPage <= 0 {
		perPage = 60
	}
	start := page * perPage
	if start >= len(items) {
		return nil
	}
	return items[start:min(start+perPage, len(items))]
}

func postList(posts []*model.Post) *model.PostList {
	l := model.NewPostList()
	for _, p := range posts {
		l.AddPost(p)
		l.AddOrder(p.Id)
	}
	return l
}

func (s *Server) routes() {
	m := s.mux
	m.HandleFunc("POST /api/v4/teams/{id}/channels/search", func(w http.ResponseWriter, r *http.Request) {
		var cs model.ChannelSearch
		_ = json.NewDecoder(r.Body).Decode(&cs)
		s.mu.Lock()
		out := model.ChannelList{}
		for _, c := range s.channels {
			if c.TeamId == r.PathValue("id") && c.Type == model.ChannelTypeOpen && (c.DeleteAt == 0 || cs.IncludeDeleted) &&
				(containsFold(c.Name, cs.Term) || containsFold(c.DisplayName, cs.Term)) {
				out = append(out, c)
			}
		}
		s.mu.Unlock()
		sort.Slice(out, func(i, j int) bool { return out[i].Id < out[j].Id })
		writeJSON(w, 200, out)
	})
	m.HandleFunc("GET /api/v4/teams/{id}/channels/search_autocomplete", func(w http.ResponseWriter, r *http.Request) {
		term := r.URL.Query().Get("name")
		s.mu.Lock()
		out := model.ChannelList{}
		for _, c := range s.channels {
			if c.TeamId == r.PathValue("id") && (containsFold(c.Name, term) || containsFold(c.DisplayName, term)) {
				out = append(out, c)
			}
		}
		s.mu.Unlock()
		sort.Slice(out, func(i, j int) bool { return out[i].Id < out[j].Id })
		writeJSON(w, 200, out)
	})
	m.HandleFunc("POST /api/v4/users/search", func(w http.ResponseWriter, r *http.Request) {
		var us model.UserSearch
		_ = json.NewDecoder(r.Body).Decode(&us)
		s.mu.Lock()
		out := []*model.User{}
		for _, u := range s.users {
			if containsFold(u.Username, us.Term) || containsFold(u.FirstName+" "+u.LastName, us.Term) {
				out = append(out, u)
			}
		}
		s.mu.Unlock()
		sort.Slice(out, func(i, j int) bool { return out[i].Id < out[j].Id })
		writeJSON(w, 200, out)
	})
	m.HandleFunc("POST /api/v4/emoji/search", func(w http.ResponseWriter, r *http.Request) {
		var es model.EmojiSearch
		_ = json.NewDecoder(r.Body).Decode(&es)
		s.mu.Lock()
		out := []*model.Emoji{}
		for _, e := range s.emojis {
			if containsFold(e.Name, es.Term) {
				out = append(out, e)
			}
		}
		s.mu.Unlock()
		writeJSON(w, 200, out)
	})
	m.HandleFunc("GET /api/v4/users/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, &model.Status{UserId: r.PathValue("id"), Status: model.StatusOnline})
	})
	m.HandleFunc("GET /api/v4/channels/{id}/members", func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		s.mu.Lock()
		ids := append([]string(nil), s.members[r.PathValue("id")]...)
		s.mu.Unlock()
		out := model.ChannelMembers{}
		for _, id := range pageOf(ids, page, perPage) {
			out = append(out, model.ChannelMember{ChannelId: r.PathValue("id"), UserId: id})
		}
		writeJSON(w, 200, out)
	})
	m.HandleFunc("POST /api/v4/posts/search", func(w http.ResponseWriter, r *http.Request) {
		var params model.SearchParameter
		_ = json.NewDecoder(r.Body).Decode(&params)
		page, perPage := 0, 60
		if params.Page != nil {
			page = *params.Page
		}
		if params.PerPage != nil {
			perPage = *params.PerPage
		}
		writeJSON(w, 200, postList(pageOf(s.sortedPosts(nil), page, perPage)))
	})
	m.HandleFunc("POST /api/v4/files/search", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		l := &model.FileInfoList{Order: []string{}, FileInfos: map[string]*model.FileInfo{}}
		ids := make([]string, 0, len(s.files))
		for id := range s.files {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			l.Order = append(l.Order, id)
			l.FileInfos[id] = s.files[id]
		}
		s.mu.Unlock()
		writeJSON(w, 200, l)
	})
	m.HandleFunc("GET /api/v4/users/me", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.me(r))
	})
	m.HandleFunc("GET /api/v4/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		u := s.users[r.PathValue("id")]
		s.mu.Unlock()
		if u == nil {
			writeErr(w, 404, "app.user.missing_account.const")
			return
		}
		writeJSON(w, 200, u)
	})
	m.HandleFunc("POST /api/v4/users/ids", func(w http.ResponseWriter, r *http.Request) {
		var ids []string
		_ = json.NewDecoder(r.Body).Decode(&ids)
		s.mu.Lock()
		out := []*model.User{}
		for _, id := range ids {
			if u := s.users[id]; u != nil {
				out = append(out, u)
			}
		}
		s.mu.Unlock()
		writeJSON(w, 200, out)
	})
	m.HandleFunc("GET /api/v4/users/{id}/teams", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		out := append([]*model.Team{}, s.teams...)
		s.mu.Unlock()
		writeJSON(w, 200, out)
	})
	m.HandleFunc("GET /api/v4/channels/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		c := s.channels[r.PathValue("id")]
		s.mu.Unlock()
		if c == nil {
			writeErr(w, 404, "app.channel.get.existing.app_error")
			return
		}
		writeJSON(w, 200, c)
	})
	m.HandleFunc("POST /api/v4/channels/direct", func(w http.ResponseWriter, r *http.Request) {
		var ids []string
		_ = json.NewDecoder(r.Body).Decode(&ids)
		if len(ids) != 2 {
			writeErr(w, 400, "api.channel.create_direct_channel.invalid_user.app_error")
			return
		}
		name := model.GetDMNameFromIds(ids[0], ids[1])
		s.mu.Lock()
		var c *model.Channel
		for _, existing := range s.channels {
			if existing.Type == model.ChannelTypeDirect && existing.Name == name {
				c = existing // 실제 orlu처럼 이미 있는 DM을 돌려준다
			}
		}
		s.mu.Unlock()
		if c == nil {
			c = &model.Channel{Id: model.NewId(), Type: model.ChannelTypeDirect, Name: name}
			s.AddChannel(c)
		}
		writeJSON(w, 201, c)
	})
	m.HandleFunc("GET /api/v4/channels/{id}/posts", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		id := r.PathValue("id")
		if since := q.Get("since"); since != "" {
			ms, _ := strconv.ParseInt(since, 10, 64)
			writeJSON(w, 200, postList(s.sortedPosts(func(p *model.Post) bool { return p.ChannelId == id && p.UpdateAt >= ms })))
			return
		}
		page, _ := strconv.Atoi(q.Get("page"))
		perPage, _ := strconv.Atoi(q.Get("per_page"))
		writeJSON(w, 200, postList(pageOf(s.sortedPosts(func(p *model.Post) bool { return p.ChannelId == id && p.DeleteAt == 0 }), page, perPage)))
	})
	m.HandleFunc("GET /api/v4/posts/{id}/thread", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		p := s.posts[r.PathValue("id")]
		s.mu.Unlock()
		if p == nil {
			writeErr(w, 404, "app.post.get.app_error")
			return
		}
		root := p.Id
		if p.RootId != "" {
			root = p.RootId // 실제 orlu처럼 답글 ID로도 스레드 전체를 준다
		}
		writeJSON(w, 200, postList(s.sortedPosts(func(p *model.Post) bool { return p.Id == root || p.RootId == root })))
	})
	m.HandleFunc("GET /api/v4/files/{id}/info", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		fi := s.files[r.PathValue("id")]
		s.mu.Unlock()
		if fi == nil {
			writeErr(w, 404, "app.file_info.get.app_error")
			return
		}
		writeJSON(w, 200, fi)
	})
	m.HandleFunc("GET /api/v4/files/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		data, ok := s.fileData[r.PathValue("id")]
		s.mu.Unlock()
		if !ok {
			writeErr(w, 404, "app.file_info.get.app_error")
			return
		}
		_, _ = w.Write(data)
	})
	m.HandleFunc("POST /api/v4/posts", func(w http.ResponseWriter, r *http.Request) {
		var p model.Post
		_ = json.NewDecoder(r.Body).Decode(&p)
		p.Id, p.UserId, p.CreateAt = model.NewId(), s.me(r).Id, time.Now().UnixMilli()
		p.UpdateAt = p.CreateAt
		s.AddPost(&p)
		writeJSON(w, 201, &p)
	})
	m.HandleFunc("GET /api/v4/posts/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		p := s.posts[r.PathValue("id")]
		s.mu.Unlock()
		if p == nil {
			writeErr(w, 404, "app.post.get.app_error")
			return
		}
		writeJSON(w, 200, p)
	})
	m.HandleFunc("POST /api/v4/drafts", func(w http.ResponseWriter, r *http.Request) {
		var d model.Draft
		_ = json.NewDecoder(r.Body).Decode(&d)
		s.AddDraft(&d)
		writeJSON(w, 201, &d)
	})
	m.HandleFunc("GET /api/v4/users/{id}/teams/{tid}/drafts", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		out := []*model.Draft{}
		for _, d := range s.drafts {
			if d.UserId == r.PathValue("id") {
				out = append(out, d)
			}
		}
		s.mu.Unlock()
		writeJSON(w, 200, out)
	})
	m.HandleFunc("POST /api/v4/channels", func(w http.ResponseWriter, r *http.Request) {
		var c model.Channel
		_ = json.NewDecoder(r.Body).Decode(&c)
		s.mu.Lock()
		for _, existing := range s.channels {
			if existing.TeamId == c.TeamId && existing.Name == c.Name {
				s.mu.Unlock()
				writeErr(w, 400, "store.sql_channel.save_channel.exists.app_error")
				return
			}
		}
		s.mu.Unlock()
		if !model.IsValidChannelIdentifier(c.Name) {
			writeErr(w, 400, "model.channel.is_valid.name.app_error")
			return
		}
		c.Id = model.NewId()
		s.AddChannel(&c)
		s.AddMember(c.Id, s.me(r).Id)
		writeJSON(w, 201, &c)
	})
	m.HandleFunc("POST /api/v4/channels/{id}/members", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			UserIDs []string `json:"user_ids"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		out := []*model.ChannelMember{}
		for _, id := range body.UserIDs {
			s.AddMember(r.PathValue("id"), id)
			out = append(out, &model.ChannelMember{ChannelId: r.PathValue("id"), UserId: id})
		}
		writeJSON(w, 201, out)
	})
	m.HandleFunc("POST /api/v4/channels/group", func(w http.ResponseWriter, r *http.Request) {
		var ids []string
		_ = json.NewDecoder(r.Body).Decode(&ids)
		c := &model.Channel{Id: model.NewId(), Type: model.ChannelTypeGroup, Name: model.NewId(), DisplayName: strings.Join(ids, ", ")}
		s.AddChannel(c)
		writeJSON(w, 201, c)
	})
	m.HandleFunc("POST /api/v4/reactions", func(w http.ResponseWriter, r *http.Request) {
		var re model.Reaction
		_ = json.NewDecoder(r.Body).Decode(&re)
		s.AddReaction(&re)
		writeJSON(w, 200, &re)
	})
	m.HandleFunc("GET /api/v4/posts/{id}/reactions", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		out := append([]*model.Reaction{}, s.reactions[r.PathValue("id")]...)
		s.mu.Unlock()
		writeJSON(w, 200, out)
	})
}
