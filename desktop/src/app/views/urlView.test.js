// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import performanceMonitor from 'main/performanceMonitor';

import {URLView} from './urlView';

jest.mock('electron', () => ({
    ipcMain: {on: jest.fn(), off: jest.fn()},
    WebContentsView: jest.fn().mockImplementation(() => ({
        webContents: {
            id: 7,
            loadURL: jest.fn(),
            close: jest.fn(),
            isDestroyed: jest.fn(() => false),
        },
        setBackgroundColor: jest.fn(),
    })),
}));
jest.mock('main/performanceMonitor', () => ({
    registerView: jest.fn(),
    unregisterView: jest.fn(),
}));
jest.mock('main/utils', () => ({
    getLocalPreload: jest.fn(),
}));

describe('app/views/urlView', () => {
    describe('destroy', () => {
        const parent = {
            contentView: {addChildView: jest.fn()},
            webContents: {id: 123},
        };
        let urlView;

        beforeEach(() => {
            jest.clearAllMocks();
            urlView = new URLView(parent);
        });

        it('should unregister and close the webContents', () => {
            const webContents = urlView.urlView.webContents;

            urlView.destroy();

            expect(performanceMonitor.unregisterView).toHaveBeenCalledWith(7);
            expect(webContents.close).toHaveBeenCalled();
        });

        it('should not throw when webContents is undefined while the app quits', () => {
            urlView.urlView.webContents = undefined;

            expect(() => urlView.destroy()).not.toThrow();
            expect(performanceMonitor.unregisterView).not.toHaveBeenCalled();
        });
    });
});
