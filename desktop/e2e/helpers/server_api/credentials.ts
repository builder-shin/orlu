// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {testServerURL} from '../config';

export type TestServerCredentials = {
    baseUrl: string;
    username: string;
    password: string;
};

export function getTestServerCredentials(): TestServerCredentials {
    const username = process.env.ORLU_TEST_USER_NAME;
    const password = process.env.ORLU_TEST_PASSWORD;
    const baseUrl = (process.env.ORLU_TEST_SERVER_URL ?? testServerURL).replace(/\/$/, '');

    if (!username || !password) {
        throw new Error('ORLU_TEST_USER_NAME and ORLU_TEST_PASSWORD must be set');
    }

    return {baseUrl, username, password};
}
