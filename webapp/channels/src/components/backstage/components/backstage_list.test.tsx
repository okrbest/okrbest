// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import type {JSX} from 'react';

import {renderWithContext, screen} from 'tests/react_testing_utils';

import BackstageList from './backstage_list';

describe('components/backstage/components/BackstageList', () => {
    const baseProps = {
        header: 'Things',
        loading: false,
        children: [] as JSX.Element[],
        emptyText: 'No things yet',
    };

    describe('footer', () => {
        const Item = ({name}: {name: string}) => <div>{name}</div>;
        const items = [
            <Item
                key='1'
                name='Thing 1'
            />,
            <Item
                key='2'
                name='Thing 2'
            />,
        ];

        it('shows the item count in the footer by default', () => {
            renderWithContext(
                <BackstageList {...baseProps}>
                    {items}
                </BackstageList>,
            );

            expect(screen.getByText('1 - 2 of 2')).toBeInTheDocument();
            expect(screen.getByRole('button', {name: 'Next'})).toBeInTheDocument();
        });

        it('leaves out the footer when hideFooter is set', () => {
            renderWithContext(
                <BackstageList
                    {...baseProps}
                    hideFooter={true}
                >
                    {items}
                </BackstageList>,
            );

            expect(screen.getByText('Thing 1')).toBeInTheDocument();
            expect(screen.queryByText('1 - 2 of 2')).not.toBeInTheDocument();
            expect(screen.queryByRole('button', {name: 'Next'})).not.toBeInTheDocument();
        });
    });
});
