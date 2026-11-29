// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package web

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/gorilla/mux"

	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
)

// orlu 데스크톱 설치 파일은 R2에 버전이 붙은 이름으로 올라간다(docs/desktop-auto-update.md).
// 다운로드 페이지가 고정 주소를 쓸 수 있게 latest*.yml의 버전을 읽어 그 파일로 넘겨 준다.
var desktopUpdatesURL = "https://updates.beginbuddy.com"

type desktopDownload struct {
	dir, latest, file string
}

var desktopDownloads = map[string]desktopDownload{
	"win":       {"win", "latest.yml", "orlu-desktop-Setup-%s.exe"},
	"mac-arm64": {"mac", "latest-mac.yml", "orlu-desktop-%s-mac-arm64.dmg"},
	"mac-x64":   {"mac", "latest-mac.yml", "orlu-desktop-%s-mac-x64.dmg"},
}

// 버전은 리다이렉트 주소에 들어가므로 숫자와 점만 받는다
var latestVersionRe = regexp.MustCompile(`(?m)^version:\s*['"]?(\d+\.\d+\.\d+)['"]?\s*$`)

var desktopDownloadClient = &http.Client{Timeout: 10 * time.Second}

func desktopDownloadHandler(w http.ResponseWriter, r *http.Request) {
	d, ok := desktopDownloads[mux.Vars(r)["target"]]
	if !ok {
		http.NotFound(w, r)
		return
	}

	version, err := latestDesktopVersion(d)
	if err != nil {
		mlog.Warn("Failed to read latest desktop version", mlog.Err(err))
		http.Error(w, "설치 파일을 찾지 못했습니다. 잠시 뒤 다시 시도해 주세요.", http.StatusBadGateway)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, fmt.Sprintf("%s/%s/"+d.file, desktopUpdatesURL, d.dir, version), http.StatusFound)
}

func latestDesktopVersion(d desktopDownload) (string, error) {
	url := fmt.Sprintf("%s/%s/%s?t=%d", desktopUpdatesURL, d.dir, d.latest, time.Now().Unix())
	res, err := desktopDownloadClient.Get(url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: HTTP %d", url, res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 64*1024))
	if err != nil {
		return "", err
	}
	m := latestVersionRe.FindSubmatch(body)
	if m == nil {
		return "", fmt.Errorf("%s: version이 없습니다", url)
	}
	return string(m[1]), nil
}
