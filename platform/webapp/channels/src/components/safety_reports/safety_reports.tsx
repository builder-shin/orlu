// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useEffect, useState} from 'react';
import {defineMessages, FormattedDate, FormattedMessage, useIntl} from 'react-intl';
import {useDispatch, useSelector} from 'react-redux';

import {Button} from '@orlu/compass-ui/components/button';
import type {SafetyReport, SafetyReportDetail, SafetyReviewAction} from '@orlu/types/safety';

import {isBasicSafetyEnabled} from '@orlu/redux/selectors/entities/user_blocks';
import {getCurrentUserId, isCurrentUserSystemAdmin} from '@orlu/redux/selectors/entities/users';

import {getMySafetyReports, getSafetyReportFile, getSafetyReportForReview, getSafetyReportsForReview, reviewSafetyReport} from 'actions/safety_reports';

import {loadError, reasons, retryLabel, statuses} from './messages';
import ReportStatus from './report_status';

import './safety_reports.scss';

const PAGE_SIZE = 20;
const actions = defineMessages({
    review: {id: 'safety.review.review', defaultMessage: 'Mark under review'},
    hide_post: {id: 'safety.review.hide', defaultMessage: 'Hide reported message'},
    suspend_user: {id: 'safety.review.suspend', defaultMessage: 'Suspend reported account'},
    close_no_action: {id: 'safety.review.close', defaultMessage: 'Close without action'},
});
const sourceStates = defineMessages({
    current: {id: 'safety.review.source_current', defaultMessage: 'Current version matches the report'},
    edited: {id: 'safety.review.source_edited', defaultMessage: 'Edited since the report'},
    deleted: {id: 'safety.review.source_deleted', defaultMessage: 'The reported message has been deleted or is no longer available'},
});

function Timestamp({value}: {value: number}) {
    return (
        <FormattedDate
            value={value}
            year='numeric'
            month='short'
            day='numeric'
            hour='numeric'
            minute='2-digit'
        />
    );
}

