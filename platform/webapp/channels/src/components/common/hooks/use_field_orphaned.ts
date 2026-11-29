// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {PropertyField} from '@mattermost/types/properties';

import {isFieldOrphaned} from 'utils/properties';

// 플러그인 시스템이 없으므로 설치된 플러그인은 항상 없다.
export const NO_INSTALLED_PLUGIN_IDS: ReadonlySet<string> = new Set();

export function useIsFieldOrphaned(field: Pick<PropertyField, 'attrs'>): boolean {
    return isFieldOrphaned(field, NO_INSTALLED_PLUGIN_IDS);
}
