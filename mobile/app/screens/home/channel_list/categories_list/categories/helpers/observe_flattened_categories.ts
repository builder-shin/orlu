// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {Q} from '@nozbe/watermelondb';
import {of as of$, combineLatest, type Observable} from 'rxjs';
import {switchMap, map, distinctUntilChanged} from 'rxjs/operators';

import {General, Preferences} from '@constants';
import {DMS_CATEGORY, FAVORITES_CATEGORY, MANAGED_LOCAL_CATEGORY_PREFIX, UNREADS_CATEGORY} from '@constants/categories';
import {MM_TABLES} from '@constants/database';
import {getSidebarPreferenceAsBool} from '@helpers/api/preference';
import {filterAndSortMyChannels, makeChannelsMap} from '@helpers/database';
import {queryCategoriesByTeamIds} from '@queries/servers/categories';
import {getChannelById, observeChannelsByLastPostAt, observeNotifyPropsByChannels, queryMyChannelUnreads} from '@queries/servers/channel';
import {queryPreferencesByCategoryAndName, querySidebarPreferences} from '@queries/servers/preference';
import {observeConfigValue, observeCurrentChannelId, observeLastUnreadChannelId} from '@queries/servers/system';
import {observeDeactivatedUsers} from '@queries/servers/user';
import {
    type ChannelWithMyChannel,
    filterArchivedChannels,
    filterAutoclosedDMs,
    filterDMsOutsideTeam,
    filterManuallyClosedDms,
    getUnreadIds,
    sortChannels,
    type TeamDMVisibility,
} from '@utils/categories';

import {flattenCategories, type CategoryData, type FlattenedItem} from './flatten_categories';

import type Database from '@nozbe/watermelondb/Database';
import type CategoryModel from '@typings/database/models/servers/category';
import type ChannelModel from '@typings/database/models/servers/channel';
import type ChannelMembershipModel from '@typings/database/models/servers/channel_membership';
import type MyChannelModel from '@typings/database/models/servers/my_channel';
import type PreferenceModel from '@typings/database/models/servers/preference';
import type TeamMembershipModel from '@typings/database/models/servers/team_membership';
import type UserModel from '@typings/database/models/servers/user';

const observeCategoryChannels = (category: CategoryModel, myChannels: Observable<MyChannelModel[]>) => {
    // observe delete_at to react to channel archive/unarchive
    const channels = category.channels.observeWithColumns(['create_at', 'display_name', 'delete_at']);
    const manualSort = category.categoryChannelsBySortOrder.observeWithColumns(['sort_order']);
    return myChannels.pipe(
        switchMap((my) => combineLatest([of$(my), channels, manualSort])),
        map(([my, cs, sorted]) => {
            const channelMap = new Map<string, ChannelModel>(cs.map((c) => [c.id, c]));
            const categoryChannelMap = new Map<string, number>(sorted.map((s) => [s.channelId, s.sortOrder]));
            return my.reduce<ChannelWithMyChannel[]>((result, myChannel) => {
                const channel = channelMap.get(myChannel.id);
                if (channel) {
                    const channelWithMyChannel: ChannelWithMyChannel = {
                        channel,
                        myChannel,
                        sortOrder: categoryChannelMap.get(myChannel.id) || 0,
                    };
                    result.push(channelWithMyChannel);
                }
                return result;
            }, []);
        }),
    );
};

const toTeamDMVisibility = (currentUserId: string, teamMembers: TeamMembershipModel[], bots: UserModel[], gmMembers: ChannelMembershipModel[]): TeamDMVisibility => {
    const visibleUserIds = new Set([currentUserId, ...teamMembers.map((m) => m.userId), ...bots.map((b) => b.id)]);
    const gmMap = new Map<string, string[]>();
    for (const m of gmMembers) {
        gmMap.set(m.channelId, [...(gmMap.get(m.channelId) ?? []), m.userId]);
    }
    return {visibleUserIds, gmMembers: gmMap};
};

