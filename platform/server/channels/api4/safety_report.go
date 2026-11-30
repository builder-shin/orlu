// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/app"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/platform/shared/web"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func (api *API) InitSafetyReports() {
	root := api.BaseRoutes.APIRoot.PathPrefix("/safety/reports").Subrouter()
	const item = "/{report_id:[A-Za-z0-9]+}"
	root.Handle("", api.APISessionRequired(safetyEnabled(createSafetyReport))).Methods(http.MethodPost)
	root.Handle("", api.APISessionRequired(safetyEnabled(listSafetyReports))).Methods(http.MethodGet)
	root.Handle(item, api.APISessionRequired(safetyEnabled(getSafetyReport))).Methods(http.MethodGet)
	root.Handle(item, api.APISessionRequired(safetyEnabled(reviewSafetyReport))).Methods(http.MethodPut)
	root.Handle(item+"/files/{file_id:[A-Za-z0-9]+}", api.APISessionRequired(safetyEnabled(getSafetyFile))).Methods(http.MethodGet)
}

func safetyEnabled(next handlerFunc) handlerFunc {
	return func(c *Context, w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !model.SafeDereference(c.App.Config().ServiceSettings.EnableBasicSafety) {
			c.Err = app.SafetyReportError(store.NewErrNotFound("SafetyReport", ""))
			return
		}
		next(c, w, r)
	}
}

func safetyInput(c *Context, w http.ResponseWriter, r *http.Request, input any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		c.SetInvalidParam("body")
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		c.SetInvalidParam("body")
		return false
	}
	return true
}

func writeSafetyResponse(c *Context, w http.ResponseWriter, value any) {
	if err := json.NewEncoder(w).Encode(value); err != nil {
		c.Logger.Warn("Error writing safety report response")
	}
}

func createSafetyReport(c *Context, w http.ResponseWriter, r *http.Request) {
	var input model.SafetyReportInput
	if !safetyInput(c, w, r, &input) {
		return
	}
	report, err := c.App.SaveSafetyReport(c.AppContext, input)
	if err != nil {
		c.Err = err
		return
	}
	w.WriteHeader(http.StatusCreated)
	writeSafetyResponse(c, w, report)
}

func listSafetyReports(c *Context, w http.ResponseWriter, r *http.Request) {
	scope := r.URL.Query().Get("scope")
	if scope != "" && scope != "own" && scope != "review" {
		c.SetInvalidParam("scope")
		return
	}
	if scope == "review" && !model.IsInRole(c.AppContext.Session().Roles, model.SystemAdminRoleId) {
		c.Err = app.SafetyReportError(store.ErrSafetyReviewForbidden)
		return
	}
	records, err := c.App.Srv().Store().Safety().ListReports(c.AppContext, c.AppContext.Session().UserId, scope == "review", c.Params.Page, min(c.Params.PerPage, 100))
	if err != nil {
		c.Err = app.SafetyReportError(err)
		return
	}
	if scope == "review" {
		writeSafetyResponse(c, w, records)
		return
	}
	own := make([]model.SafetyReport, len(records))
	for i, report := range records {
		own[i] = report.SafetyReport
	}
	writeSafetyResponse(c, w, own)
}

func getSafetyReport(c *Context, w http.ResponseWriter, r *http.Request) {
	if c.RequireReportId(); c.Err != nil {
		return
	}
	uid := c.AppContext.Session().UserId
	st := c.App.Srv().Store().Safety()
	report, err := st.GetReport(c.AppContext, uid, c.Params.ReportId)
	if err != nil {
		c.Err = app.SafetyReportError(err)
		return
	}
	if !model.IsInRole(c.AppContext.Session().Roles, model.SystemAdminRoleId) {
		if report.ReporterID != uid {
			c.Err = app.SafetyReportError(store.NewErrNotFound("SafetyReport", ""))
			return
		}
		writeSafetyResponse(c, w, report.SafetyReport)
		return
	}
	source, appErr := c.App.GetSafetyReportSource(c.AppContext, report)
	if appErr != nil {
		c.Err = appErr
		return
	}
	writeSafetyResponse(c, w, model.SafetyReportDetail{SafetyReportRecord: *report, Source: *source})
}

func reviewSafetyReport(c *Context, w http.ResponseWriter, r *http.Request) {
	if c.RequireReportId(); c.Err != nil {
		return
	}
	var input model.SafetyReviewInput
	if !safetyInput(c, w, r, &input) {
		return
	}
	if !model.IsInRole(c.AppContext.Session().Roles, model.SystemAdminRoleId) {
		c.Err = app.SafetyReportError(store.ErrSafetyReviewForbidden)
		return
	}
	record, err := c.App.ReviewSafetyReport(c.AppContext, c.Params.ReportId, input)
	if err != nil {
		c.Err = err
		return
	}
	writeSafetyResponse(c, w, record)
}

func getSafetyFile(c *Context, w http.ResponseWriter, r *http.Request) {
	c.RequireReportId()
	c.RequireFileId()
	if c.Err != nil {
		return
	}
	uid := c.AppContext.Session().UserId
	if !model.IsInRole(c.AppContext.Session().Roles, model.SystemAdminRoleId) {
		c.Err = app.SafetyReportError(store.ErrSafetyReviewForbidden)
		return
	}
	file, err := c.App.Srv().Store().Safety().GetReportFile(c.AppContext, uid, c.Params.ReportId, c.Params.FileId)
	if err != nil {
		c.Err = app.SafetyReportError(err)
		return
	}
	if !c.App.HasPermissionToChannelAction(c.AppContext, uid, c.AppContext.Session().Roles, file.ChannelId, model.AccessControlPolicyActionDownloadFileAttachment) {
		c.SetPermissionError(model.PermissionReadChannelContent)
		return
	}
	reader, appErr := c.App.FileReader(file.Path)
	if appErr != nil {
		c.Err = appErr
		return
	}
	defer reader.Close()
	web.WriteFileResponse(file.Name, file.MimeType, file.Size, time.UnixMilli(file.UpdateAt), *c.App.Config().ServiceSettings.WebserverMode, reader, true, w, r)
}
