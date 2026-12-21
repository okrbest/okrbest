// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import type {CSSProperties} from 'react';
import {useIntl} from 'react-intl';

export default function MattermostLogo(props: React.HTMLAttributes<HTMLSpanElement>) {
    const {formatMessage} = useIntl();
    return (
        <span {...props}>
            {/* okrbest: O'talk mark, from branding/otalk/icon.svg (specs/035-otalk-rebrand-assets). */}
            <svg
                version='1.1'
                x='0px'
                y='0px'
                viewBox='0 0 120 120'
                role='img'
                aria-label={formatMessage({id: 'generic_icons.mattermost', defaultMessage: 'Mattermost Logo'})}
            >
                <path
                    style={style}
                    d='M60 0a60 60 0 1 0 0 120a60 60 0 1 0 0-120ZM60 20.4a39.6 39.6 0 1 1 0 79.2a39.6 39.6 0 1 1 0-79.2ZM60 39.18a20.82 20.82 0 1 0 0 41.64a20.82 20.82 0 1 0 0 -41.64Z'
                />
            </svg>
        </span>
    );
}

const style: CSSProperties = {
    fillRule: 'evenodd',
    clipRule: 'evenodd',
};