// orlu: "팀 멤버에게만 개인 메시지" 모드일 때 현재 팀에서 보일 DM/GM 상대를 계산한다(filterDMsOutsideTeam).
// 팀 멤버십은 fetchTeamMembersOfDirectChannels가 채운다.
const observeTeamDMVisibility = (database: Database, teamId: string, currentUserId: string): Observable<TeamDMVisibility | undefined> => {
    return observeConfigValue(database, 'RestrictDirectMessage').pipe(
        switchMap((restrict) => {
            if (restrict !== General.RESTRICT_DIRECT_MESSAGE_TEAM) {
                return of$(undefined);
            }

            const members = database.get<TeamMembershipModel>(MM_TABLES.SERVER.TEAM_MEMBERSHIP).query(Q.where('team_id', teamId)).observe();
            const bots = database.get<UserModel>(MM_TABLES.SERVER.USER).query(Q.where('is_bot', true)).observe();
            const gmMembers = database.get<ChannelMembershipModel>(MM_TABLES.SERVER.CHANNEL_MEMBERSHIP).query(
                Q.on(MM_TABLES.SERVER.CHANNEL, Q.where('type', General.GM_CHANNEL)),
            ).observe();

            return combineLatest([members, bots, gmMembers]).pipe(
                map(([ms, bs, gms]) => toTeamDMVisibility(currentUserId, ms, bs, gms)),
            );
        }),
    );
};

const observeCategoryData = (
    category: CategoryModel,
    database: Database,
    currentUserId: string,
    locale: string,
    isTablet: boolean,
): Observable<CategoryData> => {
    const categoryMyChannels = category.myChannels.observeWithColumns(['last_post_at', 'is_unread']);
    const channelsWithMyChannel = observeCategoryChannels(category, categoryMyChannels);
    const currentChannelId = isTablet ? observeCurrentChannelId(database) : of$('');
    const lastUnreadId = isTablet ? observeLastUnreadChannelId(database) : of$(undefined);

    let limit = of$(Preferences.CHANNEL_SIDEBAR_LIMIT_DMS_DEFAULT);
    if (category.type === DMS_CATEGORY) {
        limit = querySidebarPreferences(database, Preferences.CHANNEL_SIDEBAR_LIMIT_DMS).
            observeWithColumns(['value']).pipe(
                switchMap((val) => {
                    return val[0] ? of$(parseInt(val[0].value, 10)) : of$(Preferences.CHANNEL_SIDEBAR_LIMIT_DMS_DEFAULT);
                }),
            );
    }

    const notifyPropsPerChannel = categoryMyChannels.pipe(
        switchMap((mc) => observeNotifyPropsByChannels(database, mc)),
    );

    const hiddenDmPrefs = queryPreferencesByCategoryAndName(database, Preferences.CATEGORIES.DIRECT_CHANNEL_SHOW, undefined, 'false').
        observeWithColumns(['value']);
    const hiddenGmPrefs = queryPreferencesByCategoryAndName(database, Preferences.CATEGORIES.GROUP_CHANNEL_SHOW, undefined, 'false').
        observeWithColumns(['value']);
    const manuallyClosedPrefs = hiddenDmPrefs.pipe(
        switchMap((dms) => combineLatest([of$(dms), hiddenGmPrefs])),
        map(([dms, gms]) => dms.concat(gms)),
    );

    const approxViewTimePrefs = queryPreferencesByCategoryAndName(database, Preferences.CATEGORIES.CHANNEL_APPROXIMATE_VIEW_TIME, undefined).
        observeWithColumns(['value']);
    const openTimePrefs = queryPreferencesByCategoryAndName(database, Preferences.CATEGORIES.CHANNEL_OPEN_TIME, undefined).
        observeWithColumns(['value']);
    const autoclosePrefs = approxViewTimePrefs.pipe(
        switchMap((viewTimes) => combineLatest([of$(viewTimes), openTimePrefs])),
        map(([viewTimes, openTimes]) => viewTimes.concat(openTimes)),
    );

    // Observe category changes (especially collapsed state and sorting)
    const categoryObservable = category.observe().pipe(
        map((c) => ({sorting: c.sorting, collapsed: c.collapsed, type: c.type})),
        distinctUntilChanged((a, b) => a.sorting === b.sorting && a.collapsed === b.collapsed && a.type === b.type),
    );

    const deactivated = (category.type === DMS_CATEGORY) ? observeDeactivatedUsers(database) : of$(undefined);
    const teamDMVisibility = (category.type === DMS_CATEGORY || category.type === FAVORITES_CATEGORY) ? observeTeamDMVisibility(database, category.teamId, currentUserId) : of$(undefined);

    return combineLatest([
        channelsWithMyChannel,
        categoryObservable,
        currentChannelId,
        lastUnreadId,
        notifyPropsPerChannel,
        manuallyClosedPrefs,
        autoclosePrefs,
        deactivated,
        limit,
        teamDMVisibility,
    ]).pipe(
        map(([cwms, catData, channelId, unreadId, notifyProps, manuallyClosedDms, autoclose, deactivatedUsers, maxDms, dmVisibility]) => {
            let channelsW = cwms;
            channelsW = filterArchivedChannels(channelsW, channelId);
            channelsW = filterManuallyClosedDms(channelsW, notifyProps, manuallyClosedDms, currentUserId, unreadId);
            channelsW = filterDMsOutsideTeam(catData.type, channelsW, dmVisibility, currentUserId, channelId, notifyProps, unreadId);
            channelsW = filterAutoclosedDMs(catData.type, maxDms, currentUserId, channelId, channelsW, autoclose, notifyProps, deactivatedUsers, unreadId);

            const sortedChannels = sortChannels(catData.sorting, channelsW, notifyProps, locale);
            const unreadIds = getUnreadIds(cwms, notifyProps, unreadId);
            const allUnreadChannels = sortedChannels.filter((c) => unreadIds.has(c.id));

            return {
                category,
                sortedChannels,
                unreadIds,
                allUnreadChannels,
            };
        }),
    );
};

