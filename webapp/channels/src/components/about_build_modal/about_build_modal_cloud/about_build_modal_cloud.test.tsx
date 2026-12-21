// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext, screen} from 'tests/react_testing_utils';

import AboutBuildModalCloud from './about_build_modal_cloud';

// okrbest: the About title names O'talk (specs/035-otalk-rebrand-assets).
describe('components/AboutBuildModalCloud', () => {
    test('titles the modal with the O\'talk brand', () => {
        renderWithContext(
            <AboutBuildModalCloud
                onExited={jest.fn()}
                doHide={jest.fn()}
                show={true}
                config={{SiteName: "O'talk", BuildNumber: '1', Version: '1', BuildHash: 'abc'}}
                license={{Company: 'OKR Best Inc.'}}
            />,
            {entities: {cloud: {}}},
        );

        expect(screen.getByRole('heading', {level: 3})).toHaveTextContent("O'talk Cloud");
    });
});
