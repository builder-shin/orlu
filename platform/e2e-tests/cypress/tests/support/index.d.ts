// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

/// <reference types="cypress" />

declare namespace Cypress {
    type AdminConfig = import('@orlu/types/config').AdminConfig;
    type AnalyticsRow = import('@orlu/types/admin').AnalyticsRow;
    type Bot = import('@orlu/types/bots').Bot;
    type BotPatch = import('@orlu/types/bots').BotPatch;
    type Channel = import('@orlu/types/channels').Channel;
    type ClusterInfo = import('@orlu/types/admin').ClusterInfo;
    type Client = import('./client-impl').E2EClient;
    type ClientLicense = import('@orlu/types/config').ClientLicense;
    type ChannelMembership = import('@orlu/types/channels').ChannelMembership;
    type ChannelType = import('@orlu/types/channels').ChannelType;
    type IncomingWebhook = import('@orlu/types/integrations').IncomingWebhook;
    type OutgoingWebhook = import('@orlu/types/integrations').OutgoingWebhook;
    type Permissions = string[];
    type PluginManifest = import('@orlu/types/plugins').PluginManifest;
    type PluginsResponse = import('@orlu/types/plugins').PluginsResponse;
    type PreferenceType = import('@orlu/types/preferences').PreferenceType;
    type Product = import('@orlu/types/cloud').Product;
    type Role = import('@orlu/types/roles').Role;
    type Scheme = import('@orlu/types/schemes').Scheme;
    type Session = import('@orlu/types/sessions').Session;
    type Subscription = import('@orlu/types/cloud').Subscription;
    type Team = import('@orlu/types/teams').Team;
    type TeamMembership = import('@orlu/types/teams').TeamMembership;
    type TermsOfService = import('@orlu/types/terms_of_service').TermsOfService;
    type UserProfile = import('@orlu/types/users').UserProfile;
    type UserStatus = import('@orlu/types/users').UserStatus;
    type UserCustomStatus = import('@orlu/types/users').UserCustomStatus;
    type UserAccessToken = import('@orlu/types/users').UserAccessToken;
    type DeepPartial = import('@orlu/types/utilities').DeepPartial;
    type Group = import('@orlu/types/groups').Group;
    interface Chainable {
        tab: (options?: {shift?: boolean}) => Chainable<JQuery>;
    }
}