export type FlattenedCategoriesData = {
    items: FlattenedItem[];
    unreadChannelIds: Set<string>;
};

// Observable for onlyUnreads mode - flat list of unread channels sorted by lastPostAt
const observeFlattenedUnreads = (
    database: Database,
    currentTeamId: string,
    isTablet: boolean,
): Observable<FlattenedCategoriesData> => {
    const getC = (lastUnreadChannelId: string) => getChannelById(database, lastUnreadChannelId);

    const lastUnread = isTablet ? observeLastUnreadChannelId(database).pipe(
        switchMap(getC),
    ) : of$(undefined);

    const myUnreadChannels = queryMyChannelUnreads(database, currentTeamId).observeWithColumns(['last_post_at', 'is_unread']);
    const notifyProps = myUnreadChannels.pipe(switchMap((cs) => observeNotifyPropsByChannels(database, cs)));
    const channels = myUnreadChannels.pipe(switchMap((myChannels) => observeChannelsByLastPostAt(database, myChannels)));
    const channelsMap = channels.pipe(switchMap((cs) => of$(makeChannelsMap(cs))));

    return combineLatest([myUnreadChannels, channelsMap, notifyProps, lastUnread]).pipe(
        map(([myChannels, chMap, nProps, lastUnreadChannel]) => {
            const filtered = filterAndSortMyChannels([myChannels, chMap, nProps]);

            let sortedChannels = filtered;
            if (lastUnreadChannel && isTablet) {
                sortedChannels = filtered.filter((c) => c && c.id !== lastUnreadChannel.id);
                sortedChannels.unshift(lastUnreadChannel);
            }

            const items: FlattenedItem[] = sortedChannels.
                filter((c): c is ChannelModel => c !== null).
                map((channel) => ({
                    type: 'channel',
                    categoryId: UNREADS_CATEGORY,
                    categoryType: UNREADS_CATEGORY,
                    channelId: channel.id,
                    channel,
                }));

            const unreadChannelIds = new Set<string>();
            for (const item of items) {
                if (item.type === 'channel') {
                    unreadChannelIds.add(item.channelId);
                }
            }

            return {items, unreadChannelIds};
        }),
    );
};

const processCategoriesData = (categoriesData: CategoryData[], unreadsOnTopValue: boolean): FlattenedCategoriesData => {
    const filtered = filterManagedDuplicates(categoriesData);

    const unreadChannelIds = new Set<string>();
    for (const catData of filtered) {
        for (const ch of catData.allUnreadChannels) {
            unreadChannelIds.add(ch.id);
        }
    }

    let processed = filtered;
    if (unreadsOnTopValue) {
        processed = filtered.map((catData) => ({
            ...catData,
            sortedChannels: catData.sortedChannels.filter((ch) => !catData.unreadIds.has(ch.id)),
        }));
    }

    const items = flattenCategories(processed, unreadsOnTopValue);
    return {items, unreadChannelIds};
};

