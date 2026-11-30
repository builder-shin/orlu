// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import type {SafetyReport} from '@orlu/types/safety';

import {outcomes, statuses} from './messages';

export default function ReportStatus({report}: {report: SafetyReport}) {
    const {formatDate, formatTime} = useIntl();
    const timestamp = (date: number) => (
        <time dateTime={new Date(date).toISOString()}>
            {formatDate(date, {year: 'numeric', month: 'short', day: 'numeric'})}
            {' '}
            {formatTime(date)}
        </time>
    );

    return (
        <dl className='SafetyReport__facts'>
            <dt>
                <FormattedMessage
                    id='safety.report.id'
                    defaultMessage='Report ID'
                />
            </dt>
            <dd>{report.id}</dd>
            <dt>
                <FormattedMessage
                    id='safety.report.created'
                    defaultMessage='Received at'
                />
            </dt>
            <dd>{timestamp(report.create_at)}</dd>
            <dt>
                <FormattedMessage
                    id='safety.report.status'
                    defaultMessage='Status'
                />
            </dt>
            <dd><FormattedMessage {...statuses[report.status]}/></dd>
            <dt>
                <FormattedMessage
                    id='safety.report.first_response'
                    defaultMessage='First staff response'
                />
            </dt>
            <dd>
                {report.first_response_at ? timestamp(report.first_response_at) : (
                    <FormattedMessage
                        id='safety.report.awaiting_response'
                        defaultMessage='Awaiting staff response'
                    />
                )}
            </dd>
            {report.closed_at > 0 && (
                <>
                    <dt>
                        <FormattedMessage
                            id='safety.report.closed'
                            defaultMessage='Closed at'
                        />
                    </dt>
                    <dd>{timestamp(report.closed_at)}</dd>
                    <dt>
                        <FormattedMessage
                            id='safety.report.outcome'
                            defaultMessage='Outcome'
                        />
                    </dt>
                    <dd><FormattedMessage {...outcomes[report.outcome]}/></dd>
                </>
            )}
            {report.result && (
                <>
                    <dt>
                        <FormattedMessage
                            id='safety.report.public_result'
                            defaultMessage='Response to reporter'
                        />
                    </dt>
                    <dd>{report.result}</dd>
                </>
            )}
        </dl>
    );
}
