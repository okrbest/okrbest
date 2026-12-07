// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {Browser, Page} from '@playwright/test';
import {test as base} from '@playwright/test';
import type {AxeResults} from 'axe-core';
import {AxeBuilder} from '@axe-core/playwright';

import {TestBrowser} from './browser_context';
import {
    ensureLicense,
    ensurePluginsLoaded,
    ensureServerDeployment,
    shouldHaveCallsEnabled,
    shouldHaveFeatureFlag,
    shouldRunInLinux,
    skipIfNoLicense,
} from './flag';
import {getBlobFromAsset, getFileFromAsset} from './file';
import {
    configureAIBridgeMock,
    createKeycloakUser,
    createLdapGroup,
    createLdapGroup,
    createLdapUser,
    createMockAIAgent,
    createNewUserProfile,
    createNewTeam,
    createRandomChannel,
    createRandomPost,
    createRandomTeam,
    createRandomUser,
    createUserWithAttributes,
    deleteKeycloakUser,
    deleteLdapUser,
    disableMfa,
    enableAIBridgeTestMode,
    ensureChannelIntroActions,
    enableUserMfa,
    listMinioObjectKeys,
    ensureMinio,
    ensureAzurite,
    listAzuriteBlobNames,
    ensureLocalFile,
    ensurePostgresSearch,
    ensureFeatureFlag,
    generateLdapUser,
    getAIBridgeMock,
    getAdminClient,
    initSetup,
    isOutsideRemoteUserHour,
    ldapServerConfig,
    linkLdapGroupToChannel,
    ensureOpenldap,
    makeClient,
    mergeWithOnPremServerConfig,
    recapCompletion,
    resetAIBridgeMock,
    rewriteCompletion,
    installAndEnablePlugin,
    isPluginActive,
    samlServerConfig,
    ensureKeycloak,
    generateKeycloakUser,
    setDefaultOnboardingPreferences,
    suspendKeycloakUser,
    keycloakSamlDescriptorUrl,
    openidServerConfig,
    ensureKeycloakOpenId,
    ensureServerEnv,
    ensureSiteUrl,
    elasticsearchServerConfig,
    opensearchServerConfig,
    ensureElasticsearch,
    ensureOpensearch,
    runMmctl,
    ensureMmctl,
    updateLdapUser,
} from './server';
import {
    toBeFocusedWithFocusVisible,
    hideDynamicChannelsContent,
    waitForAnimationEnd,
    waitUntil,
    logFocusedElement,
} from './test_action';
import {pages} from './ui/pages';
import {matchSnapshot} from './visual';
import {
    clearCapturedNotifications,
    clickNotification,
    closeWebsockets,
    connectWebsockets,
    mockWebsockets,
    stubNotification,
    waitForNotification,
} from './mock_browser_api';
import {duration, getRandomId, newTestPassword, simpleEmailRe, wait} from './util';

export {expect} from '@playwright/test';

export type ExtendedFixtures = {
    axe: AxeBuilderExtended;
    pw: PlaywrightExtended;
};

type AxeBuilderOptions = {
    disableColorContrast?: boolean;
    disableLinkInTextBlock?: boolean;
};

export const test = base.extend<ExtendedFixtures>({
    axe: async ({}, use) => {
        const ab = new AxeBuilderExtended();
        await use(ab);
    },
    pw: async ({browser, page, isMobile}, use) => {
        const pw = new PlaywrightExtended(browser, page, isMobile);
        await use(pw);
        await pw.testBrowser.close();
    },
});

export class PlaywrightExtended {
    // ./browser_context
    readonly testBrowser;

    // ./flag
    readonly shouldHaveCallsEnabled;
    readonly shouldHaveFeatureFlag;
    readonly shouldRunInLinux;
    readonly ensureLicense;
    readonly ensureServerDeployment;
    readonly skipIfNoLicense;

    // ./file
    readonly getBlobFromAsset;
    readonly getFileFromAsset;

