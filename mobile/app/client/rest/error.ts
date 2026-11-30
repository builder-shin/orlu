// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {cleanUrlForLogging} from '@utils/url';

export default class ClientError extends Error {
    url: string;
    intl?: ClientErrorIntl;
    server_error_id?: string;
    status_code?: number;
    details?: unknown;
    headers?: Record<string, string>;

    // Kept out of enumerable error payloads and logs. A delayed response belongs to its dispatching session.
    #sessionMatches?: (client: object) => boolean;

    matchesSession(client: object) {
        return !this.#sessionMatches || this.#sessionMatches(client);
    }

    constructor(baseUrl: string, data: ClientErrorProps, sessionMatches?: (client: object) => boolean) {
        super(data.message + ': ' + cleanUrlForLogging(baseUrl, data.url));

        this.#sessionMatches = sessionMatches;
        this.message = data.message;
        this.url = data.url;
        this.intl = data.intl;
        this.server_error_id = data.server_error_id;
        this.status_code = data.status_code;
        this.details = data.details;
        this.headers = data.headers;

        // Ensure message is treated as a property of this class when object spreading. Without this,
        // copying the object by using `{...error}` would not include the message.
        Object.defineProperty(this, 'message', {enumerable: true});
    }
}
