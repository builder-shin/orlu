// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import AutoLaunch from 'auto-launch';
import {app} from 'electron';

import {AutoLauncher} from './AutoLauncher';

jest.mock('auto-launch', () => jest.fn());
jest.mock('electron', () => ({
    app: {
        name: 'Orlu',
        getLoginItemSettings: jest.fn(),
        setLoginItemSettings: jest.fn(),
    },
}));

jest.mock('electron-is-dev', () => false);

jest.mock('main/i18nManager', () => ({
    localizeMessage: jest.fn(),
}));

describe('main/AutoLauncher', () => {
    const originalPlatform = process.platform;
    let autoLauncher;
    const isEnabled = jest.fn();
    const enable = jest.fn();
    const disable = jest.fn();

    const setPlatform = (value) => Object.defineProperty(process, 'platform', {value});

    beforeEach(() => {
        jest.clearAllMocks();
        setPlatform('win32');
        AutoLaunch.mockImplementation(() => ({
            isEnabled,
            enable,
            disable,
        }));
        autoLauncher = new AutoLauncher();
    });

    afterEach(() => {
        setPlatform(originalPlatform);
    });

    it('should toggle enabled/disabled', async () => {
        isEnabled.mockReturnValue(true);
        await autoLauncher.enable();
        expect(enable).not.toBeCalled();

        isEnabled.mockReturnValue(false);
        await autoLauncher.enable();
        expect(enable).toBeCalled();

        isEnabled.mockReturnValue(false);
        await autoLauncher.disable();
        expect(disable).not.toBeCalled();

        isEnabled.mockReturnValue(true);
        await autoLauncher.disable();
        expect(disable).toBeCalled();
    });

    describe('macOS', () => {
        beforeEach(() => {
            setPlatform('darwin');
            autoLauncher = new AutoLauncher();
        });

        it('should register the login item through Electron, not auto-launch', async () => {
            app.getLoginItemSettings.mockReturnValue({openAtLogin: false, status: 'not-registered'});
            await autoLauncher.enable();
            expect(app.setLoginItemSettings).toHaveBeenCalledWith({openAtLogin: true});
            expect(enable).not.toBeCalled();

            app.getLoginItemSettings.mockReturnValue({openAtLogin: true, status: 'enabled'});
            await autoLauncher.disable();
            expect(app.setLoginItemSettings).toHaveBeenCalledWith({openAtLogin: false});
            expect(disable).not.toBeCalled();
        });

        it('should not re-register a login item the user turned off in System Settings', async () => {
            app.getLoginItemSettings.mockReturnValue({openAtLogin: false, status: 'requires-approval'});
            await autoLauncher.enable();
            expect(app.setLoginItemSettings).not.toBeCalled();
        });
    });
});
