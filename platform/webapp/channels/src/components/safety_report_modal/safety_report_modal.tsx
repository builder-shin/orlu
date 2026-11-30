// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';
import {useDispatch} from 'react-redux';

import {GenericModal} from '@orlu/components';
import type {SafetyReport, SafetyReportReason} from '@orlu/types/safety';

import {createSafetyReport} from 'actions/safety_reports';

import {reasons, reportLabel} from 'components/safety_reports/messages';
import ReportStatus from 'components/safety_reports/report_status';

import 'components/safety_reports/safety_reports.scss';

export const SAFETY_REPORT_MODAL_ID = 'basic_safety_report_modal';

type Props = {
    postId: string;
    onExited: () => void;
};

export default function SafetyReportModal({postId, onExited}: Props) {
    const {formatMessage} = useIntl();
    const dispatch = useDispatch();
    const [reason, setReason] = useState<SafetyReportReason | ''>('');
    const [comment, setComment] = useState('');
    const [submitting, setSubmitting] = useState(false);
    const [error, setError] = useState('');
    const [receipt, setReceipt] = useState<SafetyReport>();
    const title = formatMessage(reportLabel);

    async function submit() {
        if (submitting || !reason || Array.from(comment).length > 2000) {
            return;
        }
        setSubmitting(true);
        setError('');
        const result = await dispatch(createSafetyReport({post_id: postId, reason, comment}));
        setSubmitting(false);
        if (result.data) {
            setReceipt(result.data);
        } else if (result.error?.server_error_id === 'app.safety.report.limit') {
            setError(formatMessage({id: 'safety.report.rate_limit', defaultMessage: 'Report limit reached. Try again later.'}));
        } else {
            setError(formatMessage({id: 'safety.report.submit_error', defaultMessage: 'Your report could not be submitted. Try again.'}));
        }
    }

    return (
        <GenericModal
            id='SafetyReportModal'
            compassDesign={true}
            ariaLabel={title}
            modalHeaderText={title}
            onExited={onExited}
            handleCancel={receipt ? undefined : onExited}
            handleConfirm={receipt ? onExited : submit}
            autoCloseOnConfirmButton={false}
            isConfirmDisabled={submitting || (!receipt && (!reason || Array.from(comment).length > 2000))}
            confirmButtonText={receipt ? formatMessage({id: 'safety.done', defaultMessage: 'Done'}) : formatMessage({id: 'safety.report.submit', defaultMessage: 'Submit report'})}
        >
            {receipt ? <ReportStatus report={receipt}/> : (
                <>
                    <p>
                        <FormattedMessage
                            id='safety.report.scope'
                            defaultMessage='The operator can review the reported message and its attachments.'
                        />
                    </p>
                    <p>
                        <FormattedMessage
                            id='safety.report.response_goal'
                            defaultMessage='The operator aims to respond within 3 business days.'
                        />
                    </p>
                    <div className='form-group'>
                        <label htmlFor='SafetyReportReason'>
                            <FormattedMessage
                                id='safety.report.reason'
                                defaultMessage='Reason'
                            />
                        </label>
                        <select
                            className='form-control'
                            id='SafetyReportReason'
                            value={reason}
                            onChange={(event) => setReason(event.target.value as SafetyReportReason)}
                            disabled={submitting}
                        >
                            <option value=''>{formatMessage({id: 'safety.report.choose_reason', defaultMessage: 'Select a reason'})}</option>
                            {(Object.keys(reasons) as SafetyReportReason[]).map((value) => (
                                <option
                                    key={value}
                                    value={value}
                                >{formatMessage(reasons[value])}</option>
                            ))}
                        </select>
                    </div>
                    <div className='form-group'>
                        <label htmlFor='SafetyReportComment'>
                            <FormattedMessage
                                id='safety.report.comment'
                                defaultMessage='Additional details (optional)'
                            />
                        </label>
                        <textarea
                            className='form-control'
                            id='SafetyReportComment'
                            value={comment}
                            onChange={(event) => setComment(event.target.value)}
                            rows={3}
                            disabled={submitting}
                        />
                        {Array.from(comment).length > 2000 && (
                            <p role='alert'>
                                <FormattedMessage
                                    id='safety.report.comment_length'
                                    defaultMessage='Use 2,000 characters or fewer.'
                                />
                            </p>
                        )}
                    </div>
                    {error && <p role='alert'>{error}</p>}
                </>
            )}
        </GenericModal>
    );
}
