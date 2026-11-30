// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {useManagedConfig} from '@orlu/react-native-emm';
import React, {useCallback, useMemo} from 'react';
import {useIntl} from 'react-intl';
import {Pressable, StyleSheet} from 'react-native';
import Animated from 'react-native-reanimated';

import FormattedText from '@components/formatted_text';
import {ITEM_HEIGHT} from '@components/option_item';
import {useServerUrl} from '@context/server';
import {useGalleryItem} from '@hooks/gallery';
import {TITLE_HEIGHT} from '@screens/bottom_sheet';
import {bottomSheet} from '@screens/navigation';
import {isDocument} from '@utils/file';
import {bottomSheetSnapPoint} from '@utils/helpers';
import {openLink} from '@utils/url/links';

import BookmarkDetails from './bookmark_details';
import BookmarkDocument from './bookmark_document';
import ChannelBookmarkOptions from './bookmark_options';

import type ChannelBookmarkModel from '@typings/database/models/servers/channel_bookmark';
import type FileModel from '@typings/database/models/servers/file';

type Props = {
    bookmark: ChannelBookmarkModel;
    canDeleteBookmarks: boolean;
    canDownloadFiles: boolean;
    canEditBookmarks: boolean;
    enableSecureFilePreview: boolean;
    file?: FileModel;
    galleryIdentifier: string;
    index?: number;
    onPress?: (index: number) => void;
    publicLinkEnabled: boolean;
    siteURL: string;
}

const styles = StyleSheet.create({
    pressable: {
        alignItems: 'center',
        flexDirection: 'row',
        paddingVertical: 6,
        height: 48,
        paddingHorizontal: 0,
    },
});

const ChannelBookmark = ({
    bookmark, canDeleteBookmarks, canDownloadFiles, canEditBookmarks, enableSecureFilePreview,
    file: observedFile, galleryIdentifier, index, onPress, publicLinkEnabled, siteURL,
}: Props) => {
    const unavailable = bookmark.type === 'file' && !bookmark.fileId;
    const file = unavailable ? undefined : observedFile;
    const managedConfig = useManagedConfig<ManagedConfig>();
    const serverUrl = useServerUrl();
    const intl = useIntl();
    const isDocumentFile = useMemo(() => isDocument(file), [file]);
    const canCopyPublicLink = !enableSecureFilePreview && Boolean((bookmark.type === 'link' || (file?.id && publicLinkEnabled)) && managedConfig.copyAndPasteProtection !== 'true');

    const handlePress = useCallback(() => {
        if (unavailable) {
            return;
        }
        if (bookmark.linkUrl) {
            openLink(bookmark.linkUrl, serverUrl, siteURL, intl);
            return;
        }

        if (index !== undefined && index >= 0) {
            onPress?.(index);
        }
    }, [bookmark.linkUrl, index, intl, onPress, serverUrl, siteURL, unavailable]);

    const handleLongPress = useCallback(() => {
        const canShare = !unavailable && !enableSecureFilePreview && (canDownloadFiles || bookmark.type === 'link');
        const count = [canCopyPublicLink, canDeleteBookmarks, canShare, canEditBookmarks].
            filter((e) => e).length;

        const renderContent = () => (
            <ChannelBookmarkOptions
                bookmark={bookmark}
                canCopyPublicLink={canCopyPublicLink}
                canDeleteBookmarks={canDeleteBookmarks}
                canDownloadFiles={!unavailable && !enableSecureFilePreview && canDownloadFiles}
                canEditBookmarks={canEditBookmarks}
                enableSecureFilePreview={enableSecureFilePreview}
                file={file}
            />
        );

        const snapPoints = [1, bottomSheetSnapPoint(count, ITEM_HEIGHT) + TITLE_HEIGHT];
        bottomSheet(renderContent, snapPoints);
    }, [bookmark, canCopyPublicLink, canDeleteBookmarks, canDownloadFiles, canEditBookmarks, enableSecureFilePreview, file, unavailable]);

    const {onGestureEvent, ref} = useGalleryItem(galleryIdentifier, index ?? -1, handlePress);

    if (isDocumentFile) {
        return (
            <BookmarkDocument
                bookmark={bookmark}
                canDownloadFiles={canDownloadFiles}
                enableSecureFilePreview={enableSecureFilePreview}
                file={file!}
                onLongPress={handleLongPress}
            />
        );
    }

    return (
        <Animated.View
            ref={ref}
        >
            <Pressable
                accessibilityRole='button'
                style={({pressed}) => [styles.pressable, pressed && {opacity: 0.72}]}
                onPress={unavailable ? handlePress : onGestureEvent}
                onLongPress={handleLongPress}
                testID={`channel_bookmark.${bookmark.id}`}
            >
                <BookmarkDetails
                    bookmark={bookmark}
                    file={file}
                />
                {unavailable && (
                    <FormattedText
                        id='account_management.deleted_attachment'
                        defaultMessage='Attachment deleted'
                    />
                )}
            </Pressable>
        </Animated.View>
    );
};

export default ChannelBookmark;
