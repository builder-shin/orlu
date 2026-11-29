// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {type JSX} from 'react';
import {Modal} from 'react-bootstrap';
import {useDispatch, useSelector} from 'react-redux';

import {closeModal} from 'actions/views/modals';
import {isModalOpen} from 'selectors/views/modals';

import IconMessage from 'components/purchase_modal/icon_message';
import FullScreenModal from 'components/widgets/modals/full_screen_modal';

import type {GlobalState} from 'types/store';

import './result_modal.scss';

type Props = {
    type?: string;
    onHide?: () => void;
    icon: JSX.Element;
    title: JSX.Element;
    subtitle: JSX.Element;
    primaryButtonText: JSX.Element;
    primaryButtonHandler: () => void;
    identifier: string;
    resultType: string;
    ignoreExit: boolean;
};

export default function ResultModal({type, icon, title, subtitle, primaryButtonText, primaryButtonHandler, identifier, resultType, ignoreExit, onHide}: Props) {
    const dispatch = useDispatch();

    const isResultModalOpen = useSelector((state: GlobalState) =>
        isModalOpen(state, identifier),
    );

    const handleHide = () => {
        dispatch(closeModal(identifier));
        onHide?.();
    };

    const modalType = `delete-workspace-result_modal__${resultType}`;
    if (type === 'small') {
        return (
            <Modal
                className='ResultModal__small'
                show={isResultModalOpen}
                onHide={handleHide}
            >
                <Modal.Header closeButton={true}/>
                <div className={modalType}>
                    <IconMessage
                        formattedTitle={title}
                        formattedSubtitle={subtitle}
                        error={false}
                        icon={icon}
                        formattedButtonText={primaryButtonText}
                        buttonHandler={primaryButtonHandler}
                        className={'success'}
                    />
                </div>
            </Modal>
        );
    }

    return (
        <FullScreenModal
            show={isResultModalOpen}
            onClose={handleHide}
            ignoreExit={ignoreExit}
        >
            <div className={modalType}>
                <IconMessage
                    formattedTitle={title}
                    formattedSubtitle={subtitle}
                    error={false}
                    icon={icon}
                    formattedButtonText={primaryButtonText}
                    buttonHandler={primaryButtonHandler}
                    className={'success'}
                />
            </div>
        </FullScreenModal>
    );
}
