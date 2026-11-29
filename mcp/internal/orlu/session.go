// Package orlu는 요청한 사용자의 토큰으로 orlu API를 부르는 세션과 요청 안 캐시를 제공한다.
package orlu

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

type Session struct {
	Client  *model.Client4
	Me      *model.User
	SiteURL string
	Loc     *time.Location // 사용자 시간대. 읽지 못하면 UTC

	mu       sync.Mutex
	channels map[string]*model.Channel
	users    map[string]*model.User
	teams    []*model.Team
}

// requestTimeout은 orlu 호출 한 번의 최대 시간이다. 10MB 파일 내려받기도 이 안에 끝난다.
var requestTimeout = 30 * time.Second

// NewClient는 시간 제한이 있는 orlu API 클라이언트를 만든다.
func NewClient(apiURL, token string) *model.Client4 {
	c := model.NewAPIv4Client(apiURL)
	c.HTTPClient = &http.Client{Timeout: requestTimeout}
	c.SetToken(token)
	return c
}

func NewSession(apiURL, siteURL, token string, me *model.User) *Session {
	loc := time.UTC
	if tz := me.GetPreferredTimezone(); tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	return &Session{
		Client:   NewClient(apiURL, token),
		Me:       me,
		Loc:      loc,
		SiteURL:  siteURL,
		channels: map[string]*model.Channel{},
		users:    map[string]*model.User{me.Id: me},
	}
}

// Status는 orlu 응답의 HTTP 상태를 돌려준다. 알 수 없으면 0이다.
func Status(resp *model.Response, err error) int {
	if resp != nil && resp.StatusCode != 0 {
		return resp.StatusCode
	}
	var appErr *model.AppError
	if errors.As(err, &appErr) {
		return appErr.StatusCode
	}
	return 0
}

func (s *Session) Channel(ctx context.Context, id string) (*model.Channel, error) {
	s.mu.Lock()
	ch := s.channels[id]
	s.mu.Unlock()
	if ch != nil {
		return ch, nil
	}
	ch, _, err := s.Client.GetChannel(ctx, id)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.channels[id] = ch
	s.mu.Unlock()
	return ch, nil
}

func (s *Session) User(ctx context.Context, id string) (*model.User, error) {
	s.mu.Lock()
	u := s.users[id]
	s.mu.Unlock()
	if u != nil {
		return u, nil
	}
	u, _, err := s.Client.GetUser(ctx, id, "")
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.users[id] = u
	s.mu.Unlock()
	return u, nil
}

// Users는 캐시에 없는 사용자만 한 번에 가져온다. 찾지 못한 ID는 결과에서 빠진다.
func (s *Session) Users(ctx context.Context, ids []string) (map[string]*model.User, error) {
	out := map[string]*model.User{}
	var missing []string
	s.mu.Lock()
	for _, id := range ids {
		if u := s.users[id]; u != nil {
			out[id] = u
		} else if id != "" {
			missing = append(missing, id)
		}
	}
	s.mu.Unlock()
	if len(missing) == 0 {
		return out, nil
	}
	got, _, err := s.Client.GetUsersByIds(ctx, missing)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	for _, u := range got {
		s.users[u.Id] = u
		out[u.Id] = u
	}
	s.mu.Unlock()
	return out, nil
}

func (s *Session) Teams(ctx context.Context) ([]*model.Team, error) {
	s.mu.Lock()
	teams := s.teams
	s.mu.Unlock()
	if teams != nil {
		return teams, nil
	}
	teams, _, err := s.Client.GetTeamsForUser(ctx, s.Me.Id, "")
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.teams = teams
	s.mu.Unlock()
	return teams, nil
}

// ResolveChannel은 채널 ID를 채널로 바꾼다. 채널이 아니라 사용자 ID이면 그 사람과의 DM 채널을 돌려준다.
// teamID가 있으면 그 팀의 DM을, 없으면 서버가 고른 기본 팀의 DM을 연다.
func (s *Session) ResolveChannel(ctx context.Context, id, teamID string) (*model.Channel, error) {
	ch, chErr := s.Channel(ctx, id)
	if chErr == nil {
		return ch, nil
	}
	if st := Status(nil, chErr); st != http.StatusNotFound && st != http.StatusForbidden {
		return nil, chErr
	}
	if _, err := s.User(ctx, id); err != nil {
		return nil, chErr
	}
	var err error
	if teamID != "" {
		ch, _, err = s.Client.CreateDirectChannelInTeam(ctx, teamID, s.Me.Id, id)
	} else {
		ch, _, err = s.Client.CreateDirectChannel(ctx, s.Me.Id, id)
	}
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.channels[ch.Id] = ch
	s.mu.Unlock()
	return ch, nil
}
