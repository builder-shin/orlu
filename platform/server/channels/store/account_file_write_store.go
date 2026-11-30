// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package store

import "errors"

var ErrFileWriteFenced = errors.New("file write is no longer admitted")
