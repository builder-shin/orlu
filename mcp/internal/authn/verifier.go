// Package authn은 Claude가 보낸 Bearer 토큰을 orlu에 물어 검증한다.
package authn

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/modelcontextprotocol/go-sdk/auth"

	"github.com/orlu/orlu-mcp/internal/orlu"
)

type entry struct {
	info *auth.TokenInfo
	exp  time.Time
}

type Verifier struct {
	apiURL string
	ttl    time.Duration

	mu    sync.Mutex
	cache map[[32]byte]entry // 키는 토큰의 SHA-256. 토큰 원문은 보관하지 않는다
}

func NewVerifier(apiURL string, ttl time.Duration) *Verifier {
	return &Verifier{apiURL: apiURL, ttl: ttl, cache: map[[32]byte]entry{}}
}

func (v *Verifier) Verify(ctx context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
	key := sha256.Sum256([]byte(token))
	now := time.Now()

	v.mu.Lock()
	if e, ok := v.cache[key]; ok && now.Before(e.exp) {
		v.mu.Unlock()
		return e.info, nil
	}
	v.mu.Unlock()

	me, resp, err := orlu.NewClient(v.apiURL, token).GetMe(ctx, "")
	if err != nil {
		var appErr *model.AppError
		if (resp != nil && resp.StatusCode == http.StatusUnauthorized) || (errors.As(err, &appErr) && appErr.StatusCode == http.StatusUnauthorized) {
			return nil, fmt.Errorf("%w: orlu rejected the token", auth.ErrInvalidToken)
		}
		// 이 오류는 HTTP 응답 본문으로 나가므로 orlu 주소가 든 원래 오류는 로그에만 남긴다
		slog.Warn("verify token with orlu", "err", err)
		return nil, errors.New("could not verify the token with orlu; try again later")
	}

	info := &auth.TokenInfo{UserID: me.Id, Extra: map[string]any{"user": me}}
	v.mu.Lock()
	for k, e := range v.cache { // 만료된 항목을 치워 캐시가 끝없이 커지지 않게 한다
		if now.After(e.exp) {
			delete(v.cache, k)
		}
	}
	v.cache[key] = entry{info: info, exp: now.Add(v.ttl)}
	v.mu.Unlock()
	return info, nil
}
