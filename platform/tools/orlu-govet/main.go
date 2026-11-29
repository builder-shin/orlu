// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package main

import (
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/apiAuditLogs"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/concurrentIndex"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/configtelemetry"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/emptyInterface"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/emptyStrCmp"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/equalLenAsserts"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/errorAssertions"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/errorVars"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/errorVarsName"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/immut"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/inconsistentReceiverName"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/license"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/mlogFieldNaming"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/mutexLock"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/noSelectStar"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/openApiSync"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/pointerToSlice"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/rawSql"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/requestCtxNaming"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/sortSlices"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/structuredLogging"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/tFatal"
	"github.com/builder-shin/orlu/platform/tools/orlu-govet/wraperrors"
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
