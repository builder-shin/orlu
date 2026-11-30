// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import * as Keychain from 'react-native-keychain';

import {Launch} from '@constants';
import DatabaseManager from '@database/manager';
import {getServerCredentials} from '@init/credentials';
import {discardFirstRejectedReceipt, prepareDeletionReceipt} from '@init/deletion_receipts';
import {getLastViewedTeamIdAndServer} from '@queries/app/global';
import {getServer} from '@queries/app/servers';
import {getThemeForCurrentTeam} from '@queries/servers/preference';
import * as systems from '@queries/servers/system';
import {queryMyTeams} from '@queries/servers/team';

import {determineRouteFromLaunchProps} from './launch';

import type ServersModel from '@typings/database/models/app/servers';
import type {LaunchProps} from '@typings/launch';

jest.mock('expo-crypto', () => ({getRandomBytes: (size: number) => new Uint8Array(size)}));
jest.mock('@init/credentials');
jest.mock('@queries/app/global');
jest.mock('@queries/app/servers');
jest.mock('@queries/servers/preference');
jest.mock('@queries/servers/team');
jest.mock('@store/ephemeral_store');

describe('determineRouteFromLaunchProps', () => {
    const serverUrl = 'https://server-1.com';
    const props: LaunchProps = {launchType: Launch.Normal, serverUrl, coldStart: false};

    beforeEach(() => {
        jest.mocked(getServerCredentials).mockResolvedValue({token: 'token1'} as ServerCredential);
        jest.mocked(getThemeForCurrentTeam).mockResolvedValue(undefined);
    });

    it('cold starts normally after first rejection and restores a previously uncertain retry', async () => {
        let payload: string | undefined;
        const read = jest.spyOn(Keychain, 'getGenericPassword').mockImplementation(async () => (payload ? {password: payload} as Keychain.UserCredentials : false));
        const write = jest.spyOn(Keychain, 'setGenericPassword').mockImplementation(async (_name, value) => {
            payload = value;
            return {service: 'unit-test'} as Keychain.Result;
        });
        const reset = jest.spyOn(Keychain, 'resetGenericPassword').mockImplementation(async () => {
            payload = undefined;
            return true;
        });
        const uid = jest.spyOn(systems, 'getCurrentUserId').mockResolvedValue('a');
        DatabaseManager.getServerDatabaseAndOperator = jest.fn().mockReturnValue({database: {}});
        jest.mocked(getServer).mockResolvedValue({persistenceFlag: 'zero-persistence'} as ServersModel);
        jest.mocked(getLastViewedTeamIdAndServer).mockResolvedValue({server_url: serverUrl, team_id: 'team1'});
        try {
            const first = await prepareDeletionReceipt(serverUrl, 'a', 'binding');
            await discardFirstRejectedReceipt(first.receipt);
            expect((await determineRouteFromLaunchProps({...props, coldStart: true})).route).toBe('/(authenticated)/(home)');
            const uncertain = await prepareDeletionReceipt(serverUrl, 'a', 'binding');
            await prepareDeletionReceipt(serverUrl, 'a', 'binding');
            await discardFirstRejectedReceipt(uncertain.receipt);
            expect((await determineRouteFromLaunchProps({...props, coldStart: true})).route).toBe('/(modals)/(settings)/deletion_status');
        } finally {
            read.mockRestore();
            write.mockRestore();
            reset.mockRestore();
            uid.mockRestore();
        }
    });

    it('should route to home without querying team count when a last viewed team matches the server on a zero persistence server', async () => {
        jest.mocked(getServer).mockResolvedValue({persistenceFlag: 'zero-persistence'} as unknown as ServersModel);
        jest.mocked(getLastViewedTeamIdAndServer).mockResolvedValue({server_url: serverUrl, team_id: 'team1'});

        const result = await determineRouteFromLaunchProps(props);

        expect(result).toEqual({route: '/(authenticated)/(home)', params: props});
        expect(queryMyTeams).not.toHaveBeenCalled();
    });

    it('should query team count instead of trusting a cached last viewed team on a non-zero-persistence server', async () => {
        jest.mocked(getServer).mockResolvedValue({persistenceFlag: 'default'} as unknown as ServersModel);
        jest.mocked(getLastViewedTeamIdAndServer).mockResolvedValue({server_url: serverUrl, team_id: 'team1'});
        DatabaseManager.getServerDatabaseAndOperator = jest.fn().mockReturnValue({database: {}, operator: {}});
        jest.mocked(queryMyTeams).mockReturnValue({fetch: jest.fn().mockResolvedValue([])} as unknown as ReturnType<typeof queryMyTeams>);

        const result = await determineRouteFromLaunchProps(props);

        expect(result).toEqual({route: '/(authenticated)/select_team', params: props});
    });

    it('should route to select_team when there is no last viewed team and the user has not joined any team', async () => {
        jest.mocked(getLastViewedTeamIdAndServer).mockResolvedValue(undefined);
        DatabaseManager.getServerDatabaseAndOperator = jest.fn().mockReturnValue({database: {}, operator: {}});
        jest.mocked(queryMyTeams).mockReturnValue({fetch: jest.fn().mockResolvedValue([])} as unknown as ReturnType<typeof queryMyTeams>);

        const result = await determineRouteFromLaunchProps(props);

        expect(result).toEqual({route: '/(authenticated)/select_team', params: props});
    });

    it('should route to home when there is no last viewed team but the user has already joined a team', async () => {
        jest.mocked(getLastViewedTeamIdAndServer).mockResolvedValue(undefined);
        DatabaseManager.getServerDatabaseAndOperator = jest.fn().mockReturnValue({database: {}, operator: {}});
        jest.mocked(queryMyTeams).mockReturnValue({fetch: jest.fn().mockResolvedValue([{id: 'team1'}])} as unknown as ReturnType<typeof queryMyTeams>);

        const result = await determineRouteFromLaunchProps(props);

        expect(result).toEqual({route: '/(authenticated)/(home)', params: props});
    });
});
