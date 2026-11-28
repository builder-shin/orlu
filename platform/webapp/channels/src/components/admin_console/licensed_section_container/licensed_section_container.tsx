// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import type {MessageDescriptor} from 'react-intl';
import {connect} from 'react-redux';

import type {ClientLicense} from '@mattermost/types/config';

import {getLicense} from 'mattermost-redux/selectors/entities/general';

import AdminSectionPanel from 'components/widgets/admin_console/admin_section_panel';

import {LicenseSkus} from 'utils/constants';
import {isMinimumEnterpriseAdvancedLicense} from 'utils/license_utils';

import type {GlobalState} from 'types/store';

type OwnProps = {
    settingsList: React.ReactNode[];
    requiredSku: LicenseSkus;
    sectionTitle?: string | MessageDescriptor;
    sectionDescription?: string | MessageDescriptor;
};

type StateProps = {
    license: ClientLicense | undefined;
};

type Props = OwnProps & StateProps;

const LicensedSectionContainer: React.FC<Props> = ({
    settingsList,
    requiredSku,
    sectionTitle,
    sectionDescription,
    license,
}) => {
    // Determine if user has sufficient licensing to access the feature
    const isEntryLicense = license?.SkuShortName === LicenseSkus.Entry;
    const hasEnterpriseAdvanced = license ? isMinimumEnterpriseAdvancedLicense(license) : false;
    const canAccessFeature = isEntryLicense || hasEnterpriseAdvanced;

    if (canAccessFeature) {
        // Render settings panel with optional license badge for trial users
        return (
            <AdminSectionPanel
                title={sectionTitle}
                description={sectionDescription}
                licenseSku={isEntryLicense ? requiredSku : undefined}
            >
                {settingsList}
            </AdminSectionPanel>
        );
    }

    // orlu shows no upsell: without the license the section is simply absent.
    return null;
};

function mapStateToProps(state: GlobalState): StateProps {
    return {
        license: getLicense(state),
    };
}

export default connect(mapStateToProps)(LicensedSectionContainer);

