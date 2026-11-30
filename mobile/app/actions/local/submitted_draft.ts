// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {DeviceEventEmitter} from 'react-native';

import {getLoginGeneration} from '@actions/local/session/transition';
import {Events} from '@constants';
import DatabaseManager from '@database/manager';
import {getDraft} from '@queries/servers/drafts';
import {getCurrentUserId} from '@queries/servers/system';

const pending = new Map<string, {edited: boolean}>();
const key = (serverUrl: string, channelId: string, rootId: string) => JSON.stringify([serverUrl, channelId, rootId]);

export function noteComposerEdit(serverUrl: string, channelId: string, rootId: string) {
    const entry = pending.get(key(serverUrl, channelId, rootId));
    if (entry) {
        entry.edited = true;
    }
}

export function beginDraftSubmission(serverUrl: string, owner: string, channelId: string, rootId: string, message: string, files: FileInfo[], priority: PostPriority, bor?: PostBoRConfig) {
    const location = key(serverUrl, channelId, rootId);
    if (pending.has(location)) {
        return undefined;
    }
    const entry = {edited: false};
    pending.set(location, entry);
    const generation = getLoginGeneration(serverUrl);
    const database = DatabaseManager.serverDatabases[serverUrl]?.database;
    const current = () => !entry.edited && Boolean(database) && DatabaseManager.serverDatabases[serverUrl]?.database === database && generation === getLoginGeneration(serverUrl);
    const baseline = database && getDraft(database, channelId, rootId).then((row) => row && {
        id: row.id,
        at: row.updateAt,
        message: row.message,
        files: JSON.stringify(row.files),
        metadata: JSON.stringify(row.metadata),
    });
    const fileKeys = (items: FileInfo[]) => items.map((file) => file.id || file.clientId).join(',');
    return {
        end: () => pending.delete(location),
        clear: async () => {
            if (!database || !current()) {
                return;
            }
            const original = await baseline;
            await database.write(async () => {
                const row = await getDraft(database, channelId, rootId);
                if (await getCurrentUserId(database) !== owner || !current()) {
                    return;
                }
                if (row) {
                    // Leaving the editor may have saved the submitted text since the request began.
                    const sameRow = row.id === original?.id && row.updateAt === original.at && row.message === original.message &&
                        JSON.stringify(row.files) === original.files && JSON.stringify(row.metadata) === original.metadata;
                    const p = row.metadata?.priority;
                    const sameContent = row.message === message && fileKeys(row.files) === fileKeys(files) &&
                        (p?.priority || '') === priority.priority && Boolean(p?.requested_ack) === Boolean(priority.requested_ack) &&
                        Boolean(p?.persistent_notifications) === Boolean(priority.persistent_notifications) &&
                        Boolean(row.metadata?.borConfig?.enabled) === Boolean(bor?.enabled);
                    if (!sameRow && !sameContent) {
                        return;
                    }
                    await row.destroyPermanently();
                }
                if (current()) {
                    DeviceEventEmitter.emit(Events.DRAFT_SEND_CONFIRMED, {serverUrl, channelId, rootId, message});
                }
            });
        },
    };
}
