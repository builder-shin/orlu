// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {PreferenceType} from '@orlu/types/preferences';

import {PreferenceTypes} from '@orlu/redux/action_types';
import {Client4} from '@orlu/redux/client';
import {USER_BLOCK_CATEGORY} from '@orlu/redux/reducers/entities/preferences';
import {getMyPreferences as getMyPreferencesSelector, getThemePreferences} from '@orlu/redux/selectors/entities/preferences';
import type {Theme} from '@orlu/redux/selectors/entities/preferences';
import {getCurrentUserId} from '@orlu/redux/selectors/entities/users';
import type {ActionFuncAsync, ThunkActionFunc} from '@orlu/redux/types/actions';
import {getPreferenceKey} from '@orlu/redux/utils/preference_utils';

import {bindClientFunc} from './helpers';
import {refreshUserBlocks} from './user_blocks';

import {Preferences} from '../constants';

export function deletePreferences(userId: string, preferences: PreferenceType[]): ActionFuncAsync {
    return async (dispatch, getState) => {
        const state = getState();
        const myPreferences = getMyPreferencesSelector(state);
        const currentPreferences = preferences.map((pref) => myPreferences[getPreferenceKey(pref.category, pref.name)]);

        (async function deletePreferencesWrapper() {
            try {
                dispatch({
                    type: PreferenceTypes.DELETED_PREFERENCES,
                    data: preferences,
                });

                await Client4.deletePreferences(userId, preferences);
            } catch {
                dispatch({
                    type: PreferenceTypes.RECEIVED_PREFERENCES,
                    data: currentPreferences,
                });
            }
        }());

        return {data: true};
    };
}

export function getMyPreferences(): ActionFuncAsync<PreferenceType[]> {
    return async (dispatch) => {
        const result = await dispatch(bindClientFunc({
            clientFunc: Client4.getMyPreferences,
            onSuccess: PreferenceTypes.RECEIVED_ALL_PREFERENCES,
        }));
        if (result.data) {
            // The complete response has no ordering guarantee relative to the block endpoint.
            dispatch(refreshUserBlocks(result.data.some((pref) => pref.category === USER_BLOCK_CATEGORY)));
        }
        return result;
    };
}

// used for fetching some other user's preferences other than current user
export function getUserPreferences(userID: string) {
    return bindClientFunc({
        clientFunc: () => Client4.getUserPreferences(userID),
        onSuccess: PreferenceTypes.RECEIVED_USER_ALL_PREFERENCES,
    });
}

export function setCustomStatusInitialisationState(initializationState: Record<string, boolean>): ThunkActionFunc<void> {
    return async (dispatch, getState) => {
        const state = getState();
        const currentUserId = getCurrentUserId(state);
        const preference: PreferenceType = {
            user_id: currentUserId,
            category: Preferences.CATEGORY_CUSTOM_STATUS,
            name: Preferences.NAME_CUSTOM_STATUS_TUTORIAL_STATE,
            value: JSON.stringify(initializationState),
        };
        await dispatch(savePreferences(currentUserId, [preference]));
    };
}

export function savePreferences(userId: string, preferences: PreferenceType[]): ActionFuncAsync {
    return async (dispatch, getState) => {
        (async function savePreferencesWrapper() {
            const state = getState();
            const currentUserId = getCurrentUserId(state);
            const actionType = userId === currentUserId ? PreferenceTypes.RECEIVED_PREFERENCES : PreferenceTypes.RECEIVED_USER_PREFERENCES;

            try {
                dispatch({
                    type: actionType,
                    data: preferences,
                });

                await Client4.savePreferences(userId, preferences);
            } catch {
                dispatch({
                    type: PreferenceTypes.DELETED_PREFERENCES,
                    data: preferences,
                });
            }
        }());

        return {data: true};
    };
}

export function saveTheme(teamId: string, theme: Theme): ActionFuncAsync {
    return async (dispatch, getState) => {
        const state = getState();
        const currentUserId = getCurrentUserId(state);
        const preference: PreferenceType = {
            user_id: currentUserId,
            category: Preferences.CATEGORY_THEME,
            name: teamId || '',
            value: JSON.stringify(theme),
        };

        await dispatch(savePreferences(currentUserId, [preference]));
        return {data: true};
    };
}

export function deleteTeamSpecificThemes(): ActionFuncAsync {
    return async (dispatch, getState) => {
        const state = getState();

        const themePreferences: PreferenceType[] = getThemePreferences(state);
        const currentUserId = getCurrentUserId(state);

        const toDelete = themePreferences.filter((pref) => pref.name !== '');
        if (toDelete.length > 0) {
            await dispatch(deletePreferences(currentUserId, toDelete));
        }

        return {data: true};
    };
}
