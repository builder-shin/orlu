// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {fireEvent, waitFor} from '@testing-library/react-native';
import React, {type ReactElement} from 'react';

import {retryFailedPost} from '@actions/remote/post';
import {Screens} from '@constants';
import {getDefaultThemeByAppearance} from '@context/theme';
import DatabaseManager from '@database/manager';
import {bottomSheet, navigateToScreen} from '@screens/navigation';
import {renderWithEverything} from '@test/intl-test-helper';
import TestHelper from '@test/test_helper';
import {showSnackBar} from '@utils/snack_bar';

import Failed from './index';

import type PostModel from '@typings/database/models/servers/post';

jest.mock('@actions/remote/post');
jest.mock('@screens/navigation');
jest.mock('@utils/snack_bar');

it('announces a rejected retry and opens its original attachment in Edit', async () => {
    const serverUrl = 'failed-menu-test';
    await DatabaseManager.init([serverUrl]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(serverUrl);
    try {
        const post = {id: 'pending', userId: 'author'} as PostModel;
        const attachment = TestHelper.fakeFileInfo({id: 'attachment', post_id: post.id, localPath: ''});
        await operator.handleFiles({files: [attachment], prepareRecordsOnly: false});
        jest.mocked(retryFailedPost).mockResolvedValue({error: 'app.safety_filter.blocked'});
        const wrap = (node: ReactElement) => renderWithEverything(node, {database, serverUrl});
        const row = wrap(
            <Failed
                post={post}
                theme={getDefaultThemeByAppearance()}
            />,
        );
        fireEvent.press(row.getByTestId('post.failed.button'));
        const renderSheet = jest.mocked(bottomSheet).mock.calls[0][0] as () => ReactElement;
        const sheet = wrap(renderSheet());
        fireEvent.press(sheet.getByTestId('post.failed.retry'));
        await waitFor(() => expect(showSnackBar).toHaveBeenCalledWith(expect.objectContaining({customMessage: expect.stringMatching(/Edit the content/)})));
        fireEvent.press(await sheet.findByTestId('post_options.edit_post.option'));
        await waitFor(() => expect(navigateToScreen).toHaveBeenCalledWith(Screens.EDIT_POST, expect.objectContaining({
            postId: post.id, files: [expect.objectContaining({id: attachment.id})],
        })));
    } finally {
        await DatabaseManager.destroyServerDatabase(serverUrl);
    }
});
