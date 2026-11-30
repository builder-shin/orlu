// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useCallback, useMemo, useState} from 'react';
import {useIntl} from 'react-intl';
import {FlatList, type ListRenderItemInfo, type StyleProp, type ViewStyle, View} from 'react-native';

import Button from '@components/button';
import NoResults from '@components/files_search/no_results';
import FormattedText from '@components/formatted_text';
import NoResultsWithTerm from '@components/no_results_with_term';
import messages from '@components/safety/messages';
import {useTheme} from '@context/theme';
import {useImageAttachments} from '@hooks/files';
import {useOpenGallery} from '@hooks/open_gallery';
import {useUserBlocks} from '@hooks/user_blocks';
import {usePreventDoubleTap} from '@hooks/utils';
import {
    getChannelNamesWithID,
    getFileInfosIndexes,
    getOrderedFileInfos,
    getOrderedGalleryItems,
} from '@utils/files';
import {TabTypes} from '@utils/search';
import {makeStyleSheetFromTheme} from '@utils/theme';
import {typography} from '@utils/typography';

import Toasts from './file_options/toasts';
import FileResult from './file_result';

import type {BlockSnapshot} from '@actions/remote/user_blocks';
import type ChannelModel from '@typings/database/models/servers/channel';
import type {GalleryAction} from '@typings/screens/gallery';

const getStyles = makeStyleSheetFromTheme((theme: Theme) => ({
    resultsNumber: {
        ...typography('Heading', 300),
        padding: 20,
        color: theme.centerChannelColor,
    },
}));

type Props = {
    canDownloadFiles: boolean;
    enableSecureFilePreview: boolean;
    fileChannels: ChannelModel[];
    fileInfos: FileInfo[];
    paddingTop: StyleProp<ViewStyle>;
    publicLinkEnabled: boolean;
    searchValue: string;
    isChannelFiles?: boolean;
    isFilterEnabled?: boolean;
}

const galleryIdentifier = 'search-files-location';

const separatorStyle = {height: 10};
const Separator = () => <View style={separatorStyle}/>;

