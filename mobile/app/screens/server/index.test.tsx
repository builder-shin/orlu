// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {useManagedConfig} from '@orlu/react-native-emm';
import GenericClient from '@orlu/react-native-network-client';
import React from 'react';
import {Alert} from 'react-native';

import {fetchConfigAndLicense} from '@actions/remote/systems';
import LocalConfig from '@assets/config.json';
import {DeepLink, Launch, Screens} from '@constants';
import Preferences from '@constants/preferences';
import {getServerCredentials} from '@init/credentials';
import NetworkManager from '@managers/network_manager';
import {navigateToScreen} from '@screens/navigation';
import {act, renderWithIntl, waitFor} from '@test/intl-test-helper';
import {handleDeepLink, parseDeepLink} from '@utils/deep_link';

import ServerForm from './form';

import Server from './index';

import type {Client} from '@client/rest';
import type {LaunchProps} from '@typings/launch';

jest.mock('@actions/remote/systems');
jest.mock('@hooks/screen_transition_animation', () => ({useScreenTransitionAnimation: () => ({})}));
jest.mock('@init/credentials');
jest.mock('@init/push_notifications');
jest.mock('@managers/network_manager');
jest.mock('@queries/app/global');
jest.mock('@queries/app/servers');
jest.mock('@screens/navigation');
jest.mock('@utils/push_proxy');
jest.mock('./header', () => () => null);
jest.mock('./form', () => jest.fn(() => null));

const linked = 'https://workspace.example.test';
const managed = 'https://managed.example.test';

function link(url = ''): LaunchProps {
    const extra = parseDeepLink(url, true);
    return {
        launchType: Launch.AddServerFromDeepLink,
        serverUrl: extra.data?.serverUrl,
        extra,
    };
}

function renderServer(props: LaunchProps) {
    return renderWithIntl(
        <Server
            {...props}
            theme={Preferences.THEMES.quartz}
        />,
    );
}

function form() {
    return jest.mocked(ServerForm).mock.lastCall![0];
}

function headResponse(code: number, headers: Record<string, string> = {}, redirectUrls?: string[]) {
    return {code, ok: code >= 200 && code < 300, headers, redirectUrls};
}

