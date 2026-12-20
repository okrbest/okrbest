// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useCallback} from 'react';
import {FormattedMessage} from 'react-intl';
import {useDispatch} from 'react-redux';

import {AccountMultipleOutlineIcon} from '@mattermost/compass-icons/components';

import {openHR} from 'actions/hr_integration';

// 레일의 「인사」 버튼 — 제품 버튼(rail_product_button)과 같은 모양이지만, 화면을 옮기지 않고
// 인사 시스템을 새 탭으로 여는 동작이라 링크가 아니라 버튼이다. 활성 표시는 없다.
export default function RailHRButton() {
    const dispatch = useDispatch();
    const handleClick = useCallback(() => {
        dispatch(openHR());
    }, [dispatch]);

    return (
        <button
            id='railProduct-hr'
            type='button'
            className='rail-product-button'
            onClick={handleClick}
        >
            <span
                className='rail-product-button__icon'
                aria-hidden='true'
            >
                <AccountMultipleOutlineIcon size={20}/>
            </span>
            <span className='rail-product-button__label'>
                <FormattedMessage
                    id='hr_integration.menu'
                    defaultMessage='HR'
                    description='Menu label that opens the human resources (HR) system in a new tab, with automatic sign-in.'
                />
            </span>
        </button>
    );
}
