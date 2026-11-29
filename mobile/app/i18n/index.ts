// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import moment from 'moment';
import 'moment/locale/ko';

import en from '@assets/i18n/en.json';
import {logError} from '@utils/log';

import availableLanguages from './languages';

// Defining the ko locale also activates it; keep moment's load-time default as before.
moment.locale('en');

// Used before login and whenever a user's locale is empty or unsupported.
// English (en.json) stays the source for strings missing from a translation.
export const DEFAULT_LOCALE = 'ko';

function loadTranslation(locale?: string): {[x: string]: string} {
    try {
        let translations: {[x: string]: string};

        switch (locale) {
            case 'ko':
                require('@formatjs/intl-pluralrules/locale-data/ko');
                require('@formatjs/intl-numberformat/locale-data/ko');
                require('@formatjs/intl-datetimeformat/locale-data/ko');
                require('@formatjs/intl-listformat/locale-data/ko');
                require('@formatjs/intl-relativetimeformat/locale-data/ko');
                require('@formatjs/intl-displaynames/locale-data/ko');

                translations = require('@assets/i18n/ko.json');
                break;
            default:
                require('@formatjs/intl-pluralrules/locale-data/en');
                require('@formatjs/intl-numberformat/locale-data/en');
                require('@formatjs/intl-datetimeformat/locale-data/en');
                require('@formatjs/intl-listformat/locale-data/en');
                require('@formatjs/intl-relativetimeformat/locale-data/en');
                require('@formatjs/intl-displaynames/locale-data/en');

                translations = en;
                break;
        }

        return translations;
    } catch (e) {
        logError('NO Translation found', e);
        return en;
    }
}

export function getLocaleFromLanguage(lang: string) {
    const languageCode = lang.split('-')[0];
    const locale = availableLanguages[lang] || availableLanguages[languageCode] || DEFAULT_LOCALE;
    return locale;
}

export function resetMomentLocale(locale?: string) {
    moment.locale(getLocaleFromLanguage(locale || DEFAULT_LOCALE));
}

export function getTranslations(lang: string) {
    const locale = getLocaleFromLanguage(lang);
    return loadTranslation(locale);
}

export function getLocalizedMessage(lang: string, id: string, defaultMessage?: string) {
    const locale = getLocaleFromLanguage(lang);
    const translations = getTranslations(locale);

    return translations[id] || defaultMessage || (en as Record<string, string>)[id] || '';
}
