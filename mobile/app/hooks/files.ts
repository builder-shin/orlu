// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {viewDocument} from '@react-native-documents/viewer';
import {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {useIntl} from 'react-intl';
import {Platform, StatusBar, type StatusBarStyle} from 'react-native';
import tinyColor from 'tinycolor2';

import {getLocalFileInfo} from '@actions/local/file';
import {buildFilePreviewUrl, buildFileUrl, downloadFile} from '@actions/remote/file';
import {useServerUrl} from '@context/server';
import {useTheme} from '@context/theme';
import EphemeralStore from '@store/ephemeral_store';
import {alertDownloadFailed, alertFailedToOpenDocument, alertOnlyPDFSupported} from '@utils/document';
import {getFullErrorMessage, isErrorWithMessage} from '@utils/errors';
import {deleteFile, fileExists, getDocumentCacheURI, getLocalFilePathFromFile, isAudio, isGif, isImage, isPdf, isVideo} from '@utils/file';
import {getImageSize} from '@utils/gallery';
import {logDebug} from '@utils/log';
import {previewPdf} from '@utils/navigation';

import type {ClientResponse, ProgressPromise} from '@orlu/react-native-network-client';
import type ChannelBookmarkModel from '@typings/database/models/servers/channel_bookmark';

const getFileInfo = async (serverUrl: string, bookmarks: ChannelBookmarkModel[], cb: (files: FileInfo[]) => void) => {
    const fileInfos: FileInfo[] = [];
    for await (const b of bookmarks) {
        if (b.fileId) {
            const res = await getLocalFileInfo(serverUrl, b.fileId);
            if (res.file) {
                const fileInfo = res.file.toFileInfo(b.ownerId);
                const imageFile = isImage(fileInfo);
                const videoFile = isVideo(fileInfo);

                let uri;
                if (imageFile || videoFile) {
                    if (fileInfo.localPath) {
                        uri = fileInfo.localPath;
                    } else {
                        uri = (isGif(fileInfo) || (imageFile && !fileInfo.has_preview_image) || videoFile) ? buildFileUrl(serverUrl, fileInfo.id!) : buildFilePreviewUrl(serverUrl, fileInfo.id!);
                    }
                } else {
                    uri = fileInfo.localPath || buildFileUrl(serverUrl, fileInfo.id!);
                }

                let {width, height} = fileInfo;
                if (imageFile && !width) {
                    const size = await getImageSize(serverUrl, uri, b.fileId);
                    width = size.width;
                    height = size.height;
                }

                fileInfos.push({...fileInfo, uri, width, height});
            }
        }
    }

    if (fileInfos.length) {
        cb(fileInfos);
    }
};

export const useImageAttachments = (filesInfo: FileInfo[]) => {
    const serverUrl = useServerUrl();
    return useMemo(() => {
        return filesInfo.reduce(({images, nonImages}: {images: FileInfo[]; nonImages: FileInfo[]}, file) => {
            const imageFile = isImage(file);
            const videoFile = isVideo(file);
            const audioFile = isAudio(file);

            // Check if file is rejected by plugin - treat rejected files as non-images
            // so they display as file cards instead of broken image previews
            const isRejected = file.id && EphemeralStore.isFileRejected(file.id);

            if ((imageFile || videoFile || audioFile) && !isRejected) {
                let uri;
                if (file.localPath) {
                    uri = file.localPath;
                } else {
                    // If no local path and no id, we skip the image
                    if (!file.id) {
                        return {images, nonImages};
                    }
                    uri = (isGif(file) || videoFile || audioFile) ? buildFileUrl(serverUrl, file.id) : buildFilePreviewUrl(serverUrl, file.id);
                }
                images.push({...file, uri});
            } else {
                nonImages.push({...file});
            }
            return {images, nonImages};
        }, {images: [], nonImages: []});
    }, [filesInfo, serverUrl]);
};

export const useChannelBookmarkFiles = (bookmarks: ChannelBookmarkModel[]) => {
    const serverUrl = useServerUrl();
    const [files, setFiles] = useState<FileInfo[]>([]);

    useEffect(() => {
        let active = true;
        getFileInfo(serverUrl, bookmarks, (result) => {
            if (active) {
                setFiles(result);
            }
        });
        return () => {
            active = false;
        };
    }, [serverUrl, bookmarks]);

    return files;
};

export const useDownloadFileAndPreview = (enableSecureFilePreview: boolean) => {
    const serverUrl = useServerUrl();
    const intl = useIntl();
    const theme = useTheme();
    const downloadTask = useRef<ProgressPromise<ClientResponse> | undefined>(undefined);

    const [progress, setProgress] = useState<number>(0);

    const [preview, setPreview] = useState(false);
    const [downloading, setDownloading] = useState(false);
    const canceled = useRef(false);
    useEffect(() => () => {
        canceled.current = true;
        downloadTask.current?.cancel?.();
    }, [serverUrl]);

    const setStatusBarColor = useCallback((style: StatusBarStyle = 'light-content') => {
        if (Platform.OS === 'ios') {
            if (style) {
                StatusBar.setBarStyle(style, true);
            } else {
                const headerColor = tinyColor(theme.sidebarHeaderBg);
                let barStyle: StatusBarStyle = 'light-content';
                if (headerColor.isLight() && Platform.OS === 'ios') {
                    barStyle = 'dark-content';
                }
                StatusBar.setBarStyle(barStyle, true);
            }
        }
    }, [theme.sidebarHeaderBg]);

    const onDonePreviewingFile = useCallback(() => {
        setProgress(0);
        setDownloading(false);
        setPreview(false);
        setStatusBarColor();
    }, [setStatusBarColor]);

    const openDocument = useCallback((file: FileInfo, path: string) => {
        if (!canceled.current && !preview) {
            if (enableSecureFilePreview) {
                if (isPdf(file)) {
                    previewPdf(file, path, theme, onDonePreviewingFile);
                } else {
                    alertOnlyPDFSupported(intl);
                }
                return;
            }

            setPreview(true);
            setStatusBarColor('dark-content');
            viewDocument({
                uri: path,
                headerTitle: file.name,
                mimeType: file.mime_type,
            }).then(() => {
                setDownloading(false);
                setProgress(0);
            }).catch(() => {
                alertFailedToOpenDocument(file, intl);
            }).finally(() => {
                onDonePreviewingFile();
            });
        }
    }, [preview, enableSecureFilePreview, setStatusBarColor, onDonePreviewingFile, theme, intl]);

    const downloadAndPreviewFile = useCallback(async (file: FileInfo) => {
        canceled.current = false;
        let downloadingURI: string | undefined;
        try {
            const generated = getLocalFilePathFromFile(serverUrl, file);
            const cacheURI = getDocumentCacheURI(serverUrl, file);
            const recorded = file.localPath;
            const recordedURI = recorded?.startsWith('file://') ? recorded : (recorded && 'file://' + recorded.split('/').map(encodeURIComponent).join('/'));
            if (recordedURI && recorded !== generated && fileExists(recordedURI)) {
                openDocument(file, recordedURI);
            } else if (fileExists(cacheURI)) {
                openDocument(file, cacheURI);
            } else {
                setDownloading(true);
                downloadingURI = cacheURI;
                downloadTask.current = downloadFile(serverUrl, file.id!, generated);
                downloadTask.current?.progress?.(setProgress);
                const response = await downloadTask.current;
                if (!response?.ok) {
                    throw new Error('Document download failed');
                }
                setProgress(1);
                openDocument(file, cacheURI);
            }
        } catch (error) {
            if (downloadingURI) {
                deleteFile(downloadingURI);
            }
            setDownloading(false);
            setProgress(0);

            if (!canceled.current && (!isErrorWithMessage(error) || error.message !== 'cancelled')) {
                logDebug('error on downloadAndPreviewFile', getFullErrorMessage(error));
                alertDownloadFailed(intl);
            }
        }
    }, [intl, openDocument, serverUrl]);

    const toggleDownloadAndPreview = useCallback((file: FileInfo) => {
        if (downloading && progress < 1) {
            cancelDownload();
        } else if (downloading) {
            setProgress(0);
            cancelDownload();
            setDownloading(false);
        } else {
            downloadAndPreviewFile(file);
        }
    }, [downloading, progress, downloadAndPreviewFile]);

    const cancelDownload = () => {
        canceled.current = true;
        if (downloadTask.current?.cancel) {
            downloadTask.current.cancel();
        }
    };

    return {
        downloading,
        progress,
        toggleDownloadAndPreview,
    };
};
