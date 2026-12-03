// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {execFileSync} from 'child_process';
import fs from 'fs';
import os from 'os';
import path from 'path';

import {app} from 'electron';

import {clearUpdateQuarantine, findOriginalApp, leaveAppTranslocation} from './appTranslocation';

jest.mock('child_process', () => ({
    execFileSync: jest.fn(),
}));

jest.mock('electron', () => ({
    app: {
        isPackaged: true,
        getPath: jest.fn(),
        relaunch: jest.fn(),
        exit: jest.fn(),
    },
}));

jest.mock('common/log', () => ({
    Logger: jest.fn().mockImplementation(() => ({
        info: jest.fn(),
        warn: jest.fn(),
    })),
}));

const exec = jest.mocked(execFileSync);

const MOUNT_POINT = '/private/var/folders/ab/cd/T/AppTranslocation/1F2E3D4C-0000-1111-2222-333344445555';
const MOUNT_OUTPUT = [
    '/dev/disk3s1s1 on / (apfs, sealed, local, read-only, journaled)',
    `/Users/me/My Apps/orlu.app on ${MOUNT_POINT} (nullfs, local, nodev, nosuid, read-only, nobrowse, mounted by me)`,
].join('\n');
const TRANSLOCATED_EXEC = `${MOUNT_POINT}/d/orlu.app/Contents/MacOS/orlu`;
const ORIGINAL = {
    bundlePath: '/Users/me/My Apps/orlu.app',
    execPath: '/Users/me/My Apps/orlu.app/Contents/MacOS/orlu',
};

const originalPlatform = process.platform;
const originalExecPath = process.execPath;
const setProcess = (platform: string, execPath: string) => {
    Object.defineProperty(process, 'platform', {value: platform});
    Object.defineProperty(process, 'execPath', {value: execPath});
};

describe('main/appTranslocation', () => {
    afterEach(() => {
        jest.clearAllMocks();
        setProcess(originalPlatform, originalExecPath);
    });

    describe('findOriginalApp', () => {
        it('should map the translocated executable back to the original app', () => {
            expect(findOriginalApp(MOUNT_OUTPUT, TRANSLOCATED_EXEC)).toEqual(ORIGINAL);
        });

        it('should ignore an executable outside any translocation mount', () => {
            expect(findOriginalApp(MOUNT_OUTPUT, '/Applications/orlu.app/Contents/MacOS/orlu')).toBeUndefined();
        });
    });

    describe('leaveAppTranslocation', () => {
        beforeEach(() => {
            exec.mockImplementation(((file: string) => (file === '/sbin/mount' ? MOUNT_OUTPUT : '')) as typeof execFileSync);
        });

        it('should clear the quarantine on the original app and relaunch from there', () => {
            setProcess('darwin', TRANSLOCATED_EXEC);

            expect(leaveAppTranslocation()).toBe(true);
            expect(exec).toHaveBeenCalledWith('/usr/bin/xattr', ['-dr', 'com.apple.quarantine', ORIGINAL.bundlePath]);
            expect(app.relaunch).toHaveBeenCalledWith({execPath: ORIGINAL.execPath});
            expect(app.exit).toHaveBeenCalledWith(0);
        });

        it('should keep running when the quarantine cannot be cleared', () => {
            setProcess('darwin', TRANSLOCATED_EXEC);
            exec.mockImplementation(((file: string) => {
                if (file === '/usr/bin/xattr') {
                    throw new Error('Operation not permitted');
                }
                return MOUNT_OUTPUT;
            }) as typeof execFileSync);

            expect(leaveAppTranslocation()).toBe(false);
            expect(app.relaunch).not.toHaveBeenCalled();
            expect(app.exit).not.toHaveBeenCalled();
        });

        it('should do nothing when the app runs from its own location', () => {
            setProcess('darwin', ORIGINAL.execPath);

            expect(leaveAppTranslocation()).toBe(false);
            expect(exec).not.toHaveBeenCalled();
        });

        it('should do nothing outside macOS', () => {
            setProcess('win32', TRANSLOCATED_EXEC);

            expect(leaveAppTranslocation()).toBe(false);
            expect(exec).not.toHaveBeenCalled();
        });
    });

    describe('clearUpdateQuarantine', () => {
        let home: string;

        beforeEach(() => {
            home = fs.mkdtempSync(path.join(os.tmpdir(), 'orlu-shipit-'));
            jest.mocked(app.getPath).mockReturnValue(home);
        });

        afterEach(() => {
            fs.rmSync(home, {recursive: true, force: true});
        });

        it('should clear the quarantine on the downloaded update bundle itself', () => {
            const shipIt = path.join(home, 'Library/Caches/Orlu.Desktop.ShipIt');
            fs.mkdirSync(shipIt, {recursive: true});
            fs.writeFileSync(path.join(shipIt, 'ShipItState.plist'), JSON.stringify({
                targetBundleURL: 'file:///Applications/orlu.app/',
                updateBundleURL: 'file:///Users/me/Library/Caches/Orlu.Desktop.ShipIt/update.OSEpz3C/orlu.app/',
            }));

            clearUpdateQuarantine();

            expect(exec).toHaveBeenCalledWith('/usr/bin/xattr', ['-dr', 'com.apple.quarantine', '/Users/me/Library/Caches/Orlu.Desktop.ShipIt/update.OSEpz3C/orlu.app/']);
        });

        it('should not throw when no update is waiting', () => {
            expect(() => clearUpdateQuarantine()).not.toThrow();
            expect(exec).not.toHaveBeenCalled();
        });
    });
});