function ReviewDetail({reportId, onReview}: {reportId: string; onReview: () => void}) {
    const dispatch = useDispatch();
    const {formatMessage} = useIntl();
    const [detail, setDetail] = useState<SafetyReportDetail>();
    const [loadFailed, setLoadFailed] = useState(false);
    const [revision, setRevision] = useState(0);
    const [action, setAction] = useState<SafetyReviewAction | ''>('');
    const [publicResult, setPublicResult] = useState('');
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');

    useEffect(() => {
        let current = true;
        dispatch(getSafetyReportForReview(reportId)).then(({data}) => {
            if (current) {
                setDetail(data);
                setLoadFailed(!data);
            }
        });
        return () => {
            current = false;
        };
    }, [dispatch, reportId, revision]);

    async function apply() {
        if (!action || busy || Array.from(publicResult).length > 500) {
            return;
        }
        setBusy(true);
        setError('');
        const {data} = await dispatch(reviewSafetyReport(reportId, {action, result: publicResult}));
        setBusy(false);
        if (data) {
            setAction('');
            setPublicResult('');
            onReview();
        } else {
            setError(formatMessage({id: 'safety.review.error', defaultMessage: 'The action could not be completed. Check the latest report status or try again.'}));
        }
        setDetail(undefined);
        setRevision((value) => value + 1);
    }

    async function download(file: {id: string; name: string}) {
        setError('');
        const {data} = await dispatch(getSafetyReportFile(reportId, file.id));
        if (!data) {
            setError(formatMessage({id: 'safety.review.download_error', defaultMessage: 'The reported attachment could not be downloaded.'}));
            return;
        }
        const href = URL.createObjectURL(data);
        const link = document.createElement('a');
        link.href = href;
        link.download = file.name;
        link.click();
        window.setTimeout(() => URL.revokeObjectURL(href), 1000);
    }

    return (
        <section>
            {error && <p role='alert'>{error}</p>}
            {loadFailed && (
                <>
                    <p role='alert'><FormattedMessage {...loadError}/></p>
                    <Button
                        onClick={() => {
                            setLoadFailed(false);
                            setRevision((value) => value + 1);
                        }}
                    >
                        {formatMessage(retryLabel)}
                    </Button>
                </>
            )}
            {!detail && !loadFailed && (
                <p role='status'>
                    <FormattedMessage
                        id='safety.loading'
                        defaultMessage='Loading…'
                    />
                </p>
            )}
            {detail && (
                <>
                    <ReportStatus report={detail}/>
                    <h3><FormattedMessage {...reasons[detail.reason]}/></h3>
                    {detail.comment && <p className='SafetyReport__text'>{detail.comment}</p>}
                    <h3>
                        <FormattedMessage
                            id='safety.review.source'
                            defaultMessage='Reported message'
                        />
                    </h3>
                    <p><FormattedMessage {...sourceStates[detail.source.state]}/></p>
                    <dl className='SafetyReport__facts'>
                        {detail.reported_update_at > 0 && (
                            <>
                                <dt>
                                    <FormattedMessage
                                        id='safety.review.reported_version'
                                        defaultMessage='Version at reporting'
                                    />
                                </dt>
                                <dd><Timestamp value={detail.reported_update_at}/></dd>
                            </>
                        )}
                        {Boolean(detail.source.update_at) && (
                            <>
                                <dt>
                                    <FormattedMessage
                                        id='safety.review.current_version'
                                        defaultMessage='Current version'
                                    />
                                </dt>
                                <dd><Timestamp value={detail.source.update_at!}/></dd>
                            </>
                        )}
                    </dl>
                    {detail.source.message && <p className='SafetyReport__text'>{detail.source.message}</p>}
                    {Boolean(detail.source.files?.length) && (
                        <ul>
                            {detail.source.files?.map((file) => (
                                <li key={file.id}>
                                    <Button onClick={() => download(file)}>
                                        <FormattedMessage
                                            id='safety.review.download'
                                            defaultMessage='Download {name}'
                                            values={{name: file.name}}
                                        />
                                    </Button>
                                </li>
                            ))}
                        </ul>
                    )}
                    {detail.closed_at === 0 && (
                        <>
                            <div className='form-group'>
                                <label htmlFor='SafetyReviewAction'>
                                    <FormattedMessage
                                        id='safety.review.action'
                                        defaultMessage='Review action'
                                    />
                                </label>
                                <select
                                    id='SafetyReviewAction'
                                    className='form-control'
                                    value={action}
                                    onChange={(event) => setAction(event.target.value as SafetyReviewAction)}
                                >
                                    <option value=''>{formatMessage({id: 'safety.review.choose_action', defaultMessage: 'Select an action'})}</option>
                                    {Object.entries(actions).map(([name, label]) => (
                                        <option
                                            key={name}
                                            value={name}
                                            disabled={(name === 'suspend_user' && !detail.target_id) || (name === 'hide_post' && !detail.post_id)}
                                        >
                                            {formatMessage(label)}
                                        </option>
                                    ))}
                                </select>
                            </div>
                            <div className='form-group'>
                                <label htmlFor='SafetyReviewResult'>
                                    <FormattedMessage
                                        id='safety.review.result'
                                        defaultMessage='Response visible to the reporter (optional)'
                                    />
                                </label>
                                <textarea
                                    id='SafetyReviewResult'
                                    className='form-control'
                                    onChange={(event) => setPublicResult(event.target.value)}
                                    value={publicResult}
                                    rows={3}
                                />
                                {Array.from(publicResult).length > 500 && (
                                    <p role='alert'>
                                        <FormattedMessage
                                            id='safety.review.result_length'
                                            defaultMessage='Use 500 characters or fewer.'
                                        />
                                    </p>
                                )}
                            </div>
                            <Button
                                disabled={!action || busy || Array.from(publicResult).length > 500}
                                onClick={apply}
                            >
                                <FormattedMessage
                                    id='safety.review.apply'
                                    defaultMessage='Apply action'
                                />
                            </Button>
                        </>
                    )}
                </>
            )}
        </section>
    );
}

