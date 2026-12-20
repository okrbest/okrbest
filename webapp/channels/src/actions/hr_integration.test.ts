// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {Client4} from 'mattermost-redux/client';

import {openHR} from 'actions/hr_integration';
import {openModal} from 'actions/views/modals';

import mockStore from 'tests/test_store';
import {ModalIdentifiers} from 'utils/constants';

jest.mock('actions/views/modals', () => ({
    openModal: jest.fn(() => ({type: 'MOCK_OPEN_MODAL'})),
    closeModal: jest.fn(() => ({type: 'MOCK_CLOSE_MODAL'})),
}));

describe('actions/hr_integration openHR', () => {
    let tab: {opener: unknown; location: {href: string}; close: jest.Mock};
    let openSpy: jest.SpyInstance;

    beforeEach(() => {
        jest.clearAllMocks();
        tab = {opener: window, location: {href: ''}, close: jest.fn()};
        openSpy = jest.spyOn(window, 'open').mockImplementation(() => tab as unknown as Window);
    });

    afterEach(() => {
        jest.restoreAllMocks();
    });

    function expectToast(message: string) {
        expect(openModal).toHaveBeenCalledWith(expect.objectContaining({
            modalId: ModalIdentifiers.INFO_TOAST,
            dialogProps: expect.objectContaining({content: expect.objectContaining({message})}),
        }));
    }

    test('빈 탭을 먼저 열고 opener 를 끊은 뒤 받은 주소로 보낸다', async () => {
        let openerWhenRequested: unknown = 'not-called';
        jest.spyOn(Client4, 'openHR').mockImplementation(async () => {
            openerWhenRequested = tab.opener;
            return {url: 'https://hr.example.com/org/login/messenger/enter#t=abc'};
        });

        const pending = mockStore({}).dispatch(openHR());

        // 누른 순간(첫 await 전)에 탭을 열어야 팝업 차단을 피한다.
        expect(openSpy).toHaveBeenCalledWith('', '_blank');
        expect(tab.opener).toBeNull();
        await pending;

        expect(openSpy).toHaveBeenCalledTimes(1);
        expect(openSpy).toHaveBeenCalledWith('', '_blank');
        expect(openerWhenRequested).toBeNull();
        expect(tab.location.href).toBe('https://hr.example.com/org/login/messenger/enter#t=abc');
        expect(tab.close).not.toHaveBeenCalled();
        expect(openModal).not.toHaveBeenCalled();
    });

    test('실패하면 연 탭을 닫고 알린다', async () => {
        jest.spyOn(Client4, 'openHR').mockRejectedValue(new Error('502'));

        await mockStore({}).dispatch(openHR());

        expect(tab.close).toHaveBeenCalled();
        expect(tab.location.href).toBe('');
        expectToast('Could not open HR. Try again later.');
    });

    test.each([
        ['주소가 없다', {}],
        ['주소가 빈 문자열', {url: ''}],
        ['주소가 문자열이 아니다', {url: 42}],
        ['javascript: 주소', {url: 'javascript:alert(1)'}], // eslint-disable-line no-script-url
        ['상대 주소', {url: '/org/login'}],
        ['파일 주소', {url: 'file:///etc/passwd'}],
    ])('받은 주소가 올바르지 않으면(%s) 탭을 닫고 알린다', async (_name, response) => {
        jest.spyOn(Client4, 'openHR').mockResolvedValue(response as {url: string});

        await mockStore({}).dispatch(openHR());

        expect(tab.close).toHaveBeenCalled();
        expect(tab.location.href).toBe('');
        expectToast('Could not open HR. Try again later.');
    });

    test('http 주소도 받는다(로컬 개발 인사)', async () => {
        jest.spyOn(Client4, 'openHR').mockResolvedValue({url: 'http://localhost:3000/org/login?mstate=abc'});

        await mockStore({}).dispatch(openHR());

        expect(tab.location.href).toBe('http://localhost:3000/org/login?mstate=abc');
        expect(tab.close).not.toHaveBeenCalled();
    });

    test('탭을 여는 중 예외가 나면 API 를 부르지 않고 알린다', async () => {
        openSpy.mockImplementation(() => {
            throw new Error('blocked');
        });
        const openHRSpy = jest.spyOn(Client4, 'openHR');

        await mockStore({}).dispatch(openHR());

        expect(openHRSpy).not.toHaveBeenCalled();
        expectToast('Could not open a new tab. Allow pop-ups for this site and try again.');
    });

    test('opener 를 끊지 못하면 탭을 닫고 API 를 부르지 않는다', async () => {
        Object.defineProperty(tab, 'opener', {
            get: () => window,
            set: () => {
                throw new Error('cross-origin');
            },
        });
        const openHRSpy = jest.spyOn(Client4, 'openHR');

        await mockStore({}).dispatch(openHR());

        expect(openHRSpy).not.toHaveBeenCalled();
        expect(tab.close).toHaveBeenCalled();
        expectToast('Could not open HR. Try again later.');
    });

    test('탭이 막히면 API 를 부르지 않고 알린다', async () => {
        openSpy.mockImplementation(() => null);
        const openHRSpy = jest.spyOn(Client4, 'openHR');

        await mockStore({}).dispatch(openHR());

        expect(openHRSpy).not.toHaveBeenCalled();
        expectToast('Could not open a new tab. Allow pop-ups for this site and try again.');
    });
});
