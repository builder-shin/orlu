// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

export function getWindowsAppUserModelId(): string {
    // Store apps use the package family and application ID from the AppX manifest.
    return process.windowsStore ? '382522C2.394311F16B9AD_2we76w396e090!orlu' : 'Orlu.Desktop';
}
