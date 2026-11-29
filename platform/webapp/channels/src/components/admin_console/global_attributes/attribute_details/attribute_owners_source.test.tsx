// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import type {PropertyFieldOwner} from '@mattermost/types/properties_user';

import {Client4} from 'mattermost-redux/client';

import {renderWithContext, screen} from 'tests/react_testing_utils';

import AttributeOwnersSource from './attribute_owners_source';

describe('AttributeOwnersSource', () => {
    const plugin: PropertyFieldOwner = {id: 'com.mattermost.scim', type: 'plugin', scopes: []};
    const service: PropertyFieldOwner = {id: 'svc-sync', type: 'service', scopes: []};

    const renderComponent = (owners: PropertyFieldOwner[]) => {
        return renderWithContext(<AttributeOwnersSource owners={owners}/>);
    };

    it('names a plugin owner by its ID', () => {
        renderComponent([plugin]);

        expect(screen.getByTestId('attributeOwnersSourceManagedBy')).toHaveTextContent(`Managed by ${plugin.id}`);
        expect(screen.queryByRole('link')).not.toBeInTheDocument();
    });

    it('names a service owner by its ID with no link', () => {
        renderComponent([service]);

        expect(screen.getByTestId('attributeOwnersSourceManagedBy')).toHaveTextContent('Managed by svc-sync');
        expect(screen.queryByRole('link')).not.toBeInTheDocument();
    });

    it('names every owner in order', () => {
        renderComponent([plugin, service]);

        expect(screen.getByTestId('attributeOwnersSourceManagedBy')).toHaveTextContent(`Managed by ${plugin.id} and svc-sync`);
    });

    it('shows owner scopes on the Managed by line but not in the helper text', () => {
        renderComponent([{...plugin, scopes: ['local']}]);

        expect(screen.getByTestId('attributeOwnersSourceManagedBy')).toHaveTextContent(`Managed by ${plugin.id}: local`);
        expect(screen.getByTestId('attributeOwnersSourceHelperText')).toHaveTextContent(`Values for users are set by ${plugin.id}.`);
    });

    it('names the owners in helper text that differs from the plugin-created text', () => {
        renderComponent([plugin]);

        const helperText = screen.getByTestId('attributeOwnersSourceHelperText');
        expect(helperText).toHaveTextContent(`Values for users are set by ${plugin.id}.`);
        expect(helperText).not.toHaveTextContent('read-only');
    });

    it('makes no Client4 calls', () => {
        const patchPropertyField = jest.spyOn(Client4, 'patchPropertyField');

        renderComponent([plugin]);

        expect(patchPropertyField).not.toHaveBeenCalled();
    });
});
