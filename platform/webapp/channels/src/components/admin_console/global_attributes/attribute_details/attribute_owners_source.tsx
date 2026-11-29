// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {type JSX} from 'react';
import {defineMessages, useIntl} from 'react-intl';

import {PowerPlugOutlineIcon} from '@mattermost/compass-icons/components';
import type {PropertyFieldOwner} from '@mattermost/types/properties_user';

import './attribute_owners_source.scss';

import {useOwnersLabel} from '../use_owners_label';

type Props = {
    owners: PropertyFieldOwner[];
};

function AttributeOwnersSource({owners}: Props): JSX.Element {
    const {formatMessage} = useIntl();
    const ownersLabel = useOwnersLabel(owners);
    const scopedOwnersLabel = useOwnersLabel(owners, {withScopes: true});

    return (
        <div
            className='AttributeOwnersSource'
            data-testid='attributeOwnersSource'
        >
            <div className='AttributeOwnersSource__managedBy'>
                <PowerPlugOutlineIcon
                    size={16}
                    aria-hidden={true}
                />
                <span data-testid='attributeOwnersSourceManagedBy'>
                    {formatMessage(messages.managedBy, {owners: scopedOwnersLabel})}
                </span>
            </div>
            <p
                className='AttributeOwnersSource__helperText'
                data-testid='attributeOwnersSourceHelperText'
            >
                {formatMessage(messages.helperText, {owners: ownersLabel})}
            </p>
        </div>
    );
}

export default AttributeOwnersSource;

const messages = defineMessages({
    managedBy: {
        id: 'admin.global_attributes.attribute_details.owners_source.managed_by',
        defaultMessage: 'Managed by {owners}',
    },
    helperText: {
        id: 'admin.global_attributes.attribute_details.owners_source.helper_text',
        defaultMessage: 'Values for users are set by {owners}. Unique name and type are locked; display name, options, and Profile display can still be changed here.',
    },
});
