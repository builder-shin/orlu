// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {PropertyFieldOwner} from '@mattermost/types/properties_user';

import {renderHookWithContext} from 'tests/react_testing_utils';

import {getFieldOwners, useOwnersLabel} from './use_owners_label';

const owner = (id: string, type: PropertyFieldOwner['type'] = 'plugin'): PropertyFieldOwner => ({id, type, scopes: []});

describe('useOwnersLabel', () => {
    const label = (owners: PropertyFieldOwner[]) => {
        return renderHookWithContext(() => useOwnersLabel(owners)).result.current;
    };

    it('uses the ID of a plugin owner', () => {
        expect(label([owner('scim')])).toBe('scim');
    });

    it.each(['service', 'role', 'user'] as const)('uses the ID of a %s owner', (type) => {
        expect(label([owner('svc-sync', type)])).toBe('svc-sync');
    });

    it('lists every owner in stored order', () => {
        expect(label([owner('scim'), owner('svc-sync', 'service')])).toBe('scim and svc-sync');
    });

    it('appends scopes only when asked', () => {
        const owners = [{...owner('scim'), scopes: ['local', 'okta']}, owner('svc-sync', 'service')];
        expect(label(owners)).toBe('scim and svc-sync');
        expect(renderHookWithContext(() => useOwnersLabel(owners, {withScopes: true})).result.current).toBe('scim: local, okta and svc-sync');
    });

    it('is empty without owners', () => {
        expect(label([])).toBe('');
    });
});

describe('getFieldOwners', () => {
    it('returns an empty list when attrs or owners are missing or empty', () => {
        expect(getFieldOwners({attrs: undefined})).toEqual([]);
        expect(getFieldOwners({attrs: {}})).toEqual([]);
        expect(getFieldOwners({attrs: {owners: []}})).toEqual([]);
    });

    it('returns the same empty array each time', () => {
        expect(getFieldOwners({attrs: {}})).toBe(getFieldOwners({attrs: {owners: []}}));
    });

    it('returns the owners when present', () => {
        const owners = [owner('scim')];
        expect(getFieldOwners({attrs: {owners}})).toBe(owners);
    });
});
