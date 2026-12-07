// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

export {makeClient} from './client';
export {PlaywrightClient4} from './playwright_client';
export {createRandomChannel} from './channel';
export {getOnPremServerConfig, mergeWithOnPremServerConfig} from './default_config';
export {initSetup, getAdminClient} from './init';
export {createRandomPost} from './post';
export {createNewTeam, createRandomTeam} from './team';
export {
    createNewUserProfile,
    createRandomUser,
    ensureChannelIntroActions,
    getDefaultAdminUser,
    isOutsideRemoteUserHour,
    setDefaultOnboardingPreferences,
} from './user';
export {extractEmailLink, getRecentEmail} from './email';
export type {InbucketEmail} from './email';
export {
    enableAIBridgeTestMode,
    configureAIBridgeMock,
    getAIBridgeMock,
    resetAIBridgeMock,
    createMockAIAgent,
    rewriteCompletion,
    recapCompletion,
} from './ai_bridge';
export {
    createUserWithAttributes,
    enableABAC,
    disableABAC,
    navigateToABACPage,
    navigateToPermissionPoliciesPage,
    navigateToAttributeBasedAccessPage,
    createBasicPolicy,
    createAdvancedPolicy,
    editPolicy,
    deletePolicy,
    runSyncJob,
    verifyUserInChannel,
    verifyUserNotInChannel,
    updateUserAttributes,
} from './abac_helpers';
export {installAndEnablePlugin, isPluginActive, getPluginStatus} from './plugin';
export {
    buildWebappPluginBundle,
    ensureTestWebappPlugins,
    postAuthTestPluginId,
    preAuthTestPluginId,
    removeTestWebappPlugins,
    testWebappPluginMarkerTestId,
    testWebappPluginRoute,
} from './test_webapp_plugin';
export type {WebappPluginBundleOptions} from './test_webapp_plugin';
export {isWebhookTestServerReachable, setupWebhookTestServer} from './webhook_server';
export {
    generateLdapUser,
    createLdapUser,
    updateLdapUser,
    deleteLdapUser,
    createLdapGroup,
    deleteLdapGroup,
    linkLdapGroupToChannel,
    ldapServerConfig,
    ensureOpenldap,
} from './openldap';
export type {LdapUser} from './openldap';
export {
    generateKeycloakUser,
    createKeycloakUser,
    deleteKeycloakUser,
    suspendKeycloakUser,
    samlServerConfig,
    keycloakSamlDescriptorUrl,
    ensureKeycloak,
    openidServerConfig,
    ensureKeycloakOpenId,
} from './keycloak';
export type {KeycloakUser} from './keycloak';
export {listMinioObjectKeys, ensureMinio} from './minio';
export {elasticsearchServerConfig, ensureElasticsearch} from './elasticsearch';
export {opensearchServerConfig, ensureOpensearch} from './opensearch';
export {ensureAzurite, listAzuriteBlobNames} from './azurite';
export {ensureServerEnv, ensureSiteUrl} from './server_env';
export {ensureLocalFile} from './filestore';
export {ensurePostgresSearch} from './postgres_search';
export {ensureFeatureFlag} from './feature_flags';
export {generateTotp, enableUserMfa, disableMfa} from './mfa';
export {runMmctl, runMmctlLocal, ensureMmctl} from './mmctl';
export type {MmctlResult} from './mmctl';
