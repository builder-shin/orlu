// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {createServer} from 'node:http';
import {type AddressInfo, createConnection} from 'node:net';

import GenericClient, {type ClientResponse, type RequestOptions} from '@orlu/react-native-network-client';

import {fetchDeletionStatus, getAnonymousDeletionStatus, getIsolatedAccountId} from './account_deletion';

jest.mock('@orlu/react-native-network-client', () => ({__esModule: true, default: {post: jest.fn(), get: jest.fn()}}));

it('recovers a dropped admission response with the same secret in anonymous request bodies', async () => {
    const receipt = 'unit-test-device-secret';
    const observations: Array<{path?: string; includesReceipt: boolean; hasAuthorization: boolean; keys: string[]}> = [];
    let committed = false;
    const server = createServer(async (req, res) => {
        let body = '';
        for await (const packet of req) {
            body += packet;
        }
        const data = JSON.parse(body);
        observations.push({path: req.url, includesReceipt: data.receipt === receipt, hasAuthorization: Boolean(req.headers.authorization), keys: Object.keys(data)});
        if (req.url?.endsWith('/me/deletion')) {
            req.socket.destroy();
            return;
        }
        const dataOut = JSON.stringify(committed ? {status: 'processing', requested_at: 1} : {});
        res.writeHead(committed ? 200 : 404, {'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(dataOut)});
        res.end(dataOut);
    });
    await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
    const base = `http://127.0.0.1:${(server.address() as AddressInfo).port}`;

    // Supply only the native transport boundary. The real HTTP socket closes without a response.
    jest.mocked(GenericClient.post).mockImplementation((url: string, options?: RequestOptions) => new Promise<ClientResponse>((resolve, reject) => {
        // The global test environment intercepts http.request. Use a real loopback socket here.
        const socket = createConnection({host: '127.0.0.1', port: (server.address() as AddressInfo).port});
        const body = JSON.stringify(options?.body);
        const headers = Object.entries({...options?.headers, Host: 'localhost', Connection: 'close', 'Content-Length': Buffer.byteLength(body)});
        socket.on('connect', () => socket.write([
            `POST ${url.slice(base.length)} HTTP/1.1`, ...headers.map(([k, v]) => `${k}: ${v}`), '', body,
        ].join('\r\n')));
        let raw = '';
        socket.setEncoding('utf8').on('data', (part) => {
            raw += part;
        });
        socket.on('error', reject);
        socket.on('close', () => {
            if (!raw) {
                reject(new Error('Connection closed before response'));
                return;
            }
            const code = Number(raw.split(' ')[1]);
            resolve({ok: code === 200, code, data: JSON.parse(raw.split('\r\n\r\n')[1])});
        });
    }));
    try {
        await expect(fetchDeletionStatus(base + '/api/v4/users/me/deletion', {password: 'sample', receipt}, {Authorization: 'BEARER sample'})).rejects.toThrow();
        await expect(getAnonymousDeletionStatus(base, receipt)).rejects.toMatchObject({status_code: 404});
        committed = true;
        await expect(getAnonymousDeletionStatus(base, receipt)).resolves.toMatchObject({status: 'processing'});
        expect(observations).toEqual([
            {path: '/api/v4/users/me/deletion', includesReceipt: true, hasAuthorization: true, keys: ['password', 'receipt']},
            {path: '/api/v4/users/deletion/status', includesReceipt: true, hasAuthorization: false, keys: ['receipt']},
            {path: '/api/v4/users/deletion/status', includesReceipt: true, hasAuthorization: false, keys: ['receipt']},
        ]);
    } finally {
        await new Promise<void>((resolve, reject) => server.close((error) => (error ? reject(error) : resolve())));
    }
});

it('checks only the returned UID through an isolated credential request to the selected server', async () => {
    jest.mocked(GenericClient.get).mockResolvedValue({code: 200, ok: true, data: {id: 'a', email: 'fixture'}} as ClientResponse);
    expect(await getIsolatedAccountId('https://selected/api/v4/users/me', {Authorization: 'BEARER sample'})).toBe('a');
    expect(GenericClient.get).toHaveBeenCalledWith('https://selected/api/v4/users/me', expect.objectContaining({
        isolated: true, headers: {Authorization: 'BEARER sample', 'Cache-Control': 'no-store'},
    }));
});