export function ReportList({review = false}: {review?: boolean}) {
    const dispatch = useDispatch();
    const [reports, setReports] = useState<SafetyReport[]>();
    const [page, setPage] = useState(0);
    const [failed, setFailed] = useState(false);
    const [selectedId, setSelectedId] = useState('');
    const [revision, setRevision] = useState(0);
    const refresh = () => {
        setFailed(false);
        setRevision((value) => value + 1);
    };

    useEffect(() => {
        let current = true;
        dispatch(review ? getSafetyReportsForReview(page, PAGE_SIZE) : getMySafetyReports(page, PAGE_SIZE)).then(({data}) => {
            if (current) {
                setReports(data);
                setFailed(!data);
            }
        });
        return () => {
            current = false;
        };
    }, [dispatch, page, revision, review]);

    function changePage(nextPage: number) {
        setReports(undefined);
        setSelectedId('');
        setPage(nextPage);
    }

    return (
        <section className='SafetyReports'>
            {failed && (
                <>
                    <p role='alert'><FormattedMessage {...loadError}/></p>
                    <Button onClick={refresh}><FormattedMessage {...retryLabel}/></Button>
                </>
            )}
            {!failed && !reports && (
                <p role='status'>
                    <FormattedMessage
                        id='safety.loading'
                        defaultMessage='Loading…'
                    />
                </p>
            )}
            {reports?.length === 0 && (
                <p>
                    <FormattedMessage
                        id='safety.reports.empty'
                        defaultMessage='No reports found.'
                    />
                </p>
            )}
            {reports?.map((report) => (
                <article key={report.id}>
                    {review ? (
                        <Button
                            aria-expanded={selectedId === report.id}
                            onClick={() => setSelectedId(selectedId === report.id ? '' : report.id)}
                        >
                            <FormattedMessage {...reasons[report.reason]}/>
                            {' · '}
                            <FormattedMessage {...statuses[report.status]}/>
                            {' · '}
                            <Timestamp value={report.create_at}/>
                        </Button>
                    ) : (
                        <>
                            <h4><FormattedMessage {...reasons[report.reason]}/></h4>
                            <ReportStatus report={report}/>
                        </>
                    )}
                    {review && selectedId === report.id && (
                        <ReviewDetail
                            reportId={report.id}
                            onReview={refresh}
                        />
                    )}
                </article>
            ))}
            <div className='SafetyReports__navigation'>
                {page > 0 && (
                    <Button
                        disabled={!reports && !failed}
                        onClick={() => changePage(page - 1)}
                    >
                        <FormattedMessage
                            id='safety.reports.previous'
                            defaultMessage='Previous page'
                        />
                    </Button>
                )}
                {reports?.length === PAGE_SIZE && (
                    <Button onClick={() => changePage(page + 1)}>
                        <FormattedMessage
                            id='safety.reports.next'
                            defaultMessage='Next page'
                        />
                    </Button>
                )}
            </div>
        </section>
    );
}

export default function SafetyReports() {
    const enabled = useSelector(isBasicSafetyEnabled);
    const isSystemAdmin = useSelector(isCurrentUserSystemAdmin);
    const userId = useSelector(getCurrentUserId);
    if (!enabled || !isSystemAdmin || !userId) {
        return null;
    }
    return (
        <div className='wrapper--fixed'>
            <h2>
                <FormattedMessage
                    id='safety.reports.admin_title'
                    defaultMessage='Safety reports'
                />
            </h2>
            <p>
                <FormattedMessage
                    id='safety.reports.operator'
                    defaultMessage='Operator: Shin Junwon (sjw@beginbuddy.com). First response within 3 business days. Closed reports are retained for 30 days.'
                />
            </p>
            <ReportList
                key={userId}
                review={true}
            />
        </div>
    );
}
