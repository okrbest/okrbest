// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {AlertCircleOutlineIcon} from '@mattermost/compass-icons/components';

import {Client4} from 'mattermost-redux/client';

import {closeModal, openModal} from 'actions/views/modals';

import InfoToast from 'components/info_toast/info_toast';

import {ModalIdentifiers} from 'utils/constants';
import {getIntl} from 'utils/i18n';

import type {ThunkActionFunc} from 'types/store';

function showHRError(message: string): ThunkActionFunc<void> {
    return (dispatch) => {
        dispatch(openModal({
            modalId: ModalIdentifiers.INFO_TOAST,
            dialogType: InfoToast,
            dialogProps: {
                content: {
                    icon: React.createElement(AlertCircleOutlineIcon, {size: 18}),
                    message,
                },
                position: 'bottom-center',
                onExited: () => {
                    dispatch(closeModal(ModalIdentifiers.INFO_TOAST));
                },
            },
        }));
    };
}

// hrAddress 는 「열기」 응답에서 탭에 넣을 주소를 꺼낸다. 빈 탭은 메신저와 같은 원점이므로
// http · https 절대 주소만 받는다(javascript: · data: · 상대 주소는 거절). 운영 주소가 https 인지는
// 서버 설정 검사가 지킨다 — 같은 규칙을 여기 두지 않는다.
function hrAddress(response: unknown): string {
    const url = (response as {url?: unknown} | null)?.url;
    if (typeof url !== 'string' || !['https:', 'http:'].includes(new URL(url).protocol)) {
        throw new Error('invalid HR address');
    }
    return url;
}

// openHR 은 인사 시스템을 새 탭으로 연다. 누른 순간에 빈 탭을 먼저 열어야 팝업 차단을 피한다.
// 탭의 opener 를 끊어 인사 화면이 메신저 창을 건드리지 못하게 한 뒤, 서버가 준 주소로 보낸다.
// 실패하면(받은 주소가 http · https 절대 주소가 아닐 때 포함) 연 탭을 닫고 알린다. 주소에는 입장권 · state 가 실리므로 저장하거나 기록하지 않는다.
export function openHR(): ThunkActionFunc<Promise<void>> {
    return async (dispatch) => {
        const intl = getIntl();
        let tab: Window | null = null;
        try {
            tab = window.open('', '_blank');
        } catch {
            // 막힌 것과 같게 다룬다.
        }
        if (!tab) {
            dispatch(showHRError(intl.formatMessage({
                id: 'hr_integration.open.blocked',
                defaultMessage: 'Could not open a new tab. Allow pop-ups for this site and try again.',
                description: 'Toast shown when the browser blocked the new tab that opens the HR system from the HR menu.',
            })));
            return;
        }
        try {
            // opener 를 끊지 못하면 인사 화면이 메신저 창을 건드릴 수 있으므로 요청하지 않는다.
            tab.opener = null;
            tab.location.href = hrAddress(await Client4.openHR());
        } catch {
            tab.close();
            dispatch(showHRError(intl.formatMessage({
                id: 'hr_integration.open.failed',
                defaultMessage: 'Could not open HR. Try again later.',
                description: 'Toast shown when the messenger could not get the address to open the HR system. HR is the human resources system menu.',
            })));
        }
    };
}
