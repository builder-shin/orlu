// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {viewDocument} from '@react-native-documents/viewer';
import {File, Paths} from 'expo-file-system';

import {APK_UPDATE_BASE_URL, fetchApkUpdate, installApkUpdate} from './apk_update';

// test/setup.ts의 expo-application 모의는 설치된 versionCode를 '0'으로 준다
const respond = (body: unknown, ok = true) => jest.spyOn(global, 'fetch').mockResolvedValue({ok, status: ok ? 200 : 404, json: async () => body} as Response);

const update = {versionCode: 1, versionName: '2.47.0', url: `${APK_UPDATE_BASE_URL}orlu-2.47.0-1.apk`};

describe('fetchApkUpdate', () => {
    afterEach(() => {
        jest.restoreAllMocks();
    });

    it('should return the published update when its versionCode is higher than the installed one', async () => {
        respond(update);

        await expect(fetchApkUpdate()).resolves.toEqual(update);
        expect(fetch).toHaveBeenCalledWith(expect.stringMatching(/^https:\/\/updates\.beginbuddy\.com\/android\/latest\.json\?t=\d+$/), {headers: {'Cache-Control': 'no-cache'}});
    });

    it('should return undefined when the installed versionCode is already the latest', async () => {
        respond({...update, versionCode: 0});

        await expect(fetchApkUpdate()).resolves.toBeUndefined();
    });

    it('should throw when latest.json cannot be fetched', async () => {
        respond({}, false);

        await expect(fetchApkUpdate()).rejects.toThrow('latest.json responded with 404');
    });

    it('should reject an APK hosted outside the update bucket', async () => {
        respond({...update, url: 'https://example.com/orlu.apk'});

        await expect(fetchApkUpdate()).rejects.toThrow('latest.json is malformed');
    });
});

describe('installApkUpdate', () => {
    it('should download the APK into the cache and open the package installer', async () => {
        await installApkUpdate(update);

        expect(File).toHaveBeenCalledWith(Paths.cache, 'orlu-update.apk');
        expect(File.downloadFileAsync).toHaveBeenCalledWith(update.url, expect.anything(), {idempotent: true});
        expect(viewDocument).toHaveBeenCalledWith({uri: 'file:///downloaded', mimeType: 'application/vnd.android.package-archive'});
    });
});
