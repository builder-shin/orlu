// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import classNames from 'classnames';
import React, {useState} from 'react';
import {FormattedMessage} from 'react-intl';

import LoadingSpinner from 'renderer/components/SaveButton/LoadingSpinner';

import CheckSetting from './CheckSetting';

import './UpdatesSetting.scss';

export default function UpdatesSetting({
    id,
    onSave,
    value,
}: {
    id: string;
    onSave: (key: string, value: boolean) => void;
    value: boolean;
}) {
    const [checking, setChecking] = useState(false);

    const handleCheckForUpdatesNow = async (event: React.MouseEvent<HTMLButtonElement>) => {
        event.stopPropagation();
        if (checking) {
            return;
        }
        setChecking(true);
        try {
            await window.desktop.checkForUpdates();
        } finally {
            setChecking(false);
        }
    };

    return (
        <>
            <CheckSetting
                id={id}
                onSave={onSave}
                value={value}
                label={
                    <FormattedMessage
                        id='renderer.components.settingsPage.updates.automatic'
                        defaultMessage='Automatically check for updates'
                    />
                }
                subLabel={
                    <div className='UpdatesSetting__subLabel'>
                        <FormattedMessage
                            id='renderer.components.settingsPage.updates.automatic.newDescription'
                            defaultMessage='If enabled, you will be automatically notified when a new update is available.'
                        />
                        <button
                            className={classNames('UpdatesSetting__button btn btn-primary', {'UpdatesSetting__button--checking': checking})}
                            id='checkForUpdatesNow'
                            onClick={handleCheckForUpdatesNow}
                            aria-busy={checking}
                        >
                            <span className='UpdatesSetting__buttonText'>
                                <FormattedMessage
                                    id='renderer.components.settingsPage.updates.checkNow'
                                    defaultMessage='Check for Updates Now'
                                />
                            </span>
                            {checking && <LoadingSpinner/>}
                        </button>
                    </div>
                }
            />
        </>
    );
}