    // ./server
    readonly ensureChannelIntroActions;
    readonly ensurePluginsLoaded;
    readonly getAdminClient;
    readonly mergeWithOnPremServerConfig;
    readonly initSetup;
    readonly enableAIBridgeTestMode;
    readonly configureAIBridgeMock;
    readonly getAIBridgeMock;
    readonly resetAIBridgeMock;
    readonly createMockAIAgent;
    readonly rewriteCompletion;
    readonly recapCompletion;
    readonly installAndEnablePlugin;
    readonly isPluginActive;

    // ./server/openldap, ./server/keycloak, ./server/elasticsearch, ./server/opensearch, ./server/minio
    readonly generateLdapUser;
    readonly createLdapGroup;
    readonly createLdapUser;
    readonly updateLdapUser;
    readonly deleteLdapUser;
    readonly ldapServerConfig;
    readonly linkLdapGroupToChannel;
    readonly ensureOpenldap;
    readonly createKeycloakUser;
    readonly deleteKeycloakUser;
    readonly samlServerConfig;
    readonly ensureKeycloak;
    readonly generateKeycloakUser;
    readonly suspendKeycloakUser;
    readonly keycloakSamlDescriptorUrl;
    readonly openidServerConfig;
    readonly ensureKeycloakOpenId;
    readonly enableUserMfa;
    readonly disableMfa;
    readonly ensureServerEnv;
    readonly ensureSiteUrl;
    readonly elasticsearchServerConfig;
    readonly opensearchServerConfig;
    readonly ensureElasticsearch;
    readonly ensureOpensearch;
    readonly listMinioObjectKeys;
    readonly ensureMinio;
    readonly ensureAzurite;
    readonly ensureLocalFile;
    readonly ensurePostgresSearch;
    readonly ensureFeatureFlag;
    readonly listAzuriteBlobNames;
    readonly runMmctl;
    readonly ensureMmctl;

    // ./test_action
    readonly toBeFocusedWithFocusVisible;
    readonly hideDynamicChannelsContent;
    readonly waitForAnimationEnd;
    readonly waitUntil;
    readonly logFocusedElement;

    // ./mock_browser_api
    readonly stubNotification;
    readonly clearCapturedNotifications;
    readonly waitForNotification;
    readonly clickNotification;
    readonly mockWebsockets;
    readonly connectWebsockets;
    readonly closeWebsockets;

    // ./server
    readonly createNewUserProfile;
    readonly createNewTeam;
    readonly isOutsideRemoteUserHour;
    readonly makeClient;
    readonly setDefaultOnboardingPreferences;

    // ./visual
    readonly matchSnapshot;

    // ./util
    readonly duration;
    readonly newTestPassword;
    readonly simpleEmailRe;
    readonly wait;

    // random
    readonly random;

    // unauthenticated page
    readonly loginPage;
    readonly landingLoginPage;
    readonly signupPage;
    readonly selectTeamPage;
    readonly verifyEmailPage;
    readonly mfaSetupPage;
    readonly resetPasswordPage;
    readonly keycloakLoginPage;
    readonly errorPage;
    readonly emailToOAuthPage;
    readonly oauthToEmailPage;
    readonly emailToLdapPage;
    readonly ldapToEmailPage;

    // Same default page as above, post-login, for specs that authenticate it directly.
    readonly channelsPage;

    readonly hasSeenLandingPage;

