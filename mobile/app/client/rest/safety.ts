// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type ClientBase from './base';
import type {SafetyReport, SafetyReportInput} from '@typings/api/safety';

export interface ClientSafetyMix {
    createSafetyReport: (input: SafetyReportInput) => Promise<SafetyReport>;
    getOwnSafetyReports: (page: number) => Promise<SafetyReport[]>;
    getUserBlocks: () => Promise<{user_ids: string[]}>;
    setUserBlock: (id: string, blocked: boolean) => Promise<{status: string}>;
}

const ClientSafety = <TBase extends Constructor<ClientBase>>(superclass: TBase) => class extends superclass {
    createSafetyReport = (input: SafetyReportInput) => this.doFetch(`${this.urlVersion}/safety/reports`, {method: 'post', body: input});
    getOwnSafetyReports = (page: number) => this.doFetch(`${this.urlVersion}/safety/reports?scope=own&page=${page}&per_page=50`, {method: 'get'});
    getUserBlocks = () => this.doFetch(`${this.getUserRoute('me')}/blocks`, {method: 'get'});
    setUserBlock = (id: string, blocked: boolean) => this.doFetch(`${this.getUserRoute('me')}/blocks/${encodeURIComponent(id)}`, {method: blocked ? 'put' : 'delete'});
};

export default ClientSafety;
