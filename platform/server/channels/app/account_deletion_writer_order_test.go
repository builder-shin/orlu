// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestAccountDeletionOrdinaryWriterOrder(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	st, db, rctx := th.Server.Store(), th.SQLStore.GetInternalMasterDB(), th.Context
	var seq int
	for _, kind := range []string{"sessions", "useraccesstokens", "oauthaccessdata", "tokens", "posts", "reply", "edit", "fileinfo", "minipreview", "drafts", "scheduledposts", "preferences", "status"} {
		for _, first := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/acceptFirst=%t", kind, first), func(t *testing.T) {
				user, session, proof := deletionProof(t, th)
				owner, channel := user.Id, th.BasicChannel.Id
				table := kind
				var write func() error
				switch kind {
				case "sessions":
					write = func() error { _, err := st.Session().Save(rctx, &model.Session{UserId: owner}); return err }
				case "useraccesstokens":
					write = func() error {
						_, err := st.UserAccessToken().Save(&model.UserAccessToken{UserId: owner, Token: model.NewId()})
						return err
					}
				case "oauthaccessdata":
					write = func() error {
						_, err := st.OAuth().SaveAccessData(&model.AccessData{UserId: owner, Token: model.NewId(), ClientId: model.NewId(), RedirectUri: "https://example.com"})
						return err
					}
				case "tokens":
					write = func() error {
						return st.Token().Save(model.NewToken(model.TokenTypeVerifyEmail, fmt.Sprintf(`{"UserId":%q}`, owner)))
					}
				case "posts", "reply", "edit":
					table = "posts"
					post := &model.Post{UserId: owner, ChannelId: channel, Message: "sample"}
					if kind != "posts" {
						parent, err := st.Post().Save(rctx, post.Clone())
						require.NoError(t, err)
						if kind == "edit" {
							write = func() error {
								edit := parent.Clone()
								edit.Message = "replacement"
								_, err := st.Post().Update(rctx, edit, parent.Clone())
								return err
							}
						} else {
							post.RootId = parent.Id
						}
					}
					if write == nil {
						write = func() error { _, err := st.Post().Save(rctx, post); return err }
					}
				case "fileinfo", "minipreview":
					table = "fileinfo"
					file := &model.FileInfo{CreatorId: owner, Path: "files/" + owner + "/sample", Name: "sample"}
					if kind == "minipreview" {
						_, err := st.FileInfo().Save(rctx, file)
						require.NoError(t, err)
						write = func() error { return st.FileInfo().SetMiniPreview(rctx, file, []byte{1}) }
					} else {
						write = func() error { _, err := st.FileInfo().Save(rctx, file); return err }
					}
				case "drafts":
					write = func() error {
						_, err := st.Draft().Upsert(&model.Draft{UserId: owner, ChannelId: channel, Message: "sample"})
						return err
					}
				case "scheduledposts":
					write = func() error {
						_, err := st.ScheduledPost().CreateScheduledPost(rctx, &model.ScheduledPost{Draft: model.Draft{UserId: owner, ChannelId: channel, Message: "sample"}})
						return err
					}
				case "preferences":
					write = func() error {
						return st.Preference().Save(model.Preferences{{UserId: owner, Category: "test", Name: "test"}})
					}
				case "status":
					write = func() error {
						return st.Status().SaveOrUpdate(&model.Status{UserId: owner, Status: model.StatusOffline})
					}
				}
				gate, err := db.Begin()
				require.NoError(t, err)
				defer gate.Rollback()
				var holder int
				require.NoError(t, gate.QueryRow("SELECT pg_backend_pid()").Scan(&holder))
				if first {
					_, err = gate.Exec("SELECT id FROM sessions WHERE id=$1 FOR UPDATE", session.Id)
				} else {
					// Block the writer after it has acquired its owner lock.
					_, err = gate.Exec("LOCK TABLE " + table + " IN SHARE MODE")
				}
				require.NoError(t, err)
				blocked := func(blocker int) int {
					t.Helper()
					var pid int
					require.Eventually(t, func() bool {
						return db.QueryRow("SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) LIMIT 1", blocker).Scan(&pid) == nil
					}, 5*time.Second, 10*time.Millisecond)
					return pid
				}
				seq++
				hash := fmt.Sprintf("%064x", seq)
				ac, wc := make(chan error, 1), make(chan error, 1)
				accept := func() { _, err := st.AccountDeletion().Accept(rctx, proof, hash); ac <- err }
				writer := func() { wc <- write() }
				if first {
					go accept()
					pid := blocked(holder)
					go writer()
					blocked(pid)
				} else {
					go writer()
					pid := blocked(holder)
					go accept()
					blocked(pid)
				}
				require.NoError(t, gate.Commit())
				require.NoError(t, <-ac)
				if first {
					require.ErrorIs(t, <-wc, store.ErrAccountDeletionPending)
				} else {
					require.NoError(t, <-wc)
				}
			})
		}
	}
}
