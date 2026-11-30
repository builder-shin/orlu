// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"flag"
	"os"
	"strconv"
	"testing"

	"github.com/builder-shin/orlu/platform/server/channels/testlib"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
)

var (
	mainHelper *testlib.MainHelper
)

func TestMain(m *testing.M) {
	if os.Getenv("ORLU_F2_PURGE_CHILD") == "1" {
		os.Exit(m.Run())
	}
	var parallelism int
	if f := flag.Lookup("test.parallel"); f != nil {
		parallelism, _ = strconv.Atoi(f.Value.String())
	}
	runParallel := os.Getenv("ENABLE_FULLY_PARALLEL_TESTS") == "true" && parallelism > 1
	if runParallel {
		mlog.Info("Fully parallel tests enabled", mlog.Int("parallelism", parallelism))
	}

	options := testlib.HelperOptions{
		EnableStore:     true,
		EnableResources: true,
		RunParallel:     runParallel,
		Parallelism:     parallelism,
	}

	mainHelper = testlib.NewMainHelperWithOptions(&options)
	defer mainHelper.Close()

	mainHelper.Main(m)
}