    constructor(browser: Browser, page: Page, isMobile: boolean) {
        // ./browser_context
        this.testBrowser = new TestBrowser(browser);

        // ./flag
        this.shouldHaveCallsEnabled = shouldHaveCallsEnabled;
        this.shouldHaveFeatureFlag = shouldHaveFeatureFlag;
        this.shouldRunInLinux = shouldRunInLinux;
        this.ensureLicense = ensureLicense;
        this.ensureServerDeployment = ensureServerDeployment;
        this.skipIfNoLicense = skipIfNoLicense;

        // ./file
        this.getBlobFromAsset = getBlobFromAsset;
        this.getFileFromAsset = getFileFromAsset;

        // ./server
        this.ensureChannelIntroActions = ensureChannelIntroActions;
        this.ensurePluginsLoaded = ensurePluginsLoaded;
        this.initSetup = initSetup;
        this.getAdminClient = getAdminClient;
        this.mergeWithOnPremServerConfig = mergeWithOnPremServerConfig;
        this.enableAIBridgeTestMode = enableAIBridgeTestMode;
        this.configureAIBridgeMock = configureAIBridgeMock;
        this.getAIBridgeMock = getAIBridgeMock;
        this.resetAIBridgeMock = resetAIBridgeMock;
        this.createMockAIAgent = createMockAIAgent;
        this.rewriteCompletion = rewriteCompletion;
        this.recapCompletion = recapCompletion;
        this.isOutsideRemoteUserHour = isOutsideRemoteUserHour;
        this.installAndEnablePlugin = installAndEnablePlugin;
        this.isPluginActive = isPluginActive;

        // ./server/openldap, ./server/keycloak, ./server/elasticsearch, ./server/opensearch, ./server/minio
        this.generateLdapUser = generateLdapUser;
        this.createLdapGroup = createLdapGroup;
        this.createLdapUser = createLdapUser;
        this.updateLdapUser = updateLdapUser;
        this.deleteLdapUser = deleteLdapUser;
        this.ldapServerConfig = ldapServerConfig;
        this.linkLdapGroupToChannel = linkLdapGroupToChannel;
        this.ensureOpenldap = ensureOpenldap;
        this.createKeycloakUser = createKeycloakUser;
        this.deleteKeycloakUser = deleteKeycloakUser;
        this.samlServerConfig = samlServerConfig;
        this.ensureKeycloak = ensureKeycloak;
        this.generateKeycloakUser = generateKeycloakUser;
        this.suspendKeycloakUser = suspendKeycloakUser;
        this.keycloakSamlDescriptorUrl = keycloakSamlDescriptorUrl;
        this.openidServerConfig = openidServerConfig;
        this.ensureKeycloakOpenId = ensureKeycloakOpenId;
        this.enableUserMfa = enableUserMfa;
        this.disableMfa = disableMfa;
        this.ensureServerEnv = ensureServerEnv;
        this.ensureSiteUrl = ensureSiteUrl;
        this.elasticsearchServerConfig = elasticsearchServerConfig;
        this.opensearchServerConfig = opensearchServerConfig;
        this.ensureElasticsearch = ensureElasticsearch;
        this.ensureOpensearch = ensureOpensearch;
        this.listMinioObjectKeys = listMinioObjectKeys;
        this.ensureMinio = ensureMinio;
        this.ensureAzurite = ensureAzurite;
        this.ensureLocalFile = ensureLocalFile;
        this.ensurePostgresSearch = ensurePostgresSearch;
        this.ensureFeatureFlag = ensureFeatureFlag;
        this.listAzuriteBlobNames = listAzuriteBlobNames;
        this.runMmctl = runMmctl;
        this.ensureMmctl = ensureMmctl;

        // ./test_action
        this.toBeFocusedWithFocusVisible = toBeFocusedWithFocusVisible;
        this.hideDynamicChannelsContent = hideDynamicChannelsContent;
        this.waitForAnimationEnd = waitForAnimationEnd;
        this.waitUntil = waitUntil;
        this.logFocusedElement = logFocusedElement;

        // unauthenticated page
        this.loginPage = new pages.LoginPage(page);
        this.landingLoginPage = new pages.LandingLoginPage(page, isMobile);
        this.signupPage = new pages.SignupPage(page);
        this.selectTeamPage = new pages.SelectTeamPage(page);
        this.verifyEmailPage = new pages.VerifyEmailPage(page);
        this.mfaSetupPage = new pages.MfaSetupPage(page);
        this.resetPasswordPage = new pages.ResetPasswordPage(page);
        this.keycloakLoginPage = new pages.KeycloakLoginPage(page);
        this.errorPage = new pages.ErrorPage(page);
        this.emailToOAuthPage = new pages.EmailToOAuthPage(page);
        this.oauthToEmailPage = new pages.OAuthToEmailPage(page);
        this.emailToLdapPage = new pages.EmailToLdapPage(page);
        this.ldapToEmailPage = new pages.LdapToEmailPage(page);

        // Same default page as above, post-login
        this.channelsPage = new pages.ChannelsPage(page);

        // ./mock_browser_api
        this.stubNotification = stubNotification;
        this.clearCapturedNotifications = clearCapturedNotifications;
        this.waitForNotification = waitForNotification;
        this.clickNotification = clickNotification;
        this.mockWebsockets = mockWebsockets;
        this.connectWebsockets = connectWebsockets;
        this.closeWebsockets = closeWebsockets;

        // ./server
        this.createNewUserProfile = createNewUserProfile;
        this.createNewTeam = createNewTeam;
        this.makeClient = makeClient;
        this.setDefaultOnboardingPreferences = setDefaultOnboardingPreferences;

        // ./visual
        this.matchSnapshot = matchSnapshot;

        // ./util
        this.duration = duration;
        this.wait = wait;
        this.newTestPassword = newTestPassword;
        this.simpleEmailRe = simpleEmailRe;

        this.random = {
            id: getRandomId,
            channel: createRandomChannel,
            post: createRandomPost,
            team: createRandomTeam,
            user: createRandomUser,
            userWithAttributes: createUserWithAttributes,
        };

        this.hasSeenLandingPage = async (url = '/') => {
            // Visit the base URL to be able to set the localStorage
            await page.goto(url);
            return waitUntilLocalStorageIsSet(page, '__landingPageSeen__', 'true');
        };
    }
}

