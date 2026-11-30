// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import mix from '@utils/mix';

import ClientAccessControl, {type ClientAccessControlMix} from './access_control';
import ClientBase from './base';
import ClientCategories, {type ClientCategoriesMix} from './categories';
import ClientChannelBookmarks, {type ClientChannelBookmarksMix} from './channel_bookmark';
import ClientChannels, {type ClientChannelsMix} from './channels';
import {DEFAULT_LIMIT_AFTER, DEFAULT_LIMIT_BEFORE, HEADER_X_VERSION_ID} from './constants';
import ClientCustomAttributes, {type ClientCustomAttributesMix} from './custom_profile_attributes';
import ClientEmojis, {type ClientEmojisMix} from './emojis';
import ClientEphemeralMode, {type ClientEphemeralModeMix} from './ephemeral_mode';
import ClientFiles, {type ClientFilesMix} from './files';
import ClientGeneral, {type ClientGeneralMix} from './general';
import ClientGroups, {type ClientGroupsMix} from './groups';
import ClientIntegrations, {type ClientIntegrationsMix} from './integrations';
import ClientPosts, {type ClientPostsMix} from './posts';
import ClientPreferences, {type ClientPreferencesMix} from './preferences';
import ClientProperties, {type ClientPropertiesMix} from './properties';
import ClientSafety, {type ClientSafetyMix} from './safety';
import ClientScheduledPost, {type ClientScheduledPostMix} from './scheduled_post';
import ClientTeams, {type ClientTeamsMix} from './teams';
import ClientThreads, {type ClientThreadsMix} from './threads';
import ClientTos, {type ClientTosMix} from './tos';
import ClientUsers, {type ClientUsersMix} from './users';

import type {APIClientInterface} from '@orlu/react-native-network-client';

interface Client extends ClientBase,
    ClientAccessControlMix,
    ClientCategoriesMix,
    ClientChannelsMix,
    ClientChannelBookmarksMix,
    ClientEmojisMix,
    ClientEphemeralModeMix,
    ClientFilesMix,
    ClientGeneralMix,
    ClientGroupsMix,
    ClientIntegrationsMix,
    ClientPostsMix,
    ClientPreferencesMix,
    ClientPropertiesMix,
    ClientSafetyMix,
    ClientScheduledPostMix,
    ClientTeamsMix,
    ClientThreadsMix,
    ClientTosMix,
    ClientUsersMix,
    ClientCustomAttributesMix
{
    setClientCredentials: (token: string, preauthSecret?: string) => void;
    setCSRFToken: (csrfToken: string) => void;
}

class Client extends mix(ClientBase).with(
    ClientAccessControl,
    ClientCategories,
    ClientChannels,
    ClientChannelBookmarks,
    ClientEmojis,
    ClientEphemeralMode,
    ClientFiles,
    ClientGeneral,
    ClientGroups,
    ClientIntegrations,
    ClientPosts,
    ClientPreferences,
    ClientProperties,
    ClientSafety,
    ClientScheduledPost,
    ClientTeams,
    ClientThreads,
    ClientTos,
    ClientUsers,
    ClientCustomAttributes,
    ClientScheduledPost,
) {
    // eslint-disable-next-line no-useless-constructor
    constructor(apiClient: APIClientInterface, serverUrl: string, bearerToken?: string, csrfToken?: string, preauthSecret?: string) {
        super(apiClient, serverUrl, bearerToken, csrfToken, preauthSecret);
    }
}

export {Client, DEFAULT_LIMIT_AFTER, DEFAULT_LIMIT_BEFORE, HEADER_X_VERSION_ID};
