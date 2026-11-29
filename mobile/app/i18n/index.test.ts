// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import moment from 'moment';

import * as logUtils from '@utils/log';

import {
    getLocaleFromLanguage,
    resetMomentLocale,
    getTranslations,
    getLocalizedMessage,
    DEFAULT_LOCALE,
} from './index';

jest.mock('@utils/log', () => ({
    logError: jest.fn(),
}));

jest.mock('@assets/i18n/en.json', () => ({test: 'Test', hello: 'Hello', englishOnly: 'English only'}));
jest.mock('@assets/i18n/ko.json', () => ({test: '테스트', hello: '안녕하세요'}));

describe('i18n', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    describe('DEFAULT_LOCALE', () => {
        it('is Korean regardless of the device locale', () => {
            expect(DEFAULT_LOCALE).toBe('ko');
        });
    });

    describe('getLocaleFromLanguage', () => {
        it('returns supported locales', () => {
            expect(getLocaleFromLanguage('en')).toBe('en');
            expect(getLocaleFromLanguage('ko')).toBe('ko');
            expect(getLocaleFromLanguage('en-AU')).toBe('en');
            expect(getLocaleFromLanguage('ko-KR')).toBe('ko');
        });

        it('returns default locale for removed or unsupported languages', () => {
            expect(getLocaleFromLanguage('es')).toBe('ko');
            expect(getLocaleFromLanguage('es-ES')).toBe('ko');
            expect(getLocaleFromLanguage('zh-TW')).toBe('ko');
            expect(getLocaleFromLanguage('pt-BR')).toBe('ko');
            expect(getLocaleFromLanguage('xx')).toBe('ko');
            expect(getLocaleFromLanguage('')).toBe('ko');
            expect(getLocaleFromLanguage('not-valid')).toBe('ko');
        });
    });

    describe('resetMomentLocale', () => {
        let spy: jest.SpyInstance;

        beforeEach(() => {
            spy = jest.spyOn(moment, 'locale');
        });

        afterEach(() => {
            spy.mockRestore();
        });

        it('sets moment locale correctly for supported languages', () => {
            resetMomentLocale('en');
            expect(spy).toHaveBeenCalledWith('en');

            resetMomentLocale('en-AU');
            expect(spy).toHaveBeenLastCalledWith('en');

            resetMomentLocale('ko');
            expect(spy).toHaveBeenLastCalledWith('ko');
        });

        it('uses default locale when no locale provided', () => {
            resetMomentLocale();
            expect(spy).toHaveBeenCalledWith(DEFAULT_LOCALE);
        });

        it('uses default locale for removed or invalid locales', () => {
            resetMomentLocale('es-ES');
            expect(spy).toHaveBeenLastCalledWith(DEFAULT_LOCALE);

            resetMomentLocale('invalid-locale');
            expect(spy).toHaveBeenLastCalledWith(DEFAULT_LOCALE);

            resetMomentLocale('');
            expect(spy).toHaveBeenLastCalledWith(DEFAULT_LOCALE);
        });
    });

    describe('getTranslations', () => {
        beforeEach(() => {
            (logUtils.logError as jest.Mock).mockClear();
        });

        it('returns correct translations for all supported locales', () => {
            const testCases = [
                {locale: 'en', hello: 'Hello', test: 'Test'},
                {locale: 'en-AU', hello: 'Hello', test: 'Test'},
                {locale: 'ko', hello: '안녕하세요', test: '테스트'},
            ];

            testCases.forEach(({locale, hello, test: testWord}) => {
                const translations = getTranslations(locale);
                expect(translations.hello).toBe(hello);
                expect(translations.test).toBe(testWord);
            });
        });

        it('returns korean translations for removed or unsupported locales', () => {
            ['xx', 'es', 'zh-TW', 'pt-BR'].forEach((locale) => {
                expect(getTranslations(locale).hello).toBe('안녕하세요');
            });
            expect(logUtils.logError).not.toHaveBeenCalled();
        });
    });

    describe('getLocalizedMessage', () => {
        it('returns correct message for existing key in various languages', () => {
            expect(getLocalizedMessage('en', 'test')).toBe('Test');
            expect(getLocalizedMessage('ko', 'test')).toBe('테스트');
            expect(getLocalizedMessage('en', 'hello')).toBe('Hello');
            expect(getLocalizedMessage('ko', 'hello')).toBe('안녕하세요');
            expect(getLocalizedMessage('es', 'hello')).toBe('안녕하세요');
        });

        it('returns default message when key not found', () => {
            expect(getLocalizedMessage('en', 'nonexistent', 'Default')).toBe('Default');
            expect(getLocalizedMessage('ko', 'nonexistent', '기본값')).toBe('기본값');
        });

        it('returns empty string when no translation or default', () => {
            expect(getLocalizedMessage('en', 'nonexistent')).toBe('');
            expect(getLocalizedMessage('ko', 'nonexistent')).toBe('');
        });

        it('falls back to the english message when the locale lacks the key', () => {
            expect(getLocalizedMessage('ko', 'englishOnly')).toBe('English only');
        });

        it('handles invalid inputs gracefully', () => {
            expect(getLocalizedMessage('', 'test')).toBe('테스트');
            expect(getLocalizedMessage('invalid-locale', 'test')).toBe('테스트');
            expect(getLocalizedMessage('en', '')).toBe('');
            expect(getLocalizedMessage('en', undefined as unknown as string)).toBe('');
            expect(getLocalizedMessage('en', null as unknown as string)).toBe('');
        });
    });
});
