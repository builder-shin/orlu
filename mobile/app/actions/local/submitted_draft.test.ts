// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import DatabaseManager from '@database/manager';
import {getDraft} from '@queries/servers/drafts';

import {updateDraftMessage} from './draft';
import {beginDraftSubmission, noteComposerEdit} from './submitted_draft';

const server = 'submitted-draft-test';

it('clears only the acknowledged source and preserves a new edit, including retyping the same text', async () => {
    await DatabaseManager.init([server]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    const begin = () => beginDraftSubmission(server, 'actor', 'channel', '', 'submitted', [], {priority: ''})!;
    try {
        await operator.handleSystem({systems: [{id: 'currentUserId', value: 'actor'}], prepareRecordsOnly: false});
        await updateDraftMessage(server, 'channel', '', 'old saved text');
        const first = begin();
        expect(begin()).toBeUndefined();
        await updateDraftMessage(server, 'other', '', 'keep');
        await updateDraftMessage(server, 'channel', '', 'submitted');
        await first.clear();
        first.end();
        expect(await getDraft(database, 'channel', '')).toBeUndefined();
        expect((await getDraft(database, 'other', ''))?.message).toBe('keep');

        await updateDraftMessage(server, 'channel', '', 'submitted');
        const second = begin();
        noteComposerEdit(server, 'channel', '');
        await second.clear();
        second.end();
        expect((await getDraft(database, 'channel', ''))?.message).toBe('submitted');

        const third = begin();
        await updateDraftMessage(server, 'channel', '', 'changed elsewhere');
        await third.clear();
        third.end();
        expect((await getDraft(database, 'channel', ''))?.message).toBe('changed elsewhere');
    } finally {
        await DatabaseManager.destroyServerDatabase(server);
    }
});