const filterManagedDuplicates = (categoriesData: CategoryData[]): CategoryData[] => {
    const managedChannelIds = new Set<string>();
    for (const catData of categoriesData) {
        if (catData.category.id.startsWith(MANAGED_LOCAL_CATEGORY_PREFIX)) {
            for (const ch of catData.sortedChannels) {
                managedChannelIds.add(ch.id);
            }
        }
    }

    if (managedChannelIds.size === 0) {
        return categoriesData;
    }

    return categoriesData.map((catData) => {
        if (catData.category.id.startsWith(MANAGED_LOCAL_CATEGORY_PREFIX)) {
            return catData;
        }
        const channels = catData.sortedChannels.filter((ch) => !managedChannelIds.has(ch.id));
        if (channels.length === catData.sortedChannels.length) {
            return catData;
        }
        return {...catData, sortedChannels: channels};
    });
};

// Observable for normal mode - categories with headers and grouped channels
const observeFlattenedCategoriesNormal = (
    categories: CategoryModel[],
    database: Database,
    currentUserId: string,
    locale: string,
    isTablet: boolean,
): Observable<FlattenedCategoriesData> => {
    if (categories.length === 0) {
        return of$({items: [], unreadChannelIds: new Set<string>()});
    }

    const unreadsOnTop = querySidebarPreferences(database, Preferences.CHANNEL_SIDEBAR_GROUP_UNREADS).
        observeWithColumns(['value']).
        pipe(
            switchMap((prefs: PreferenceModel[]) => of$(getSidebarPreferenceAsBool(prefs, Preferences.CHANNEL_SIDEBAR_GROUP_UNREADS))),
        );

    const categoryDataObservables = categories.map((category) =>
        observeCategoryData(category, database, currentUserId, locale, isTablet),
    );

    return combineLatest([combineLatest(categoryDataObservables), unreadsOnTop]).pipe(
        map(([categoriesData, unreadsOnTopValue]) => processCategoriesData(categoriesData, unreadsOnTopValue)),
        distinctUntilChanged((prev, curr) => {
            if (prev.items.length !== curr.items.length) {
                return false;
            }

            for (let i = 0; i < prev.items.length; i++) {
                const prevItem = prev.items[i];
                const currItem = curr.items[i];

                if (prevItem.type !== currItem.type) {
                    return false;
                }

                if (prevItem.type === 'unreads_header') {
                    continue;
                }

                if (prevItem.type === 'header' && currItem.type === 'header') {
                    if (prevItem.categoryId !== currItem.categoryId) {
                        return false;
                    }
                } else if (prevItem.type === 'channel' && currItem.type === 'channel') {
                    if (prevItem.channelId !== currItem.channelId) {
                        return false;
                    }
                }
            }

            // Check if unread IDs changed
            if (prev.unreadChannelIds.size !== curr.unreadChannelIds.size) {
                return false;
            }

            for (const id of prev.unreadChannelIds) {
                if (!curr.unreadChannelIds.has(id)) {
                    return false;
                }
            }

            return true;
        }),
    );
};

const sortCategories = (categories: CategoryModel[]) => {
    return categories.sort((a, b) => a.sortOrder - b.sortOrder);
};

// Routes to the appropriate observable based on onlyUnreads mode
export const observeFlattenedCategories = (
    database: Database,
    currentUserId: string,
    locale: string,
    isTablet: boolean,
    onlyUnreads: boolean,
    currentTeamId: string,
): Observable<FlattenedCategoriesData> => {
    if (onlyUnreads) {
        return observeFlattenedUnreads(database, currentTeamId, isTablet);
    }

    // Observe categories for the current team
    const categories = queryCategoriesByTeamIds(database, [currentTeamId]).observeWithColumns(['sort_order', 'collapsed']);

    return categories.pipe(
        switchMap((cats) => observeFlattenedCategoriesNormal(sortCategories(cats), database, currentUserId, locale, isTablet)),
    );
};