export class AxeBuilderExtended {
    readonly builder: (page: Page, options?: AxeBuilderOptions) => AxeBuilder;

    // See https://github.com/dequelabs/axe-core/blob/master/doc/API.md#axe-core-tags
    readonly tags: string[] = ['wcag2a', 'wcag2aa', 'wcag21aa'];

    constructor() {
        this.builder = (page: Page, options: AxeBuilderOptions = {}) => {
            // See https://github.com/dequelabs/axe-core/blob/master/doc/rule-descriptions.md#wcag-20-level-a--aa-rules
            const disabledRules: string[] = [];

            if (options.disableColorContrast) {
                // Disabled in pages due to impact to overall theme of Mattermost.
                // Option: make use of custom theme to improve color contrast.
                disabledRules.push('color-contrast');
            }

            if (options.disableLinkInTextBlock) {
                // Disabled in pages due to impact to overall theme of Mattermost.
                // Option: make use of custom theme to improve color contrast.
                disabledRules.push('link-in-text-block');
            }

            return new AxeBuilder({page}).withTags(this.tags).disableRules(disabledRules);
        };
    }

    violationFingerprints(accessibilityScanResults: AxeResults) {
        const fingerprints = accessibilityScanResults.violations.map((violation) => ({
            rule: violation.id,
            description: violation.description,
            helpUrl: violation.helpUrl,
            targets: violation.nodes.map((node) => {
                return {target: node.target, impact: node.impact, html: node.html};
            }),
        }));

        return JSON.stringify(fingerprints, null, 2);
    }
}

async function waitUntilLocalStorageIsSet(page: Page, key: string, value: string, timeout = duration.ten_sec) {
    await waitUntil(
        () =>
            page.evaluate(
                ({key, value}) => {
                    if (localStorage.getItem(key) === value) {
                        return true;
                    }
                    localStorage.setItem(key, value);
                    return false;
                },
                {key, value},
            ),
        {timeout},
    );
}
