// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"context"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

const deletionWorkerLease = time.Minute

func (s *Server) startDeletionWorker() {
	ctx, cancel := context.WithCancel(context.Background())
	s.deletionWorkerCancel = cancel
	s.deletionWorkerDone = make(chan struct{})
	go func() {
		defer close(s.deletionWorkerDone)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		app := New(ServerConnector(s.Channels()))
		r := request.EmptyContext(s.Log()).WithContext(ctx)
		d := s.Store().AccountDeletion()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			_, _ = d.PruneExpiredReceipts(r)
			ids, err := d.ListRunnable(r, 16)
			if err != nil {
				continue
			}
			for _, id := range ids {
				if ctx.Err() != nil {
					return
				}
				op, err := d.Claim(r, id, model.NewId(), deletionWorkerLease)
				if err != nil {
					continue
				}
				if err := app.processClaimedDeletion(r, op); err != nil {
					if ctx.Err() != nil {
						release, cancel := context.WithTimeout(context.Background(), 2*time.Second)
						_ = d.ReleaseWorkerLease(r.WithContext(release), op.Lease)
						cancel()
						return
					}
					_ = d.ScheduleRetry(r, op.Lease, model.AccountDeletionErrorTransient, 10*time.Second)
				}
			}
		}
	}()
	s.Platform().SetAccountDeletionWorkerRunning(true)
}

func (a *App) processClaimedDeletion(r request.CTX, op *model.AccountDeletionProgress) error {
	d := a.Srv().Store().AccountDeletion()
	for i := 0; i < 128; i++ {
		done, err := a.processDeletionStep(r, op)
		if err != nil || done {
			return err
		}
	}
	return d.ReleaseWorkerLease(r, op.Lease)
}

func (a *App) processDeletionStep(r request.CTX, op *model.AccountDeletionProgress) (bool, error) {
	unlock := a.Srv().Platform().GetConfigStore().LockAccountDeletion()
	defer unlock()
	ns, err := a.verifiedDeletionStorage(r)
	if err != nil {
		return false, err
	}
	d := a.Srv().Store().AccountDeletion()
	step, err := d.RefreshWorkerLease(r, op.Lease, deletionWorkerLease, ns, false)
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	work := r.WithContext(ctx)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		ticker := time.NewTicker(deletionWorkerLease / 3)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if _, err := d.RefreshWorkerLease(work, op.Lease, deletionWorkerLease, ns, false); err != nil {
					cancel()
					return
				}
			}
		}
	}()
	defer func() { cancel(); <-finished }()
	switch step {
	case "freeze":
		if err = a.finishAccountDeletionFreeze(work, op.UserID); err == nil {
			_, err = d.RefreshWorkerLease(work, op.Lease, deletionWorkerLease, ns, true)
		}
	case "files":
		_, err = a.purgeAccountFiles(work, op.Lease, ns)
	case "posts":
		_, err = a.purgeAccountPosts(work, op.Lease, ns)
	case "metadata":
		return a.purgeAccountMetadata(work, op.Lease, ns)
	default:
		return false, store.ErrAccountDeletionConflict
	}
	return false, err
}

func (s *Server) stopDeletionWorker() {
	s.Platform().SetAccountDeletionWorkerRunning(false)
	s.deletionWorkerCancel()
	<-s.deletionWorkerDone
}
