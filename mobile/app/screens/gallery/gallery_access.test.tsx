// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {act, renderHook, waitFor} from '@testing-library/react-native';
import React from 'react';

import {useServerUrl} from '@context/server';
import DatabaseManager from '@database/manager';
import {useOpenGallery} from '@hooks/open_gallery';
import {useUserBlocks} from '@hooks/user_blocks';
import {navigateToScreen} from '@screens/navigation';
import {renderWithIntlAndTheme} from '@test/intl-test-helper';

import ProtectedGallery, {type GalleryProps} from './index';

import type {BlockSnapshot} from '@actions/remote/user_blocks';
import type {GalleryItemType} from '@typings/screens/gallery';

jest.mock('@screens/navigation');
jest.mock('@hooks/user_blocks');
jest.mock('@context/server', () => ({useServerUrl: jest.fn()}));
jest.mock('./gallery', () => function MockGallery({items}: {items: GalleryItemType[]}) {
    const {Text} = jest.requireActual('react-native');
    return <Text>{items.map((file) => file.id).join(',')}</Text>;
});
jest.mock('./header', () => () => null);
jest.mock('./footer', () => () => null);
jest.mock('@hooks/gallery', () => ({useGalleryControls: () => ({})}));

const server = 'gallery-access-test';
const snapshot: BlockSnapshot = {status: 'ready', owner: 'reader', ids: [], enabled: true};
const item = {id: 'file', postId: 'source', type: 'image'} as GalleryItemType;

it.each(['O', 'D'])('rechecks origin before mounting and during refresh (%s)', async (type) => {
    await DatabaseManager.init([server]);
    const {operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    try {
        await operator.handleChannel({channels: [{id: 'room', display_name: 'Room', type} as Channel], prepareRecordsOnly: false});
        jest.mocked(useServerUrl).mockReturnValue(server);
        jest.mocked(useUserBlocks).mockReturnValue(snapshot);
        const origin = () => ({postId: 'source', channelId: 'room', authorId: 'author'});
        const hook = renderHook(() => useOpenGallery(origin));
        act(() => hook.result.current('files', 0, [item]));
        const props = jest.mocked(navigateToScreen).mock.lastCall![1] as GalleryProps;
        jest.mocked(useUserBlocks).mockReturnValue({...snapshot, ids: ['author']});
        const screen = renderWithIntlAndTheme(<ProtectedGallery {...props}/>);
        if (type === 'D') {
            await waitFor(() => expect(screen.getByTestId('gallery.media')).toBeTruthy());
            jest.mocked(useUserBlocks).mockReturnValue({...snapshot, ids: ['author'], status: 'loading'});
            screen.rerender(<ProtectedGallery {...props}/>);
            expect(screen.getByTestId('gallery.media')).toBeTruthy();
        } else {
            // Wait for the database lookup; the placeholder also covers its pending state.
            await waitFor(() => expect(screen.getByText('Message from a blocked user')).toBeTruthy());
            expect(screen.queryByTestId('gallery.media')).toBeNull();
        }
    } finally {
        await DatabaseManager.destroyServerDatabase(server);
    }
});

it('limits an explicit reveal to the original post, snapshot and actor', async () => {
    await DatabaseManager.init([server]);
    try {
        const blocked = {...snapshot, ids: ['author']};
        jest.mocked(useServerUrl).mockReturnValue(server);
        jest.mocked(useUserBlocks).mockReturnValue(blocked);
        const sibling = {...item, id: 'second-file', postId: 'other'};
        const hook = renderHook(() => useOpenGallery((file) => ({
            postId: file.postId,
            channelId: 'room',
            authorId: 'author',
            revealedFor: file.postId === 'source' ? blocked : undefined,
        })));
        act(() => hook.result.current('files', 0, [item, sibling]));
        const props = jest.mocked(navigateToScreen).mock.lastCall![1] as GalleryProps;
        const screen = renderWithIntlAndTheme(<ProtectedGallery {...props}/>);
        await waitFor(() => expect(screen.getByText('file')).toBeTruthy());
        expect(screen.queryByText(/second-file/)).toBeNull();

        jest.mocked(useUserBlocks).mockReturnValue({...blocked});
        screen.rerender(<ProtectedGallery {...props}/>);
        expect(screen.queryByTestId('gallery.media')).toBeNull();

        jest.mocked(useUserBlocks).mockReturnValue({...snapshot, owner: 'other-reader'});
        screen.rerender(<ProtectedGallery {...props}/>);
        expect(screen.queryByTestId('gallery.media')).toBeNull();
    } finally {
        await DatabaseManager.destroyServerDatabase(server);
    }
});
