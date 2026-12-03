// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// 맥은 quarantine 표시가 남은 앱을 읽기 전용 임시 경로(App Translocation)로 옮겨 실행한다.
// 그러면 Squirrel이 "read-only volume"이라며 업데이트를 거부한다. 자동 업데이트로 설치된 .app 폴더에
// 표시가 남아 이렇게 된다(clearUpdateQuarantine). 그 수정 전에 설치된 앱은 원래 앱의 표시를 지우고 다시 띄운다.

import {execFileSync} from 'child_process';
import fs from 'fs';
import path from 'path';
import {fileURLToPath} from 'url';

import {app} from 'electron';

import {Logger} from 'common/log';

const log = new Logger('AppTranslocation');

// Squirrel이 받아 푼 업데이트의 위치. 폴더 이름은 electron-builder의 appId를 따른다
const SHIPIT_STATE = 'Library/Caches/Orlu.Desktop.ShipIt/ShipItState.plist';

// `mount` 출력은 "<원래 앱> on <임시 마운트> (nullfs, ...)"이고, 실행 파일은 <임시 마운트>/d/<앱 이름>.app/... 에 있다
export function findOriginalApp(mountOutput: string, execPath: string) {
    for (const line of mountOutput.split('\n')) {
        const match = line.match(/^(.+) on (.+\/AppTranslocation\/[^/ ]+) \(/);
        const prefix = match && `${match[2]}/d/`;
        if (match && prefix && execPath.startsWith(prefix)) {
            const inBundle = execPath.slice(prefix.length);
            return {
                bundlePath: match[1],
                execPath: path.join(match[1], inBundle.slice(inBundle.indexOf('/') + 1)),
            };
        }
    }
    return undefined;
}

// 다시 띄우면 true. 호출한 쪽은 초기화를 멈춘다
export function leaveAppTranslocation() {
    if (process.platform !== 'darwin' || !app.isPackaged || !process.execPath.includes('/AppTranslocation/')) {
        return false;
    }
    try {
        const original = findOriginalApp(execFileSync('/sbin/mount', {encoding: 'utf8'}), process.execPath);
        if (!original) {
            log.warn('Running translocated, but the original app was not found');
            return false;
        }
        execFileSync('/usr/bin/xattr', ['-dr', 'com.apple.quarantine', original.bundlePath]);
        log.info('Cleared quarantine, relaunching from the original app', {bundlePath: original.bundlePath});
        app.relaunch({execPath: original.execPath});
        app.exit(0);
        return true;
    } catch (error) {
        log.warn('Could not leave App Translocation, updates will fail until the app is reinstalled', {error});
        return false;
    }
}

// LSFileQuarantineEnabled 때문에 Squirrel이 받아 푼 업데이트에도 quarantine 표시가 붙는다. ShipIt은 설치 전에
// .app 안쪽 파일의 표시만 지우고 .app 폴더 자체는 남긴다(clearQuarantineForDirectory). 그대로 설치되면 다음 실행에
// "인터넷에서 다운로드된 앱" 확인 창이 뜨고 앱이 App Translocation으로 실행되므로, 설치 전에 지운다
export function clearUpdateQuarantine() {
    try {
        const state = JSON.parse(fs.readFileSync(path.join(app.getPath('home'), SHIPIT_STATE), 'utf8'));
        const bundlePath = fileURLToPath(state.updateBundleURL);
        execFileSync('/usr/bin/xattr', ['-dr', 'com.apple.quarantine', bundlePath]);
        log.info('Cleared quarantine on the downloaded update', {bundlePath});
    } catch (error) {
        log.warn('Could not clear quarantine on the downloaded update, the next launch will ask to open it', {error});
    }
}
