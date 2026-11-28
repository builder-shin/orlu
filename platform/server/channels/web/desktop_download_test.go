// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func TestDesktopDownloadHandler(t *testing.T) {
	latest := map[string]string{
		"/win/latest.yml":     "version: 6.4.47\nfiles:\n  - url: orlu-desktop-Setup-6.4.47.exe\n",
		"/mac/latest-mac.yml": "version: '6.4.48'\n",
	}
	updates := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := latest[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	defer updates.Close()

	orig := desktopUpdatesURL
	desktopUpdatesURL = updates.URL
	defer func() { desktopUpdatesURL = orig }()

	router := mux.NewRouter()
	router.HandleFunc("/download/desktop/{target}", desktopDownloadHandler)

	get := func(target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/download/desktop/"+target, nil))
		return rec
	}

	rec := get("win")
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, updates.URL+"/win/orlu-desktop-Setup-6.4.47.exe", rec.Header().Get("Location"))

	rec = get("mac-arm64")
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, updates.URL+"/mac/orlu-desktop-6.4.48-mac-arm64.dmg", rec.Header().Get("Location"))

	assert.Equal(t, http.StatusNotFound, get("linux").Code)

	latest["/mac/latest-mac.yml"] = "version: ../evil\n"
	assert.Equal(t, http.StatusBadGateway, get("mac-x64").Code)
}
