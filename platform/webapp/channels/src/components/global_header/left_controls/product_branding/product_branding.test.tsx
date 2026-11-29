// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext, screen} from 'tests/react_testing_utils';
import {TestHelper} from 'utils/test_helper';

import {ProductBranding} from './product_branding';

describe('ProductBranding', () => {
    test('should not render an edition badge for unlicensed users', () => {
        const state = {
            entities: {
                general: {
                    license: TestHelper.getLicenseMock({
                        IsLicensed: 'false',
                        SkuShortName: '',
                    }),
                },
            },
        };

        renderWithContext(<ProductBranding/>, state);

        expect(screen.queryByText('TEAM EDITION')).not.toBeInTheDocument();
    });

    test('should not render an edition badge for Entry license', () => {
        const state = {
            entities: {
                general: {
                    license: TestHelper.getLicenseMock({
                        IsLicensed: 'true',
                        SkuShortName: 'entry',
                    }),
                },
            },
        };

        renderWithContext(<ProductBranding/>, state);

        expect(screen.queryByText('ENTRY EDITION')).not.toBeInTheDocument();
    });

    test('should not render a license name for a licensed edition that is not Entry', () => {
        const state = {
            entities: {
                general: {
                    license: TestHelper.getLicenseMock({
                        IsLicensed: 'true',
                        SkuShortName: 'professional',
                    }),
                },
            },
        };

        renderWithContext(<ProductBranding/>, state);

        expect(screen.queryByText('TEAM EDITION')).not.toBeInTheDocument();
        expect(screen.queryByText('ENTRY EDITION')).not.toBeInTheDocument();
        expect(screen.queryByText('PROFESSIONAL')).not.toBeInTheDocument();
    });

    test('should show Channels', () => {
        const state = {
            entities: {
                general: {
                    license: TestHelper.getLicenseMock({
                        IsLicensed: 'true',
                        SkuShortName: 'professional',
                    }),
                },
            },
        };

        renderWithContext(<ProductBranding/>, state);

        expect(screen.getAllByText('Channels').length).toBeGreaterThan(0);
    });

    test('should not render an edition badge for Enterprise license', () => {
        const state = {
            entities: {
                general: {
                    license: TestHelper.getLicenseMock({
                        IsLicensed: 'true',
                        SkuShortName: 'enterprise',
                    }),
                },
            },
        };

        renderWithContext(<ProductBranding/>, state);

        expect(screen.queryByText('ENTRY EDITION')).not.toBeInTheDocument();
        expect(screen.queryByText('TEAM EDITION')).not.toBeInTheDocument();
    });

    test('should not render an edition badge when the license object is empty', () => {
        const state = {
            entities: {
                general: {
                    license: {},
                },
            },
        };

        renderWithContext(<ProductBranding/>, state);

        expect(screen.queryByText('ENTRY EDITION')).not.toBeInTheDocument();
        expect(screen.queryByText('TEAM EDITION')).not.toBeInTheDocument();
    });
});
