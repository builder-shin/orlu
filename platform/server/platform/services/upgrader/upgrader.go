// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// orlu 는 releases.mattermost.com 에서 바이너리를 내려받는 업그레이드를 지원하지 않는다.
package upgrader

func CanIUpgradeToE0() error {
	return &InvalidArch{}
}

func UpgradeToE0() error {
	return &InvalidArch{}
}

func UpgradeToE0Status() (int64, error) {
	return 0, &InvalidArch{}
}
