// Copyright (c) 2015-2016 Yuya Ochiai
// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {BuildConfig} from 'types/config';

/**
 * Build-time configuration. End-users can't change these parameters.
 * @prop {Object[]} defaultServers
 * @prop {string} defaultServers[].name - The view name for default server.
 * @prop {string} defaultServers[].url - The URL for default server.
 * @prop {string} defaultServers[].order - Sort order for server views (0, 1, 2)
 * @prop {boolean} enableServerManagement - Whether users can edit servers configuration.
 *                                          Specify at least one server for "defaultServers"
 *                                          when "enableServerManagement is set to false
 * @prop {[]} managedResources - Defines which paths are managed
 * @prop {[]} allowedProtocols - Defines which protocols should be automatically allowed
 * @prop {[]} trustedEmbeddedMediaOrigins - Explicit origin pairs that may share media permissions for embedded content
 */
// orlu: 사내 서버 하나만 쓰므로 주소 입력 없이 바로 로그인 화면을 연다
const buildConfig: BuildConfig = {
    defaultServers: [
        {
            name: 'orlu',
            url: 'https://orlu.beginbuddy.com',
        },
    ],
    enableServerManagement: false,

    // orlu: 업데이트는 electron-updater가 설치된 앱의 app-update.yml 주소(updates.beginbuddy.com)에서 받는다
    enableUpdateNotifications: true,
    windowsStoreUpdateURL: 'ms-windows-store://pdp/?productid=9P2RGFB3F4T2',

    // Store에 게시된 패키지 이름(버전 포함)을 주는 공개 카탈로그. Store 앱이 새 버전을 알릴 때 쓴다
    windowsStoreCatalogURL: 'https://displaycatalog.mp.microsoft.com/v7.0/products?bigIds=9P2RGFB3F4T2&market=KR&languages=ko-KR',
    managedResources: ['trusted'],
    allowedProtocols: [
        'orlu',
        'ftp',
        'mailto',
        'tel',
    ],
    trustedEmbeddedMediaOrigins: [],
};

export default buildConfig;
