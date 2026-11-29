// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {AppCallResponseType, AppFieldType} from '@mattermost/types/apps';

export const AppCallResponseTypes: {[name: string]: AppCallResponseType} = {
    OK: 'ok',
    ERROR: 'error',
    FORM: 'form',
    CALL: 'call',
    NAVIGATE: 'navigate',
};

export const AppFieldTypes: {[name: string]: AppFieldType} = {
    TEXT: 'text',
    STATIC_SELECT: 'static_select',
    DYNAMIC_SELECT: 'dynamic_select',
    BOOL: 'bool',
    USER: 'user',
    CHANNEL: 'channel',
    MARKDOWN: 'markdown',
    RADIO: 'radio',
    DATE: 'date',
    DATETIME: 'datetime',
    COLLAPSIBLE: 'collapsible',
    CHECKBOX_GROUP: 'checkbox_group',
    CHECKBOX_MATRIX: 'checkbox_matrix',
    FILE: 'file',
    ACTION_BUTTON: 'action_button',
};
