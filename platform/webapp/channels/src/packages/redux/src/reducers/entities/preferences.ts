// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {combineReducers} from 'redux';

import type {PreferencesType, PreferenceType} from '@orlu/types/preferences';
import type {UserBlockState} from '@orlu/types/safety';

import type {MMReduxAction} from '@orlu/redux/action_types';
import {PreferenceTypes, UserTypes} from '@orlu/redux/action_types';

export const USER_BLOCK_CATEGORY = 'blocked_user';

function getKey(preference: PreferenceType) {
    return `${preference.category}--${preference.name}`;
}

function setAllPreferences(preferences: PreferenceType[]): any {
    const nextState: any = {};

    if (preferences) {
        for (const preference of preferences) {
            if (preference.category !== USER_BLOCK_CATEGORY) {
                nextState[getKey(preference)] = preference;
            }
        }
    }

    return nextState;
}

function setAllUserPreferences(preferences: PreferenceType[]): {[key: string]: PreferencesType} {
    const nextState: {[key: string]: PreferencesType} = {};
    if (preferences.length === 0) {
        return nextState;
    }

    const userID = preferences[0].user_id;
    nextState[userID] = {};

    if (preferences) {
        for (const preference of preferences) {
            nextState[userID][getKey(preference)] = preference;
        }
    }

    return nextState;
}

function myPreferences(state: Record<string, PreferenceType> = {}, action: MMReduxAction) {
    switch (action.type) {
    case PreferenceTypes.RECEIVED_ALL_PREFERENCES:
        return setAllPreferences(action.data);

    case UserTypes.LOGIN: // Used by the mobile app
        return setAllPreferences(action.data.preferences);

    case PreferenceTypes.RECEIVED_PREFERENCES: {
        const nextState = {...state};

        if (action.data) {
            for (const preference of action.data) {
                if (preference.category !== USER_BLOCK_CATEGORY) {
                    nextState[getKey(preference)] = preference;
                }
            }
        }

        return nextState;
    }
    case PreferenceTypes.DELETED_PREFERENCES: {
        const nextState = {...state};

        if (action.data) {
            for (const preference of action.data) {
                Reflect.deleteProperty(nextState, getKey(preference));
            }
        }

        return nextState;
    }

    case UserTypes.LOGOUT_SUCCESS:
        return {};
    default:
        return state;
    }
}

function userPreferences(state: Record<string, PreferencesType> = {}, action: MMReduxAction) {
    switch (action.type) {
    case PreferenceTypes.RECEIVED_USER_ALL_PREFERENCES:
        return setAllUserPreferences(action.data);

    case PreferenceTypes.RECEIVED_USER_PREFERENCES: {
        const nextState = {...state};

        const data = action.data as PreferenceType[];
        if (action.data && data.length > 0) {
            const userID = data[0].user_id;
            nextState[userID] = nextState[userID] ? {...nextState[userID]} : {};

            for (const preference of action.data) {
                nextState[preference.user_id][getKey(preference)] = preference;
            }
        }

        return nextState;
    }

    case UserTypes.LOGOUT_SUCCESS:
        return {};
    default:
        return state;
    }
}

function userBlocks(state: UserBlockState = {scope: null, status: 'loading', userIds: []}, action: MMReduxAction): UserBlockState {
    switch (action.type) {
    case UserTypes.LOGOUT_REQUEST:
    case UserTypes.LOGOUT_SUCCESS:
    case UserTypes.LOGIN:
        return {scope: null, status: 'loading', userIds: []};
    case UserTypes.RECEIVED_ME:
        if (state.scope && action.data.id !== state.scope.userId) {
            return {scope: null, status: 'loading', userIds: []};
        }
        return state;
    case PreferenceTypes.SET_USER_BLOCK_SCOPE:
        return {scope: action.data, status: 'loading', userIds: []};
    case PreferenceTypes.INVALIDATE_USER_BLOCK_SNAPSHOT:
        return state.status === 'loading' ? state : {...state, status: 'loading'};
    case PreferenceTypes.RECEIVE_USER_BLOCK_SNAPSHOT:
        return {...state, status: 'ready', userIds: action.data};
    case PreferenceTypes.USER_BLOCK_SNAPSHOT_FAILED:
        return {...state, status: 'error'};
    default:
        return state;
    }
}

export default combineReducers({
    userBlocks,

    // object where the key is the category-name and has the corresponding value
    myPreferences,
    userPreferences,
});
