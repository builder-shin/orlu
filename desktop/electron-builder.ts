// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
const semver = require('semver');

const pkg = require('./package.json');

// orlu: 자동 업데이트 빌더가 6.4.N을 넣는다. 없으면 업데이트 설정 없이 지금처럼 빌드한다
const releaseVersion = process.env.ORLU_RELEASE_VERSION;

function getMacVersions() {
    if (releaseVersion) {
        return {bundleShortVersion: releaseVersion, bundleVersion: String(semver.patch(releaseVersion))};
    }
    const stableVersion = semver.coerce(pkg.version)?.version || pkg.version;
    let buildVersion = stableVersion;
    if (process.env.GITHUB_RUN_ID) {
        buildVersion = `${process.env.GITHUB_RUN_ID}${process.env.GITHUB_RUN_ATTEMPT || ''}`;
    } else {
        const match = pkg.version.match(/-[^.]+\.(\d+)$/);
        if (match) {
            buildVersion = match[1];
        }
    }
    return {bundleShortVersion: stableVersion, bundleVersion: buildVersion};
}

const config = {
    appId: 'Orlu.Desktop',
    copyright: `Copyright ${new Date().getFullYear()} orlu.`,
    artifactName: '${version}/${name}-${version}-${os}-${arch}.${ext}',
    directories: {
        buildResources: 'src/assets',
        output: 'release',
    },
    extraMetadata: {
        main: 'index.js',
        ...(releaseVersion ? {version: releaseVersion} : {}),
    },

    // null이어야 package.json의 저장소를 보고 GitHub 업로드를 추측하지 않는다
    publish: releaseVersion ? [
        {provider: 'generic', url: 'https://updates.beginbuddy.com/${os}'},
        ...(process.env.ORLU_R2_BUCKET ? [{
            provider: 's3',
            bucket: process.env.ORLU_R2_BUCKET,
            endpoint: process.env.ORLU_R2_ENDPOINT,
            region: 'auto',
            path: '${os}',
            acl: null,
        }] : []),
    ] : null,
    files: [
        '!node_modules/**/*',
        'node_modules/bindings/**/*',
        'node_modules/file-uri-to-path/**/*',
        'node_modules/macos-notification-state/**/*',
        'node_modules/windows-focus-assist/**/*',
        'node_modules/registry-js/**/*',
        'node_modules/cf-prefs/**/*',
        'node_modules/@koromix/**/*',
        'node_modules/koffi/**/*',
        '!**/node_modules/macos-notification-state/bin/**/*',
        '!**/node_modules/macos-notification-state/build/**/*',
        '!**/node_modules/windows-focus-assist/bin/**/*',
        '!**/node_modules/windows-focus-assist/build/**/*',
        '!**/node_modules/registry-js/bin/**/*',
        '!**/node_modules/registry-js/build/**/*',
        '!**/node_modules/cf-prefs/bin/**/*',
        '!**/node_modules/cf-prefs/build/**/*',
        'node_modules/macos-notification-state/build/**/*.node',
        'node_modules/windows-focus-assist/build/Release/**/*.node',
        'node_modules/registry-js/build/Release/**/*.node',
        'node_modules/cf-prefs/build/Release/**/*.node',
        'node_modules/@koromix/**/*.node',
        {
            from: 'dist',
            to: '.',
            filter: '**/*',
        },
    ],
    protocols: [
        {
            name: 'orlu',
            schemes: [
                'orlu',
            ],
        },
    ],
    beforePack: 'scripts/beforepack.js',
    afterPack: 'scripts/afterpack.js',
    deb: {
        artifactName: '${version}/${name}_${version}-1_${arch}.${ext}',
        synopsis: 'orlu Desktop App',
        depends: [
            'libnotify4',
            'libxtst6',
            'libnss3',
        ],
        priority: 'optional',
    },
    asarUnpack: [
        './node_modules/macos-notification-state/build/Release/**/*.node',
        './node_modules/windows-focus-assist/build/Release/**/*.node',
        './node_modules/registry-js/build/Release/**/*.node',
        './node_modules/cf-prefs/build/Release/**/*.node',
        './node_modules/@koromix/**/*.node',
    ],
    linux: {
        category: 'Network;InstantMessaging',
        target: [
            'deb',
            'tar.gz',
            'appimage',
            'rpm',
            'flatpak',
        ],
        appId: 'com.Orlu.Desktop',
        executableName: 'com.Orlu.Desktop',
        desktop: {
            entry: {
                StartupWMClass: pkg.desktopName,
            },
        },
        extraFiles: [
            {
                filter: [
                    'LICENSE.txt',
                    'NOTICE.txt',
                ],
            },
            {
                from: 'src/assets/linux',
                filter: [
                    'create_desktop_file.sh',
                    'app_icon.png',
                    'README.md',
                ],
            },
        ],
    },
    appImage: {
        executableArgs: [' '],
    },
    mac: {
        category: 'public.app-category.productivity',
        target: [
            'zip',
            'dmg',
        ],
        darkModeSupport: true,
        extraResources: [
            {
                filter: [
                    'LICENSE.txt',
                    'NOTICE.txt',
                ],
            },

            // 한국어 macOS에서 앱 이름을 '오를루'로 보여 준다(LSHasLocalizedDisplayName과 함께 쓴다)
            {from: 'resources/mac/ko.lproj', to: 'ko.lproj'},
        ],
        hardenedRuntime: true,
        gatekeeperAssess: true,
        entitlements: './resources/mac/entitlements.mac.plist',
        entitlementsInherit: './resources/mac/entitlements.mac.inherit.plist',
        extendInfo: {
            NSMicrophoneUsageDescription: 'Microphone access is used to capture audio for voice communication and recordings.',
            NSCameraUsageDescription: 'Camera access is used to capture video for video conferencing and recordings.',
            NSFocusStatusUsageDescription: 'Focus status is used by orlu to determine whether to send notifications or not.',
            LSFileQuarantineEnabled: true,
            LSHasLocalizedDisplayName: true,
        },
        x64ArchFiles: '**/node_modules/@koromix/koffi-darwin-*/darwin_*/koffi.node',
        ...getMacVersions(),
    },
    mas: {
        entitlements: './resources/mac/entitlements.mas.plist',
        entitlementsInherit: './resources/mac/entitlements.mas.inherit.plist',
        entitlementsLoginHelper: './resources/mac/entitlements.mas.inherit.plist',
        provisioningProfile: './mas.provisionprofile',
        extendInfo: {
            ITSAppUsesNonExemptEncryption: false,
            NSUserActivityTypes: ['INSendMessageIntent'],
        },
        singleArchFiles: '*',
        x64ArchFiles: '**/node_modules/@koromix/koffi-darwin-*/darwin_*/koffi.node',
    },
    masDev: {
        provisioningProfile: './dev.provisionprofile',
    },
    dmg: {
        background: 'src/assets/osx/DMG_BG.png',
        contents: [
            {
                x: 135,
                y: 165,
            },
            {
                x: 407,
                y: 165,
                type: 'link',
                path: '/Applications',
            },
        ],
        iconSize: 120,
        iconTextSize: 14,
        window: {
            height: 380,
        },
    },
    win: {
        target: [
            'nsis',
        ],
        extraFiles: [
            {
                filter: [
                    'LICENSE.txt',
                    'NOTICE.txt',
                ],
            },
            {
                from: 'resources/windows/gpo',
                to: 'gpo',
            },
        ],

        // 인증서가 없으면 서명하지 않는다(맥에서는 서명하려고 wine을 띄우다 실패한다)
        signExts: process.env.AZURE_CLIENT_ID ? ['.dll', '.node'] : [],
        azureSignOptions: process.env.AZURE_CLIENT_ID ? {
            certificateProfileName: 'orlu-desktop-app',
            codeSigningAccountName: 'DesktopAppCodeSigning',
            endpoint: 'https://eus.codesigning.azure.net',
            publisherName: 'CN="Orlu, Inc.", O="Orlu, Inc.", L=Palo Alto, S=California, C=US',
        } : null,
    },

    // Microsoft Store 패키지(MSIX). 값은 Partner Center '오를루'(9P2RGFB3F4T2)의 제품 ID 화면에서 가져왔다.
    // 서명은 Store가 제출 뒤에 하므로 따로 하지 않는다. 빌드는 Windows에서만 된다(.github/workflows/desktop-windows-store.yml)
    appx: {
        identityName: '382522C2.394311F16B9AD',
        publisher: 'CN=0EA1DAF4-29E5-4F42-A055-86F43819D941',
        publisherDisplayName: '비긴버디',
        displayName: '오를루',
        applicationId: 'orlu',
        backgroundColor: '#FFFFFF',
        languages: ['ko-KR', 'en-US'],
        artifactName: '${name}-${version}-store-${arch}.${ext}',

        // MSIX 앱은 Run 레지스트리로 자동 시작할 수 없어 windows.startupTask로 등록한다. 켜고 끄기는 Windows 설정 > 앱 > 시작 프로그램에서 한다
        addAutoLaunchExtension: true,
    },
    nsis: {
        oneClick: true,
        perMachine: false,
        allowElevation: false,
        createDesktopShortcut: true,
        createStartMenuShortcut: true,

        // 바로 가기와 '앱 및 기능'에 보이는 이름. 설치 폴더와 데이터 경로는 productName(orlu)을 그대로 쓴다
        shortcutName: '오를루',
        uninstallDisplayName: '오를루 ${version}',
        artifactName: '${name}-Setup-${version}.${ext}',
    },
    msi: {
        additionalWixArgs: ['-ext', 'WixUtilExtension'],
        upgradeCode: '{8523DAF0-699D-4CC7-9A65-C5E696A9DE6D}',
        perMachine: true,
    },
    rpm: {
        fpm: ['--rpm-rpmbuild-define', '_build_id_links none', '--rpm-digest=sha256'],
    },
    flatpak: {
        baseVersion: process.env.FLATPAK_BASE_VERSION || '25.08',
        runtimeVersion: process.env.FLATPAK_RUNTIME_VERSION || '25.08',
        useWaylandFlags: true,
    },
};

if (process.env.CI_MAC_ZIP_ONLY) {
    config.mac.target = ['zip'];
    config.mac.gatekeeperAssess = false;
}

module.exports = config;
