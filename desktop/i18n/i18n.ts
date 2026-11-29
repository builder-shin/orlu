// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import en from './en.json';
import ko from './ko.json';

export type Language = {
    value: string;
    name: string;
    order: number;
    url: Record<string, string>;
};

export const languages: Record<string, Language> = {
    en: {
        value: 'en',
        name: 'English (US)',
        order: 0,
        url: en,
    },
    ko: {
        value: 'ko',
        name: '한국어',
        order: 1,
        url: ko,
    },
};