describe('server selection for automatic login', () => {
    const ping = jest.fn();
    beforeAll(() => {
        Object.assign(GenericClient, {head: jest.fn()});
    });
    beforeEach(() => {
        jest.clearAllMocks();
        jest.spyOn(jest.requireMock('@orlu/react-native-emm'), 'useManagedConfig').mockReturnValue({});
        jest.spyOn(Alert, 'alert').mockImplementation(jest.fn());
        jest.mocked(GenericClient.head).mockReset().mockResolvedValue(headResponse(200));
        ping.mockResolvedValue({ok: true, code: 200, data: {}});
        jest.mocked(NetworkManager.createClient).mockResolvedValue({ping} as unknown as Client);
        jest.mocked(fetchConfigAndLicense).mockReset().mockResolvedValue({
            config: {DiagnosticId: 'test', EnableSignInWithEmail: 'true', Version: '11.0.0'} as ClientConfig,
            license: {IsLicensed: 'false'} as ClientLicense,
        });
    });
    afterEach(() => jest.restoreAllMocks());

    it('connects an unregistered login link using the props dispatched to the server screen', async () => {
        const extra = parseDeepLink(linked + '/login?next=example', true);
        expect(await handleDeepLink(extra)).toEqual({error: false});
        const [screen, props] = jest.mocked(navigateToScreen).mock.calls[0];
        expect(screen).toBe(Screens.SERVER);
        expect(props).toMatchObject({launchType: Launch.AddServerFromDeepLink, serverUrl: 'workspace.example.test', extra});
        renderServer(props as unknown as LaunchProps);
        await waitFor(() => expect(GenericClient.head).toHaveBeenCalledWith(linked, {isolated: true, headers: {}}));
        expect(NetworkManager.createClient).toHaveBeenCalledWith(linked, undefined, undefined);
        expect(ping).toHaveBeenCalledTimes(1);
        expect(fetchConfigAndLicense).toHaveBeenCalledWith(linked, true);
        expect(navigateToScreen).toHaveBeenLastCalledWith(Screens.LOGIN, expect.objectContaining({serverUrl: linked, extra: undefined}), false);
    });

    it.each<[string, LaunchProps, ManagedConfig, string, boolean]>([
        ['fixed normal launch', {launchType: Launch.Normal}, {}, LocalConfig.DefaultServerUrl, true],
        ['fixed launch with another suggested URL', {launchType: Launch.Normal, serverUrl: linked}, {}, LocalConfig.DefaultServerUrl, true],
        ['already absolute link data', {launchType: Launch.AddServerFromDeepLink, extra: {type: DeepLink.Server, url: linked, data: {serverUrl: linked}}}, {}, linked, false],
        ['HTTP channel link with port and base path', link('http://workspace.example.test:8445/base/team/channels/town-square?view=example'), {}, 'http://workspace.example.test:8445/base', false],
        ['login link with a parser-normalized base path', link(linked + '/base//office/login'), {}, linked + '/base/office', false],
        ['custom app scheme', link('orlu://workspace.example.test:8443/base/login'), {}, 'https://workspace.example.test:8443/base', false],
        ['matching restricted EMM link', link(managed + '/base/login'), {allowOtherServers: 'false', serverUrl: 'https://MANAGED.example.test:443/base/'}, managed + '/base', false],
    ])('%s uses the same destination for HEAD, ping and login', async (_, props, policy, expected, replaceScreen) => {
        jest.mocked(useManagedConfig).mockReturnValue(policy);
        renderServer(props);
        await waitFor(() => expect(navigateToScreen).toHaveBeenCalledWith(Screens.LOGIN, expect.objectContaining({serverUrl: expected}), replaceScreen));
        expect(GenericClient.head).toHaveBeenCalledTimes(1);
        expect(GenericClient.head).toHaveBeenCalledWith(expected, {isolated: true, headers: {}});
        expect(NetworkManager.createClient).toHaveBeenCalledWith(expected, undefined, undefined);
        expect(ping).toHaveBeenCalledTimes(1);
        expect(fetchConfigAndLicense).toHaveBeenCalledWith(expected, true);
        expect(getServerCredentials).toHaveBeenCalledWith(expected);
    });

    it.each<[string, LaunchProps, ManagedConfig]>([
        ['link to a different EMM server', link(linked), {allowOtherServers: 'false', serverUrl: managed}],
        ['link with another EMM scheme', link('http://managed.example.test/login'), {allowOtherServers: 'false', serverUrl: managed}],
        ['link with another EMM base path', link(managed + '/other/login'), {allowOtherServers: 'false', serverUrl: managed + '/base'}],
        ['unsupported link scheme', link('ftp://workspace.example.test/login'), {}],
        ['link containing user info', link('https://user@workspace.example.test/login'), {}],
        ['invalid parsed link', link(linked + '/login/one_time_link'), {}],
        ['missing link destination', link(), {}],
        ['missing deep link data', {launchType: Launch.AddServerFromDeepLink}, {}],
        ['invalid additional link', {...link(linked), launchError: true}, {}],
        ['invalid managed link', {...link(managed), launchError: true}, {allowOtherServers: 'false', serverUrl: managed}],
    ])('%s makes no connection', async (_, props, policy) => {
        jest.mocked(useManagedConfig).mockReturnValue(policy);
        renderServer(props);
        await act(async () => {});
        if (policy.serverUrl) {
            expect(Alert.alert).toHaveBeenCalled();
        }
        expect(getServerCredentials).not.toHaveBeenCalled();
        expect(GenericClient.head).not.toHaveBeenCalled();
        expect(NetworkManager.createClient).not.toHaveBeenCalled();
        expect(navigateToScreen).not.toHaveBeenCalled();
    });

    it.each([
        ['http://workspace.example.test:8445/team', 'http://workspace.example.test:8445/team', headResponse(200)],
        ['https://WORKSPACE.example.test:443/team/', linked + '/team', headResponse(301, {location: '/team/'})],
    ] as const)('keeps the approved server from HEAD through login for %s', async (input, expected, response) => {
        jest.mocked(GenericClient.head).mockResolvedValueOnce(response);
        renderServer(link(input));
        await waitFor(() => expect(navigateToScreen).toHaveBeenCalledWith(Screens.LOGIN, expect.objectContaining({serverUrl: expected}), false));
        expect(GenericClient.head).toHaveBeenCalledTimes(1);
        expect(GenericClient.head).toHaveBeenCalledWith(expected, expect.objectContaining({isolated: true}));
        expect(NetworkManager.createClient).toHaveBeenCalledWith(expected, undefined, undefined);
        expect(ping).toHaveBeenCalledTimes(1);
        expect(fetchConfigAndLicense).toHaveBeenCalledWith(expected, true);
        expect(getServerCredentials).toHaveBeenLastCalledWith(expected);
    });

    it.each([
        ['different host', headResponse(302, {Location: linked + '/team'})],
        ['different port', headResponse(307, {location: 'https://managed.example.test:8443/team'})],
        ['different scheme', headResponse(301, {Location: 'http://managed.example.test/team'})],
        ['different base path', headResponse(308, {Location: '/teams'})],
        ['unreported location', headResponse(302)],
        ['unexpected intermediate server', headResponse(200, {}, [managed + '/team', linked, managed + '/team'])],
    ] as const)('stops at HEAD for a managed server (%s)', async (_, response) => {
        const target = managed + '/team';
        jest.mocked(useManagedConfig).mockReturnValue({allowOtherServers: 'false', serverUrl: target});
        jest.mocked(GenericClient.head).mockResolvedValueOnce(response);
        renderServer(link(target));
        await act(async () => {});
        expect(GenericClient.head).toHaveBeenCalledTimes(1);
        expect(NetworkManager.createClient).not.toHaveBeenCalled();
        expect(ping).not.toHaveBeenCalled();
        expect(fetchConfigAndLicense).not.toHaveBeenCalled();
        expect(navigateToScreen).not.toHaveBeenCalled();
        expect(form().urlError).toBeTruthy();
    });

    it('keeps a fixed-server retry on HTTPS after HEAD fails', async () => {
        jest.mocked(GenericClient.head).mockRejectedValue(new Error('HEAD failed'));
        renderServer({launchType: Launch.Normal});
        await act(async () => {});
        expect(form().urlError).toBeTruthy();
        expect(GenericClient.head).toHaveBeenCalledTimes(1);
        await act(async () => form().handleConnect());
        expect(jest.mocked(GenericClient.head).mock.calls.map(([url]) => url)).toEqual([LocalConfig.DefaultServerUrl, LocalConfig.DefaultServerUrl]);
        expect(ping).not.toHaveBeenCalled();
        expect(fetchConfigAndLicense).not.toHaveBeenCalled();
        expect(navigateToScreen).not.toHaveBeenCalled();
    });

    it('uses an isolated HEAD when retrying an unchanged link with a preauth secret', async () => {
        jest.mocked(GenericClient.head).mockRejectedValueOnce(new Error('HEAD unavailable'));
        renderServer(link(linked));
        await act(async () => {});
        await act(async () => form().handlePreauthSecretTextChanged('test-placeholder'));
        jest.mocked(GenericClient.head).mockResolvedValueOnce(headResponse(302, {Location: managed}));
        await act(async () => form().handleConnect());
        const calls = jest.mocked(GenericClient.head).mock.calls;
        expect(calls.map(([url]) => url)).toEqual([linked, linked]);
        expect(calls[1][1]?.isolated).toBe(true);
        expect(Boolean(calls[1][1]?.headers?.['X-Orlu-Preauth-Secret'])).toBe(true);
        expect(NetworkManager.createClient).not.toHaveBeenCalled();
        expect(navigateToScreen).not.toHaveBeenCalled();
    });

    it('keeps the parsed address fixed when EMM allows manual connection to a suggested link', async () => {
        jest.mocked(useManagedConfig).mockReturnValue({allowOtherServers: 'true', serverUrl: managed});
        renderServer(link(managed + '/login'));
        await act(async () => {});
        expect(GenericClient.head).not.toHaveBeenCalled();
        await act(async () => form().handleConnect());
        expect(GenericClient.head).toHaveBeenCalledWith(managed, {isolated: true, headers: {}});
        expect(navigateToScreen).toHaveBeenCalledWith(Screens.LOGIN, expect.objectContaining({serverUrl: managed}), false);
    });

    it.each([
        ['config error', {error: new Error('Config unavailable')}],
        ['missing DiagnosticId', {config: {} as ClientConfig}],
    ] as const)('keeps an additional server base path on %s', async (_, result) => {
        const target = linked + '/team';
        jest.mocked(fetchConfigAndLicense).mockResolvedValueOnce(result);
        renderServer(link(target));
        await act(async () => {});
        expect(GenericClient.head).toHaveBeenCalledTimes(1);
        expect(NetworkManager.createClient).toHaveBeenCalledWith(target, undefined, undefined);
        expect(ping).toHaveBeenCalledTimes(1);
        expect(fetchConfigAndLicense).toHaveBeenCalledTimes(1);
        expect(fetchConfigAndLicense).toHaveBeenCalledWith(target, true);
        expect(navigateToScreen).not.toHaveBeenCalled();
        expect(form().urlError).toBeTruthy();
    });

    it('still discovers a server base path for an address entered in the editable form', async () => {
        renderServer({launchType: Launch.AddServer});
        await act(async () => {
            form().handleDisplayNameTextChanged('Work');
            form().handleUrlTextChanged(linked + '/team');
        });
        jest.mocked(fetchConfigAndLicense).mockResolvedValueOnce({error: new Error('Config unavailable')});
        await act(async () => form().handleConnect());
        expect(jest.mocked(GenericClient.head).mock.calls.map(([url]) => url)).toEqual([linked + '/team', linked]);
        expect(fetchConfigAndLicense).toHaveBeenLastCalledWith(linked, true);
        expect(navigateToScreen).toHaveBeenCalledWith(Screens.LOGIN, expect.objectContaining({serverUrl: linked}), false);
    });

    it('preserves protocol discovery and redirects for an address entered in the editable form', async () => {
        renderServer({launchType: Launch.AddServer});
        await act(async () => {
            form().handleDisplayNameTextChanged('Work');
            form().handleUrlTextChanged(linked);
        });
        jest.mocked(GenericClient.head).mockRejectedValueOnce(new Error('HEAD failed')).
            mockResolvedValueOnce(headResponse(200, {}, [managed]));
        await act(async () => form().handleConnect());
        const calls = jest.mocked(GenericClient.head).mock.calls;
        expect(calls.map(([url]) => url)).toEqual([linked, 'http://workspace.example.test']);
        expect(calls.every(([, options]) => !options?.isolated)).toBe(true);
        expect(NetworkManager.createClient).toHaveBeenCalledWith(managed, undefined, undefined);
        expect(fetchConfigAndLicense).toHaveBeenCalledWith(managed, true);
        expect(navigateToScreen).toHaveBeenCalledWith(Screens.LOGIN, expect.objectContaining({serverUrl: managed}), false);
    });
});
