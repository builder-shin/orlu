// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {app, ipcMain} from 'electron';

import {GET_AVAILABLE_LANGUAGES, GET_LANGUAGE_INFORMATION} from 'common/communication';
import {Logger} from 'common/log';

import type {Language} from '../../i18n/i18n';
import {languages} from '../../i18n/i18n';

export function localizeMessage(s: string, defaultString = '', values: any = {}) {
    let str = i18nManager.currentLanguage.url[s] || defaultString;
    for (const key of Object.keys(values)) {
        str = str.replace(new RegExp(`{${key}}`, 'g'), values[key]);
    }
    return str;
}

// 화면에 보이는 앱 이름. app.name은 데이터 경로·자동 시작 항목 이름이라 바꾸지 않고, 보이는 이름만 번역한다
export function appDisplayName() {
    return localizeMessage('main.app.displayName', app.name);
}

const log = new Logger('i18nManager');

// Only these languages are offered; Korean is the default.
const SUPPORTED_LANGUAGES = ['ko', 'en'];
const DEFAULT_LANGUAGE = 'ko';

export class I18nManager {
    currentLanguage: Language;

    constructor() {
        this.currentLanguage = this.getLanguages()[DEFAULT_LANGUAGE];

        ipcMain.handle(GET_LANGUAGE_INFORMATION, this.getCurrentLanguage);
        ipcMain.handle(GET_AVAILABLE_LANGUAGES, this.getAvailableLanguages);
    }

    setLocale = (locale: string) => {
        log.debug('setLocale', {locale});

        if (this.isLanguageAvailable(locale)) {
            this.currentLanguage = this.getLanguages()[locale];
            log.info('Set new language', {locale});
            return true;
        }

        log.warn('Failed to set new language', {locale});
        return false;
    };

    getLanguages = () => {
        return languages;
    };

    getAvailableLanguages = () => {
        return SUPPORTED_LANGUAGES.filter((locale) => locale in languages);
    };

    isLanguageAvailable = (locale: string) => {
        return SUPPORTED_LANGUAGES.includes(locale) && Boolean(this.getLanguages()[locale]);
    };

    getCurrentLanguage = () => {
        return this.currentLanguage;
    };
}

const i18nManager = new I18nManager();
export default i18nManager;
