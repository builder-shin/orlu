// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {screen} from '@testing-library/react';
import type {ComponentProps} from 'react';
import React from 'react';

import {renderWithContext} from 'tests/react_testing_utils';

import SettingsSidebar from './settings_sidebar';

type Props = ComponentProps<typeof SettingsSidebar>;

const baseProps: Props = {
    isMobileView: false,
    tabs: [],
    updateTab: jest.fn(),
};

const makeTab = (overrides: Partial<Props['tabs'][number]> = {}) => ({
    icon: 'icon',
    iconTitle: 'Icon title',
    name: 'tab',
    uiName: 'Tab UI Name',
    ...overrides,
});

describe('properly use the correct icon', () => {
    it('icon as a string', () => {
        const iconTitle = 'Icon title';
        const icon = 'icon';
        const props: Props = {
            ...baseProps,
            tabs: [makeTab({icon, iconTitle})],
        };
        renderWithContext(<SettingsSidebar {...props}/>);

        const element = screen.queryByTitle(iconTitle);
        expect(element).toBeInTheDocument();
        expect(element!.nodeName).toBe('I');
        expect(element!.className).toBe(icon);
    });
});

describe('tabs are properly rendered', () => {
    it('tabs are properly rendered', () => {
        const uiName1 = 'Tab UI Name 1';
        const uiName2 = 'Tab UI Name 2';
        const props: Props = {
            ...baseProps,
            tabs: [
                makeTab({icon: 'icon1', iconTitle: 'title1', name: 'tab1', uiName: uiName1}),
                makeTab({icon: 'icon2', iconTitle: 'title2', name: 'tab2', uiName: uiName2}),
            ],
        };

        renderWithContext(<SettingsSidebar {...props}/>);

        expect(screen.queryByText(uiName1)).toBeInTheDocument();
        expect(screen.queryByText(uiName2)).toBeInTheDocument();
    });
});
