// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package main

import (
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/apiAuditLogs"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/concurrentIndex"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/configtelemetry"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/emptyInterface"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/emptyStrCmp"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/equalLenAsserts"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/errorAssertions"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/errorVars"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/errorVarsName"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/immut"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/inconsistentReceiverName"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/license"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/mlogFieldNaming"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/mutexLock"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/noSelectStar"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/openApiSync"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/pointerToSlice"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/rawSql"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/requestCtxNaming"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/sortSlices"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/structuredLogging"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/tFatal"
	"github.com/builder-shin/orlu/platform/tools/mattermost-govet/wraperrors"
	"golang.org/x/tools/go/analysis/unitchecker"
)

func main() {
	unitchecker.Main(
		license.Analyzer,
		license.EEAnalyzer,
		structuredLogging.Analyzer,
		mlogFieldNaming.Analyzer,
		// appErrorWhere.Analyzer,
		tFatal.Analyzer,
		equalLenAsserts.Analyzer,
		openApiSync.Analyzer,
		rawSql.Analyzer,
		inconsistentReceiverName.Analyzer,
		apiAuditLogs.Analyzer,
		immut.Analyzer,
		emptyInterface.Analyzer,
		emptyStrCmp.Analyzer,
		configtelemetry.Analyzer,
		errorAssertions.Analyzer,
		errorVarsName.Analyzer,
		errorVars.Analyzer,
		pointerToSlice.Analyzer,
		mutexLock.Analyzer,
		wraperrors.Analyzer,
		noSelectStar.Analyzer,
		requestCtxNaming.Analyzer,
		concurrentIndex.Analyzer,
		sortSlices.Analyzer,
	)
}
