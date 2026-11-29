// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import classNames from 'classnames';
import React from 'react';

import Constants from 'utils/constants';
import {isKeyPressed} from 'utils/keyboard';

export type Tab = {
    icon: string;
    iconTitle: string;
    name: string;
    uiName: string;
    newGroup?: boolean;
    display?: boolean; // Controls whether the tab is displayed, defaults to true
};

export type Props = {
    activeTab?: string;
    tabs: Tab[];
    updateTab: (name: string) => void;
    isMobileView: boolean;
};

export default class SettingsSidebar extends React.PureComponent<Props> {
    buttonRefs: Map<string, HTMLButtonElement>;

    constructor(props: Props) {
        super(props);

        this.buttonRefs = new Map();
    }

    private getVisibleTabs(): Tab[] {
        return this.props.tabs.filter((tab) => tab.display !== false);
    }

    public handleClick = (tab: Tab, e: React.MouseEvent) => {
        e.preventDefault();
        this.props.updateTab(tab.name);
        (e.target as Element).closest('.settings-modal')?.classList.add('display--content');
    };

    public handleKeyDown = (tab: Tab, e: React.KeyboardEvent) => {
        // Only handle UP and DOWN arrow keys
        if (!isKeyPressed(e, Constants.KeyCodes.UP) && !isKeyPressed(e, Constants.KeyCodes.DOWN)) {
            return;
        }

        // Prevent scrolling
        e.preventDefault();

        // Get all visible tabs
        const visibleTabs = this.getVisibleTabs();

        // If no tabs are visible, do nothing
        if (visibleTabs.length === 0) {
            return;
        }

        // Find the current tab's position in the visible tabs
        const currentIndex = visibleTabs.findIndex((t) => t.name === tab.name);

        // If tab not found in visible tabs, do nothing
        if (currentIndex === -1) {
            return;
        }

        let nextIndex: number;

        // Determine which tab to focus based on the key pressed
        if (isKeyPressed(e, Constants.KeyCodes.UP)) {
            // UP arrow key - move to previous tab or wrap to last
            nextIndex = currentIndex > 0 ? currentIndex - 1 : visibleTabs.length - 1;
        } else {
            // DOWN arrow key - move to next tab or wrap to first
            nextIndex = currentIndex < visibleTabs.length - 1 ? currentIndex + 1 : 0;
        }

        // Get the target tab
        const targetTab = visibleTabs[nextIndex];

        // Update the active tab
        this.props.updateTab(targetTab.name);

        // Focus the target tab button directly
        const targetButton = this.buttonRefs.get(targetTab.name);
        if (targetButton) {
            // Use direct focus instead of a11yFocus to ensure Cypress tests can detect the focus change
            targetButton.focus();
        }
    };

    private renderTab(tab: Tab) {
        const key = `${tab.name}_li`;
        const isActive = this.props.activeTab === tab.name;

        const icon = (
            <i
                className={tab.icon}
                title={tab.iconTitle}
            />
        );

        return (
            <React.Fragment key={key}>
                {tab.newGroup && <hr/>}
                <button
                    data-testid={`${tab.name}-tab-button`}
                    ref={(element: HTMLButtonElement) => {
                        if (element) {
                            this.buttonRefs.set(tab.name, element);
                        } else {
                            this.buttonRefs.delete(tab.name);
                        }
                    }}
                    id={`${tab.name}Button`}
                    className={classNames('cursor--pointer style--none nav-pills__tab', {active: isActive})}
                    onClick={this.handleClick.bind(null, tab)}
                    onKeyDown={this.handleKeyDown.bind(null, tab)}
                    aria-label={tab.uiName.toLowerCase()}
                    role='tab'
                    aria-selected={isActive}
                    tabIndex={!isActive && !this.props.isMobileView ? -1 : 0}
                    aria-controls={`${tab.name}Settings`}
                >
                    {icon}
                    {tab.uiName}
                </button>
            </React.Fragment>
        );
    }

    public render() {
        const tabList = this.getVisibleTabs().map((tab) => this.renderTab(tab));

        return (
            <div
                id='tabList'
                className='nav nav-pills nav-stacked'
                role='tablist'
                aria-orientation='vertical'
            >
                <div role='group'>
                    {tabList}
                </div>
            </div>
        );
    }
}
