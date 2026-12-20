// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {RESOURCE_KEYS} from 'mattermost-redux/constants/permissions_sysconsole';

import AdminDefinition from './admin_definition';
import type {AdminDefinitionSetting, AdminDefinitionSubSection, ConsoleAccess} from './types';

type Check = (config: object, state: object, license: undefined, enterpriseReady: boolean, consoleAccess: ConsoleAccess, cloud?: undefined, isSystemAdmin?: boolean) => boolean;

function settingsOf(subsection: AdminDefinitionSubSection): AdminDefinitionSetting[] {
    const schema = subsection.schema;

    return schema && 'settings' in schema && schema.settings ? schema.settings : [];
}

const corsRead: ConsoleAccess = {read: {[RESOURCE_KEYS.INTEGRATIONS.CORS]: true}, write: {}};
const corsWrite: ConsoleAccess = {read: {[RESOURCE_KEYS.INTEGRATIONS.CORS]: true}, write: {[RESOURCE_KEYS.INTEGRATIONS.CORS]: true}};

describe('AdminDefinition - 인사 연동', () => {
    const section = () => (AdminDefinition.integrations.subsections as Record<string, AdminDefinitionSubSection>).hr_integration;

    test('통합 아래 integrations/hr_integration 화면이 있다', () => {
        expect(section()).toBeDefined();
        expect(section().url).toBe('integrations/hr_integration');
        expect(section().title).toBeDefined();
    });

    test('CORS 읽기 권한이 없으면 숨긴다', () => {
        const isHidden = section().isHidden as Check;
        expect(isHidden({}, {}, undefined, true, {read: {}, write: {}})).toBe(true);
        expect(isHidden({}, {}, undefined, true, corsRead)).toBe(false);
    });

    test('사용 여부(bool)와 인사 주소(text)를 보인다', () => {
        const keys = settingsOf(section()).map((s) => [s.key, s.type]);
        expect(keys).toEqual([
            ['HRIntegrationSettings.Enable', 'bool'],
            ['HRIntegrationSettings.SiteURL', 'text'],
        ]);
    });

    test('시스템 관리자이면서 CORS 쓰기 권한이 있을 때만 바꿀 수 있다', () => {
        for (const setting of settingsOf(section())) {
            const isDisabled = setting.isDisabled as Check;
            expect(isDisabled({}, {}, undefined, true, corsWrite, undefined, true)).toBe(false);
            expect(isDisabled({}, {}, undefined, true, corsWrite, undefined, false)).toBe(true);
            expect(isDisabled({}, {}, undefined, true, corsRead, undefined, true)).toBe(true);
        }
    });
});
