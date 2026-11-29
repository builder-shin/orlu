// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package localcachelayer

import (
	"testing"

	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
)

func TestReadReceiptStore(t *testing.T) {
	StoreTestWithSqlStore(t, storetest.TestReadReceiptStore)
}
