// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {DeepPartial} from '@orlu/types/utilities';

import {General} from '@orlu/redux/constants';

import {getCurrentLocale, getTranslations} from 'selectors/i18n';

import type {GlobalState} from 'types/store';

describe('selectors/i18n', () => {
    describe('getCurrentLocale', () => {
        test('not logged in', () => {
            const state: DeepPartial<GlobalState> = {
                entities: {
                    general: {
                        config: {
                            DefaultClientLocale: 'ko',
                        },
                    },
                    users: {
                        currentUserId: '',
                        profiles: {},
                    },
                },
            };

            expect(getCurrentLocale(state as GlobalState)).toEqual('ko');
        });

        test('logged in', () => {
            const state: DeepPartial<GlobalState> = {
                entities: {
                    general: {
                        config: {
                            DefaultClientLocale: 'en',
                        },
                    },
                    users: {
                        currentUserId: 'abcd',
                        profiles: {
                            abcd: {
                                locale: 'ko',
                            },
                        },
                    },
                },
            };

            expect(getCurrentLocale(state as GlobalState)).toEqual('ko');
        });

        test('falls back to DefaultClientLocale when the stored user locale is no longer shipped', () => {
            const state: DeepPartial<GlobalState> = {
                entities: {
                    general: {
                        config: {
                            DefaultClientLocale: 'ko',
                        },
                    },
                    users: {
                        currentUserId: 'abcd',
                        profiles: {
                            abcd: {
                                locale: 'ja',
                            },
                        },
                    },
                },
            };

            expect(getCurrentLocale(state as GlobalState)).toEqual('ko');
        });

        test('returns default locale when invalid user locale specified', () => {
            const state: DeepPartial<GlobalState> = {
                entities: {
                    general: {
                        config: {
                            DefaultClientLocale: 'en',
                        },
                    },
                    users: {
                        currentUserId: 'abcd',
                        profiles: {
                            abcd: {
                                locale: 'not_valid',
                            },
                        },
                    },
                },
            };

            expect(getCurrentLocale(state as GlobalState)).toEqual(General.DEFAULT_LOCALE);
        });

        describe('locale from query parameter', () => {
            const setWindowLocaleQueryParameter = (locale: string) => {
                const url = new URL(window.location.href);
                url.searchParams.set('locale', locale);
                window.history.replaceState({}, '', url.toString());
            };

            afterEach(() => {
                // Reset the URL
                window.history.replaceState({}, '', 'http://localhost:8065/');
            });

            test('returns locale from query parameter if provided and not logged in', () => {
                const state: DeepPartial<GlobalState> = {
                    entities: {
                        general: {
                            config: {
                                DefaultClientLocale: 'en',
                            },
                        },
                        users: {
                            currentUserId: '',
                            profiles: {},
                        },
                    },
                };

                setWindowLocaleQueryParameter('ko');

                expect(getCurrentLocale(state as GlobalState)).toEqual('ko');
            });

            test('returns DefaultClientLocale if locale from query parameter is not valid', () => {
                const state: DeepPartial<GlobalState> = {
                    entities: {
                        general: {
                            config: {
                                DefaultClientLocale: 'ko',
                            },
                        },
                        users: {
                            currentUserId: '',
                            profiles: {},
                        },
                    },
                };

                setWindowLocaleQueryParameter('invalid_locale');

                expect(getCurrentLocale(state as GlobalState)).toEqual('ko');
            });

            test('returns user locale when logged in and locale is provided in query parameter', () => {
                const state: DeepPartial<GlobalState> = {
                    entities: {
                        general: {
                            config: {
                                DefaultClientLocale: 'en',
                            },
                        },
                        users: {
                            currentUserId: 'abcd',
                            profiles: {
                                abcd: {
                                    locale: 'en',
                                },
                            },
                        },
                    },
                };

                setWindowLocaleQueryParameter('ko');

                expect(getCurrentLocale(state as GlobalState)).toEqual('en');
            });
        });
    });

    describe('getTranslations', () => {
        // Not DeepPartial: the assertions below read state.views.i18n.translations back.
        const state = {
            views: {
                i18n: {
                    translations: {
                        en: {
                            'test.hello_world': 'Hello, World!',
                        },
                    },
                },
            },
        } as unknown as GlobalState;

        test('returns loaded translations', () => {
            expect(getTranslations(state, 'en')).toBe(state.views.i18n.translations.en);
        });

        test('returns null for unloaded translations', () => {
            expect(getTranslations(state, 'ko')).toEqual(undefined);
        });

        test('returns English translations for unsupported locale', () => {
            // This test will have to be changed if we add support for Gaelic
            expect(getTranslations(state, 'gd')).toBe(state.views.i18n.translations.en);
        });
    });
});
