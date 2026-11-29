// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {GlobalState} from 'types/store';

import {getAllLanguages, getLanguageInfo, getLanguages, isLanguageAvailable, languages} from './i18n';

describe('i18n', () => {
    test('getAllLanguages', () => {
        expect(getAllLanguages()).toBe(languages);
    });

    test('getLanguages', () => {
        const state = {
            entities: {
                general: {
                    config: {
                    },
                },
            },
        } as GlobalState;

        expect(getLanguages(state)).toBe(languages);
    });

    test('getLanguages honours AvailableLocales', () => {
        const state = {
            entities: {
                general: {
                    config: {
                        AvailableLocales: 'ko,en',
                    },
                },
            },
        } as GlobalState;

        expect(Object.keys(getLanguages(state))).toEqual(['ko', 'en']);
    });

    test('getLanguages ignores unsupported codes in AvailableLocales', () => {
        const state = {
            entities: {
                general: {
                    config: {
                        AvailableLocales: 'ko,ja',
                    },
                },
            },
        } as GlobalState;

        expect(Object.keys(getLanguages(state))).toEqual(['ko']);
    });

    test('getLanguageInfo', () => {
        expect(getLanguageInfo('en')).toStrictEqual({
            name: 'English (US)',
            order: 0,
            url: '',
            value: 'en',
        });

        // a locale that is not supported, including ones removed from this build
        expect(getLanguageInfo('ja')).not.toBeDefined();
        expect(getLanguageInfo('invalid')).not.toBeDefined();
    });

    test('isLanguageAvailable', () => {
        const state = {
            entities: {
                general: {
                    config: {
                    },
                },
            },
        } as GlobalState;

        expect(isLanguageAvailable(state, 'ko')).toBe(true);
        expect(isLanguageAvailable(state, 'ja')).toBe(false);
    });
});