const FileResults = ({
    canDownloadFiles,
    enableSecureFilePreview,
    fileChannels,
    fileInfos,
    paddingTop,
    publicLinkEnabled,
    searchValue,
    isChannelFiles,
    isFilterEnabled,
    revealed,
    blocks,
}: Props & {revealed: string[]; blocks: BlockSnapshot}) => {
    const sourceForItem = useCallback((item: {id: string}) => {
        const file = fileInfos.find((f) => f.id === item.id);
        if (!file?.post_id) {
            return undefined;
        }
        return {
            postId: file.post_id,
            authorId: file.postAuthorId,
            channelId: file.channel_id,
            revealedFor: revealed.includes(file.post_id) ? blocks : undefined,
        };
    }, [fileInfos, revealed, blocks]);
    const openGallery = useOpenGallery(sourceForItem);
    const theme = useTheme();
    const styles = getStyles(theme);

    const [action, setAction] = useState<GalleryAction>('none');
    const [lastViewedFileInfo, setLastViewedFileInfo] = useState<FileInfo | undefined>(undefined);

    const containerStyle = useMemo(() => ([paddingTop, {flexGrow: 1}]), [paddingTop]);

    const {images: imageAttachments, nonImages: nonImageAttachments} = useImageAttachments(fileInfos);
    const filesForGallery = useMemo(() => imageAttachments.concat(nonImageAttachments), [imageAttachments, nonImageAttachments]);

    const channelNames = useMemo(() => getChannelNamesWithID(fileChannels), [fileChannels]);
    const orderedFileInfos = useMemo(() => getOrderedFileInfos(filesForGallery), [filesForGallery]);
    const fileInfosIndexes = useMemo(() => getFileInfosIndexes(orderedFileInfos), [orderedFileInfos]);
    const orderedGalleryItems = useMemo(() => getOrderedGalleryItems(orderedFileInfos), [orderedFileInfos]);

    const onPreviewPress = usePreventDoubleTap(useCallback((idx: number) => {
        openGallery(galleryIdentifier, idx, orderedGalleryItems);
    }, [openGallery, orderedGalleryItems]));

    const updateFileForGallery = useCallback((idx: number, file: FileInfo) => {
        orderedFileInfos[idx] = file;
    }, [orderedFileInfos]);

    const onOptionsPress = useCallback((fInfo: FileInfo) => {
        setLastViewedFileInfo(fInfo);
    }, []);

    const renderItem = useCallback(({item}: ListRenderItemInfo<FileInfo>) => {
        let channelName: string | undefined;
        if (!isChannelFiles && item.channel_id) {
            channelName = channelNames[item.channel_id];
        }

        return (
            <FileResult
                canDownloadFiles={canDownloadFiles}
                enableSecureFilePreview={enableSecureFilePreview}
                publicLinkEnabled={publicLinkEnabled}
                channelName={channelName}
                fileInfo={item}
                index={fileInfosIndexes[item.id!] || 0}
                key={`${item.id}-${item.name}`}
                onOptionsPress={onOptionsPress}
                onPress={onPreviewPress}
                setAction={setAction}
                updateFileForGallery={updateFileForGallery}
            />
        );
    }, [
        canDownloadFiles,
        enableSecureFilePreview,
        publicLinkEnabled,
        channelNames,
        fileInfosIndexes,
        onPreviewPress,
        onOptionsPress,
        isChannelFiles,
        updateFileForGallery,
    ]);

    const noResults = useMemo(() => {
        if (!searchValue && isChannelFiles) {
            return (
                <NoResults isFilterEnabled={isFilterEnabled}/>
            );
        }
        return (
            <NoResultsWithTerm
                term={searchValue}
                type={TabTypes.FILES}
            />
        );
    }, [isChannelFiles, isFilterEnabled, searchValue]);

    return (
        <>
            <FlatList
                ListHeaderComponent={
                    <FormattedText
                        style={styles.resultsNumber}
                        id='mobile.search.results'
                        defaultMessage='{count} search {count, plural, one {result} other {results}}'
                        values={{count: orderedFileInfos.length}}
                    />
                }
                ItemSeparatorComponent={Separator}
                ListEmptyComponent={noResults}
                contentContainerStyle={containerStyle}
                data={orderedFileInfos}
                indicatorStyle='black'
                nestedScrollEnabled={true}
                refreshing={false}
                removeClippedSubviews={false}
                renderItem={renderItem}
                scrollToOverflowEnabled={true}
                showsVerticalScrollIndicator={true}
                testID='search_results.post_list.flat_list'
            />
            {!enableSecureFilePreview &&
            <Toasts
                action={action}
                fileInfo={lastViewedFileInfo}
                setAction={setAction}
            />
            }
        </>
    );
};

function BlockAwareFiles({blocks, ...props}: Props & {blocks: BlockSnapshot}) {
    const [revealed, setRevealed] = useState<string[]>([]);
    const theme = useTheme();
    const intl = useIntl();
    const {visible, hidden} = useMemo(() => {
        const direct = new Set(props.fileChannels.filter((channel) => channel.type === 'D').map((channel) => channel.id));
        const hiddenPosts = new Set<string>();
        const visibleFiles = props.fileInfos.filter((file) => {
            if (direct.has(file.channel_id || '') || (blocks.owner && blocks.owner === file.postAuthorId)) {
                return true;
            }
            if (blocks.status !== 'ready') {
                return false;
            }
            if (!blocks.ids.length || (file.postAuthorId && !blocks.ids.includes(file.postAuthorId))) {
                return true;
            }
            if (file.postAuthorId && file.post_id) {
                if (revealed.includes(file.post_id)) {
                    return true;
                }
                hiddenPosts.add(file.post_id);
            }
            return false;
        });
        return {visible: visibleFiles, hidden: Array.from(hiddenPosts)};
    }, [blocks, props.fileChannels, props.fileInfos, revealed]);
    return (
        <>
            {hidden.map((id) => (
                <Button
                    key={id}
                    theme={theme}
                    text={intl.formatMessage(messages.hidden) + ' · ' + intl.formatMessage(messages.reveal)}
                    emphasis='tertiary'
                    onPress={() => setRevealed([...revealed, id])}
                />
            ))}
            <FileResults
                {...props}
                fileInfos={visible}
                revealed={revealed}
                blocks={blocks}
            />
        </>
    );
}

export default function ProtectedFileResults(props: Props) {
    const blocks = useUserBlocks();
    return (
        <BlockAwareFiles
            key={JSON.stringify([blocks.owner, blocks.status, blocks.ids])}
            {...props}
            blocks={blocks}
        />
    );
}
