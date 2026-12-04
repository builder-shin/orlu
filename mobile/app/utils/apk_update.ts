// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {viewDocument} from '@react-native-documents/viewer';
import {nativeBuildVersion} from 'expo-application';
import {File, Paths} from 'expo-file-system';

// 안드로이드 APK는 Play가 아니라 R2(updates.beginbuddy.com)로 배포한다. latest.json은 scripts/publish-android-apk.sh가 올린다
export const APK_UPDATE_BASE_URL = 'https://updates.beginbuddy.com/android/';

export type ApkUpdate = {
    versionCode: number;
    versionName: string;
    url: string;
};

const isApkUpdate = (value: unknown): value is ApkUpdate => {
    const update = value as ApkUpdate | undefined;

    // 받은 파일을 설치 화면으로 넘기므로 우리 배포 경로의 APK만 받는다
    return Number.isInteger(update?.versionCode) &&
        typeof update?.versionName === 'string' &&
        typeof update?.url === 'string' &&
        update.url.startsWith(APK_UPDATE_BASE_URL);
};

// 설치된 것보다 높은 versionCode가 게시돼 있으면 그 정보를, 아니면 undefined를 준다
export async function fetchApkUpdate(): Promise<ApkUpdate | undefined> {
    // CDN 캐시 규칙이 걸려 있어도 방금 올린 latest.json을 받게 주소를 매번 바꾼다
    const response = await fetch(`${APK_UPDATE_BASE_URL}latest.json?t=${Date.now()}`, {headers: {'Cache-Control': 'no-cache'}});
    if (!response.ok) {
        throw new Error(`latest.json responded with ${response.status}`);
    }

    const latest: unknown = await response.json();
    if (!isApkUpdate(latest)) {
        throw new Error('latest.json is malformed');
    }

    return latest.versionCode > Number(nativeBuildVersion) ? latest : undefined;
}

// APK를 캐시에 받아 안드로이드 설치 화면을 연다. 서명이 다르면 안드로이드가 설치를 거부한다
export async function installApkUpdate(update: ApkUpdate) {
    const apk = await File.downloadFileAsync(update.url, new File(Paths.cache, 'orlu-update.apk'), {idempotent: true});
    await viewDocument({uri: apk.uri, mimeType: 'application/vnd.android.package-archive'});
}
