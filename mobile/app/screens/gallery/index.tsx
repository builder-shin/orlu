// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useCallback, useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';
import {DeviceEventEmitter, View} from 'react-native';
import {useSafeAreaInsets} from 'react-native-safe-area-context';

import {getLoginGeneration} from '@actions/local/session/transition';
import Button from '@components/button';
import FormattedText from '@components/formatted_text';
import messages from '@components/safety/messages';
import {Events, Screens} from '@constants';
import {getGalleryOpening, observeGalleryOrigins, releaseGalleryOpening} from '@context/gallery_access';
import {useServerUrl} from '@context/server';
import {useTheme} from '@context/theme';
import DatabaseManager from '@database/manager';
import useAndroidHardwareBackHandler from '@hooks/android_back_handler';
import {useWindowDimensions} from '@hooks/device';
import useDidMount from '@hooks/did_mount';
import {useGalleryControls} from '@hooks/gallery';
import {useUserBlocks} from '@hooks/user_blocks';
import {navigateBack} from '@screens/navigation';
import EphemeralStore from '@store/ephemeral_store';

import Footer from './footer';
import Gallery, {type GalleryRef} from './gallery';
import Header from './header';

import type {GalleryItemType} from '@typings/screens/gallery';

export type GalleryProps = {
    galleryIdentifier: string;
    hideActions: boolean;
    initialIndex: number;
    openingId?: number;
}
type MediaProps = Pick<GalleryProps, 'galleryIdentifier' | 'hideActions' | 'initialIndex'> & {
    items: GalleryItemType[];
    onSelect: (id: string) => void;
}

const GalleryScreen = ({galleryIdentifier, hideActions, initialIndex, items, onSelect}: MediaProps) => {
    const dim = useWindowDimensions();
    const {bottom: bottomInset} = useSafeAreaInsets();
    const [localIndex, setLocalIndex] = useState(initialIndex);

    useDidMount(() => {
        const previousPostId = EphemeralStore.getCurrentFileViewerPostId();
        const postId = items[initialIndex]?.postId;
        if (postId) {
            EphemeralStore.setCurrentFileViewerPostId(postId);
        } else {
            EphemeralStore.clearCurrentFileViewerPostId();
        }
        return () => EphemeralStore.setCurrentFileViewerPostId(previousPostId);
    });

    const {headerAndFooterHidden, hideHeaderAndFooter, headerStyles, footerStyles} = useGalleryControls(bottomInset);
    const galleryRef = useRef<GalleryRef>(null);

    const containerStyle = dim;

    const onClose = useCallback(() => {
        requestAnimationFrame(() => {
            hideHeaderAndFooter();
            galleryRef.current?.close();
        });
    }, [hideHeaderAndFooter]);

    const close = useCallback(() => {
        requestAnimationFrame(async () => {
            navigateBack();
        });
    }, []);

    const onIndexChange = useCallback((index: number) => {
        setLocalIndex(index);
        if (items[index]) {
            onSelect(items[index].id);
        }
        const postId = items[index]?.postId;
        if (postId) {
            EphemeralStore.setCurrentFileViewerPostId(postId);
        } else {
            EphemeralStore.clearCurrentFileViewerPostId();
        }
    }, [items, onSelect]);

    useEffect(() => {
        const listener = DeviceEventEmitter.addListener(Events.CLOSE_GALLERY, () => {
            onClose();
        });

        return () => {
            listener.remove();
        };
    }, [onClose]);

    useAndroidHardwareBackHandler(Screens.GALLERY, close);

    return (
        <View
            style={containerStyle}
            testID='gallery.media'
        >
            <Header
                index={localIndex}
                onClose={onClose}
                style={headerStyles}
                total={items.length}
            />
            <Gallery
                headerAndFooterHidden={headerAndFooterHidden}
                galleryIdentifier={galleryIdentifier}
                initialIndex={initialIndex}
                items={items}
                onHide={close}
                onIndexChange={onIndexChange}
                hideHeaderAndFooter={hideHeaderAndFooter}
                ref={galleryRef}
                targetDimensions={dim}
            />
            <Footer
                hideActions={hideActions}
                item={items[localIndex]}
                style={footerStyles}
            />
        </View>
    );
};

export default function ProtectedGallery(props: GalleryProps) {
    const blocks = useUserBlocks();
    const serverUrl = useServerUrl();
    const intl = useIntl();
    const theme = useTheme();
    const [opening] = useState(() => getGalleryOpening(props.openingId));
    const [selected, setSelected] = useState(opening?.items[props.initialIndex]?.id);
    const database = DatabaseManager.serverDatabases[serverUrl]?.database;
    const [origins, setOrigins] = useState<Array<{author?: string; direct: boolean; deleted: boolean}>>();
    useEffect(() => {
        if (!opening || !database || opening.database !== database) {
            return undefined;
        }
        const sub = observeGalleryOrigins(database, opening.posts).subscribe({
            next: setOrigins,
            error: () => setOrigins(undefined),
        });
        return () => {
            sub.unsubscribe();
            releaseGalleryOpening(opening.id);
        };
    }, [database, opening]);

    const inScope = opening && database && opening.database === database && serverUrl === opening.serverUrl &&
        opening.owner === blocks.owner && opening.generation === getLoginGeneration(serverUrl);
    const items = inScope && origins ? opening.items.filter((_, index) => {
        const source = opening.posts[index];
        const origin = origins[index];
        if (!source) {
            return true;
        }
        if (!opening.owner || origin.deleted) {
            return false;
        }
        if (origin.direct || origin.author === blocks.owner) {
            return true;
        }
        return blocks.status === 'ready' && (!blocks.ids.length || Boolean(origin.author && !blocks.ids.includes(origin.author)) ||
            Boolean(source.postId && source.authorId === origin.author && source.revealedFor === blocks));
    }) : [];
    const index = items.findIndex((item) => item.id === selected);
    if (index < 0) {
        return (
            <View testID='gallery.protected'>
                <FormattedText {...(blocks.status === 'ready' && origins ? messages.hidden : messages.checking)}/>
                <Button
                    theme={theme}
                    text={intl.formatMessage({id: 'mobile.post.cancel', defaultMessage: 'Cancel'})}
                    onPress={navigateBack}
                />
            </View>
        );
    }
    return (
        <GalleryScreen
            {...props}
            key={JSON.stringify(items.map((item) => item.id))}
            initialIndex={index}
            items={items}
            onSelect={setSelected}
        />
    );
}
