// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"errors"
	"net/http"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func SafetyReportError(err error) *model.AppError {
	if err == nil {
		return nil
	}
	var invalid *store.ErrInvalidInput
	var conflict *store.ErrConflict
	switch {
	case errors.Is(err, store.ErrSafetyRateLimited):
		return model.NewAppError("SafetyReport", "app.safety.report.limit", nil, "", http.StatusTooManyRequests)
	case errors.Is(err, store.ErrInactiveSession):
		return model.NewAppError("SafetyReport", "api.context.session_expired.app_error", nil, "", http.StatusUnauthorized)
	case errors.Is(err, store.ErrSafetySelfSuspension):
		return model.NewAppError("SafetyReport", "app.safety.report.self_suspension", nil, "", http.StatusForbidden)
	case errors.Is(err, store.ErrSafetyReviewForbidden):
		return model.NewAppError("SafetyReport", "app.safety.report.forbidden", nil, "", http.StatusForbidden)
	case store.IsErrNotFound(err):
		return model.NewAppError("SafetyReport", "app.safety.report.not_found", nil, "", http.StatusNotFound)
	case errors.As(err, &invalid):
		return model.NewAppError("SafetyReport", "app.safety.report.invalid", nil, "", http.StatusBadRequest)
	case errors.As(err, &conflict), errors.Is(err, store.ErrAccountDeletionPending), errors.Is(err, store.ErrFileWriteFenced):
		return model.NewAppError("SafetyReport", "app.safety.report.conflict", nil, "", http.StatusConflict)
	}
	return model.NewAppError("SafetyReport", "app.safety.report.failed", nil, "", http.StatusInternalServerError)
}

func (a *App) SaveSafetyReport(r request.CTX, input model.SafetyReportInput) (*model.SafetyReport, *model.AppError) {
	if !input.IsValid() {
		return nil, SafetyReportError(store.NewErrInvalidInput("SafetyReport", "input", nil))
	}
	post, appErr, _ := a.GetPostIfAuthorized(r.With(RequestContextWithMaster), input.PostID, r.Session(), false)
	if appErr != nil {
		return nil, appErr
	}
	input.ReadChannelID = post.ChannelId
	record, err := a.Srv().Store().Safety().SaveReport(r, r.Session().UserId, input)
	return record, SafetyReportError(err)
}

func (a *App) GetSafetyReportSource(r request.CTX, report *model.SafetyReportRecord) (*model.SafetyReportSource, *model.AppError) {
	r = r.With(RequestContextWithMaster)
	st := a.Srv().Store()
	uid := r.Session().UserId
	source, err := st.Safety().GetReportSource(r, uid, report.ID)
	if err != nil {
		return nil, SafetyReportError(err)
	}
	if source.HasLegacyFiles && a.HasPermissionToChannelAction(r, uid, r.Session().Roles, source.ChannelID, model.AccessControlPolicyActionDownloadFileAttachment) {
		unlock := a.Srv().Platform().GetConfigStore().LockAccountDeletion()
		defer unlock()
		post, err := st.Post().GetSingle(r, report.PostID, false)
		if err != nil {
			return nil, SafetyReportError(err)
		}
		if post.OriginalId != "" || post.UserId != report.TargetID || post.ChannelId != source.ChannelID {
			return nil, SafetyReportError(store.ErrFileWriteFenced)
		}
		if len(post.Filenames) > 0 {
			if _, _, err := a.rawFileNamespace(); err != nil {
				return nil, SafetyReportError(err)
			}
			a.MigrateFilenamesToFileInfos(r, post)
		}
		source, err = st.Safety().GetReportSource(r, uid, report.ID)
		if err != nil {
			return nil, SafetyReportError(err)
		}
		if source.ChannelID != post.ChannelId {
			return nil, SafetyReportError(store.ErrFileWriteFenced)
		}
		// Unconverted legacy paths have no verified FI. The fresh projection
		// still contains the current text and any independently verified files.
	}
	if len(source.Files) > 0 && !a.HasPermissionToChannelAction(r, uid, r.Session().Roles, source.ChannelID, model.AccessControlPolicyActionDownloadFileAttachment) {
		source.Files = nil
	}
	return source, nil
}

