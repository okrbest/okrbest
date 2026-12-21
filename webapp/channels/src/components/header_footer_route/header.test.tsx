// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext, screen} from 'tests/react_testing_utils';

import Header from './header';

// okrbest: the login header shows the O'talk wordmark for the default site name and never the
// upstream edition badge (specs/035-otalk-rebrand-assets, research R6).
describe('components/header_footer_route/Header', () => {
    const stateWith = (siteName: string) => ({
        entities: {
            general: {
                config: {SiteName: siteName},
                license: {IsLicensed: 'false'},
            },
        },
    });

    test.each(["O'talk", ''])('draws the wordmark for the site name %j', (siteName) => {
        renderWithContext(<Header/>, stateWith(siteName));

        const links = screen.getAllByTestId('header-logo-link');
        expect(links).toHaveLength(1);
        expect(links[0].querySelector('svg')).not.toBeNull();
    });

    test.each(["O'talk", ''])('does not draw the upstream edition badge for the site name %j', (siteName) => {
        renderWithContext(<Header/>, stateWith(siteName));

        expect(screen.queryByText('TEAM EDITION')).not.toBeInTheDocument();
        expect(screen.queryByText('ENTRY EDITION')).not.toBeInTheDocument();
    });

    test('names the wordmark link after the brand', () => {
        renderWithContext(<Header/>, stateWith(''));

        expect(screen.getByTestId('header-logo-link')).toHaveAttribute('aria-label', "O'talk");
    });

    test('writes a custom site name as text', () => {
        renderWithContext(<Header/>, stateWith('테스트회사'));

        const link = screen.getByTestId('header-logo-link');
        expect(link).toHaveTextContent('테스트회사');
        expect(link.querySelector('svg')).toBeNull();
    });
});