func (a *App) ReviewSafetyReport(r request.CTX, id string, in model.SafetyReviewInput) (*model.SafetyReportRecord, *model.AppError) {
	if !in.IsValid() {
		return nil, SafetyReportError(store.NewErrInvalidInput("SafetyReport", "review", nil))
	}
	uid := r.Session().UserId
	if !model.IsInRole(r.Session().Roles, model.SystemAdminRoleId) {
		return nil, SafetyReportError(store.ErrSafetyReviewForbidden)
	}
	st := a.Srv().Store().Safety()
	if in.Action == "suspend_user" {
		// Apply existing bot and user management policy before reserving this action.
		report, err := st.GetReport(r, uid, id)
		if err != nil {
			return nil, SafetyReportError(err)
		}
		if uid == report.TargetID {
			return nil, SafetyReportError(store.ErrSafetySelfSuspension)
		}
		user, appErr := a.GetUser(r, report.TargetID)
		if appErr != nil {
			return nil, appErr
		}
		if user.AuthService == model.UserAuthServiceLdap {
			return nil, model.NewAppError("ReviewSafetyReport", "api.user.update_active.cannot_modify_status_when_user_is_managed_by_ldap.app_error", nil, "", http.StatusForbidden)
		}
		if !a.SessionHasPermissionTo(*r.Session(), model.PermissionSysconsoleWriteUserManagementUsers) || (user.IsSystemAdmin() && !a.SessionHasPermissionTo(*r.Session(), model.PermissionManageSystem)) {
			return nil, SafetyReportError(store.ErrSafetyReviewForbidden)
		}
		if user.IsBot {
			if appErr := a.SessionHasPermissionToManageBot(r, *r.Session(), user.Id); appErr != nil {
				return nil, appErr
			}
		}
		reserved, err := st.BeginReportAction(r, uid, id, in.Action)
		if err != nil {
			return nil, SafetyReportError(err)
		}
		if user.Id != reserved.TargetID {
			return nil, SafetyReportError(store.NewErrConflict("SafetyReport", nil, "target changed"))
		}
		if _, appErr := a.UpdateActive(r, user, false); appErr != nil {
			return nil, appErr
		}
	}
	if in.Action == "hide_post" {
		unlock := a.Srv().Platform().GetConfigStore().LockAccountDeletion()
		defer unlock()
		if err := a.hideSafetyReportPost(r, uid, id, in.Result); err != nil {
			return nil, err
		}
	}
	record, err := st.ReviewReport(r, uid, id, in.Action, in.Result)
	return record, SafetyReportError(err)
}

func (a *App) hideSafetyReportPost(r request.CTX, reviewerID, id, result string) *model.AppError {
	r = r.With(RequestContextWithMaster)
	st := a.Srv().Store()
	report, err := st.Safety().GetReport(r, reviewerID, id)
	if err != nil {
		return SafetyReportError(err)
	}
	if a.deletionRemoteEnabled() {
		return SafetyReportError(store.NewErrConflict("SafetyReport", nil, "unsupported remote publication"))
	}
	_, ns, nsErr := a.rawFileNamespace()
	var files []*model.FileInfo
	if report.PendingAction != "hide_post" {
		post, err := st.Post().GetSingle(r, report.PostID, false)
		if err != nil {
			return SafetyReportError(err)
		}
		if len(post.Filenames) > 0 {
			if nsErr != nil {
				return SafetyReportError(nsErr)
			}
			a.MigrateFilenamesToFileInfos(r, post)
			post, err = st.Post().GetSingle(r, report.PostID, false)
			if err != nil {
				return SafetyReportError(err)
			}
			if len(post.Filenames) > 0 {
				return SafetyReportError(store.ErrFileWriteFenced)
			}
		}
		files, err = st.FileInfo().GetForPost(report.PostID, true, true, false)
		if err != nil {
			return SafetyReportError(err)
		}
		if len(files) > 0 && nsErr != nil {
			return SafetyReportError(nsErr)
		}
	}
	work, err := st.Safety().HideReportPost(r, reviewerID, id, result, ns, files)
	if err != nil {
		return SafetyReportError(err)
	}
	return SafetyReportError(a.publishSafetyHideEffects(r, work))
}

func (a *App) publishSafetyHideEffects(r request.CTX, work *model.SafetyHideWork) error {
	if len(work.Keys) > 0 {
		_, active, err := a.rawFileNamespace()
		if err != nil {
			return err
		}
		if active != work.Namespace {
			return store.ErrFileWriteFenced
		}
		if err := a.drainRawFileKeys(r, work.Namespace.StorageID, work.Keys); err != nil {
			return err
		}
	}
	return a.publishPurgedPosts(r, &work.Batch, func(event *model.WebSocketEvent) error {
		return a.Srv().Platform().PublishAccountDeletionEvent(r.Context(), event)
	})
}

func runSafetyReportCleanup(s *Server) {
	clean := func() {
		r := request.EmptyContext(s.Log())
		const limit = 1000
		for {
			count, err := s.Store().Safety().CleanupReports(r, limit)
			if err != nil {
				s.Log().Warn("Safety report retention cleanup failed")
				return
			}
			if count < limit {
				return
			}
		}
	}
	clean()
	model.CreateRecurringTask("Safety Report Cleanup", clean, time.Hour)
}
